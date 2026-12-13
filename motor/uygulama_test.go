package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAyarKanalVeOyunlar(t *testing.T) {
	y := filepath.Join(t.TempDir(), "alt", "ayar.json")
	t.Setenv("BEQO_AYAR", y)
	t.Setenv("BEQO_PENCERESIZ", "1")
	m := yeniMotor()
	h := m.yollar("127.0.0.1:47820")
	at := func(yol, govde string) int {
		r := httptest.NewRequest("POST", yol, strings.NewReader(govde))
		r.Host = "127.0.0.1:47820"
		r.Header.Set("Origin", "http://127.0.0.1:47820")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	t.Setenv("BEQO_OYUNLAR", "../oyunlar")
	for _, x := range []struct {
		y, g string
		k    int
	}{{"/api/ayar", `{"muzik":20,"hesap":"beqo"}`, 204}, {"/api/ayar", `{"hesap":null}`, 204}, {"/api/ayar", `null`, 204}, {"/api/ayar", `[1]`, 400}, {"/api/kanal", `{"k":1}`, 204}, {"/api/kanal", `{`, 400}, {"/api/ac", "ornek-kule", 204}, {"/api/ac", "../ornek-kule", 404}, {"/api/ac", "ortak", 404}, {"/api/ac", "yok", 404}} {
		if k := at(x.y, x.g); k != x.k {
			t.Fatal(x, k)
		}
	}
	n := yeniMotor()
	n.ayarOku()
	if n.ayar["muzik"] != 20.0 || n.ayar["hesap"] != nil {
		t.Fatal(n.ayar)
	}
	os.WriteFile(y, []byte("bozuk"), 0o600) // bozuk dosya uygulamayı durdurmaz
	n = yeniMotor()
	n.ayarOku()
	if n.ayarYaz(map[string]any{"a": 1}) != nil {
		t.Fatal("yazılamadı")
	}
	// depodaki örnek oyun dış klasörden (exe'nin yanındaki oyunlar/) okunur
	t.Setenv("BEQO_OYUNLAR", "../oyunlar")
	if l := oyunlar(); len(l) != 1 || l[0]["id"] != "ornek-kule" || l[0]["dis"] != true {
		t.Fatal(l)
	}
}

func TestPencereBekleme(t *testing.T) {
	m := yeniMotor()
	if m.pencereleriBekle(300*time.Millisecond, time.Second) {
		t.Fatal("pencere yokken bekledi")
	}
	c := make(chan []byte, 9)
	m.dinle[c] = true
	go func() { time.Sleep(600 * time.Millisecond); m.k.Lock(); delete(m.dinle, c); m.k.Unlock() }()
	if !m.pencereleriBekle(time.Second, 300*time.Millisecond) {
		t.Fatal("kapanışı görmedi")
	}
}
