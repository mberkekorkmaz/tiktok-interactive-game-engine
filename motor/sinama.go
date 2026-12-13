package main

// Tanı günlüğü ve motorun kendini sınaması: TikTok yerine bu bilgisayardaki küçük bir yayın sayfası açılır, aynı tarayıcı,
// aynı okuma ve aynı çözme yolundan yorum, beğeni, takip ve hediye geçirilir.

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"sort"
	"strings"
	"time"
)

func (m *motor) tani(bicim string, a ...any) {
	s := time.Now().Format("15:04:05 ") + fmt.Sprintf(bicim, a...)
	m.k.Lock()
	if m.gunluk = append(m.gunluk, s); len(m.gunluk) > 300 {
		m.gunluk = m.gunluk[len(m.gunluk)-300:]
	}
	m.k.Unlock()
}
func (m *motor) turSay(tur string, err error) {
	if err != nil {
		tur += " (çözülemedi)"
	}
	m.k.Lock()
	if len(m.turler) < 200 || m.turler[tur] > 0 {
		m.turler[tur]++
	}
	m.k.Unlock()
}

// taniMetni: izleyici adı ve ileti içeriği taşımaz, rahatça paylaşılır.
func (m *motor) taniMetni() string {
	m.k.Lock()
	defer m.k.Unlock()
	b := &strings.Builder{}
	fmt.Fprintf(b, "%s %s, %s/%s\ndurum: %s, hesap: @%s, izleyici: %d, gelen olay: %d\ntarayıcılar: %s\n\n", Ad, Surum, runtime.GOOS, runtime.GOARCH, m.d.Kaynak, m.d.Hesap, m.d.Izleyici, m.d.Gercek, strings.Join(tarayicilar(), ", "))
	l := []string{}
	for t, n := range m.turler {
		l = append(l, fmt.Sprintf("%s: %d", t, n))
	}
	sort.Strings(l)
	fmt.Fprintf(b, "gelen ileti türleri\n%s\n\ngünlük\n%s\n", strings.Join(l, "\n"), strings.Join(m.gunluk, "\n"))
	return b.String()
}

type adim struct {
	Ad    string `json:"ad"`
	Tamam bool   `json:"tamam"`
	Not   string `json:"not,omitempty"`
}

func (m *motor) sina(kok string) []adim {
	m.sinaK.Lock()
	defer m.sinaK.Unlock()
	n := yeniMotor()
	n.kok, n.profil = kok+"/sinama", "sinama"
	c := make(chan []byte, 512)
	n.dinle[c] = true
	l := []adim{}
	ekle := func(ad string, ok bool, not string) bool {
		l = append(l, adim{ad, ok, not})
		m.tani("sınama: %s: %v %s", ad, ok, not)
		return ok
	}
	n.ayar["baglanti"] = "tarayici" // öz sınama yedek yolu (tarayıcı) sınar
	n.tiktokAc("beqo")
	n.k.Lock()
	k, g := n.d.Kaynak, strings.Join(n.gunluk, " | ")
	n.k.Unlock()
	defer n.tiktokKapat()
	if !ekle("Tarayıcı bulundu", k != "tarayici-yok", "") || !ekle("Yayın penceresi açıldı", k != "hata", map[bool]string{true: g}[k == "hata"]) {
		return l
	}
	var y, b, t bool
	jeton, son := 0, time.After(15*time.Second)
bekle:
	for !(y && b && t && jeton >= 11) {
		select {
		case v := <-c:
			s := string(v)
			var o Olay
			if !strings.HasPrefix(s, "event: olay") || json.Unmarshal([]byte(s[strings.Index(s, "data: ")+6:]), &o) != nil {
				continue
			}
			y = y || (o.Tur == "yorum" && o.Metin == "merhaba şğı")
			b = b || (o.Tur == "begeni" && o.Adet == 15)
			t = t || o.Tur == "takip"
			jeton += o.Jeton
		case <-son:
			break bekle
		}
	}
	ekle("Yorum okundu", y, "")
	ekle("Beğeni okundu", b, "")
	ekle("Takip okundu", t, "")
	ekle("Hediyeler doğru sayıldı", jeton == 11, fmt.Sprintf("%d / 11 jeton", jeton))
	return l
}

/* ikili ileti yazıcıları (yalnız sınama) */
func pSayi(no int, v uint64) []byte {
	return binary.AppendUvarint(binary.AppendUvarint(nil, uint64(no)<<3), v)
}
func pIc(no int, p ...[]byte) []byte {
	g := bytes.Join(p, nil)
	return append(binary.AppendUvarint(binary.AppendUvarint(nil, uint64(no)<<3|2), uint64(len(g))), g...)
}
func sinamaPaketleri() [][]byte {
	no := uint64(1000)
	kim := func(alan int, ad string) []byte {
		return pIc(alan, pSayi(1, 70000000000+uint64(len(ad))), pIc(3, []byte(ad)), pIc(38, []byte(ad)))
	}
	il := func(tur string, p ...[]byte) []byte {
		no++
		return pIc(1, pIc(1, []byte(tur)), pIc(2, p...), pSayi(3, no))
	}
	paket := func(l ...[]byte) []byte {
		var z bytes.Buffer
		g := gzip.NewWriter(&z)
		g.Write(bytes.Join(l, nil))
		g.Close()
		return bytes.Join([][]byte{pIc(6, []byte("pb")), pIc(7, []byte("msg")), pIc(8, z.Bytes())}, nil)
	}
	hed := func(ad string, n, bitti, tip uint64) []byte {
		return il("WebcastGiftMessage", pSayi(2, 5655), pSayi(5, n), kim(7, ad), pSayi(9, bitti), pIc(15, pSayi(11, tip), pSayi(12, 1), pIc(16, []byte("Gül"))))
	}
	l := [][]byte{paket(il("WebcastChatMessage", kim(2, "sınama"), pIc(3, []byte("merhaba şğı"))), il("WebcastLikeMessage", pSayi(2, 15), kim(5, "sınama"))),
		paket(il("WebcastSocialMessage", kim(2, "takipçi"), pSayi(4, 1)), hed("tek", 1, 0, 2))}
	for i := uint64(1); i <= 10; i++ {
		l = append(l, paket(hed("seri", i, 0, 1)))
	}
	return append(l, paket(hed("seri", 10, 1, 1)))
}

func sinamaSayfasi(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Sec-WebSocket-Key") == "" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><meta charset="utf-8"><title>Beqo motor sınaması</title><body style="margin:0;height:100vh;display:grid;place-items:center;background:#262624;color:#faf9f5;font:500 20px 'Segoe UI',sans-serif">Motor sınanıyor, pencere birazdan kapanır.<script>new WebSocket('ws://'+location.host+'/sinama/webcast/im/ws/')</script>`)
		return
	}
	h, ok := w.(http.Hijacker)
	if !ok {
		return
	}
	c, tb, err := h.Hijack()
	if err != nil {
		return
	}
	defer c.Close()
	z := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	fmt.Fprintf(c, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", base64.StdEncoding.EncodeToString(z[:]))
	for _, p := range sinamaPaketleri() {
		bas := []byte{0x82, byte(len(p))}
		if len(p) > 125 {
			bas = []byte{0x82, 126, byte(len(p) >> 8), byte(len(p))}
		}
		if _, err := c.Write(append(bas, p...)); err != nil {
			return
		}
		time.Sleep(60 * time.Millisecond)
	}
	c.SetReadDeadline(time.Now().Add(20 * time.Second))
	bufio.NewReader(tb).ReadByte()
	time.Sleep(time.Second)
}
