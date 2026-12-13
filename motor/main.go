// Beqo Play: canlı yayın oyunları, localhost üzerinden. Motor açılınca tarayıcıda oyun salonu açılır.
// Tek dosyadır, dışarıdan kitaplık ve başka uygulama kullanmaz.
//
//	tiktok.go (yayın sayfasını tarayıcıda açar, gelen olayları okur) → webcast.go (ikili iletiyi çözer)
//	→ cevir.go (ortak olay, seri sayımı) → yayinci.go (açık pencerelere dağıtım)
//	ayar.go: ayarlar dosyası ve oyun listesi · pencere.go: uygulama ve sahne pencereleri
//
// TikTok'a giden bağlantıyı TikTok'un kendi sayfası kurar; motor yalnız sayfaya gelenleri okur, hiçbir şey göndermez.
package main

import (
	"embed"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const (
	Ad    = "Beqo Play"
	Surum = "1.0.0"
	kapi  = 47820
)

//go:embed sayfa
var sayfalar embed.FS

func main() {
	if err := calis(); err != nil {
		hataKutusu(Ad, err.Error())
		os.Exit(1)
	}
}

func calis() error {
	adres := fmt.Sprintf("127.0.0.1:%d", kapi)
	url := fmt.Sprintf("http://localhost:%d/", kapi)
	d, err := net.Listen("tcp", adres)
	if err != nil && acikMi("http://"+adres+"/") && !ayniSurum("http://"+adres+"/api/tani") {
		// eski bir sürüm açık kalmış: onu kapatıp yerine geç
		fmt.Println("Eski Beqo motoru açık, kapatılıyor…")
		dinleyeniKapat(kapi)
		for i := 0; i < 40 && err != nil; i++ {
			time.Sleep(250 * time.Millisecond)
			d, err = net.Listen("tcp", adres)
		}
	}
	if err != nil {
		if acikMi("http://" + adres + "/") { // zaten çalışıyor: yalnız sayfayı aç
			fmt.Println("Beqo zaten çalışıyor, tarayıcıda açıyorum: " + url)
			varsayilanAc(url)
			time.Sleep(2 * time.Second)
			return nil
		}
		return fmt.Errorf("%s adresi kullanılamıyor. Bilgisayarı yeniden başlatıp tekrar dene.\n\n%v", adres, err)
	}
	m := yeniMotor()
	m.ayarOku()
	go m.seriDongusu()
	s := &http.Server{Handler: m.yollar(adres), ReadHeaderTimeout: 5 * time.Second}
	go s.Serve(d)
	fmt.Printf("\n  %s %s çalışıyor\n\n  Oyun salonu:  %s\n\n  Bu pencere açık kaldıkça oyunlar yayına bağlı kalır.\n  Kapatmak için bu pencereyi kapat.\n\n", Ad, Surum, url)
	if os.Getenv("BEQO_PENCERESIZ") == "" {
		varsayilanAc(url)
	}
	dur := make(chan os.Signal, 1)
	signal.Notify(dur, os.Interrupt, syscall.SIGTERM)
	<-dur
	m.tiktokKapat()
	return nil
}

func acikMi(url string) bool {
	c := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{Proxy: nil}}
	y, err := c.Get(url + "api/durum")
	if err != nil {
		return false
	}
	y.Body.Close()
	return y.Header.Get("X-Motor") == Ad
}

// pencereleriBekle: ilk pencere bağlanmazsa false. Son pencere de kapanınca (kisa kadar bekleyip) true döner.
// Uygulama penceresi kipinden kalma; sınamalar kullanır.
func (m *motor) pencereleriBekle(ilk, kisa time.Duration) bool {
	bas, bos, geldi := time.Now(), time.Time{}, false
	for range time.Tick(250 * time.Millisecond) {
		m.k.Lock()
		n := len(m.dinle)
		m.k.Unlock()
		switch {
		case n > 0:
			geldi, bos = true, time.Time{}
		case !geldi:
			if time.Since(bas) > ilk {
				return false
			}
		case bos.IsZero():
			bos = time.Now()
		case time.Since(bos) > kisa:
			return true
		}
	}
	return true
}

// ayniSurum: o adreste çalışan motor bu sürüm mü? (tanı metninin ilk satırı "Beqo Play 0.4.1, …")
func ayniSurum(adres string) bool {
	c := http.Client{Timeout: 2 * time.Second}
	r, err := c.Get(adres)
	if err != nil {
		return true // bilinmiyor: dokunma
	}
	defer r.Body.Close()
	b := make([]byte, 64)
	n, _ := r.Body.Read(b)
	return strings.HasPrefix(string(b[:n]), Ad+" "+Surum+",")
}
