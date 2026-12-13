# TikTok İnteraktif Oyun Motoru: oyun arayüzü

Bu belge, bir oyunun motordan nasıl veri aldığını anlatır. Her oyun motorun sunduğu sıradan bir web sayfasıdır. Motor `http://localhost:47820` adresinde çalışır.

## 1. Oyun klasörü

```
oyunlar/
  benim-oyunum/        ← klasör adı = oyunun "yol"u (küçük harf, Türkçe karakter yok, tire serbest)
    oyun.json          ← salonda görünen bilgi ve hediye kademeleri
    index.html         ← sahne (9:16 tuval) + kumanda paneli
    oyun.js            ← oyunun kuralları ve çizimi
    ses.js             ← müzik ve efektler (Web Audio ile kodla üretilir)
```

İsteğe bağlı başka dosyalar da olabilir (`cizim.js`, `kural.js`, resimler...). Hepsi `index.html`'den göreli yolla (`src="cizim.js"`) yüklenir.

### oyun.json

```json
{
  "ad": "Kule Kur",
  "yol": "ornek-kule",
  "sira": 100,
  "kisa": "Salonda görünen bir iki cümlelik tanıtım.",
  "uc": false,
  "kademe": [
    { "min": 1,   "ad": "Altın blok", "etki": "Ne olduğunu izleyicinin anlayacağı dille yaz" },
    { "min": 100, "ad": "Roket",      "etki": "..." }
  ]
}
```

| Alan | Anlamı |
|---|---|
| `ad` | Salonda ve sahne penceresinin başlığında görünen ad |
| `yol` | Klasör adıyla aynı olmalı |
| `sira` | Salondaki sıra (küçük olan önde) |
| `kisa` | Salondaki tanıtım yazısı |
| `uc` | Oyun 3B ise `true` (three.js kullanıyorsa) |
| `kademe` | Hediye kademeleri: `min` jeton ve üstü bu etkiyi verir. Motorun hediye panosu bunu ekranda gösterir. |

## 2. Motorun verdiği ortak dosyalar

Bunları `index.html` kökten (`/` ile başlayan yolla) yükler. Oyunun klasörüne kopyalanmaz.

| Dosya | Ne işe yarar |
|---|---|
| `/beqo.js` | `window.Beqo`: motora bağlanma ve olay dinleme |
| `/sahne-masa.js` | `window.BeqoMasa`: sahnedeki `#panel`i uygulamanın Kumanda sayfasına yansıtır |
| `/oyun-kabuk.js` | `window.Kabuk`: bütün oyunların ortak işleri (kip, süzgeç, kayıt, döngü, ses ayarı, kumanda) |
| `/sahne.js` | Sahne penceresini 9:16 yapar, çift tıklamada tam ekran, hediye panosunu ekler. **En son** yüklenir. |
| `/oyunlar/ortak/three.js` | three.js r160, genel `THREE` nesnesi (3B oyunlar için) |
| `/yazi/archivo.woff`, `/yazi/poppins-Bold.woff`, `/yazi/poppins-Medium.woff` | Yazı tipleri |

Yükleme sırası: `beqo.js` → `sahne-masa.js` → `oyun-kabuk.js` → (varsa `three.js`) → oyunun kendi dosyaları → `ses.js` → `oyun.js` → `sahne.js`

## 3. Olaylar

Motor TikTok LIVE'dan gelen her şeyi tek biçime çevirir:

```js
{
  no: 1234,                 // sıra numarası, motor tekrarları kendisi eler
  tur: 'hediye',            // aşağıdaki tablodan biri
  kisi: { id: '6912…', ad: 'zeyno.47', foto: 'https://…' },
  metin: 'selam',           // yalnız 'yorum'da
  adet: 5,                  // 'begeni'de beğeni sayısı, 'hediye'de kaç tane atıldığı
  jeton: 5,                 // 'hediye'de bu olayın jeton değeri
  hediye: 'Rose',           // hediyenin adı
  hediyeId: '5655',
  resim: 'https://…',       // hediye resmi
  deneme: true              // deneme olayıysa
}
```

| `tur` | Ne zaman |
|---|---|
| `yorum` | Sohbete yazı yazıldı (`metin`) |
| `begeni` | Beğeni geldi (`adet` tane) |
| `hediye` | Hediye atıldı (`jeton`, `adet`, `hediye`) |
| `takip` | Yayıncıyı takip etti |
| `paylasim` | Yayını paylaştı |
| `katilim` | Yayına girdi |
| `abone` | Abone oldu |
| `izleyici` | İzleyici sayısı değişti |

> Jeton değerinin seri hediyelerde (aynı hediyeyi art arda atınca) nasıl geldiğini motorun "Sınama" sayfasında ya da deneme kipinde bir kez kontrol et. Oyun kuralı her zaman `o.jeton`'a bakar.

## 4. Kabuk ile oyun yazmak (önerilen yol)

