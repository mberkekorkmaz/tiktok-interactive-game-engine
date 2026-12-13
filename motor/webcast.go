package main

// TikTok yayın sayfasına gelen ikili iletileri çözer. Yalnız gereken alanlar okunur; şema dosyası ya da kitaplık yoktur.

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type deger struct {
	n uint64
	b []byte
}
type ileti map[int][]deger

// coz: protobuf tel biçimi (alan numarası + tür). Bozuk veride hata döner, taşma olmaz.
func coz(b []byte) (ileti, error) {
	bozuk := errors.New("bozuk ileti")
	m := ileti{}
	for len(b) > 0 {
		k, u := binary.Uvarint(b)
		if u <= 0 || k>>3 == 0 || k>>3 > 1<<29 {
			return nil, bozuk
		}
		b = b[u:]
		var v deger
		switch k & 7 {
		case 0:
			v.n, u = binary.Uvarint(b)
			if u <= 0 {
				return nil, bozuk
			}
			b = b[u:]
		case 1, 5:
			n := 8
			if k&7 == 5 {
				n = 4
			}
			if len(b) < n {
				return nil, bozuk
			}
			b = b[n:]
		case 2:
			n, u := binary.Uvarint(b)
			if u <= 0 || n > uint64(len(b)-u) {
				return nil, bozuk
			}
			v.b = b[u : u+int(n)]
			b = b[u+int(n):]
		default:
			return nil, bozuk
		}
		m[int(k>>3)] = append(m[int(k>>3)], v)
	}
	return m, nil
}
func (m ileti) son(no int) deger {
	if l := m[no]; len(l) > 0 {
		return l[len(l)-1]
	}
	return deger{}
}
func (m ileti) yazi(no int) string { return string(m.son(no).b) }
func (m ileti) sayi(no int) string { return strconv.FormatUint(m.son(no).n, 10) }
func (m ileti) ic(no int) ileti {
	x, err := coz(m.son(no).b)
	if err != nil {
		return ileti{}
	}
	return x
}

func gzipAc(b []byte) ([]byte, error) {
	if len(b) < 2 || b[0] != 0x1f || b[1] != 0x8b {
		return b, nil
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(z, 16<<20))
}

// cerceveOzet: tanı için çerçevenin kabuğu (içerik yok): tür alanı ve yük uzunluğu
func cerceveOzet(b []byte) string {
	c, err := coz(b)
	if err != nil {
		return "(çözülemedi)"
	}
	return fmt.Sprintf("tür=%q kodlama=%q yük=%d", c.yazi(7), c.yazi(6), len(c.son(8).b))
}

// cerceveIsle: WebSocket çerçevesi → paket → iletiler. Döner: bu gerçekten bir yayın paketi miydi?
func (m *motor) cerceveIsle(b []byte, gorulen *gorulenler) bool {
	c, err := coz(b)
	if err != nil || c.yazi(7) != "msg" {
		return err == nil && c.yazi(7) != ""
	}
	return m.paketIsle(c.son(8).b, gorulen, true)
}
func (m *motor) paketIsle(b []byte, gorulen *gorulenler, isle bool) bool {
	b, err := gzipAc(b)
	if err != nil {
		return false
	}
	p, err := coz(b)
	if err != nil {
		return false
	}
	for _, x := range p[1] {
		y, err := coz(x.b)
		if err != nil {
			continue
		}
		if y.son(6).n != 0 { // bağlanmadan önceki geçmiş
			gorulen.yeni(y.son(3).n)
			continue
		}
		if no := y.son(3).n; no != 0 && !gorulen.yeni(no) {
			continue
		}
		if isle {
			m.webcast(y.yazi(1), y.son(2).b)
		}
	}
	return true
}

// gorulenler: yeniden bağlanınca tekrar gelen iletiler ikinci kez sayılmasın
type gorulenler struct {
	m map[uint64]bool
	s []uint64
}

func (g *gorulenler) yeni(no uint64) bool {
	if g.m[no] {
		return false
	}
	if g.m == nil {
		g.m = map[uint64]bool{}
	}
	g.m[no] = true
	if g.s = append(g.s, no); len(g.s) > 6000 {
		delete(g.m, g.s[0])
		g.s = g.s[1:]
	}
	return true
}

func kisiAlan(u ileti) alan {
	a := alan{"userId": u.sayi(1), "nickname": u.yazi(3), "uniqueId": u.yazi(38)}
	for _, f := range u.ic(9)[1] {
		a["profilePictureUrl"] = string(f.b)
		break
	}
	return a
}

func (m *motor) webcast(tur string, b []byte) {
	if !strings.HasPrefix(tur, "Webcast") {
		return
	}
	v, err := coz(b)
	m.turSay(tur, err)
	if err != nil {
		return
	}
	var ad string
	var a alan
	switch tur {
	case "WebcastChatMessage":
		ad, a = "chat", kisiAlan(v.ic(2))
		a["comment"] = v.yazi(3)
	case "WebcastGiftMessage":
		g := v.ic(15)
		ad, a = "gift", kisiAlan(v.ic(7))
		a["giftId"], a["repeatCount"], a["repeatEnd"], a["groupId"] = v.sayi(2), v.sayi(5), v.son(9).n != 0, v.sayi(11)
		a["giftName"], a["giftType"], a["diamondCount"] = g.yazi(16), g.sayi(11), g.sayi(12)
		if g.son(10).n != 0 { // "combo": serisi olan hediye
			a["giftType"] = "1"
		}
		m.hediyeOgren(fmt.Sprint(a["giftId"]), g.yazi(16), g.sayi(12), g.ic(1)[1])
	case "WebcastLikeMessage":
		ad, a = "like", kisiAlan(v.ic(5))
		a["likeCount"] = v.sayi(2)
	case "WebcastMemberMessage":
		ad, a = "member", kisiAlan(v.ic(2))
	case "WebcastSocialMessage":
		a = kisiAlan(v.ic(2))
		k := v.ic(1).ic(8).yazi(1)
		switch {
		case strings.Contains(k, "follow"):
			ad = "follow"
		case strings.Contains(k, "share"):
			ad = "share"
		case v.son(4).n == 1:
			ad = "follow"
		case v.son(4).n == 3:
			ad = "share"
		}
	case "WebcastRoomUserSeqMessage":
		ad, a = "roomUser", alan{"viewerCount": v.sayi(3)}
	case "WebcastControlMessage":
		if v.son(2).n == 3 {
			m.serileriKapat(0)
			m.durumYaz(func(d *durum) { d.Kaynak = "bitti" })
		}
		return
	default:
		return
	}
	if k, err := json.Marshal(map[string]string{"tur": tur, "veri": base64.StdEncoding.EncodeToString(b)}); err == nil {
		m.hamKaydet(k)
	}
	if ad != "" {
		m.isle(ad, a, false)
	}
}
