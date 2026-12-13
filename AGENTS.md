# TikTok İnteraktif Oyun Motoru: yapay zeka ajanları için çalışma kuralları

Bu dosyayı Codex, Claude Code, Cursor, Copilot ve benzeri kod ajanları okur. (Claude Code `CLAUDE.md` üzerinden buraya yönlenir.)

Bu depo, TikTok LIVE etkileşimli oyunları için bir motordur. Kullanıcı senden büyük ihtimalle **yeni bir oyun** isteyecek. Bu dosya o işi nasıl yapacağını anlatır.

## Önce oku
1. `docs/OYUN-API.md`: motorun oyunlara verdiği her şey (olaylar, Kabuk, oyun.json, ortak dosyalar).
2. `oyunlar/ornek-kule/`: çalışan örnek oyun. Yeni oyun bu kalıbın üstüne kurulur.

## Yeni oyun yaparken

**1. Fikri netleştir.** Kullanıcı fikri kısa yazdıysa tek seferde en fazla 3 soru sor, sonra başla:
- Yorum, beğeni, hediye ve takip ekranda ne yapacak?
- Oyunun sonu var mı (round, kazanan), yoksa sonsuz mu akıyor?
- Yayından yayına ne saklanacak (rekor, kalıcı isimler)?

Kullanıcı "sen karar ver" derse en eğlenceli ve en anlaşılır seçeneği seç ve neyi seçtiğini söyle.

**2. Klasörü kur:** `oyunlar/<yol>/` içine `oyun.json`, `index.html`, `oyun.js` ve `ses.js`. `<yol>` küçük harfle yazılır, Türkçe karakter ve boşluk içermez. Örnek: `halat-cekme`.

**3. Değişmez kurallar:**
- Tuval her zaman **720 × 1280 (9:16)**. Kabuk ölçekler, sen bu koordinatlarla çiz.
- Ekrana kişi adı yazarken **her zaman `K.ad(kisi)`** kullan. Yorum metnini göstermeden ya da sayıya katmadan önce `K.temiz(metin)` ile süz.
- Her izleyici türünün ekranda **hemen görünür bir karşılığı** olsun. Yorum yazan kendini 1 saniye içinde görmeli.
- Hediye kademeleri `oyun.json`'daki `kademe` ile **birebir aynı** olsun. Kod 100 jetona roket veriyorsa json da öyle yazmalı.
- Spam süzgeci kur: aynı kişinin aynı şeyi saniyede onlarca kez tetiklemesi oyunu bozmasın.
- Kalabalığa dayanıklı ol: 500 kişi ve dakikada 2000 olayda takılmasın (dizileri sınırla, eski parçacıkları sil).
- **Deneme kipi** çalışsın: `sahte(dt)` uydurma kalabalık üretir. Panelde deneme düğmeleri her hediye kademesini tetikler.
- **Ses:** müzik ve efektleri `ses.js`'te Web Audio ile kodla üret. Hazır şarkı, ses dosyası, telifli müzik yok. "Müzik kapalı" seçeneğinde efektler çalmaya devam eder.
- **Telif:** bilinen karakter, marka, logo ve gerçek kişi çizme. Her şey özgün olsun.
- Dış kaynak (CDN, Google Fonts, uzak resim) yükleme. Oyun internetsiz de açılmalı. three.js gerekiyorsa `/oyunlar/ortak/three.js` kullan.
- Kumanda paneli (`#panel`) en az şunları içersin: özet sayılar, oyuncu listesi (gizle/çıkar), son olanlar, deneme kutusu, ses ayarları, yasaklı kelimeler, sıfırla.

**4. Sına.** Motor çalışıyorsa `http://localhost:47820/oyunlar/<yol>/?deneme` adresinde aç. Konsolda hata olmasın. Her hediye kademesine deneme düğmesiyle bas, ekran görüntüsü alıp bak. Motor yoksa sayfayı, `beqo.js` ve `oyun-kabuk.js`'i veren küçük bir yerel sunucuyla aç.

**5. Teslim et:** kullanıcıya oyunun nasıl oynandığını kısaca anlat. Yorum, beğeni, hediye kademeleri ve takip ne yapıyor, onları yaz. Kod dökümü yapma.

## Bitirmeden önce kontrol listesi
- [ ] `oyun.json` geçerli JSON, `yol` klasör adıyla aynı
- [ ] `?deneme` adresinde konsolda hata yok
- [ ] Her hediye kademesi deneme düğmesiyle tetiklendi ve ekranda göründü
- [ ] Küfürlü yorum ekrana düşmüyor, gizlenen ad "izleyici" yazıyor
- [ ] Müzik kapatılınca efektler hâlâ çalıyor
- [ ] Hiçbir dosya internetten bir şey yüklemiyor

## Motora dokunurken
Motorun Go kodu `motor/` klasöründedir. Oyun isteği için motoru değiştirme. Motor değişikliği gerekiyorsa önce kullanıcıya sor.

## Gizli bilgi
`euler-anahtari.txt`, `ayar.json` ve bağlantı kayıtları depoya girmez (`.gitignore`). Kod içine anahtar, çerez ya da oturum bilgisi yazma.
