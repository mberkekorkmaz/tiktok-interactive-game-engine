package main

// Yayın sayfasını ayrı bir tarayıcı penceresinde açar ve sayfaya gelen yayın iletilerini okur (DevTools protokolü).
// Pencerenin kendi profili vardır: kişinin tarayıcısına, oturumlarına ve parolalarına dokunmaz. TikTok doğrulama isterse
// pencere görünürdür, kişi kendisi geçer; motor doğrulamayı atlatmaya çalışmaz.

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var hesapKalip = regexp.MustCompile(`^[A-Za-z0-9._]{2,32}$`)

// hesapAdi: "@ad", "ad" ya da yayın bağlantısı → "ad"
func hesapAdi(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "tiktok.com/@"); i >= 0 {
		s = s[i+len("tiktok.com/@"):]
		if j := strings.IndexAny(s, "/?#"); j >= 0 {
			s = s[:j]
		}
	}
	s = strings.TrimPrefix(s, "@")
	if !hesapKalip.MatchString(s) {
		return ""
	}
	return s
}

type tiktok struct {
	adres, ad, oturum string
	dogru             atomic.Bool  // açık sayfa istenen hesabın yayını mı
	son               atomic.Int64 // son çerçevenin zamanı (ms)
	h                 *hat
	k                 sync.Mutex
	no                int
	bekle             map[int]chan json.RawMessage
}

func (t *tiktok) yolla(oturum, yontem string, arg any, yanit ...chan json.RawMessage) int {
	t.k.Lock()
	t.no++
	no := t.no
	if len(yanit) > 0 {
		t.bekle[no] = yanit[0]
	}
	t.k.Unlock()
	v := map[string]any{"id": no, "method": yontem}
	if arg != nil {
		v["params"] = arg
	}
	if oturum != "" {
		v["sessionId"] = oturum
	}
	b, _ := json.Marshal(v)
	t.h.yolla(1, b)
	return no
}
func (t *tiktok) sor(oturum, yontem string, arg, sonuc any) error {
	c := make(chan json.RawMessage, 1)
	t.yolla(oturum, yontem, arg, c)
	select {
	case b := <-c:
		if b == nil {
			return errors.New(yontem + " olmadı")
		}
		if sonuc != nil {
			return json.Unmarshal(b, sonuc)
		}
		return nil
	case <-time.After(10 * time.Second):
		return errors.New(yontem + " yanıt vermedi")
	}
}

func ttKok() string {
	if v := os.Getenv("BEQO_TIKTOK"); v != "" { // geliştirme: sahte yayın sayfası
		return v
	}
	return "https://www.tiktok.com"
}

// yayinHatti: sayfanın açtığı bağlantılardan hangisi yayın akışı? (ör. wss://webcast-ws.tiktok.com/webcast/im/ws_proxy/…)
func (m *motor) yayinHatti(adres string) bool {
	u, err := url.Parse(adres)
	if err != nil || !strings.Contains(adres, "webcast") {
		return false
	}
	k, _ := url.Parse(m.kok)
	return u.Hostname() == "tiktok.com" || strings.HasSuffix(u.Hostname(), ".tiktok.com") || u.Hostname() == k.Hostname()
}

func devtools(profil string) (*hat, error) {
	b, err := os.ReadFile(filepath.Join(profil, "DevToolsActivePort"))
	if err != nil {
		return nil, err
	}
	s := strings.Fields(string(b))
	if len(s) != 2 {
		return nil, errors.New("eksik")
	}
	return hatAc("127.0.0.1:"+s[0], s[1])
}

