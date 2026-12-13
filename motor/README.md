# motor/

Motorun Go kaynak kodu bu klasöre gelir (Go 1.24, dış paket yok).

Beklenen dosyalar:

```
main.go  akis.go  ayar.go  cevir.go  dogrudan.go  hediyeler.go  kayit.go
sinama.go  sistem_windows.go  tiktok.go  webcast.go  yayinci.go
go.mod   sayfa/   (beqo.js, oyun-kabuk.js, sahne-masa.js, sahne.js, hediye-pano.js, masa.js, index.html, yazi/, oyunlar/ortak/)
```

## Derleme

```
cd motor
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o "../TikTokOyunMotoru.exe" .
```

## Motorun oyunlara karşı sözü

- `http://localhost:47820` adresinde çalışır.
- Ortak dosyaları (`/beqo.js`, `/oyun-kabuk.js`, `/sahne-masa.js`, `/sahne.js`, `/hediye-pano.js`, `/yazi/*`, `/oyunlar/ortak/*`) exe'nin içinden verir.
- Oyunları exe'nin yanındaki **`oyunlar/`** klasöründen okur. İçinde `oyun.json` bulunan her alt klasör salonda bir oyun olarak görünür ve `/oyunlar/<yol>/` adresinden sunulur. Böylece motoru yeniden derlemeden oyun eklenir.
- Olay akışı: `GET /akis?sahne=<yol>` (Server-Sent Events: `olay`, `durum`, `ayar`, `kanal`).
- Ayar ve kayıt: `/api/ayar`, `/api/kayit?ad=…`. Bunlar Windows'ta AppData'da saklanır, exe klasöründe tutulmaz.
- Euler Stream imza anahtarı isteğe bağlıdır: exe'nin yanındaki `euler-anahtari.txt` dosyasından ya da `BEQO_IMZA` ortam değişkeninden okunur. **Koda gömülmez.**

Ayrıntılar için `../docs/OYUN-API.md` dosyasına bak.
