package main

// Yerel sunucu: sayfaları verir, olayları açık sayfalara SSE ile dağıtır (/akis), deneme olayı alır.

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"time"
)

type durum struct {
	Surum    string `json:"surum"`
	Kaynak   string `json:"kaynak"` // yok, aciliyor, sayfa, bak, dogrula, bagli, koptu, kapandi, bitti, tarayici-yok, hata
	Hesap    string `json:"hesap"`
	Sahne    string `json:"sahne"` // açık sahne penceresindeki oyun; yoksa boş
	Izleyici int    `json:"izleyici"`
	Gercek   int64  `json:"gercek"` // gerçek yayından gelen olay sayısı
	SonT     int64  `json:"son"`
}
type motor struct {
	k       sync.Mutex
	d       durum
	no      int64
	dinle   map[chan []byte]bool
	sahne   map[chan []byte]string // sahne pencereleri: hat → oyun
	ayar    map[string]any
	seriler map[string]*seri
	ham     [][]byte // hata ayıklama: son ham iletiler (yalnız bellekte)
	tt      *tiktok
	dd      *dogrudan // doğrudan bağlantı (dogrudan.go)
	baglanK sync.Mutex
	kok     string // TikTok adresi (sınamada kendi sayfamız)
	profil  string // tarayıcı profilinin klasörü
	gunluk  []string
	turler  map[string]int
	sinaK   sync.Mutex
	katalog *katalog // hediye kataloğu (hediyeler.go)
}

func yeniMotor() *motor {
	return &motor{kok: ttKok(), profil: "tiktok", turler: map[string]int{}, d: durum{Surum: Surum, Kaynak: "yok"}, dinle: map[chan []byte]bool{}, sahne: map[chan []byte]string{}, ayar: map[string]any{}, seriler: map[string]*seri{}, katalog: yeniKatalog(ayarDizini())}
}
func cerceve(tur string, v any) []byte {
	b, _ := json.Marshal(v)
	return []byte("event: " + tur + "\ndata: " + string(b) + "\n\n")
}

// gonder: kilit tutulurken çağrılır. Yavaş kalan sayfa bütün motoru bekletmez; hattı kapanır, sayfa yeniden bağlanır.
func (m *motor) gonder(b []byte) {
	for c := range m.dinle {
		select {
		case c <- b:
		default:
			delete(m.dinle, c)
			close(c)
		}
	}
}
func (m *motor) yay(o Olay) {
	m.k.Lock()
	defer m.k.Unlock()
	m.no++
	o.No = m.no
	if !o.Deneme {
		m.d.Gercek++
		m.d.SonT = time.Now().UnixMilli()
	}
	m.gonder(cerceve("olay", o))
}
func (m *motor) durumYaz(f func(*durum)) {
	m.k.Lock()
	defer m.k.Unlock()
	eski := m.d
	f(&m.d)
	if m.d != eski {
		m.gonder(cerceve("durum", m.d))
	}
}
func (m *motor) hamKaydet(b []byte) {
	if len(b) > 64<<10 {
		return
	}
	m.k.Lock()
	m.ham = append(m.ham, b)
	if len(m.ham) > 300 {
		m.ham = m.ham[len(m.ham)-300:]
	}
	m.k.Unlock()
}

