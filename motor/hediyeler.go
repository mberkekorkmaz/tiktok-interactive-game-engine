package main

// Hediye kataloğu: TikTok hediyelerinin adı, jeton değeri ve resmi. Panelde "Hediyeler" sayfası ve
// sahnede "hangi hediye ne yapar" kartları buradan beslenir.
//
// Kaynaklar (iyiden kötüye):
//   1. TikTok'un oda hediye listesi (webcast/gift/list). Yayına bağlanınca günde bir kez çekilir; TikTok imzasız
//      isteği geri çevirirse adres Euler Stream'e imzalatılıp yeniden denenir.
//   2. Yayında gerçekten gelen hediyeler: her hediye iletisinde adı, jetonu ve resmi vardır; katalog kendini öğrenir.
//   3. Yerleşik temel liste: bilinen hediyelerin adı ve yaklaşık jetonu (resimsiz). İlk açılışta ve çevrimdışıyken.
// Liste ve resimler ayar klasöründe saklanır; resimler sahneye aynı kökenden (/api/hediye-resim) verilir.

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type hediye struct {
	ID     string `json:"id"`
	Ad     string `json:"ad"`
	Jeton  int    `json:"jeton"`
	Resim  string `json:"resim,omitempty"`  // TikTok'taki asıl adres (yalnız motor kullanır)
	Kaynak string `json:"kaynak,omitempty"` // tiktok, yayin, temel
}

type katalog struct {
	k       sync.Mutex
	m       map[string]*hediye
	cekim   time.Time // TikTok'tan son tam liste
	cekiyor bool
	dizin   string
}

// temel: bilinen hediyeler (yaklaşık jeton; TikTok değerleri bölgeye göre değişebilir, bağlanınca güncellenir)
var temelHediye = []struct {
	ad string
	j  int
}{
	{"Rose", 1}, {"TikTok", 1}, {"GG", 1}, {"Ice Cream Cone", 1}, {"Heart Me", 1}, {"Thumbs Up", 1}, {"Finger Heart", 5}, {"Rosa", 10},
	{"Friendship Necklace", 10}, {"Perfume", 20}, {"Doughnut", 30}, {"Cap", 99}, {"Hand Hearts", 100}, {"Confetti", 100}, {"Paper Crane", 99},
	{"Corgi", 299}, {"Boxing Gloves", 299}, {"Money Gun", 500}, {"Swan", 699}, {"Train", 899}, {"Galaxy", 1000}, {"Fireworks", 1088},
	{"Gerry the Giraffe", 1000}, {"Unicorn Fantasy", 5000}, {"Interstellar", 10000}, {"Rosa Nebula", 15000}, {"Lion", 29999}, {"TikTok Universe", 44999},
}

func yeniKatalog(dizin string) *katalog {
	c := &katalog{m: map[string]*hediye{}, dizin: dizin}
	for _, t := range temelHediye {
		id := "t:" + t.ad
		c.m[id] = &hediye{ID: id, Ad: t.ad, Jeton: t.j, Kaynak: "temel"}
	}
	if dizin != "" {
		if b, err := os.ReadFile(filepath.Join(dizin, "hediyeler.json")); err == nil {
			var v struct {
				Cekim time.Time `json:"cekim"`
				Liste []hediye  `json:"liste"`
			}
			if json.Unmarshal(b, &v) == nil {
				c.cekim = v.Cekim
				for i := range v.Liste {
					h := v.Liste[i]
					if h.ID != "" && h.Kaynak != "temel" {
						c.m[h.ID] = &h
					}
				}
			}
		}
	}
	return c
}