// tarayiciAc: kurulu tarayıcıları sırayla dener. Önceki açılıştan kalan pencere varsa o kullanılır.
func (m *motor) tarayiciAc() (*hat, string) {
	veri, err := os.UserCacheDir()
	if err != nil {
		m.tani("önbellek klasörü yok: %v", err)
		return nil, "hata"
	}
	l := tarayicilar()
	m.tani("tarayıcılar: %d", len(l))
	if len(l) == 0 {
		return nil, "tarayici-yok"
	}
	for _, t := range l {
		ad := strings.TrimSuffix(filepath.Base(t), ".exe")
		profil := filepath.Join(veri, "Beqo", m.profil+"-"+ad)
		if h, err := devtools(profil); err == nil {
			m.tani("%s: açık pencere kullanılıyor", ad)
			return h, ""
		}
		os.Remove(filepath.Join(profil, "DevToolsActivePort"))
		k := exec.Command(t, append([]string{"--remote-debugging-port=0", "--user-data-dir=" + profil, "--no-first-run", "--no-default-browser-check", "--disable-background-mode", "--mute-audio", "--window-size=1280,860",
			"--disable-backgrounding-occluded-windows", "--disable-renderer-backgrounding", "--disable-background-timer-throttling", "--disable-features=CalculateNativeWinOcclusion"}, append(strings.Fields(os.Getenv("BEQO_EK")), "about:blank")...)...)
		if err := k.Start(); err != nil {
			m.tani("%s başlamadı: %v", ad, err)
			continue
		}
		m.tani("%s başladı", ad)
		go k.Wait()
		var son error
		for i := 0; i < 80; i++ {
			time.Sleep(250 * time.Millisecond)
			h, err := devtools(profil)
			if err == nil {
				m.tani("%s hazır, %.1f sn", ad, float64(i+1)/4)
				return h, ""
			}
			son = err
		}
		m.tani("%s yanıt vermedi: %v", ad, son)
	}
	return nil, "hata"
}

// tiktokAc: önce doğrudan bağlantı (dogrudan.go); olmazsa ya da ayarda istenirse yayın sayfası tarayıcıda açılır.
func (m *motor) tiktokAc(ad string) {
	m.baglanK.Lock()
	defer m.baglanK.Unlock()
	m.tiktokKapat()
	m.durumYaz(func(d *durum) { d.Kaynak, d.Hesap, d.Izleyici = "aciliyor", ad, 0 })
	m.k.Lock()
	yol, _ := m.ayar["baglanti"].(string)
	m.k.Unlock()
	if yol == "tarayici" || os.Getenv("BEQO_TARAYICI_YOLU") != "" {
		m.tarayiciYolu(ad)
		return
	}
	d := &dogrudan{bitti: make(chan struct{})}
	m.k.Lock()
	m.dd = d
	m.k.Unlock()
	m.tani("doğrudan bağlantı deneniyor: @%s", ad)
	go m.dogrudanDongu(ad, d)
}

// tarayiciYolu: yayın sayfasını kendi profiliyle tarayıcıda açar, gelenleri okur (yedek yol).
func (m *motor) tarayiciYolu(ad string) {
	hata := func(k string) { m.durumYaz(func(d *durum) { d.Kaynak = k }) }
	h, k := m.tarayiciAc()
	if h == nil {
		hata(k)
		return
	}
	t := &tiktok{h: h, bekle: map[int]chan json.RawMessage{}, adres: m.kok + "/@" + ad + "/live", ad: ad}
	t.dogru.Store(true)
	t.son.Store(time.Now().UnixMilli())
	m.k.Lock()
	m.tt = t
	m.k.Unlock()
	go m.tiktokOku(t)
	if err := t.kur(); err != nil {
		m.tani("sayfa kurulamadı: %v", err)
		m.tiktokKapat()
		hata("hata")
		return
	}
	m.tani("yayın sayfasına gidildi")
	m.durumYaz(func(d *durum) {
		if d.Kaynak == "aciliyor" {
			d.Kaynak = "sayfa"
		}
	})
	go m.gozcu(t)
}

// SAYFA: pencerede ne var? Yalnız bakar; giriş ve doğrulamayı kişi kendisi yapar.
const sayfaBak = `(()=>{const g=q=>[...document.querySelectorAll(q)].some(e=>e.getClientRects().length);return JSON.stringify({u:location.pathname,h:location.hostname,giris:/^\/login/.test(location.pathname)||g('input[type=password]'),dogrula:g('#captcha-verify-image,.captcha_verify_container,.captcha-verify-container,.captcha_verify_img_slide,[id^=captcha]'),hazir:document.readyState==='complete',video:!!document.querySelector('video')})})()`

