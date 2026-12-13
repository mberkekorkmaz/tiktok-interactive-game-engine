package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func topla(m *motor) func() []Olay {
	c := make(chan []byte, 4096)
	m.dinle[c] = true
	return func() (l []Olay) {
		for {
			select {
			case b := <-c:
				s := string(b)
				if strings.HasPrefix(s, "event: olay") {
					var o Olay
					json.Unmarshal([]byte(strings.TrimSpace(s[strings.Index(s, "data: ")+6:])), &o)
					l = append(l, o)
				}
			default:
				return
			}
		}
	}
}
func gift(kim string, tip, birim, adet int, son any) []byte {
	b, _ := json.Marshal(map[string]any{"event": "gift", "data": map[string]any{"userId": json.Number("7123456789012345678"), "uniqueId": kim, "nickname": kim, "giftId": 5655, "giftName": "Rose", "giftType": tip, "diamondCount": birim, "repeatCount": adet, "repeatEnd": son}})
	return b
}
func say(l []Olay) (j, a int) {
	for _, o := range l {
		j += o.Jeton
		a += o.Adet
	}
	return
}

func TestSeri(t *testing.T) {
	m := yeniMotor()
	al := topla(m)
	for i := 1; i <= 12; i++ {
		m.hamOlay(gift("ali", 1, 1, i, false), false)
	}
	if l := al(); len(l) != 0 {
		t.Fatal("süren seri sayıldı", l)
	}
	m.hamOlay(gift("ali", 1, 1, 12, true), false)
	l := al()
	if j, a := say(l); len(l) != 1 || j != 12 || a != 12 || l[0].Kisi.ID != "7123456789012345678" {
		t.Fatal("seri yanlış", l)
	}
	// bitişi kaybolan seri: zaman aşımıyla sayılır, bitiş sonradan gelirse yalnız fark yazılır
	m.hamOlay(gift("ali", 1, 5, 4, 0), false)
	m.serileriKapat(0)
	if j, _ := say(al()); j != 20 {
		t.Fatal("kopan seri sayılmadı", j)
	}
	m.hamOlay(gift("ali", 1, 5, 7, 1), false)
	if j, a := say(al()); j != 15 || a != 3 {
		t.Fatal("fark yanlış", j, a)
	}
	// bitişi kaybolan serinin ardından yeni seri
	m.hamOlay(gift("ali", 1, 1, 9, false), false)
	m.hamOlay(gift("ali", 1, 1, 1, false), false)
	m.hamOlay(gift("ali", 1, 1, 2, true), false)
	if j, _ := say(al()); j != 11 {
		t.Fatal("iki seri karıştı", j)
	}
	// zaman aşımıyla kapanan serinin aynı adetli bitişi ikinci kez sayılmaz
	m.hamOlay(gift("ali", 1, 1, 3, false), false)
	m.serileriKapat(0)
	m.hamOlay(gift("ali", 1, 1, 3, true), false)
	if j, _ := say(al()); j != 3 {
		t.Fatal("çift sayıldı", j)
	}
	m.hamOlay(gift("ali", 2, 500, 1, true), false)
	m.hamOlay(gift("ali", 2, 500, 1, false), false)
	if j, _ := say(al()); j != 1000 {
		t.Fatal("büyük hediye yanlış", j)
	}
}

func TestDigerVeBozuk(t *testing.T) {
	m := yeniMotor()
	al := topla(m)
	for _, s := range []string{
		`{"event":"chat","data":{"userId":"1","uniqueId":"a","nickname":"A‮li","comment":"  selam \n dostlar "}}`,
		`{"event":"like","data":{"uniqueId":"a","likeCount":15}}`, `{"event":"follow","data":{"uniqueId":"a"}}`,
		`{"event":"roomUser","data":{"viewerCount":42}}`,
		`bozuk`, `[]`, `{"event":"gift"}`, `{"event":"chat","data":null}`, `{"event":"chat","data":{"comment":"adsız"}}`, `{"event":"gift","data":{"uniqueId":"x","repeatCount":-5,"diamondCount":"abc"}}`,
	} {
		m.hamOlay([]byte(s), false)
	}
	l := al()
	if len(l) != 5 || l[0].Metin != "selam dostlar" || l[0].Kisi.Ad != "Ali" || l[1].Adet != 15 || l[2].Tur != "takip" || l[3].Adet != 42 || m.d.Izleyici != 42 || l[4].Jeton != 0 {
		t.Fatalf("%+v", l)
	}
}

