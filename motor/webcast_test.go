package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"testing"
)

func pv(no int, n uint64) []byte {
	return binary.AppendUvarint(binary.AppendUvarint(nil, uint64(no)<<3), n)
}
func pb(no int, p ...[]byte) []byte {
	b := bytes.Join(p, nil)
	return append(binary.AppendUvarint(binary.AppendUvarint(nil, uint64(no)<<3|2), uint64(len(b))), b...)
}
func ps(no int, s string) []byte { return pb(no, []byte(s)) }
func kul(no int, ad string) []byte {
	return pb(no, pv(1, 7123456789012345678), ps(3, ad), ps(38, ad+"_x"), pb(9, ps(1, "https://p.example/a.webp")))
}
func paket(l ...[]byte) []byte {
	var b []byte
	for _, x := range l {
		b = append(b, pb(1, x)...)
	}
	var z bytes.Buffer
	g := gzip.NewWriter(&z)
	g.Write(b)
	g.Close()
	return bytes.Join([][]byte{pv(1, 5), ps(6, "pb"), ps(7, "msg"), pb(8, z.Bytes())}, nil)
}
func ilt(tur string, no uint64, p ...[]byte) []byte {
	return bytes.Join([][]byte{ps(1, tur), pb(2, p...), pv(3, no)}, nil)
}
func gul(no, adet, son uint64) []byte {
	return ilt("WebcastGiftMessage", no, pv(2, 5655), pv(5, adet), kul(7, "Zeyno"), pv(9, son), pv(11, 99), pb(15, pv(11, 1), pv(12, 1), ps(16, "Rose")))
}

func TestWebcast(t *testing.T) {
	m := yeniMotor()
	al := topla(m)
	var g gorulenler
	a := paket(ilt("WebcastChatMessage", 1, kul(2, "Ayşe"), ps(3, "selam")), ilt("WebcastLikeMessage", 2, pv(2, 15), pv(3, 900), kul(5, "Mert")),
		ilt("WebcastSocialMessage", 3, pb(1, pb(8, ps(1, "pm_main_follow_message_viewer_2"))), kul(2, "Can")), ilt("WebcastRoomUserSeqMessage", 4, pv(3, 31)), gul(5, 1, 0), gul(6, 10, 0), gul(7, 10, 1))
	if !m.cerceveIsle(a, &g) || !m.cerceveIsle(a, &g) { // ikincisi tekrar: sayılmaz
		t.Fatal("paket okunmadı")
	}
	l := al()
	if len(l) != 5 || l[0].Metin != "selam" || l[0].Kisi.Ad != "Ayşe" || l[0].Kisi.ID != "7123456789012345678" || l[0].Kisi.Foto == "" || l[1].Adet != 15 || l[2].Tur != "takip" || l[3].Adet != 31 || l[4].Jeton != 10 || l[4].Hediye != "Rose" {
		t.Fatalf("%+v", l)
	}
	m.cerceveIsle(paket(ilt("WebcastControlMessage", 9, pv(2, 3))), &g)
	if m.d.Kaynak != "bitti" {
		t.Fatal(m.d)
	}
}

func FuzzCoz(f *testing.F) {
	f.Add(paket(gul(1, 1, 1)))
	f.Fuzz(func(t *testing.T, b []byte) { yeniMotor().cerceveIsle(b, &gorulenler{}) })
}

func TestHesapAdi(t *testing.T) {
	for g, b := range map[string]string{"@mbk.tv": "mbk.tv", " mbk_1 ": "mbk_1", "https://www.tiktok.com/@mbk/live?x=1": "mbk", "a b": "", "../x": "", "": ""} {
		if hesapAdi(g) != b {
			t.Fatal(g, hesapAdi(g))
		}
	}
}
