package main

// Dış oyunlar: exe'nin yanındaki oyunlar/ klasöründe oyun.json bulunan her alt klasör salonda bir oyun olarak görünür ve
// /oyunlar/<yol>/ adresinden sunulur. Böylece motor yeniden derlenmeden oyun eklenir. "ortak" adı exe'nin içindeki
// /oyunlar/ortak/ (three.js vb.) için ayrılmıştır; dışarıda bu adla bir klasör olsa da yok sayılır.
// Klasör yeri: BEQO_OYUNLAR ortam değişkeni ya da exe'nin klasöründeki oyunlar/.

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func disOyunDizini() string {
	if v := os.Getenv("BEQO_OYUNLAR"); v != "" {
		return v
	}
	y, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Join(filepath.Dir(y), "oyunlar")
}

// disOyun: <yol> geçerli bir dış oyunsa klasörünü verir, değilse "".
func disOyun(id string) string {
	if id == "ortak" || !oyunKalip.MatchString(id) {
		return ""
	}
	k := disOyunDizini()
	if k == "" {
		return ""
	}
	d := filepath.Join(k, id)
	if st, err := os.Stat(filepath.Join(d, "oyun.json")); err != nil || st.IsDir() {
		return ""
	}
	return d
}

// disOyunlar: dış klasördeki oyunların bilgisi (oyun.json + id, afiş varsa adı).
func disOyunlar() map[string]map[string]any {
	l := map[string]map[string]any{}
	k := disOyunDizini()
	if k == "" {
		return l
	}
	d, err := os.ReadDir(k)
	if err != nil {
		return l
	}
	for _, x := range d {
		if !x.IsDir() {
			continue
		}
		dz := disOyun(x.Name())
		if dz == "" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dz, "oyun.json"))
		v := map[string]any{}
		if err != nil || json.Unmarshal(b, &v) != nil {
			continue
		}
		v["id"] = x.Name()
		v["dis"] = true
		for _, a := range []string{"afis.webp", "afis.png", "afis.jpg"} {
			if _, err := os.Stat(filepath.Join(dz, a)); err == nil {
				v["afis"] = a
				break
			}
		}
		l[x.Name()] = v
	}
	return l
}

// oyunVar: sahnesi (index.html) exe'nin içinde ya da dış klasörde olan oyun.
func oyunVar(id string) bool {
	if !oyunKalip.MatchString(id) {
		return false
	}
	if d := disOyun(id); d != "" {
		if _, err := os.Stat(filepath.Join(d, "index.html")); err == nil {
			return true
		}
	}
	_, err := fs.Stat(sayfalar, "sayfa/oyunlar/"+id+"/index.html")
	return err == nil
}

// oyunDosyasi: /oyunlar/<yol>/... önce dış klasörden, yoksa exe'nin içinden. /oyunlar/ortak/ hep exe'nin içinden.
func oyunDosyasi(gomulu http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		d := disOyun(id)
		if d == "" {
			gomulu.ServeHTTP(w, r)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/oyunlar/"+id+"/") {
			http.Redirect(w, r, "/oyunlar/"+id+"/", http.StatusMovedPermanently)
			return
		}
		w.Header().Set("Cache-Control", "no-cache") // oyun dosyası düzenlenince yenile yeter
		http.StripPrefix("/oyunlar/"+id, http.FileServer(http.Dir(d))).ServeHTTP(w, r)
	}
}