func (m *motor) yollar(adres string) http.Handler {
	kok, _ := fs.Sub(sayfalar, "sayfa")
	x := http.NewServeMux()
	x.Handle("GET /", http.FileServerFS(kok))
	x.HandleFunc("GET /oyunlar/{id}/{yol...}", oyunDosyasi(http.FileServerFS(kok)))
	x.HandleFunc("GET /oyunlar/{id}", oyunDosyasi(http.FileServerFS(kok)))
	x.HandleFunc("GET /akis", m.akis)
	x.HandleFunc("GET /api/durum", func(w http.ResponseWriter, r *http.Request) {
		m.k.Lock()
		d := m.d
		m.k.Unlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(d)
	})
	x.HandleFunc("GET /api/ham", func(w http.ResponseWriter, r *http.Request) {
		m.k.Lock()
		l := append([][]byte(nil), m.ham...)
		m.k.Unlock()
		w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="beqo-baglanti-kaydi.txt"`)
		for _, b := range l {
			w.Write(append(b[:len(b):len(b)], '\n'))
		}
	})
	x.HandleFunc("POST /api/baglan", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(io.LimitReader(r.Body, 200))
		ad := hesapAdi(string(b))
		if ad == "" {
			http.Error(w, "Kullanıcı adı geçersiz.", 400)
			return
		}
		go m.tiktokAc(ad)
		w.WriteHeader(204)
	})
	x.HandleFunc("POST /api/kes", func(w http.ResponseWriter, r *http.Request) {
		m.tiktokKapat()
		m.durumYaz(func(d *durum) { d.Kaynak, d.Hesap = "yok", "" })
		w.WriteHeader(204)
	})
	x.HandleFunc("GET /api/hediyeler", m.hediyelerAPI)
	x.HandleFunc("GET /api/kayit", kayitAl)
	x.HandleFunc("POST /api/kayit", kayitYaz)
	x.HandleFunc("GET /api/hediye-resim", m.hediyeResim)
	x.HandleFunc("GET /api/oyunlar", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(oyunlar())
	})
	// ayar: {"alan": değer} birleştirilir
	x.HandleFunc("POST /api/ayar", func(w http.ResponseWriter, r *http.Request) {
		v := map[string]any{}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&v) != nil {
			http.Error(w, "Ayar okunamadı.", 400)
			return
		}
		if m.ayarYaz(v) != nil {
			http.Error(w, "Ayar diske yazılamadı.", 500)
			return
		}
		w.WriteHeader(204)
	})
	// kanal: uygulama penceresi ile sahne penceresi arasındaki iletiler (düğmeler, oyunun anlık hâli)
	x.HandleFunc("POST /api/kanal", func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
		if err != nil || !json.Valid(b) {
			http.Error(w, "geçersiz", 400)
			return
		}
		m.k.Lock()
		m.gonder(cerceve("kanal", json.RawMessage(b)))
		m.k.Unlock()
		w.WriteHeader(204)
	})
	// ac: oyunun sahne penceresi. Zaten açıksa ikinci kez açılmaz.
	x.HandleFunc("POST /api/ac", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(io.LimitReader(r.Body, 64))
		id := string(b)
		if !oyunVar(id) {
			http.Error(w, "Oyun bulunamadı.", 404)
			return
		}
		m.k.Lock()
		acik := m.d.Sahne != ""
		m.k.Unlock()
		_ = acik // localhost kipinde sahneyi tarayıcı açar (uygulama.js)
		w.WriteHeader(204)
	})
	x.HandleFunc("GET /api/tani", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, m.taniMetni())
	})
	x.HandleFunc("POST /api/sina", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(m.sina("http://" + adres))
	})
	x.HandleFunc("GET /sinama/", sinamaSayfasi)
	// deneme: kaynağın biçiminde bir ileti alır ve gerçek olayla aynı yoldan geçirir
	x.HandleFunc("POST /api/deneme", func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
		if err != nil {
			http.Error(w, "çok büyük", 413)
			return
		}
		m.hamOlay(b, true)
		w.WriteHeader(204)
	})
	// Yalnız bu bilgisayardaki kendi sayfamız: başka bir site motora istek atamaz, olayları okuyamaz.
	izinli := map[string]bool{adres: true, strings.Replace(adres, "127.0.0.1", "localhost", 1): true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		o := r.Header.Get("Origin")
		if !izinli[r.Host] || (o != "" && !izinli[strings.TrimPrefix(o, "http://")]) || (r.Method == "POST" && o == "") {
			http.Error(w, "izin yok", 403)
			return
		}
		w.Header().Set("X-Motor", Ad)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		x.ServeHTTP(w, r)
	})
}

// sahneYaz: açık sahne pencerelerini tutar; uygulama hangi oyunun açık olduğunu bundan bilir.
func (m *motor) sahneYaz(c chan []byte, oyun string) {
	m.durumYaz(func(d *durum) {
		if oyun == "" {
			delete(m.sahne, c)
		} else {
			m.sahne[c] = oyun
		}
		d.Sahne = ""
		for _, o := range m.sahne {
			d.Sahne = o
		}
	})
}

func (m *motor) akis(w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "akış yok", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	c := make(chan []byte, 512)
	m.k.Lock()
	c <- cerceve("ayar", m.ayar)
	c <- cerceve("durum", m.d)
	m.dinle[c] = true
	m.k.Unlock()
	if s := r.URL.Query().Get("sahne"); oyunKalip.MatchString(s) {
		m.sahneYaz(c, s)
	}
	defer func() {
		m.sahneYaz(c, "")
		m.k.Lock()
		delete(m.dinle, c)
		m.k.Unlock()
	}()
	nabiz := time.NewTicker(15 * time.Second)
	defer nabiz.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case b, acik := <-c:
			if !acik {
				return
			}
			if _, err := w.Write(b); err != nil {
				return
			}
		case <-nabiz.C:
			if _, err := fmt.Fprint(w, ": nabız\n\n"); err != nil {
				return
			}
		}
		f.Flush()
	}
}