// gozcu: yayın henüz açık değilse, hat koparsa ya da sayfa takılırsa sayfayı kendiliğinden yeniler.
func (m *motor) gozcu(t *tiktok) {
	gidis, sonHal := time.Now(), ""
	for range time.Tick(gozcuAra) {
		m.k.Lock()
		benim, kaynak := m.tt == t, m.d.Kaynak
		m.k.Unlock()
		if !benim || kaynak == "kapandi" {
			return
		}
		var y struct{ Result struct{ Value string } }
		var s struct {
			U, H                         string
			Giris, Dogrula, Hazir, Video bool
		}
		if t.sor(t.oturum, "Runtime.evaluate", map[string]any{"expression": sayfaBak, "returnByValue": true}, &y) == nil {
			json.Unmarshal([]byte(y.Result.Value), &s)
		}
		// yayın bitince TikTok başka bir yayına geçebilir: o odanın olayları oyuna karışmasın
		dogru := s.U == "" || strings.HasPrefix(strings.ToLower(s.U), "/@"+strings.ToLower(t.ad)) || strings.Contains(strings.ToLower(s.U), "/@"+strings.ToLower(t.ad)+"/")
		t.dogru.Store(dogru || s.Giris)
		if hal := fmt.Sprintf("%s giriş=%v doğrulama=%v video=%v", s.U, s.Giris, s.Dogrula, s.Video); hal != sonHal {
			sonHal = hal
			m.tani("sayfa: %s, durum: %s", hal, kaynak)
		}
		gecti, sessiz := time.Since(gidis), time.Since(time.UnixMilli(t.son.Load()))
		if kaynak == "bagli" && dogru && sessiz < 75*time.Second {
			continue
		}
		if s.Giris || s.Dogrula { // kişi uğraşırken sayfa yenilenmez
			gidis = time.Now()
			m.durumYaz(func(d *durum) { d.Kaynak = "dogrula" })
			continue
		}
		if kaynak == "dogrula" {
			m.durumYaz(func(d *durum) { d.Kaynak = "sayfa" })
		}
		if kaynak == "sayfa" && gecti > 25*time.Second {
			m.durumYaz(func(d *durum) {
				if d.Kaynak == "sayfa" {
					d.Kaynak = "bak"
				}
			})
		}
		bekle := gozcuYenile
		if !dogru || kaynak == "koptu" || kaynak == "bagli" {
			bekle = gozcuYenile / 2
		}
		if gecti < bekle {
			continue
		}
		m.tani("sayfa yenileniyor (%s)", kaynak)
		gidis = time.Now()
		t.son.Store(time.Now().UnixMilli())
		m.durumYaz(func(d *durum) {
			if d.Kaynak == "bitti" || d.Kaynak == "bagli" {
				d.Kaynak = "bak"
			}
		})
		t.sor(t.oturum, "Page.navigate", map[string]any{"url": t.adres}, nil)
	}
}

var gozcuAra, gozcuYenile = 3 * time.Second, 45 * time.Second

// kur: sayfaya bağlanır, ağ olaylarını açar, SONRA yayına gider (ilk ileti kaçmasın).
func (t *tiktok) kur() error {
	var l struct {
		TargetInfos []struct{ TargetID, Type string }
	}
	if err := t.sor("", "Target.getTargets", nil, &l); err != nil {
		return err
	}
	hedef := ""
	for _, x := range l.TargetInfos {
		if x.Type == "page" {
			hedef = x.TargetID
			break
		}
	}
	if hedef == "" {
		var y struct{ TargetID string }
		if err := t.sor("", "Target.createTarget", map[string]any{"url": "about:blank"}, &y); err != nil {
			return err
		}
		hedef = y.TargetID
	}
	var o struct{ SessionID string }
	if err := t.sor("", "Target.attachToTarget", map[string]any{"targetId": hedef, "flatten": true}, &o); err != nil {
		return err
	}
	t.oturum = o.SessionID
	if err := t.sor(o.SessionID, "Network.enable", nil, nil); err != nil {
		return err
	}
	if err := t.sor(o.SessionID, "Target.setAutoAttach", otoBaglan, nil); err != nil {
		return err
	}
	// kanca: sayfa kendi yayın WebSocket'inden ne alırsa motora da yollar (ağ olayları görünmese bile çalışır)
	t.sor(o.SessionID, "Runtime.enable", nil, nil)
	t.sor(o.SessionID, "Page.enable", nil, nil)
	t.sor(o.SessionID, "Runtime.addBinding", map[string]any{"name": kancaAd}, nil)
	t.sor(o.SessionID, "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": kancaJS}, nil)
	return t.sor(o.SessionID, "Page.navigate", map[string]any{"url": t.adres}, nil)
}

