# 🤖 Yapay zekayla oyun yap

Bu motor için oyun yazmak üzere kod bilmen gerekmiyor. Fikrini anlatıyorsun, yapay zeka oyunu yazıyor. Kurallar depoda hazır olduğu için hangi aracı kullanırsan kullan oyun motora uygun çıkıyor.

| Araç | Nasıl çalışır | Kuralları nereden okur |
|---|---|---|
| **OpenAI Codex** (ChatGPT içinde ya da Codex CLI) | Depoyu açar, dosyaları kendisi yazar | `AGENTS.md` (kendiliğinden) |
| **Claude Code** | Depoyu açar, dosyaları kendisi yazar | `CLAUDE.md` → `AGENTS.md` (kendiliğinden) |
| **Cursor, GitHub Copilot, Windsurf** | Editörde ajan kipiyle çalışır | `AGENTS.md` |
| **ChatGPT, Claude, Gemini sohbeti** | Dosyaları sohbette verir, sen klasöre koyarsın | Aşağıdaki hazır prompt |

---

## 1. Codex ile (ChatGPT)

**ChatGPT'deki Codex (web):**
1. Bu depoyu **Fork**'la (sağ üstteki düğme), böylece kendi kopyan olur.
2. chatgpt.com/codex adresine git ve GitHub hesabını bağla.
3. Fork'ladığın depoyu seç ve bir görev yaz. Örnek: *"Halat çekme oyunu yap: yorum yazan rastgele bir takıma girsin, beğeniler takımını çeksin, hediyeler güç versin, 3 dakikada kazanan belli olsun."*
4. Codex `AGENTS.md`'yi okur, oyunu `oyunlar/` altına yazar ve bir Pull Request açar. Beğenirsen birleştir ("merge").
5. Depoyu indir (ya da `git pull` yap) ve oyun klasörünü motorun yanındaki `oyunlar/` klasörüne kopyala.

**Codex CLI (bilgisayarında):**
```
git clone https://github.com/mberkekorkmaz/tiktok-interactive-game-engine
cd tiktok-interactive-game-engine
codex
```
Sonra oyun fikrini yaz. Codex dosyaları doğrudan klasöre yazar.

## 2. Claude Code ile

```
git clone https://github.com/mberkekorkmaz/tiktok-interactive-game-engine
cd tiktok-interactive-game-engine
claude
```
Oyun fikrini yaz. Claude Code kuralları `CLAUDE.md` üzerinden kendiliğinden okur.

## 3. Sohbetle (ChatGPT, Claude, Gemini)

1. Yeni bir sohbet aç.
2. Şu üç dosyayı sohbete ekle: `docs/OYUN-API.md`, `oyunlar/ornek-kule/oyun.js` ve `oyunlar/ornek-kule/index.html`.
3. Aşağıdaki promptu kopyala, en alttaki `[OYUN FİKRİM]` satırını kendi fikrinle değiştir ve gönder.
4. Yapay zekanın verdiği dosyaları `oyunlar/<oyun-adı>/` klasörüne kaydet ve motoru yeniden başlat.