func (c *katalog) kaydet() {
	if c.dizin == "" {
		return
	}
	c.k.Lock()
	v := struct {
		Cekim time.Time `json:"cekim"`
		Liste []hediye  `json:"liste"`
	}{Cekim: c.cekim}
	for _, h := range c.m {
		if h.Kaynak != "temel" {
			v.Liste = append(v.Liste, *h)
		}
	}
	c.k.Unlock()
	b, _ := json.Marshal(v)
	os.MkdirAll(c.dizin, 0o755)
	gecici := filepath.Join(c.dizin, "hediyeler.json.yeni")
	if os.WriteFile(gecici, b, 0o644) == nil {
		os.Rename(gecici, filepath.Join(c.dizin, "hediyeler.json"))
	}
}

// ekle: bir hediyeyi kataloğa koyar; gerçek veri gelince aynı adlı temel kayıt kalkar. Değişti mi döner.
func (c *katalog) ekle(h hediye) bool {
	h.Ad = strings.TrimSpace(h.Ad)
	if h.ID == "" || h.ID == "0" || h.Ad == "" || h.Jeton <= 0 || h.Jeton > 1000000 || len(h.Ad) > 80 {
		return false
	}
	if !resimAdresiUygun(h.Resim) {
		h.Resim = ""
	}
	c.k.Lock()
	defer c.k.Unlock()
	delete(c.m, "t:"+h.Ad)
	if e := c.m[h.ID]; e != nil {
		if h.Resim == "" {
			h.Resim = e.Resim
		}
		if e.Kaynak == "tiktok" && h.Kaynak == "yayin" {
			h.Kaynak = "tiktok"
		}
		if *e == h {
			return false
		}
	}
	c.m[h.ID] = &h
	return true
}

func (c *katalog) liste() (l []hediye, kaynak string, cekim time.Time) {
	c.k.Lock()
	gercek := 0
	for _, h := range c.m {
		if h.Kaynak != "temel" {
			gercek++
		}
	}
	for _, h := range c.m {
		if h.Kaynak == "temel" && gercek >= 20 { // gerçek liste geldiyse yaklaşık kayıtlar gösterilmez
			continue
		}
		l = append(l, *h)
	}
	cekim = c.cekim
	c.k.Unlock()
	sort.Slice(l, func(i, j int) bool {
		if l[i].Jeton != l[j].Jeton {
			return l[i].Jeton < l[j].Jeton
		}
		return l[i].Ad < l[j].Ad
	})
	switch {
	case !cekim.IsZero() && gercek >= 20:
		kaynak = "tiktok"
	case gercek > 0:
		kaynak = "yayin"
	default:
		kaynak = "temel"
	}
	return
}

func resimAdresiUygun(s string) bool {
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	for _, k := range []string{".tiktokcdn.com", ".tiktokcdn-us.com", ".tiktokcdn-eu.com", ".ibyteimg.com", ".byteimg.com", ".ttwstatic.com"} {
		if strings.HasSuffix(h, k) {
			return true
		}
	}
	return false
}

// jsonHediyeler: TikTok ya da imza sunucusunun yanıtındaki hediye nesnelerini biçimden bağımsız bulur.
func jsonHediyeler(v any, kaynak string, l *[]hediye) {
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			jsonHediyeler(e, kaynak, l)
		}
	case map[string]any:
		ad, _ := x["name"].(string)
		j := sayiAl(x["diamond_count"], x["diamondCount"], x["coins"], x["price"])
		id := yaziAl(x["id"], x["gift_id"], x["giftId"])
		if ad != "" && j > 0 && id != "" {
			*l = append(*l, hediye{ID: id, Ad: ad, Jeton: j, Resim: resimAl(x), Kaynak: kaynak})
			return
		}
		for _, e := range x {
			jsonHediyeler(e, kaynak, l)
		}
	}
}

func sayiAl(l ...any) int {
	for _, v := range l {
		switch x := v.(type) {
		case float64:
			return int(x)
		case string:
			if n, err := strconv.Atoi(x); err == nil {
				return n
			}
		}
	}
	return 0
}

func yaziAl(l ...any) string {
	for _, v := range l {
		switch x := v.(type) {
		case float64:
			return strconv.FormatInt(int64(x), 10)
		case string:
			if x != "" {
				return x
			}
		}
	}
	return ""
}