const kancaAd = "beqoAkis"

// yalnizKanca: sınama için ağ yolunu kapatır, yalnız sayfa kancası kalır
var yalnizKanca = os.Getenv("BEQO_YALNIZ_KANCA") != ""

// kancaJS: sayfa açılmadan önce çalışır. webcast WebSocket'lerine dinleyici takar, ikili çerçeveyi base64 olarak motora yollar.
const kancaJS = `(()=>{if(window.__beqoKanca)return;window.__beqoKanca=1;const W=window.WebSocket;if(!W)return;
const b64=u=>{let s='';const a=new Uint8Array(u);for(let i=0;i<a.length;i+=32768)s+=String.fromCharCode.apply(null,a.subarray(i,i+32768));return btoa(s)};
const yolla=(u,x)=>{try{window.beqoAkis(JSON.stringify({u,x}))}catch(e){}};
const tak=ws=>{try{const u=String(ws.url||'');if(!/webcast/.test(u))return;yolla(u,'');ws.addEventListener('message',e=>{const d=e.data;if(d instanceof ArrayBuffer)yolla(u,b64(d));else if(d instanceof Blob)d.arrayBuffer().then(x=>yolla(u,b64(x)))})}catch(e){}};
window.WebSocket=new Proxy(W,{construct(t,a,n){const ws=Reflect.construct(t,a,n);tak(ws);return ws}});})()`

var otoBaglan = map[string]any{"autoAttach": true, "waitForDebuggerOnStart": false, "flatten": true}

