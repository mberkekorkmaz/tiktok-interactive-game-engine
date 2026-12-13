package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// sahte itme sunucusu: istemciden gelen çerçeveleri toplar, istenince çerçeve yollar
type sahteItme struct {
	k      sync.Mutex
	gelen  []ileti
	yolla  chan []byte
	cerez  string
	adres  string
	baglan int
}

func (s *sahteItme) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.k.Lock()
	s.cerez, s.adres = r.Header.Get("Cookie"), r.URL.RawQuery
	s.baglan++
	s.k.Unlock()
	z := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	c, rw, _ := w.(http.Hijacker).Hijack()
	defer c.Close()
	rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + base64.StdEncoding.EncodeToString(z[:]) + "\r\n\r\n")
	rw.Flush()
	go func() {
		for b := range s.yolla {
			if b == nil { // kapat
				c.Write([]byte{0x88, 0})
				c.Close()
				return
			}
			h := []byte{0x82}
			if len(b) < 126 {
				h = append(h, byte(len(b)))
			} else {
				h = binary.BigEndian.AppendUint16(append(h, 126), uint16(len(b)))
			}
			c.Write(append(h, b...))
		}
	}()
	o := bufio.NewReader(rw)
	for {
		var bas [2]byte
		if _, err := io.ReadFull(o, bas[:]); err != nil {
			return
		}
		n := int(bas[1] & 0x7f)
		if n == 126 {
			var e [2]byte
			io.ReadFull(o, e[:])
			n = int(binary.BigEndian.Uint16(e[:]))
		}
		var maske [4]byte
		io.ReadFull(o, maske[:])
		g := make([]byte, n)
		io.ReadFull(o, g)
		for i := range g {
			g[i] ^= maske[i%4]
		}
		if bas[0]&0x0f == 2 {
			if x, err := coz(g); err == nil {
				s.k.Lock()
				s.gelen = append(s.gelen, x)
				s.k.Unlock()
			}
		}
	}
}
func (s *sahteItme) turler() (l []string) {
	s.k.Lock()
	defer s.k.Unlock()
	for _, x := range s.gelen {
		l = append(l, x.yazi(7))
	}
	return
}

func gz(b []byte) []byte {
	var z bytes.Buffer
	g := gzip.NewWriter(&z)
	g.Write(b)
	g.Close()
	return z.Bytes()
}