```text
TikTok İnteraktif Oyun Motoru için bir TikTok LIVE etkileşimli oyunu yapmanı istiyorum.
Motor, yayındaki yorum, beğeni, hediye ve takipleri bir web sayfasına olay olarak gönderiyor.
Oyun bu olaylarla oynanıyor. Yayıncı sahne penceresini TikTok LIVE Studio'da yakalayıp yayına veriyor.

Ekteki OYUN-API.md motorun arayüzünü anlatıyor. oyun.js ve index.html çalışan bir örnek oyun (Kule Kur).
Yeni oyunu bu örneğin kalıbıyla, Kabuk'u kullanarak yaz.

Kurallar:
- Dosyalar: oyun.json, index.html, oyun.js, ses.js. Klasör adı (yol) küçük harfle yazılsın, Türkçe karakter ve boşluk olmasın.
- Tuval 720 × 1280 (9:16). Kişi adı yazarken her zaman K.ad(kisi) kullan, yorum metnini K.temiz() ile süz.
- Yorum, beğeni, hediye ve takibin her birinin ekranda hemen görünen bir karşılığı olsun.
- Hediye kademeleri oyun.json'daki kademe listesiyle birebir aynı olsun.
- Spam süzgeci kur, kalabalığa dayanıklı ol (500 kişi, dakikada 2000 olay).
- Deneme kipi (?deneme) uydurma izleyicilerle çalışsın. Kumanda panelinde her hediye kademesi için bir deneme düğmesi olsun.
- Kumanda panelinde şunlar olsun: özet sayılar, oyuncu listesi (gizle/çıkar), son olanlar, ses ayarları, yasaklı kelimeler, sıfırla.
- Müzik ve efektleri ses.js'te Web Audio ile kodla üret. Ses dosyası ya da telifli müzik kullanma.
- Bilinen karakter, marka ya da gerçek kişi çizme. İnternetten (CDN, uzak font, uzak resim) hiçbir şey yükleme.
- Fikir eksikse önce en fazla 3 soru sor, sonra yaz.
- Sonunda her dosyayı tam haliyle ver ve oyunun nasıl oynandığını kısaca anlat.

[OYUN FİKRİM]: Buraya oyun fikrini yaz.
```

---

## 💡 Tüyolar

**İyi bir fikir nasıl yazılır?** Yapay zekaya şu dört şeyi söyle, oyun ilk denemede yüzde 90 doğru çıkar:
1. **Yorum** yazan ne olur? (oyuna girer, takıma katılır, bir şey koyar...)
2. **Beğeni** ne yapar? (hızlandırır, bir çubuğu doldurur, güç verir...)
3. **Hediyeler** kademe kademe ne yapar? (1, 10, 100, 500 jeton)
4. Oyun **nasıl biter?** (süre, round, kazanan) Ya da sonsuz mu akar?

**Kötü:** "eğlenceli bir yarış oyunu yap"
**İyi:** "Araba yarışı. Yorum yazan piste kendi arabasıyla girer, beğeniler herkesi biraz hızlandırır. 1 jeton nitro, 10 jeton rakibe muz kabuğu, 100 jeton roket verir. İlk 3 tur bitiren kazanır, kazananlar listesi saklanır."

**Adım adım ilerle.** Önce oyunu basit haliyle yaptır ve deneme kipinde dene. Sonra tek tek geliştir: "ses ekle", "kazanana konfeti patlat", "kalabalıkta kasıyor, düzelt"...

**Hatayı aynen yapıştır.** Bir şey bozuksa tarayıcıda F12'ye bas ve Console'daki kırmızı yazıyı olduğu gibi yapay zekaya gönder. "Çalışmıyor" demekten çok daha hızlı çözülür.

**Ekran görüntüsü gönder.** "Yazılar çok küçük", "isimler üst üste biniyor" gibi görsel sorunlarda ekran görüntüsü at. ChatGPT, Claude ve Gemini resmi görebiliyor.

**Örnekten kopyalattır.** "Kule Kur'daki kumanda panelinin aynısını yap" gibi yönlendirmeler yapay zekanın işini çok kolaylaştırır.

**Hediye değerlerini dengele.** Küçük hediyelerin (1 ve 5 jeton) de ekranda görünür bir etkisi olsun. İzleyicilerin çoğu küçük hediye atar, onlar kendini görmezse bir daha atmaz.

**Yayından önce dene.** Oyunu her zaman önce `?deneme` ile aç, "Otomatik kalabalık" açıkken 5 dakika izle. Yayında bozulan oyun izleyiciyi kaçırır.

**Telife dikkat.** Bilinen karakter, şarkı ya da marka kullandırma. TikTok yayını kapatabilir.
