package main

// Kaynağın JSON'unu oyunların okuduğu ortak olaya çevirir ve seri hediyeleri doğru sayar.

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type Kisi struct {
	ID   string `json:"id"`
	Ad   string `json:"ad"`
	Foto string `json:"foto,omitempty"`
}
type Olay struct {
	No     int64  `json:"no"`
	Tur    string `json:"tur"` // yorum, hediye, begeni, takip, paylasim, katilim, abone, izleyici
	Kisi   *Kisi  `json:"kisi,omitempty"`
	Metin  string `json:"metin,omitempty"`
	Hediye string `json:"hediye,omitempty"`
	HedID  string `json:"hediyeId,omitempty"`
	Adet   int    `json:"adet,omitempty"`  // hediye ya da beğeni adedi
	Jeton  int    `json:"jeton,omitempty"` // toplam jeton: birim × adet
	Deneme bool   `json:"deneme,omitempty"`
}

const enCokAdet, enCokJeton = 1000000, 100000000

// seri: süren hediye serisi. sayilan: oyuna bildirilmiş adet (seri iki kez yazılmaz).
type seri struct {
	kisi            Kisi
	ad, id          string
	birim           int
	adet, sayilan   int
	son             time.Time
	deneme, kapandi bool
}

type alan map[string]any

func (a alan) ic(ad string) alan {
	if v, ok := a[ad].(map[string]any); ok {
		return v
	}
	return nil
}
func (a alan) yazi(adlar ...string) string {
	for _, n := range adlar {
		switch v := a[n].(type) {
		case string:
			if v != "" {
				return v
			}
		case json.Number:
			return v.String()
		}
	}
	return ""
}
func (a alan) sayi(adlar ...string) int {
	for _, n := range adlar {
		var s string
		switch v := a[n].(type) {
		case json.Number:
			s = v.String()
		case string:
			s = v
		default:
			continue
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil && f >= 0 && f < 1e12 {
			return int(f)
		}
	}
	return 0
}
func (a alan) dogru(ad string) (deger, var_ bool) {
	switch v := a[ad].(type) {
	case bool:
		return v, true
	case json.Number:
		return v.String() != "0", true
	case string:
		return v == "true" || v == "1", true
	}
	return false, false
}

// temiz: görünmez ve yön değiştiren karakterler atılır, boşluklar teklenir, uzunluk kısıtlanır.
func temiz(s string, n int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) || (unicode.Is(unicode.Cf, r) && r != 0x200d) || r == unicode.ReplacementChar {
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		s = string(r[:n])
	}
	return s
}

func kisiOku(v alan) (Kisi, bool) {
	u := v
	if x := v.ic("user"); x != nil {
		u = x
	}
	k := Kisi{ID: temiz(u.yazi("userId", "id", "uniqueId"), 64), Ad: temiz(u.yazi("nickname", "uniqueId", "username"), 40)}
	if k.ID == "0" || k.ID == "" {
		k.ID = temiz(u.yazi("uniqueId", "username", "nickname"), 64)
	}
	if k.Ad == "" {
		k.Ad = temiz(u.yazi("uniqueId", "username"), 40)
	}
	if f := u.yazi("profilePictureUrl", "profilePicture"); strings.HasPrefix(f, "https://") && len(f) < 1000 {
		k.Foto = f
	}
	return k, k.ID != "" && k.Ad != ""
}

// hamOlay: {"event": "...", "data": {...}} iletisini işler. Tanınmayan ileti sessizce atlanır.
func (m *motor) hamOlay(b []byte, deneme bool) {
	var z struct {
		Event string         `json:"event"`
		Data  map[string]any `json:"data"`
	}
	c := json.NewDecoder(bytes.NewReader(b))
	c.UseNumber() // kişi numaraları 2^53'ten büyüktür
	if c.Decode(&z) != nil || z.Event == "" {
		return
	}
	if !deneme {
		m.hamKaydet(b)
	}
	m.isle(z.Event, z.Data, deneme)
}

