package main

import (
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDisOyunlar(t *testing.T) {
	d := t.TempDir()
	t.Setenv("BEQO_OYUNLAR", d)
	yaz := func(y, s string) {
		os.MkdirAll(filepath.Dir(filepath.Join(d, y)), 0o755)
		os.WriteFile(filepath.Join(d, y), []byte(s), 0o644)
	}
	yaz("deneme-oyun/oyun.json", `{"ad":"Dış Oyun","sira":5}`)
	yaz("deneme-oyun/index.html", `<p>dış sahne</p>`)
	yaz("deneme-oyun/afis.png", "x")
	yaz("ortak/oyun.json", `{"ad":"Sahte ortak"}`)
	yaz("ortak/three.js", "SAHTE")
	yaz("Kotu Ad/oyun.json", `{"ad":"x"}`)
	yaz("bozuk/oyun.json", `{bozuk`)
	yaz("jsonsuz/index.html", `x`)
	var dis map[string]any
	for _, o := range oyunlar() {
		if o["id"] == "ortak" || o["id"] == "bozuk" || o["id"] == "jsonsuz" {
			t.Fatal("geçersiz oyun listede:", o["id"])
		}
		if o["id"] == "deneme-oyun" {
			dis = o
		}
	}
	if dis == nil || dis["ad"] != "Dış Oyun" || dis["afis"] != "afis.png" || dis["dis"] != true {
		t.Fatalf("dış oyun: %v", dis)
	}
	m := yeniMotor()
	h := m.yollar("127.0.0.1:47999")
	al := func(y string) (int, string) {
		w := httptest.NewRecorder()
		q := httptest.NewRequest("GET", y, nil)
		q.Host = "127.0.0.1:47999"
		h.ServeHTTP(w, q)
		b, _ := io.ReadAll(w.Result().Body)
		return w.Code, string(b)
	}
	if k, b := al("/oyunlar/deneme-oyun/"); k != 200 || !strings.Contains(b, "dış sahne") {
		t.Fatal("dış sahne açılmadı", k, b)
	}
	if k, _ := al("/oyunlar/deneme-oyun"); k != 301 {
		t.Fatal("eğik çizgisiz adres yönlenmedi", k)
	}
	if k, b := al("/oyunlar/ortak/three.js"); k != 200 || strings.Contains(b, "SAHTE") || len(b) < 1000 {
		t.Fatal("ortak/three.js exe'nin içinden gelmeli", k, len(b))
	}
	if k, _ := al("/oyunlar/deneme-oyun/../../etc/passwd"); k == 200 {
		t.Fatal("klasör dışına çıkıldı")
	}
	if !oyunVar("deneme-oyun") || oyunVar("ortak") || oyunVar("yok-boyle") {
		t.Fatal("oyunVar")
	}
}
