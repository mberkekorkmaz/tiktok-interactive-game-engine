package main

// Oyun kayıtları diskte: rekorlar, sezonlar, oyunların yayından yayına sakladığı her şey. Sahne tarayıcının localStorage'ına da
// yazar ama tarayıcı verisi silinirse ya da başka tarayıcı açılırsa kaybolmasın diye asıl kopya motorun ayar klasöründedir.
// Her yazımda bir önceki sürüm .yedek.json olarak durur.

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sync"
)

var kayitAdi = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
var kayitK sync.Mutex

func kayitYolu(ad string) string {
	d := ayarDizini()
	if d == "" || !kayitAdi.MatchString(ad) {
		return ""
	}
	return filepath.Join(d, "kayitlar", ad+".json")
}

func kayitAl(w http.ResponseWriter, r *http.Request) {
	y := kayitYolu(r.URL.Query().Get("ad"))
	if y == "" {
		http.Error(w, "ad", 400)
		return
	}
	kayitK.Lock()
	b, err := os.ReadFile(y)
	kayitK.Unlock()
	if err != nil {
		w.WriteHeader(204)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}

func kayitYaz(w http.ResponseWriter, r *http.Request) {
	y := kayitYolu(r.URL.Query().Get("ad"))
	if y == "" {
		http.Error(w, "ad", 400)
		return
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 8<<20+1))
	if err != nil || len(b) > 8<<20 || len(b) < 2 || b[0] != '{' {
		http.Error(w, "kayıt", 400)
		return
	}
	kayitK.Lock()
	defer kayitK.Unlock()
	os.MkdirAll(filepath.Dir(y), 0o755)
	if eski, err := os.ReadFile(y); err == nil && string(eski) != string(b) {
		os.WriteFile(y[:len(y)-5]+".yedek.json", eski, 0o644)
	}
	g := y + ".yeni"
	if os.WriteFile(g, b, 0o644) != nil || os.Rename(g, y) != nil {
		http.Error(w, "yazılamadı", 500)
		return
	}
	w.WriteHeader(204)
}