// isle: kaynaktan bağımsız ortak kapı. Alan adları her kaynakta aynıdır.
func (m *motor) isle(ad string, v alan, deneme bool) {
	if ad == "roomUser" {
		n := v.sayi("viewerCount")
		m.durumYaz(func(d *durum) { d.Izleyici = n })
		m.yay(Olay{Tur: "izleyici", Adet: n, Deneme: deneme})
		return
	}
	k, ok := kisiOku(v)
	if !ok {
		return
	}
	o := Olay{Kisi: &k, Deneme: deneme}
	switch ad {
	case "chat":
		o.Tur, o.Metin = "yorum", temiz(v.yazi("comment", "content"), 200)
		if o.Metin == "" {
			return
		}
	case "like":
		o.Tur, o.Adet = "begeni", min(max(1, v.sayi("likeCount")), 1000)
	case "follow":
		o.Tur = "takip"
	case "share":
		o.Tur = "paylasim"
	case "member":
		o.Tur = "katilim"
	case "subscribe":
		o.Tur = "abone"
	case "gift":
		m.hediye(v, k, deneme)
		return
	default:
		return
	}
	m.yay(o)
}

func (m *motor) hediye(v alan, k Kisi, deneme bool) {
	g := v.ic("gift")
	if g == nil {
		g = v
	}
	id := v.yazi("giftId")
	if id == "" {
		id = g.yazi("id", "giftId")
	}
	ad := temiz(v.yazi("giftName"), 40)
	if ad == "" {
		ad = temiz(g.yazi("name", "giftName"), 40)
	}
	birim := v.sayi("diamondCount")
	if birim == 0 {
		birim = g.sayi("diamondCount", "diamond_count")
	}
	adet := min(max(1, v.sayi("repeatCount", "repeat_count")), enCokAdet)
	tur := v.sayi("giftType")
	if tur == 0 {
		tur = g.sayi("giftType", "type", "gift_type")
	}
	bitti, belli := v.dogru("repeatEnd")
	if !belli {
		bitti, _ = v.dogru("repeat_end")
	}
	yeni := seri{kisi: k, ad: ad, id: id, birim: birim, adet: adet, son: time.Now(), deneme: deneme}
	if tur != 1 { // seri yapılamayan hediye: her ileti ayrı hediyedir
		m.seriYay(&yeni)
		return
	}
	anahtar := k.ID + "|" + id + "|" + v.yazi("groupId", "group_id")
	m.k.Lock()
	s := m.seriler[anahtar]
	if s != nil && (adet < s.adet || (s.kapandi && adet <= s.sayilan && !bitti)) {
		// adet geriye düştü: eskisi bitmiş, yeni seri başlamış
		eski := *s
		s = nil
		if !eski.kapandi || eski.adet > eski.sayilan {
			m.k.Unlock()
			m.seriYay(&eski)
			m.k.Lock()
		}
	}
	if s == nil {
		s = &yeni
		m.seriler[anahtar] = s
	}
	s.adet, s.son = adet, time.Now()
	if birim > 0 {
		s.birim = birim
	}
	if !bitti {
		m.k.Unlock()
		return
	}
	delete(m.seriler, anahtar)
	m.k.Unlock()
	m.seriYay(s)
}

// seriYay: henüz bildirilmemiş adedi oyuna yollar.
func (m *motor) seriYay(s *seri) {
	n := s.adet - s.sayilan
	if n <= 0 {
		return
	}
	s.sayilan = s.adet
	k := s.kisi
	m.yay(Olay{Tur: "hediye", Kisi: &k, Hediye: s.ad, HedID: s.id, Adet: n, Jeton: min(s.birim*n, enCokJeton), Deneme: s.deneme})
}

// serileriKapat: son iletisinden bu yana "sure" geçmiş seriler sayılır. Bitişi sonradan gelirse yalnız farkı yazılır.
func (m *motor) serileriKapat(sure time.Duration) {
	var l []*seri
	m.k.Lock()
	for a, s := range m.seriler {
		g := time.Since(s.son)
		if g >= sure && s.adet > s.sayilan {
			s.kapandi = true
			kopya := *s
			s.sayilan = s.adet
			l = append(l, &kopya)
		}
		if g > time.Minute {
			delete(m.seriler, a)
		}
	}
	m.k.Unlock()
	for _, s := range l {
		m.seriYay(s)
	}
}
func (m *motor) seriDongusu() {
	for range time.Tick(time.Second) {
		m.serileriKapat(8 * time.Second)
	}
}
