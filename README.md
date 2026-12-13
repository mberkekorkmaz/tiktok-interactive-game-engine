# 🎮 TikTok İnteraktif Oyun Motoru

### TikTok LIVE Interactive Game Engine · Yayınını oyuna çevir

**İzleyicilerin yorum, beğeni ve hediyeyle oynadığı yayın oyunları için ücretsiz, açık kaynak motor. Kendi oyununu Codex, Claude ya da ChatGPT'ye dakikalar içinde yazdırabilirsin.**

### 👉 [Tarayıcıda hemen dene: canlı demo](https://mberkekorkmaz.github.io/tiktok-interactive-game-engine/)

[![Canlı demo: Kule Kur örnek oyunu](docs/gorsel/demo.png)](https://mberkekorkmaz.github.io/tiktok-interactive-game-engine/)

Motor, yayınındaki yorum, beğeni, hediye, takip ve paylaşımları anlık olarak okur ve tarayıcıdaki oyunlara gönderir. Başka bir uygulamaya (TikFinity, Streamer.bot vb.) ihtiyaç duymaz. Tek bir `.exe` dosyasıdır, kurulum istemez.

## Neler var

- ⚡ **Doğrudan bağlantı:** TikTok LIVE'a pencere açmadan bağlanır. Aracı uygulama ya da abonelik gerekmez.
- 🧩 **Hazır oyun kabuğu:** Deneme kipi (uydurma izleyiciler), küfür ve yasaklı kelime süzgeci, rekor kaydı, müzik ve efekt ayarları. Her oyunda kendiliğinden çalışır.
- 🎛️ **Kumanda paneli:** Oyuncuları gizle ya da çıkar, son olanları gör, oyunu yayın sırasında yönet.
- 🎁 **Hediye panosu:** Hangi hediyenin ne yaptığını ekranda gösterir.
- 📺 **9:16 sahne:** Sahne penceresini TikTok LIVE Studio'da yakalayıp doğrudan yayına koyarsın.
- 🤖 **Yapay zekayla oyun yap:** Codex, Claude Code, Cursor ve Copilot kuralları `AGENTS.md`'den kendisi okur. ChatGPT, Claude ve Gemini sohbetleri için hazır prompt var. Fikrini yaz, oyun motora uygun şekilde gelsin.
- 💾 **Kayıtlar güvende:** Rekorlar ve ayarlar AppData'da durur. Motoru güncellemek onları silmez.

*English: Free, open-source engine for TikTok LIVE interactive games. It reads comments, likes, gifts and follows from your live stream and streams them to browser-based games on localhost. Single Windows executable, no third-party app needed.*

## Nasıl çalışır

```
TikTok LIVE  ──►  TikTokOyunMotoru.exe  ──►  http://localhost:47820  ──►  oyun sayfası (9:16)  ──►  TikTok LIVE Studio
                  (yayına bağlanır,      (oyun salonu,                (sahne penceresi,
                   olayları çevirir)      olay akışı)                  ekran yakalama ile yayına)
```

## Başlarken

1. [Releases](../../releases) sayfasından `TikTokOyunMotoru.exe` dosyasını indir.
2. Bir klasöre koy, yanına bir `oyunlar/` klasörü aç ve oyunlarını içine yerleştir. Başlangıç için depodaki `oyunlar/ornek-kule` var.
3. `TikTokOyunMotoru.exe`'ye çift tıkla. Tarayıcıda oyun salonu açılır.
4. Salonda TikTok kullanıcı adını yaz ve oyunu seç. "Sahneyi aç" deyip açılan pencereyi TikTok LIVE Studio'da **Pencere yakalama** ile yayına ekle.

**Deneme:** Yayın açmadan denemek için oyunu `?deneme` ile aç (`http://localhost:47820/oyunlar/ornek-kule/?deneme`). Uydurma izleyiciler oynar.

**Euler Stream anahtarı (isteğe bağlı):** Motor TikTok'a bağlanırken Euler Stream'in ücretsiz imza servisini kullanır. Çok yayın yapıyorsan [eulerstream.com](https://www.eulerstream.com)'dan ücretsiz anahtar al ve exe'nin yanına `euler-anahtari.txt` adıyla koy. Bu dosyayı kimseyle paylaşma.

## Kendi oyununu yap

Her oyun `oyunlar/<oyun-adı>/` içinde duran sıradan bir web sayfasıdır. Kod bilmen gerekmiyor.

**🤖 Yapay zekayla (önerilen yol):** [YAPAY-ZEKA-ILE-OYUN-YAP.md](YAPAY-ZEKA-ILE-OYUN-YAP.md) dosyasında hepsi adım adım anlatılıyor.

| Araç | Ne yaparsın |
|---|---|
| **OpenAI Codex** | Depoyu fork'la, ChatGPT'de Codex'e bağla, oyun fikrini yaz. Codex `AGENTS.md`'yi okur ve oyunu Pull Request olarak getirir. |
| **Claude Code** | Depoda `claude` komutunu çalıştır ve fikrini yaz. |
| **Cursor / Copilot** | Depoyu aç ve ajan kipinde fikrini yaz. |
| **ChatGPT / Claude / Gemini sohbeti** | Hazır promptu kopyala, fikrini ekle, gelen dosyaları klasöre koy. |

Aynı dosyada iyi bir oyun fikrinin nasıl yazılacağına dair tüyolar da var.

**✍️ Elle:** `docs/OYUN-API.md` dosyası olayları ve ortak araçları (Kabuk) anlatır. `oyunlar/ornek-kule` dosyalarını kopyalayıp oradan başla.

## 🕹️ Oyun vitrini

| Oyun | Nasıl oynanır | Yapan |
|---|---|---|
| [Kule Kur](oyunlar/ornek-kule) | Yorum yazan kuleye adıyla blok koyar. Hediyeler altın blok ve roket getirir, beğeniler havai fişek patlatır. | [@berkekorkmazz](https://www.tiktok.com/@berkekorkmazz) |

Senin oyunun da burada olabilir: [CONTRIBUTING.md](CONTRIBUTING.md)

## Depo yapısı

```
motor/                     Go kaynak kodu (motor)
oyunlar/ornek-kule/        örnek oyun: Kule Kur
docs/OYUN-API.md           oyun arayüzü belgesi
AGENTS.md                  yapay zeka ajanları için kurallar (Codex, Cursor, Copilot...)
CLAUDE.md                  Claude Code için (AGENTS.md'ye yönlendirir)
YAPAY-ZEKA-ILE-OYUN-YAP.md adım adım rehber, hazır prompt ve tüyolar
UCUNCU-TARAF-LISANSLARI.txt
```

## Derleme

Go 1.24 gerekir:

```
cd motor
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o "../TikTokOyunMotoru.exe" .
```

## Uyarı

Bu proje TikTok'un resmî bir ürünü değildir ve TikTok ile bağlantısı yoktur. TikTok LIVE verisine resmî olmayan bir yolla bağlanır. TikTok bu yolu değiştirirse motorun güncellenmesi gerekebilir. Kullanımın TikTok kurallarına uygunluğundan yayıncı sorumludur.

## Katkı

Yeni oyun, hata bildirimi ya da öneri: [CONTRIBUTING.md](CONTRIBUTING.md). Yaptığın oyunu paylaşırsan README'deki oyun vitrinine ekleriz.

## Lisans

TikTok İnteraktif Oyun Motoru [MIT](LICENSE) lisanslıdır. İçindeki başkalarına ait parçalar (sahne çekirdeği, three.js, yazı tipleri, 3B modeller) kendi lisanslarıyla gelir: [UCUNCU-TARAF-LISANSLARI.txt](UCUNCU-TARAF-LISANSLARI.txt)

Yapan: **Berke Korkmaz (MBK)** · [beqo.io](https://www.beqo.io) · TikTok [@berkekorkmazz](https://www.tiktok.com/@berkekorkmazz)
