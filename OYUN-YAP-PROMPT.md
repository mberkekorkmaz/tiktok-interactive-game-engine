# Claude'a TikTok interaktif oyunu yaptırma

İki yol var:

**A) Claude Code kullanıyorsan:** depoyu bilgisayarına indir, klasörde `claude` komutunu çalıştır ve oyun fikrini yaz. Kurallar `CLAUDE.md`'de, Claude onu kendiliğinden okur. Bu dosyaya ihtiyacın yok.

**B) claude.ai'de (sohbette) yapıyorsan:**
1. Yeni bir sohbet aç.
2. Şu üç dosyayı sohbete ekle: `docs/OYUN-API.md`, `oyunlar/ornek-kule/oyun.js`, `oyunlar/ornek-kule/index.html`.
3. Aşağıdaki çizgiler arasını kopyala, en alttaki `[OYUN FİKRİM]` kısmını kendi fikrinle değiştir ve gönder.
4. Claude'un verdiği dosyaları motor klasöründeki `oyunlar/<oyun-adı>/` içine koy, motoru yeniden başlat.

---

TikTok İnteraktif Oyun Motoru için bir TikTok LIVE etkileşimli oyunu yapmanı istiyorum. Motor, yayındaki yorum, beğeni, hediye ve takipleri bir web sayfasına olay olarak gönderiyor. Oyun bu olaylarla oynanıyor. Yayıncı sahne penceresini TikTok LIVE Studio'da yakalayıp yayına veriyor.

Ekteki `OYUN-API.md` motorun arayüzünü anlatıyor. `oyun.js` ve `index.html` çalışan bir örnek oyun (Kule Kur). Yeni oyunu bu örneğin kalıbıyla, Kabuk'u kullanarak yaz.

Kurallar:
- Dosyalar: `oyun.json`, `index.html`, `oyun.js`, `ses.js`. Klasör adı (yol) küçük harfle yazılsın, Türkçe karakter ve boşluk olmasın.
- Tuval 720 × 1280 (9:16). Kişi adı yazarken her zaman `K.ad(kisi)` kullan, yorum metnini `K.temiz()` ile süz.
- Yorum, beğeni, hediye ve takibin her birinin ekranda hemen görünen bir karşılığı olsun. Yorum yazan izleyici kendini 1 saniye içinde görmeli.
- Hediye kademeleri `oyun.json`'daki `kademe` listesiyle birebir aynı olsun.
- Spam süzgeci kur ve kalabalığa dayanıklı ol (500 kişi, dakikada 2000 olay).
- Deneme kipi (`?deneme`) uydurma izleyicilerle çalışsın. Kumanda panelinde her hediye kademesi için bir deneme düğmesi olsun.
- Kumanda panelinde şunlar olsun: özet sayılar, oyuncu listesi (gizle/çıkar), son olanlar, ses ayarları, yasaklı kelimeler, sıfırla.
- Müzik ve efektleri `ses.js`'te Web Audio ile kodla üret. Ses dosyası ya da telifli müzik kullanma. Müzik kapatılınca efektler çalmaya devam etsin.
- Bilinen karakter, marka ya da gerçek kişi çizme. Dış kaynak (CDN, uzak font, uzak resim) yükleme. 3B gerekiyorsa `/oyunlar/ortak/three.js` kullan.
- Fikir eksikse önce en fazla 3 soru sor, sonra yaz.
- Sonunda oyunun nasıl oynandığını kısaca anlat: yorum, beğeni, her hediye kademesi ve takip ne yapıyor.

[OYUN FİKRİM]: Buraya oyun fikrini yaz. Örnek: "Halat çekme. Yorum yazan rastgele bir takıma girer, beğeniler kendi takımını çeker, hediyeler güç verir, 3 dakikada kazanan takım belli olur."

---