```js
(() => {
  const K = Kabuk({ anahtar: 'kule', yol: 'ornek-kule', kayit: 'kule-v1' });
  K.basla({
    S: {},                         // çizime giden ortak durum; K.duyuru'lar S.mesaj'a düşer
    isle(o)        { /* motordan gelen her olay */ },
    ilerle(dt)     { /* oyun mantığı, dt saniye (en çok 0.1) */ },
    ciz(c, t, dt, S) { /* 720 × 1280 tuvale çiz */ },
    sahte(dt)      { /* deneme kipinde uydurma kalabalık: K.isle({ ..., deneme: true }) */ },
    masaYaz()      { /* kumanda panelini güncelle: K.yaz, K.liste */ },
    tikla(b, li)   { /* paneldeki düğmeler */ },
    degisti(girdi, deger) { /* paneldeki girdiler */ },
    ayar(d, hepsi) { /* kayıtlı ayar değişti */ },
    kayit()        { return { rekor: 12 }; },          // yayından yayına saklanacak şey
    yukle(v)       { /* kayıtlı veriyi geri yükle */ return true; },
    tohum()        { /* deneme kipinde başlangıç görüntüsü */ },
    sifirla()      { /* panelde "Sıfırla"ya iki kez basılınca */ }
  });
})();
```

| Kabuk aracı | Ne yapar |
|---|---|
| `K.ad(kisi)` | Ekranda gösterilecek ad. Gizlenen ya da küfürlü ad "izleyici" olur. **Ekrana ad yazarken hep bunu kullan.** |
| `K.temiz(yazi)` | Yazıda küfür ya da yasaklı kelime yoksa `true` |
| `K.duyuru(yazi, alt, buyuk, sure)` | Ekranda büyük duyuru (sıraya girer, `S.mesaj`'dan çizilir) |
| `K.kaydet(yazi)` | Kumandadaki "Son olanlar" günlüğüne satır ekler |
| `K.sakla()` | Kaydı hemen diske yazdırır (6 saniyede bir kendisi de yazar) |
| `K.ayar` / `K.ayarla({...})` | Bu oyunun kayıtlı ayarları |
| `K.yaz(id, deger)`, `K.liste(id, html)` | Paneli titretmeden günceller |
| `K.esc(yazi)` | HTML'e güvenli yazı |
| `K.gizli(id)`, `K.cikti(id)` | Kumandada gizlenen / çıkarılan kişi |
| `K.DENEME` | Deneme kipinde mi |
| `K.isle(olay)` | Elle olay gönder (deneme düğmeleri ve `sahte` için) |

Kabuk ayrıca kendisi yapar:
- **Kipler:** `?deneme` uydurma izleyicilerle çalışır. Gerçek yayın bağlanınca kendiliğinden canlıya geçer.
- **Süzgeç:** küfür listesi + kumandadan girilen yasaklı kelimeler.
- **Kayıt:** tarayıcıda ve motorun diskinde (`/api/kayit`) saklar. Motor güncellense de kayıt silinmez.
- **Ses:** paneldeki `a-muzik`, `a-efekt`, `a-muzikac` girdilerini `Ses.hacim` ve `Ses.muzikKapat`'a bağlar.
- **Döngü:** pencere küçültülse de oyun ilerler.

### Kumanda panelinde tanınan kimlikler

| Kimlik | Ne |
|---|---|
| `#panel` | Kumanda paneli (sahnede gizli, Kumanda sayfasında görünür) |
| `#gunluk`, `#cikan-l` | Kabuk doldurur |
| `#deneme-kutu` | Yalnız deneme kipinde görünür |
| `#dn-oto` | Otomatik kalabalık aç/kapa |
| `#a-muzik`, `#a-efekt`, `#a-muzikac`, `#a-yasak` | Ses ve süzgeç ayarları |
| `#sifirla` | İki kez basınca `sifirla()` |
| `li[data-id][data-ad]` içinde `button[data-is=gizle|cikar|geri]` | Kişiyi gizle / çıkar / geri al |

### ses.js'in vermesi gerekenler

```js
window.Ses = { baslat(), hazir(), hacim(muzik, efekt), muzikKapat(bool), efekt(ad) }
```

Müzik ve efektler Web Audio ile kodla üretilir. Hazır şarkı ya da ses dosyası kullanılmaz (telif).

## 5. Kabuk olmadan (çok basit oyunlar için)

```html
<script src="/beqo.js"></script>
<script>
  Beqo.dinle('yorum', o => console.log(o.kisi.ad, o.metin));
  Beqo.dinle('hediye', o => console.log(o.kisi.ad, o.jeton));
  Beqo.durum(d => console.log('motor:', d.kaynak));  // 'bagli', 'motor-kapali' ...
  Beqo.baglan('benim-oyunum');
</script>
```

| `Beqo.` | |
|---|---|
| `baglan(yol)` | Olay akışını açar (`/akis`, Server-Sent Events) |
| `dinle(tur, f)` | `tur` tablodakilerden biri ya da `'*'` |
| `durum(f)`, `ayar(f)` | Motorun hâli ve kayıtlı ayarlar, her değişince çağrılır |
| `ayarla(v)` | Ayar yaz |
| `kanal(f)`, `yolla(v)` | Pencereler arası ileti |
| `deneme(event, data)` | Gerçek olayla aynı yoldan geçen deneme olayı |