func TestDogrudan(t *testing.T) {
	it := &sahteItme{yolla: make(chan []byte, 8)}
	ws := httptest.NewServer(it)
	defer ws.Close()
	canli := true
	var imzaSorgu string
	tt := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/@beqo/live":
			w.Header().Add("Set-Cookie", "ttwid=1%7Csayfa1%7Cx; Path=/")
			durum := 4
			if canli {
				durum = 2
			}
			io.WriteString(w, `<html><script id="SIGI_STATE" type="application/json">{"LiveRoom":{"liveRoomUserInfo":{"user":{"roomId":"7700","status":`+map[bool]string{true: "2", false: "4"}[durum == 2]+`}}}}</script></html>`)
		case strings.HasPrefix(r.URL.Path, "/webcast/rooms/7700/connect"):
			imzaSorgu = r.URL.RawQuery
			w.Header().Set("X-Set-Tt-Cookie", "tt_chain_token=imza1; Path=/")
			w.Header().Set("X-Room-Id", "7700")
			// ilk paket: geçmişte bir yorum (sayılmamalı) + bağlantı bilgisi
			gecmis := ilt("WebcastChatMessage", 50, kul(2, "Eski"), ps(3, "geçmiş"))
			io.Copy(w, bytes.NewReader(bytes.Join([][]byte{pb(1, gecmis), ps(2, "imlec1"), ps(5, "ek1"), pb(7, ps(1, "yol_anahtar"), ps(2, "yol_deger")), ps(10, "ws"+strings.TrimPrefix(ws.URL, "http")+"/ws")}, nil)))
		default:
			http.NotFound(w, r)
		}
	}))
	defer tt.Close()
	t.Setenv("BEQO_IMZA", tt.URL)
	imzaKok = tt.URL
	m := yeniMotor()
	m.kok = tt.URL
	al := topla(m)
	m.tiktokAc("beqo")
	defer m.tiktokKapat()
	bekle := func(f func() bool) bool {
		for i := 0; i < 180; i++ {
			if f() {
				return true
			}
			time.Sleep(50 * time.Millisecond)
		}
		return false
	}
	if !bekle(func() bool { l := it.turler(); return len(l) > 0 && l[0] == "im_enter_room" }) {
		t.Fatal("oda girişi gelmedi", it.turler(), m.taniMetni())
	}
	it.k.Lock()
	cerez, adres := it.cerez, it.adres
	it.k.Unlock()
	if !strings.Contains(cerez, "ttwid=1%7Csayfa1%7Cx") || !strings.Contains(cerez, "tt_chain_token=imza1") || !strings.Contains(adres, "room_id=7700") || !strings.Contains(adres, "cursor=imlec1") || !strings.Contains(adres, "internal_ext=ek1") || !strings.Contains(adres, "yol_anahtar=yol_deger") || !strings.HasSuffix(adres, "version_code=270000") {
		t.Fatal(cerez, adres)
	}
	if !strings.Contains(imzaSorgu, "client=") || !strings.Contains(imzaSorgu, "client_enter=true") {
		t.Fatal(imzaSorgu)
	}
	// canlı paket: yorum + hediye, alındı yanıtı isteniyor
	ic := bytes.Join([][]byte{pb(1, ilt("WebcastChatMessage", 1, kul(2, "Ayşe"), ps(3, "selam"))), pb(1, gul(2, 1, 1)), ps(5, "ek2"), pv(9, 1)}, nil)
	it.yolla <- bytes.Join([][]byte{pv(1, 1), pv(2, 4242), ps(6, "pb"), ps(7, "msg"), pb(8, gz(ic))}, nil)
	var l []Olay
	if !bekle(func() bool { l = append(l, al()...); return len(l) >= 2 }) {
		t.Fatal("olay gelmedi", l, m.taniMetni())
	}
	if l[0].Metin != "selam" || l[0].Kisi.Ad != "Ayşe" || l[1].Jeton != 1 {
		t.Fatalf("%+v", l)
	}
	if m.d.Kaynak != "bagli" {
		t.Fatal(m.d.Kaynak)
	}
	if !bekle(func() bool {
		it.k.Lock()
		defer it.k.Unlock()
		for _, x := range it.gelen {
			if x.yazi(7) == "ack" && x.son(2).n == 4242 && string(x.son(8).b) == "ek2" {
				return true
			}
		}
		return false
	}) {
		t.Fatal("alındı yanıtı yok", it.turler())
	}
	for _, o := range l {
		if o.Metin == "geçmiş" {
			t.Fatal("geçmiş yorum sayıldı")
		}
	}
	// hat kopunca yeniden bağlanır
	it.yolla <- nil
	if !bekle(func() bool { it.k.Lock(); defer it.k.Unlock(); return it.baglan >= 2 }) {
		t.Fatal("yeniden bağlanmadı", m.taniMetni())
	}
	// yayın kapalıysa bekler, tarayıcı açmaz
	m.tiktokKapat()
	canli = false
	m.tiktokAc("beqo")
	if !bekle(func() bool { m.k.Lock(); defer m.k.Unlock(); return m.d.Kaynak == "sayfa" }) || m.tt != nil {
		t.Fatal("yayın yokken beklemedi", m.d.Kaynak)
	}
}

func TestItmeCercevesi(t *testing.T) {
	c, err := coz(itmeCercevesi(9, "hb", pbVarint(pbVarint(nil, 1, 7700), 2, 3)))
	if err != nil || c.son(2).n != 9 || c.yazi(6) != "pb" || c.yazi(7) != "hb" {
		t.Fatal(err)
	}
	h, _ := coz(c.son(8).b)
	if h.son(1).n != 7700 || h.son(2).n != 3 {
		t.Fatal("kalp atışı")
	}
}

func TestJsKodla(t *testing.T) {
	if jsKodla(jsCoz("1%7Cab%7C+c d")) != "1%7Cab%7C%2Bc%20d" || jsKodla("a!*()'~") != "a!*()'~" {
		t.Fatal(jsKodla(jsCoz("1%7Cab%7C+c d")))
	}
}
