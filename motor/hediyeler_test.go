package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestHediyeKatalogu(t *testing.T) {
	k := yeniKatalog(t.TempDir())
	if l, kay, _ := k.liste(); kay != "temel" || len(l) < 20 || l[0].Jeton != 1 {
		t.Fatalf("temel liste: %s %d", kay, len(l))
	}
	// yayında gelen hediye temel kaydın yerini alır, kötü resim adresi atılır
	k.ekle(hediye{ID: "5655", Ad: "Rose", Jeton: 1, Resim: "https://p16-webcast.tiktokcdn.com/img/rose.webp", Kaynak: "yayin"})
	k.ekle(hediye{ID: "99", Ad: "Kötü", Jeton: 5, Resim: "http://evil.example/x.png", Kaynak: "yayin"})
	if _, ok := k.m["t:Rose"]; ok {
		t.Fatal("temel Rose kalkmadı")
	}
	if k.m["99"].Resim != "" || k.m["5655"].Resim == "" {
		t.Fatal("resim süzgeci")
	}
	k.kaydet()
	k2 := yeniKatalog(k.dizin)
	if k2.m["5655"] == nil || k2.m["5655"].Ad != "Rose" {
		t.Fatal("kayıt geri yüklenmedi")
	}
}

func TestHediyeListesiCek(t *testing.T) {
	gifts := []map[string]any{}
	for i := 0; i < 30; i++ {
		gifts = append(gifts, map[string]any{"id": 1000 + i, "name": "Hediye" + string(rune('A'+i)), "diamond_count": i*10 + 1, "image": map[string]any{"url_list": []string{"https://p16-webcast.tiktokcdn.com/g/" + string(rune('a'+i)) + ".webp"}}})
	}
	imzasiz := 0
	tt := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/webcast/gift/list/" || r.URL.Query().Get("room_id") != "77" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("X-Bogus") == "" { // imzasız istek boş döner
			imzasiz++
			w.Write([]byte(`{"data":{"gifts":[]},"status_code":0}`))
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"gifts": gifts}})
	}))
	defer tt.Close()
	imza := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var v map[string]string
		json.NewDecoder(r.Body).Decode(&v)
		if r.URL.Path != "/tiktok/sign_url" || !strings.Contains(v["url"], "room_id=77") {
			http.Error(w, "x", 400)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"response": map[string]string{"signedUrl": v["url"] + "&X-Bogus=abc", "userAgent": "UA"}})
	}))
	defer imza.Close()
	eskiW, eskiI := webcastKok, imzaKok
	webcastKok, imzaKok = tt.URL, imza.URL
	defer func() { webcastKok, imzaKok = eskiW, eskiI }()
	m := yeniMotor()
	m.katalog = yeniKatalog(t.TempDir())
	m.hediyeListesiCek(http.DefaultClient, "77")
	l, kay, _ := m.katalog.liste()
	if imzasiz != 1 || kay != "tiktok" || len(l) != 30 || l[0].Ad != "HediyeA" || l[29].Jeton != 291 {
		t.Fatalf("liste: imzasız %d, kaynak %s, %d", imzasiz, kay, len(l))
	}
	// 12 saat dolmadan yeniden çekilmez
	m.hediyeListesiCek(http.DefaultClient, "77")
	if imzasiz != 1 {
		t.Fatal("yeniden çekti")
	}
	// API: resim adresleri dışarı verilmez
	w := httptest.NewRecorder()
	m.hediyelerAPI(w, httptest.NewRequest("GET", "/api/hediyeler", nil))
	if strings.Contains(w.Body.String(), "tiktokcdn") || !strings.Contains(w.Body.String(), `"resim":true`) {
		t.Fatal("api: " + w.Body.String()[:200])
	}
	_ = time.Now
}

func TestHediyeIletisindenOgren(t *testing.T) {
	m := yeniMotor()
	m.katalog = yeniKatalog("")
	// giftDetails: image(1){url_list(1)}, type(11), diamond_count(12), name(16)
	resim := pbBayt(nil, 1, []byte("https://p19-webcast.tiktokcdn.com/r/rose.png"))
	g := pbBayt(nil, 1, resim)
	g = pbVarint(g, 12, 1)
	g = pbBayt(g, 16, []byte("Gül"))
	kisi := pbBayt(nil, 3, []byte("Ali"))
	kisi = pbVarint(kisi, 1, 42)
	b := pbVarint(nil, 2, 5655)
	b = pbVarint(b, 5, 1)
	b = pbBayt(b, 7, kisi)
	b = pbBayt(b, 15, g)
	m.webcast("WebcastGiftMessage", b)
	h := m.katalog.m["5655"]
	if h == nil || h.Ad != "Gül" || h.Jeton != 1 || !strings.HasSuffix(h.Resim, "rose.png") {
		t.Fatalf("öğrenilmedi: %+v", h)
	}
}

func TestOyunKaydi(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			kayitYaz(w, r)
		} else {
			kayitAl(w, r)
		}
	}))
	defer ts.Close()
	al := func() (int, string) {
		y, _ := http.Get(ts.URL + "/?ad=ornek-v1")
		b := new(strings.Builder)
		io.Copy(b, y.Body)
		return y.StatusCode, b.String()
	}
	if k, _ := al(); k != 204 {
		t.Fatal("boş kayıt", k)
	}
	for _, v := range []string{`{"s":1,"kalpler":[{"id":"a","n":1}]}`, `{"s":1,"kalpler":[{"id":"a","n":2}]}`} {
		y, _ := http.Post(ts.URL+"/?ad=ornek-v1", "application/json", strings.NewReader(v))
		if y.StatusCode != 204 {
			t.Fatal("yazılamadı", y.StatusCode)
		}
	}
	if k, b := al(); k != 200 || !strings.Contains(b, `"n":2`) {
		t.Fatal("okunamadı", k, b)
	}
	if b, err := os.ReadFile(strings.TrimSuffix(kayitYolu("ornek-v1"), ".json") + ".yedek.json"); err != nil || !strings.Contains(string(b), `"n":1`) {
		t.Fatal("yedek yok")
	}
	for _, kotu := range []string{"../x", "A", ""} {
		y, _ := http.Post(ts.URL+"/?ad="+kotu, "application/json", strings.NewReader(`{}`))
		if y.StatusCode != 400 {
			t.Fatal("kötü ad geçti", kotu)
		}
	}
}
