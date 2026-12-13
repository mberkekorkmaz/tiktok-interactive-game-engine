package main

// Doğrudan bağlantı: tarayıcı açmadan TikTok'un yayın akışına bağlanır.
//
// Yol, açık kaynak tiktok-live-connector 2.5.0 kütüphanesinden (AGPL-3.0, 18. madde: TikTok LIVE oyunları için
// AGPL'ye girmeden kullanım izni) Go'ya aktarılmıştır:
//  1. Oda numarası TikTok'un yayın sayfasından (SIGI_STATE) ya da api-live/user/room'dan okunur.
//  2. İmzalı bağlantı Euler Stream'den istenir (/webcast/rooms/{oda}/connect). Ücretsiz katman IP başına sınırlıdır;
//     klasörde euler-anahtari.txt varsa o anahtar kullanılır.
//  3. Dönen pushServer adresine WebSocket açılır, oda giriş iletisi yollanır, 10 sn'de bir kalp atışı gider,
//     needAck isteyen paketlere alındı yanıtı verilir. Gelen çerçeveler webcast.go'daki çözücüye gider.
// Motor hiçbir yorum ya da hediye göndermez; yalnız okur.

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// sinirHatasi: imza servisinin kullanım sınırı doldu; söylenen süre beklenir, tarayıcı yoluna geçilmez.
type sinirHatasi struct{ bekle time.Duration }

func (e *sinirHatasi) Error() string {
	return fmt.Sprintf("imza servisinin kullanım sınırı doldu (429), %d sn sonra yeniden denenecek", int(e.bekle.Seconds()))
}

var (
	errYayinYok = errors.New("yayın açık değil")
	errImza     = errors.New("imza alınamadı")
)

const ddTarayici = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36"