func resimAl(x map[string]any) string {
	for _, k := range []string{"image", "icon"} {
		if r, ok := x[k].(map[string]any); ok {
			for _, a := range []string{"url_list", "urlList", "url"} {
				switch u := r[a].(type) {
				case []any:
					for _, s := range u {
						if s, _ := s.(string); resimAdresiUygun(s) {
							return s
						}
					}
				case string:
					if resimAdresiUygun(u) {
						return u
					}
				}
			}
		}
	}
	for _, k := range []string{"image_url", "imageUrl", "icon_url"} {
		if s, _ := x[k].(string); resimAdresiUygun(s) {
			return s
		}
	}
	return ""
}

var webcastKok = func() string {
	if v := os.Getenv("BEQO_WEBCAST"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "https://webcast.tiktok.com"
}()

// hediyeListesiCek: yayına bağlanınca bir kez çalışır (son tam liste 12 saatten eskiyse).
func (m *motor) hediyeListesiCek(c *http.Client, oda string) {
	k := m.katalog
	k.k.Lock()
	if k.cekiyor || time.Since(k.cekim) < 12*time.Hour {
		k.k.Unlock()
		return
	}
	k.cekiyor = true
	k.k.Unlock()
	defer func() { k.k.Lock(); k.cekiyor = false; k.k.Unlock() }()
	q := url.Values{"aid": {"1988"}, "app_language": {"tr-TR"}, "app_name": {"tiktok_web"}, "browser_language": {"tr-TR"}, "browser_name": {"Mozilla"},
		"browser_online": {"true"}, "browser_platform": {"Win32"}, "browser_version": {strings.TrimPrefix(ddTarayici, "Mozilla/")}, "cookie_enabled": {"true"},
		"device_platform": {"web"}, "webcast_language": {"tr-TR"}, "room_id": {oda}}
	adres := webcastKok + "/webcast/gift/list/?" + q.Encode()
	al := func(a, ua string) []hediye {
		r, err := http.NewRequest("GET", a, nil)
		if err != nil {
			return nil
		}
		r.Header.Set("User-Agent", ua)
		r.Header.Set("Referer", "https://www.tiktok.com/")
		y, err := c.Do(r)
		if err != nil {
			m.tani("hediye listesi: %v", err)
			return nil
		}
		defer y.Body.Close()
		var v any
		if json.NewDecoder(io.LimitReader(y.Body, 16<<20)).Decode(&v) != nil {
			return nil
		}
		var l []hediye
		jsonHediyeler(v, "tiktok", &l)
		return l
	}
	l := al(adres, ddTarayici)
	if len(l) < 10 { // imzasız istek boş döndü: Euler Stream'e imzalat
		if imzali, ua := m.imzala(c, adres); imzali != "" {
			l = al(imzali, ua)
		}
	}
	if len(l) < 10 {
		m.tani("hediye listesi TikTok'tan alınamadı (%d); yayında gelen hediyelerden öğrenilecek", len(l))
		return
	}
	for _, h := range l {
		k.ekle(h)
	}
	k.k.Lock()
	k.cekim = time.Now()
	k.k.Unlock()
	k.kaydet()
	m.tani("hediye listesi alındı: %d hediye", len(l))
	m.k.Lock()
	m.gonder(cerceve("hediyeler", map[string]any{"n": len(l)}))
	m.k.Unlock()
}

func (m *motor) imzala(c *http.Client, adres string) (string, string) {
	govde, _ := json.Marshal(map[string]string{"url": adres, "method": "GET", "userAgent": ddTarayici})
	q := url.Values{"client": {"ttlive-node"}}
	anahtar := eulerAnahtari()
	if anahtar != "" {
		q.Set("apiKey", anahtar)
	}
	r, _ := http.NewRequest("POST", imzaKok+"/tiktok/sign_url?"+q.Encode(), bytes.NewReader(govde))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("User-Agent", "beqo-play/"+Surum)
	if anahtar != "" {
		r.Header.Set("x-api-key", anahtar)
	}
	y, err := c.Do(r)
	if err != nil {
		return "", ""
	}
	defer y.Body.Close()
	var v struct {
		Response struct {
			SignedURL string `json:"signedUrl"`
			UserAgent string `json:"userAgent"`
		} `json:"response"`
	}
	if y.StatusCode != 200 || json.NewDecoder(io.LimitReader(y.Body, 1<<20)).Decode(&v) != nil || v.Response.SignedURL == "" {
		m.tani("hediye listesi: imza sunucusu %d döndü", y.StatusCode)
		return "", ""
	}
	ua := v.Response.UserAgent
	if ua == "" {
		ua = ddTarayici
	}
	return v.Response.SignedURL, ua
}

// hediyeOgren: yayında gelen bir hediye iletisinin ayrıntısı (giftDetails) kataloğa yazılır.
func (m *motor) hediyeOgren(id, ad, jeton string, resimler []deger) {
	if m.katalog == nil {
		return
	}
	j, _ := strconv.Atoi(jeton)
	h := hediye{ID: id, Ad: ad, Jeton: j, Kaynak: "yayin"}
	for _, r := range resimler {
		if s := string(r.b); resimAdresiUygun(s) {
			h.Resim = s
			break
		}
	}
	if m.katalog.ekle(h) {
		go m.katalog.kaydet()
	}
}

var resimIstemci = &http.Client{Timeout: 12 * time.Second}

// hediyeResim: resmi ayar klasöründe önbelleğe alıp aynı kökenden verir (sahnedeki tuval kirlenmesin, çevrimdışı da çalışsın).
func (m *motor) hediyeResim(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	m.katalog.k.Lock()
	h := m.katalog.m[id]
	adres := ""
	if h != nil {
		adres = h.Resim
	}
	m.katalog.k.Unlock()
	if adres == "" {
		http.NotFound(w, r)
		return
	}
	s := sha1.Sum([]byte(adres))
	dosya := ""
	if m.katalog.dizin != "" {
		dosya = filepath.Join(m.katalog.dizin, "hediye-resim", hex.EncodeToString(s[:10]))
		if b, err := os.ReadFile(dosya); err == nil {
			w.Header().Set("Cache-Control", "max-age=86400")
			w.Header().Set("Content-Type", http.DetectContentType(b))
			w.Write(b)
			return
		}
	}
	q, _ := http.NewRequest("GET", adres, nil)
	q.Header.Set("User-Agent", ddTarayici)
	y, err := resimIstemci.Do(q)
	if err != nil {
		http.Error(w, "resim alınamadı", 502)
		return
	}
	defer y.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(y.Body, 2<<20))
	tur := http.DetectContentType(b)
	if y.StatusCode != 200 || !strings.HasPrefix(tur, "image/") {
		http.Error(w, "resim alınamadı", 502)
		return
	}
	if dosya != "" {
		os.MkdirAll(filepath.Dir(dosya), 0o755)
		os.WriteFile(dosya, b, 0o644)
	}
	w.Header().Set("Cache-Control", "max-age=86400")
	w.Header().Set("Content-Type", tur)
	w.Write(b)
}

func (m *motor) hediyelerAPI(w http.ResponseWriter, r *http.Request) {
	l, kaynak, cekim := m.katalog.liste()
	type cikti struct {
		ID     string `json:"id"`
		Ad     string `json:"ad"`
		Jeton  int    `json:"jeton"`
		Resim  bool   `json:"resim"`
		Kaynak string `json:"kaynak"`
	}
	o := struct {
		Kaynak string    `json:"kaynak"`
		Cekim  time.Time `json:"cekim,omitzero"`
		Liste  []cikti   `json:"liste"`
	}{Kaynak: kaynak, Cekim: cekim, Liste: []cikti{}}
	for _, h := range l {
		o.Liste = append(o.Liste, cikti{h.ID, h.Ad, h.Jeton, h.Resim != "", h.Kaynak})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(o)
}