// Sahte kaynak: gerçek WebSocket el sıkışması, parçalı ve uzun çerçeve, ping, kopma.
func TestBaglanti(t *testing.T) {
	d, _ := net.Listen("tcp", "127.0.0.1:0")
	pong := make(chan bool, 1)
	go func() {
		for tur := 0; ; tur++ {
			c, err := d.Accept()
			if err != nil {
				return
			}
			o := bufio.NewReader(c)
			r, err := http.ReadRequest(o)
			if err != nil {
				continue
			}
			z := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
			fmt.Fprintf(c, "HTTP/1.1 101 X\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", base64.StdEncoding.EncodeToString(z[:]))
			yol := func(b0 byte, v []byte) {
				h := []byte{b0, 126, 0, 0}
				binary.BigEndian.PutUint16(h[2:], uint16(len(v)))
				c.Write(append(h, v...))
			}
			if tur == 0 {
				g := []byte(`{"event":"chat","data":{"uniqueId":"a","comment":"` + strings.Repeat("ö", 300) + `"}}`)
				yol(0x01, g[:100])
				c.Write([]byte{0x89, 2, 'h', 'i'})
				yol(0x80, g[100:])
				b := make([]byte, 8)
				if n, _ := o.Read(b); n >= 6 && b[0] == 0x8A {
					pong <- true
				}
				yol(0x81, gift("ali", 1, 1, 6, false))
				time.Sleep(100 * time.Millisecond)
				c.Close() // seri sürerken kopar
				continue
			}
			yol(0x81, []byte(`{"event":"follow","data":{"uniqueId":"b"}}`))
		}
	}()
	t.Setenv("BEQO_KAYNAK", fmt.Sprint(d.Addr().(*net.TCPAddr).Port))
	m := yeniMotor()
	al := topla(m)
	go m.kaynakDongusu()
	time.Sleep(1800 * time.Millisecond)
	l := al()
	if len(l) != 3 || len([]rune(l[0].Metin)) != 200 || l[1].Jeton != 6 || l[2].Tur != "takip" || len(pong) != 1 {
		t.Fatalf("%d %+v", len(pong), l)
	}
}

func TestSunucuKorumasi(t *testing.T) {
	h := yeniMotor().yollar("127.0.0.1:47820")
	dene := func(yontem, host, origin string) int {
		r := httptest.NewRequest(yontem, "/api/deneme", strings.NewReader(`{}`))
		if yontem == "GET" {
			r = httptest.NewRequest("GET", "/api/durum", nil)
		}
		r.Host = host
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for _, x := range []struct {
		y, h, o string
		k       int
	}{{"GET", "127.0.0.1:47820", "", 200}, {"GET", "kotu.com", "", 403}, {"GET", "127.0.0.1:47820", "https://kotu.com", 403}, {"POST", "127.0.0.1:47820", "", 403}, {"POST", "127.0.0.1:47820", "http://127.0.0.1:47820", 204}} {
		if k := dene(x.y, x.h, x.o); k != x.k {
			t.Fatal(x, k)
		}
	}
}

// kaynakDongusu: yalnız hat testi için yerel akış okuyucusu.
func (m *motor) kaynakDongusu() {
	ilk, son := 0, 0
	if v := os.Getenv("BEQO_KAYNAK"); v != "" {
		fmt.Sscanf(v, "%d", &ilk)
		son = ilk
	}
	for {
		var h *hat
		var no int
		for no = ilk; no <= son; no++ {
			if x, err := hatAc(fmt.Sprintf("127.0.0.1:%d", no), "/"); err == nil {
				h = x
				break
			}
		}
		if h == nil {
			m.durumYaz(func(d *durum) { d.Kaynak = "yok" })
			time.Sleep(2 * time.Second)
			continue
		}
		m.durumYaz(func(d *durum) { d.Kaynak = "bagli" })
		for {
			b, err := h.oku()
			if err != nil {
				break
			}
			m.hamOlay(b, false)
		}
		h.c.Close()
		// hat koptu: süren seriler o ana kadarki adetle sayılır, hediye boşa gitmez
		m.serileriKapat(0)
		m.durumYaz(func(d *durum) { d.Kaynak = "koptu" })
		time.Sleep(time.Second)
	}
}