var imzaKok = func() string {
	if v := os.Getenv("BEQO_IMZA"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "https://api.eulerstream.com"
}()

// dogrudan: bir bağlantı denemesinin durumu; tiktokKapat kapatır.
type dogrudan struct {
	h     *hat
	k     sync.Mutex
	bitti chan struct{}
	once  sync.Once
}

func (d *dogrudan) kapat() {
	d.once.Do(func() { close(d.bitti) })
	d.k.Lock()
	if d.h != nil {
		d.h.c.Close()
	}
	d.k.Unlock()
}
func (d *dogrudan) kapandi() bool {
	select {
	case <-d.bitti:
		return true
	default:
		return false
	}
}
func (d *dogrudan) bekle(s time.Duration) bool {
	select {
	case <-d.bitti:
		return false
	case <-time.After(s):
		return true
	}
}

// dogrudanDongu: bağlanır, koparsa yeniden dener. İmza art arda alınamazsa tarayıcı yoluna geçer.
func (m *motor) dogrudanDongu(ad string, d *dogrudan) {
	imzaHata, yokSay, ara := 0, 0, 5*time.Second
	for !d.kapandi() {
		bas := time.Now()
		err := m.dogrudanBaglan(ad, d)
		if d.kapandi() {
			return
		}
		var sh *sinirHatasi
		if time.Since(bas) > 2*time.Minute { // uzun süre bağlı kaldıysa bekleme baştan
			ara = 5 * time.Second
		}
		switch {
		case errors.As(err, &sh):
			m.tani("doğrudan: %v", err)
			m.durumYaz(func(x *durum) { x.Kaynak = "koptu" })
			d.bekle(sh.bekle)
		case errors.Is(err, errYayinYok):
			imzaHata = 0
			if yokSay++; yokSay == 1 || yokSay%10 == 0 {
				m.tani("doğrudan: @%s şu an yayında görünmüyor, bekleniyor", ad)
			}
			m.durumYaz(func(x *durum) { x.Kaynak = "sayfa" })
			d.bekle(15 * time.Second)
		case errors.Is(err, errImza):
			m.tani("doğrudan: %v", err)
			if imzaHata++; imzaHata >= 2 && os.Getenv("BEQO_YALNIZ_DOGRUDAN") == "" {
				m.tani("doğrudan bağlantı olmadı, tarayıcı yoluna geçiliyor")
				m.k.Lock()
				ayni := m.dd == d
				m.dd = nil
				m.k.Unlock()
				if ayni {
					m.tarayiciYolu(ad)
				}
				return
			}
			d.bekle(10 * time.Second)
		default:
			yokSay = 0
			if err != nil {
				m.tani("doğrudan: hat kapandı: %v", err)
			}
			m.serileriKapat(0)
			m.durumYaz(func(x *durum) {
				if x.Kaynak != "bitti" {
					x.Kaynak = "koptu"
				}
			})
			// her deneme imza servisinden yeni istek ister: art arda olmazsa bekleme uzar (sınır dolmasın)
			d.bekle(ara)
			ara = min(ara*2, 2*time.Minute)
		}
	}
}

// odaBul: yayının oda numarası ve açık olup olmadığı. TikTok'un kendi sayfası, imza gerekmez.
func odaBul(c *http.Client, kok, ad string) (string, bool, error) {
	r, err := ddIstek(c, kok+"/@"+url.PathEscape(ad)+"/live")
	if err == nil {
		b, _ := io.ReadAll(io.LimitReader(r.Body, 8<<20))
		r.Body.Close()
		if m := regexp.MustCompile(`<script id="SIGI_STATE" type="application/json">(.*?)</script>`).FindSubmatch(b); m != nil {
			var s struct {
				LiveRoom struct {
					LiveRoomUserInfo struct {
						User struct {
							RoomID string `json:"roomId"`
							Status int    `json:"status"`
						} `json:"user"`
						LiveRoom struct {
							Status int `json:"status"`
						} `json:"liveRoom"`
					} `json:"liveRoomUserInfo"`
				} `json:"LiveRoom"`
			}
			if json.Unmarshal(m[1], &s) == nil && s.LiveRoom.LiveRoomUserInfo.User.RoomID != "" {
				u := s.LiveRoom.LiveRoomUserInfo
				return u.User.RoomID, u.User.Status == 2 || u.LiveRoom.Status == 2, nil
			}
		}
	}
	q := url.Values{"aid": {"1988"}, "app_name": {"tiktok_web"}, "device_platform": {"web_pc"}, "uniqueId": {ad}, "sourceType": {"54"}}
	r, err = ddIstek(c, kok+"/api-live/user/room/?"+q.Encode())
	if err != nil {
		return "", false, err
	}
	defer r.Body.Close()
	var j struct {
		StatusCode int `json:"statusCode"`
		Data       struct {
			User struct {
				RoomID string `json:"roomId"`
				Status int    `json:"status"`
			} `json:"user"`
			LiveRoom struct {
				Status int `json:"status"`
			} `json:"liveRoom"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&j); err != nil {
		return "", false, fmt.Errorf("oda bilgisi okunamadı: %w", err)
	}
	if j.Data.User.RoomID == "" {
		return "", false, fmt.Errorf("oda bulunamadı (kod %d)", j.StatusCode)
	}
	return j.Data.User.RoomID, j.Data.User.Status == 2 || j.Data.LiveRoom.Status == 2, nil
}

func ddIstek(c *http.Client, adres string) (*http.Response, error) {
	q, err := http.NewRequest("GET", adres, nil)
	if err != nil {
		return nil, err
	}
	q.Header.Set("User-Agent", ddTarayici)
	q.Header.Set("Accept-Language", "tr-TR,tr;q=0.9,en;q=0.8")
	q.Header.Set("Referer", "https://www.tiktok.com/")
	return c.Do(q)
}

// eulerAnahtari: isteğe bağlı Euler Stream anahtarı. BEQO_IMZA ortam değişkeninden ya da exe'nin yanındaki
// euler-anahtari.txt dosyasından okunur; koda gömülmez, yoksa anahtarsız (ücretsiz) imza kullanılır.
func eulerAnahtari() string {
	a := strings.TrimSpace(os.Getenv("BEQO_IMZA"))
	if a == "" {
		y, _ := os.Executable()
		b, err := os.ReadFile(filepath.Join(filepath.Dir(y), "euler-anahtari.txt"))
		if err != nil {
			return ""
		}
		a = strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff"))
	}
	if regexp.MustCompile(`^[\w.\-]{8,256}$`).MatchString(a) {
		return a
	}
	return ""
}

// dogrudanBaglan: tek bir bağlantı. Hat kapanınca döner.
func (m *motor) dogrudanBaglan(ad string, d *dogrudan) error {
	kav := &kavanoz{m: map[string]string{}}
	c := &http.Client{Timeout: 15 * time.Second, Jar: kav}
	oda, acik, err := odaBul(c, m.kok, ad)
	if err != nil {
		return fmt.Errorf("%w: yayının odası bulunamadı (%v)", errImza, err)
	}
	if !acik {
		return errYayinYok
	}
	// imza
	q := url.Values{"client": {"ttlive-node"}, "user_agent": {ddTarayici}, "client_enter": {"true"}, "platform": {"web"}}
	anahtar := eulerAnahtari()
	if anahtar != "" {
		q.Set("apiKey", anahtar)
	}
	iq, _ := http.NewRequest("GET", imzaKok+"/webcast/rooms/"+url.PathEscape(oda)+"/connect?"+q.Encode(), nil)
	iq.Header.Set("Accept", "application/protobuf,application/json")
	iq.Header.Set("User-Agent", "beqo-play/"+Surum)
	if anahtar != "" {
		iq.Header.Set("x-api-key", anahtar)
	}
	ir, err := c.Do(iq)
	if err != nil {
		return fmt.Errorf("%w: imza sunucusuna ulaşılamadı (%v)", errImza, err)
	}
	govde, _ := io.ReadAll(io.LimitReader(ir.Body, 8<<20))
	ir.Body.Close()
	switch {
	case ir.StatusCode == 429:
		bekle := 60
		if v, err := strconv.Atoi(ir.Header.Get("Retry-After")); err == nil && v > 0 {
			bekle = v
		}
		return &sinirHatasi{time.Duration(min(max(bekle, 20), 600)) * time.Second}
	case ir.StatusCode != 200:
		return fmt.Errorf("%w: imza sunucusu %d döndü: %.160s", errImza, ir.StatusCode, govde)
	case ir.Header.Get("X-Set-Tt-Cookie") == "":
		return fmt.Errorf("%w: imza sunucusu çerez vermedi", errImza)
	}
	if v := ir.Header.Get("X-Room-Id"); v != "" {
		oda = v
	}
	go m.hediyeListesiCek(c, oda)
	sonuc, err := coz(govde)
	if err != nil {
		return fmt.Errorf("%w: imza yanıtı çözülemedi", errImza)
	}
	itme, imleç, ek := sonuc.yazi(10), sonuc.yazi(2), sonuc.yazi(5)
	if itme == "" || imleç == "" {
		return fmt.Errorf("%w: imza yanıtında bağlantı adresi yok", errImza)
	}
	var gorulen gorulenler
	m.paketIsle(govde, &gorulen, false) // ilk paket: bağlanmadan önceki geçmiş, yalnız "görüldü" sayılır
	// çerezler: TikTok sayfasından gelenler + imza sunucusunun verdiği
	cerez := kav.hepsi()
	if p := strings.SplitN(strings.SplitN(ir.Header.Get("X-Set-Tt-Cookie"), ";", 2)[0], "=", 2); len(p) == 2 && p[0] != "" {
		cerez[jsCoz(p[0])] = jsCoz(p[1])
	}
	delete(cerez, "sessionid")
	delete(cerez, "sessionid_ss")
	delete(cerez, "sid_tt")
	delete(cerez, "tt-target-idc")
	var cl []string
	for k, v := range cerez {
		cl = append(cl, jsKodla(k)+"="+jsKodla(v))
	}
	// WebSocket adresi (kütüphanedeki varsayılanlarla aynı sıra)
	surum := strings.TrimPrefix(ddTarayici, "Mozilla/")
	pa := [][2]string{{"version_code", "180800"}, {"aid", "1988"}, {"app_language", "tr-TR"}, {"app_name", "tiktok_web"}, {"browser_platform", "Win32"}, {"browser_language", "tr-TR"},
		{"browser_name", "Mozilla"}, {"browser_version", surum}, {"browser_online", "true"}, {"cookie_enabled", "true"}, {"tz_name", "Europe/Istanbul"}, {"device_platform", "web"},
		{"identity", "audience"}, {"live_id", "12"}, {"webcast_language", "tr-TR"}, {"ws_direct", "0"}, {"sup_ws_ds_opt", "1"}, {"update_version_code", "2.0.0"}, {"did_rule", "3"},
		{"screen_height", "1080"}, {"screen_width", "1920"}, {"heartbeat_duration", "0"}, {"resp_content_type", "protobuf"}, {"history_comment_count", "6"}, {"client_enter", "1"},
		{"last_rtt", strconv.Itoa(100 + int(time.Now().UnixNano()%100))}, {"compress", "gzip"}, {"room_id", oda}, {"internal_ext", ek}, {"cursor", imleç}}
	for _, x := range sonuc[7] {
		e, err := coz(x.b)
		if err == nil && e.yazi(1) != "" && e.yazi(2) != "" {
			pa = append(pa, [2]string{e.yazi(1), e.yazi(2)})
		}
	}
	var sb strings.Builder
	for i, x := range pa {
		if i > 0 {
			sb.WriteByte('&')
		}
		sb.WriteString(url.QueryEscape(x[0]) + "=" + url.QueryEscape(x[1]))
	}
	adres := itme + "?" + sb.String() + "&version_code=270000"
	h, err := wssAc(adres, map[string]string{"User-Agent": ddTarayici, "Cookie": strings.Join(cl, "; ")})
	if err != nil {
		return fmt.Errorf("TikTok WebSocket açılamadı: %v", err)
	}
	d.k.Lock()
	if d.kapandi() {
		d.k.Unlock()
		h.c.Close()
		return nil
	}
	d.h = h
	d.k.Unlock()
	defer h.c.Close()
	if u, err := url.Parse(itme); err == nil {
		m.tani("doğrudan: yayın hattı açıldı: %s%s (oda %s)", u.Host, u.Path, oda)
	}
	odaNo, _ := strconv.ParseUint(oda, 10, 64)
	// oda girişi
	var benzersiz [8]byte
	rand.Read(benzersiz[:])
	giris := pbVarint(nil, 1, odaNo)                                       // roomId
	giris = pbVarint(giris, 4, 12)                                         // liveId
	giris = pbBayt(giris, 5, []byte("audience"))                           // identity
	giris = pbVarint(giris, 8, binary.BigEndian.Uint64(benzersiz[:])>>2|1) // enterUniqueId
	giris = pbBayt(giris, 9, []byte("0"))                                  // filterWelcomeMsg
	h.yolla(0x2, itmeCercevesi(0, "im_enter_room", giris))
	// kalp atışı
	dur := make(chan struct{})
	defer close(dur)
	go func() {
		seq := uint64(1)
		for {
			select {
			case <-dur:
				return
			case <-time.After(10 * time.Second):
			}
			hb := pbVarint(pbVarint(nil, 1, odaNo), 2, seq)
			if h.yolla(0x2, itmeCercevesi(0, "hb", hb)) != nil {
				return
			}
			seq++
		}
	}()
	ilk := true
	for {
		b, err := h.oku()
		if err != nil {
			if d.kapandi() {
				return nil
			}
			return err
		}
		cv, err := coz(b)
		if err != nil {
			continue
		}
		tur := cv.yazi(7)
		if tur == "im_enter_room_resp" {
			m.tani("doğrudan: odaya girildi")
			continue
		}
		if tur != "msg" {
			continue
		}
		if ilk {
			ilk = false
			m.tani("doğrudan: ilk çerçeve geldi, %d bayt", len(b))
		}
		// alındı yanıtı
		if paket, err := gzipAc(cv.son(8).b); err == nil {
			if p, err := coz(paket); err == nil && p.son(9).n == 1 && p.yazi(5) != "" {
				h.yolla(0x2, itmeCercevesi(cv.son(2).n, "ack", []byte(p.yazi(5))))
			}
		}
		if m.cerceveIsle(b, &gorulen) {
			m.durumYaz(func(x *durum) {
				if x.Kaynak != "bitti" {
					x.Kaynak = "bagli"
				}
			})
		}
	}
}

// kavanoz: TikTok çerezleri yola ve alan adına bağlı değil; kütüphanedeki gibi ada göre tek yerde tutulur.
type kavanoz struct {
	k sync.Mutex
	m map[string]string
}

func (j *kavanoz) SetCookies(_ *url.URL, l []*http.Cookie) {
	j.k.Lock()
	defer j.k.Unlock()
	for _, c := range l {
		if c.MaxAge < 0 {
			delete(j.m, c.Name)
		} else {
			j.m[jsCoz(c.Name)] = jsCoz(c.Value)
		}
	}
}
func (j *kavanoz) Cookies(*url.URL) (l []*http.Cookie) {
	j.k.Lock()
	defer j.k.Unlock()
	for k, v := range j.m {
		l = append(l, &http.Cookie{Name: k, Value: v})
	}
	return
}
func (j *kavanoz) hepsi() map[string]string {
	j.k.Lock()
	defer j.k.Unlock()
	h := map[string]string{}
	for k, v := range j.m {
		h[k] = v
	}
	return h
}

// jsCoz / jsKodla: JavaScript'in decodeURIComponent / encodeURIComponent'i (kütüphanenin çerez biçimi).
// TikTok çerezleri zaten kodlu gelir (ttwid=1%7C…); bir kez çözülüp bir kez kodlanır, iki kez kodlanırsa
// TikTok "extract cookie component fail" der.
func jsCoz(s string) string {
	if v, err := url.PathUnescape(s); err == nil {
		return v
	}
	return s
}
func jsKodla(s string) string {
	return strings.NewReplacer("+", "%20", "%21", "!", "%27", "'", "%28", "(", "%29", ")", "%2A", "*").Replace(url.QueryEscape(s))
}

// itmeCercevesi: WebcastPushFrame (logId 2, payloadEncoding 6, payloadType 7, payload 8).
func itmeCercevesi(logID uint64, tur string, yuk []byte) []byte {
	var b []byte
	if logID != 0 {
		b = pbVarint(b, 2, logID)
	}
	b = pbBayt(b, 6, []byte("pb"))
	b = pbBayt(b, 7, []byte(tur))
	return pbBayt(b, 8, yuk)
}

func pbAnahtar(b []byte, alan, tur int) []byte { return binary.AppendUvarint(b, uint64(alan<<3|tur)) }
func pbVarint(b []byte, alan int, v uint64) []byte {
	return binary.AppendUvarint(pbAnahtar(b, alan, 0), v)
}
func pbBayt(b []byte, alan int, v []byte) []byte {
	return append(binary.AppendUvarint(pbAnahtar(b, alan, 2), uint64(len(v))), v...)
}

// wssAc: TLS üzerinden WebSocket (TikTok'un itme sunucusu için), ek başlıklarla.
func wssAc(adres string, baslik map[string]string) (*hat, error) {
	u, err := url.Parse(adres)
	if err != nil {
		return nil, err
	}
	host := u.Host
	if u.Port() == "" {
		if u.Scheme == "ws" {
			host += ":80"
		} else {
			host += ":443"
		}
	}
	var c net.Conn
	dl := &net.Dialer{Timeout: 10 * time.Second}
	if u.Scheme == "ws" {
		c, err = dl.Dial("tcp", host)
	} else {
		c, err = tls.DialWithDialer(dl, "tcp", host, &tls.Config{ServerName: u.Hostname()})
	}
	if err != nil {
		return nil, err
	}
	c.SetDeadline(time.Now().Add(15 * time.Second))
	ham := make([]byte, 16)
	rand.Read(ham)
	anahtar := base64.StdEncoding.EncodeToString(ham)
	var sb strings.Builder
	fmt.Fprintf(&sb, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n", u.RequestURI(), u.Host, anahtar)
	for k, v := range baslik {
		if v != "" {
			fmt.Fprintf(&sb, "%s: %s\r\n", k, v)
		}
	}
	sb.WriteString("\r\n")
	if _, err := io.WriteString(c, sb.String()); err != nil {
		c.Close()
		return nil, err
	}
	o := bufio.NewReader(c)
	y, err := http.ReadResponse(o, nil)
	if err != nil {
		c.Close()
		return nil, err
	}
	z := sha1.Sum([]byte(anahtar + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	if y.StatusCode != 101 || !strings.EqualFold(y.Header.Get("Sec-WebSocket-Accept"), base64.StdEncoding.EncodeToString(z[:])) {
		c.Close()
		msg := y.Header.Get("Handshake-Msg")
		return nil, fmt.Errorf("sunucu %d döndü %s", y.StatusCode, msg)
	}
	c.SetDeadline(time.Time{})
	return &hat{c: c, o: o}, nil
}
