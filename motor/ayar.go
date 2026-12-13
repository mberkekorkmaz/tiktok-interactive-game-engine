package main

// Ayarlar (kullanıcının klasöründe tek JSON dosyası) ve gömülü oyunların listesi.

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

func ayarYolu() string {
	if v := os.Getenv("BEQO_AYAR"); v != "" {
		return v
	}
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "Beqo", "ayar.json")
}

func (m *motor) ayarOku() {
	b, err := os.ReadFile(ayarYolu())
	v := map[string]any{}
	if err == nil && json.Unmarshal(b, &v) == nil && v != nil {
		m.ayar = v
	}
}

// ayarYaz: gelen alanları birleştirir, diske yazar, açık pencerelere duyurur. null alanı siler.
func (m *motor) ayarYaz(yeni map[string]any) error {
	m.k.Lock()
	defer m.k.Unlock()
	for a, v := range yeni {
		if v == nil {
			delete(m.ayar, a)
		} else {
			m.ayar[a] = v
		}
	}
	m.gonder(cerceve("ayar", m.ayar))
	b, err := json.MarshalIndent(m.ayar, "", " ")
	if err != nil {
		return err
	}
	y := ayarYolu()
	if err := os.MkdirAll(filepath.Dir(y), 0o755); err != nil {
		return err
	}
	// önce yan dosya: yazarken elektrik gitse bile eski ayar durur
	if err := os.WriteFile(y+".yeni", b, 0o600); err != nil {
		return err
	}
	return os.Rename(y+".yeni", y)
}

var oyunKalip = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)

// oyunlar: exe'nin içindeki sayfa/oyunlar/<kimlik>/oyun.json ve exe'nin yanındaki oyunlar/<kimlik>/oyun.json
// (dış klasör, disoyun.go). Aynı kimlik ikisinde de varsa dıştaki geçerlidir.
func oyunlar() []map[string]any {
	l := []map[string]any{}
	dis := disOyunlar()
	d, _ := fs.ReadDir(sayfalar, "sayfa/oyunlar")
	for _, x := range d {
		if x.Name() == "ortak" || dis[x.Name()] != nil {
			continue
		}
		b, err := sayfalar.ReadFile("sayfa/oyunlar/" + x.Name() + "/oyun.json")
		v := map[string]any{}
		if err != nil || json.Unmarshal(b, &v) != nil {
			continue
		}
		v["id"] = x.Name()
		l = append(l, v)
	}
	for _, v := range dis {
		l = append(l, v)
	}
	sort.SliceStable(l, func(i, j int) bool {
		a, _ := l[i]["sira"].(float64)
		b, _ := l[j]["sira"].(float64)
		return a < b
	})
	return l
}

// ayarDizini: ayar dosyasının klasörü (hediye listesi ve resimleri de burada); yoksa "".
func ayarDizini() string {
	if y := ayarYolu(); y != "" {
		return filepath.Dir(y)
	}
	return ""
}