func (m *motor) tiktokOku(t *tiktok) {
	var gorulen gorulenler
	hatlar := map[string]bool{}  // açık yayın hatları
	yoklama := map[string]bool{} // sayfa WebSocket yerine istekle sorarsa
	cevap := map[int]bool{}
	ilkYoklama, ilkCerceve := true, false
	kancaSay, wsSay, hedefSay := 0, 0, 0
	benim := func() bool { m.k.Lock(); defer m.k.Unlock(); return m.tt == t }
	durumla := func(s string) {
		if benim() {
			m.durumYaz(func(d *durum) { d.Kaynak = s })
		}
	}
	for {
		b, err := t.h.oku()
		if err != nil {
			break
		}
		var z struct {
			ID        int
			Method    string
			SessionID string
			Result    json.RawMessage
			Error     json.RawMessage
			Params    struct {
				Name       string
				Payload    string
				Type       string
				TargetInfo struct{ Type, URL string }
				RequestID  string
				URL        string
				SessionID  string
				Response   struct {
					Opcode      int
					PayloadData string
					URL         string
				}
			}
		}
		if json.Unmarshal(b, &z) != nil {
			continue
		}
		if z.ID != 0 {
			if cevap[z.ID] {
				delete(cevap, z.ID)
				var g struct {
					Body          string
					Base64Encoded bool
				}
				json.Unmarshal(z.Result, &g)
				ham := []byte(g.Body)
				if g.Base64Encoded {
					ham, _ = base64.StdEncoding.DecodeString(g.Body)
				}
				// ilk yanıt sayfa açılmadan önceki geçmişi de taşır: yalnız "görüldü" sayılır. Hat açıksa yoklama yok sayılır.
				if len(ham) > 0 && m.paketIsle(ham, &gorulen, !ilkYoklama && len(hatlar) == 0) {
					ilkYoklama = false
				}
				continue
			}
			t.k.Lock()
			c := t.bekle[z.ID]
			delete(t.bekle, z.ID)
			t.k.Unlock()
			if c != nil {
				if z.Error != nil {
					z.Result = nil
				} else if z.Result == nil {
					z.Result = json.RawMessage("{}")
				}
				c <- z.Result
			}
			continue
		}
		p := z.Params
		no := z.SessionID + "/" + p.RequestID
		switch z.Method {
		case "Target.attachedToTarget":
			if hedefSay < 12 {
				hedefSay++
				m.tani("hedef bağlandı: %s %.60s", p.TargetInfo.Type, p.TargetInfo.URL)
			}
			t.yolla(p.SessionID, "Network.enable", nil)
			t.yolla(p.SessionID, "Target.setAutoAttach", otoBaglan)
			t.yolla(p.SessionID, "Runtime.runIfWaitingForDebugger", nil)
		case "Runtime.bindingCalled":
			if p.Name != kancaAd {
				continue
			}
			var k struct{ U, X string }
			if json.Unmarshal([]byte(p.Payload), &k) != nil {
				continue
			}
			if k.X == "" { // yeni hat
				if u, err := url.Parse(k.U); err == nil {
					m.tani("kanca: yayın hattı açıldı: %s%s", u.Host, u.Path)
				}
				continue
			}
			ham, err := base64.StdEncoding.DecodeString(k.X)
			if err != nil || !benim() || !t.dogru.Load() {
				continue
			}
			t.son.Store(time.Now().UnixMilli())
			kancaSay++
			ok := m.cerceveIsle(ham, &gorulen)
			if kancaSay <= 3 || (!ok && kancaSay <= 20) {
				m.tani("kanca: çerçeve %d, %d bayt, işlendi=%v %s", kancaSay, len(ham), ok, cerceveOzet(ham))
			}
			if ok {
				m.durumYaz(func(d *durum) {
					if d.Kaynak != "bitti" {
						d.Kaynak = "bagli"
					}
				})
			}
		case "Network.webSocketCreated":
			if u, err := url.Parse(p.URL); err == nil && wsSay < 12 {
				wsSay++
				m.tani("ağ: websocket %s%s", u.Host, u.Path)
			}
			if m.yayinHatti(p.URL) {
				hatlar[no] = true
				if u, err := url.Parse(p.URL); err == nil {
					m.tani("yayın hattı açıldı: %s%s", u.Host, u.Path)
				}
			}
		case "Network.webSocketFrameReceived":
			if !hatlar[no] || p.Response.Opcode != 2 || yalnizKanca {
				continue
			}
			ham, err := base64.StdEncoding.DecodeString(p.Response.PayloadData)
			if err != nil || !benim() || !t.dogru.Load() {
				continue
			}
			t.son.Store(time.Now().UnixMilli())
			if !ilkCerceve {
				ilkCerceve = true
				m.tani("ilk çerçeve geldi, %d bayt", len(ham))
			}
			if m.cerceveIsle(ham, &gorulen) {
				m.durumYaz(func(d *durum) {
					if d.Kaynak != "bitti" {
						d.Kaynak = "bagli"
					}
				})
			}
		case "Network.webSocketClosed":
			if hatlar[no] {
				delete(hatlar, no)
				m.tani("yayın hattı kapandı")
				if len(hatlar) == 0 {
					m.serileriKapat(0)
					m.k.Lock()
					bitti := m.d.Kaynak == "bitti"
					m.k.Unlock()
					if !bitti {
						durumla("koptu")
					}
				}
			}
		case "Network.responseReceived":
			if m.yayinHatti(p.Response.URL) && strings.Contains(p.Response.URL, "/im/fetch") {
				yoklama[no] = true
			}
		case "Network.loadingFinished":
			if yoklama[no] {
				delete(yoklama, no)
				// numara yollanmadan önce ayrılır: yanıtı bu döngü okur
				cevap[t.yolla(z.SessionID, "Network.getResponseBody", map[string]any{"requestId": p.RequestID})] = true
			}
		}
	}
	t.h.c.Close()
	m.serileriKapat(0)
	if benim() {
		m.tani("TikTok penceresi kapandı")
	}
	durumla("kapandi")
}

// tiktokKapat: yayın penceresini kapatır.
func (m *motor) tiktokKapat() {
	m.k.Lock()
	t, d := m.tt, m.dd
	m.tt, m.dd = nil, nil
	m.k.Unlock()
	if d != nil {
		d.kapat()
	}
	if t == nil {
		return
	}
	t.yolla("", "Browser.close", nil)
	time.Sleep(700 * time.Millisecond)
	t.h.c.Close()
}
