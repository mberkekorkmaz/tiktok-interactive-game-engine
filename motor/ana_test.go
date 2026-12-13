package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Sınamalar kullanıcının ayar klasörüne (hediye listesi vb.) yazmasın.
func TestMain(m *testing.M) {
	d, _ := os.MkdirTemp("", "beqo-sinama")
	os.Setenv("BEQO_AYAR", filepath.Join(d, "ayar.json"))
	os.Setenv("BEQO_OYUNLAR", filepath.Join(d, "oyunlar"))
	webcastKok = "http://127.0.0.1:1" // sınamalar TikTok'a gitmesin
	k := m.Run()
	os.RemoveAll(d)
	os.Exit(k)
}
