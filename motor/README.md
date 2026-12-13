# motor/

Motorun Go kaynak kodu bu klasöre gelir (Go 1.24, dış paket yok).

Beklenen dosyalar:

```
main.go  akis.go  ayar.go  cevir.go  disoyun.go  dogrudan.go  hediyeler.go  kayit.go
sinama.go  sistem_windows.go  sistem_diger.go  tiktok.go  webcast.go  yayinci.go
*_test.go  go.mod
sayfa/   (beqo.js, oyun-kabuk.js, sahne-masa.js, sahne.js, hediye-pano.js, masa.js, masa.html,
          index.html, uygulama.js, yazi/, oyunlar/ortak/)
```

`sistem_diger.go` Windows dışında derleyip sınamak içindir. Sınamalar: `cd motor && go test ./...`

## Derleme

```
cd motor
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o "../TikTokOyunMotoru.exe" .
```

## Motorun oyunlara karşı sözü

- `http://localhost:47820` adresinde çalışır.
- Ortak dosyaları (`/beqo.js`, `/oyun-kabuk.js`, `/sahne-masa.js`, `/sahne.js`, `/hediye-pano.js`, `/yazi/*`, `/oyunlar/ortak/*`) exe'nin içinden verir.
- Oyunları exe'nin yanındaki **`oyunlar/`** klasöründen okur. İçinde `oyun.json` bulunan her alt klasör salonda bir oyun olarak görünür ve `/oyunlar/<yol>/` adresinden sunulur. Böylece motoru yeniden derlemeden oyun eklenir.
  - `ortak` adı exe'nin içindeki `/oyunlar/ortak/` (three.js, modeller) için ayrılmıştır; dışarıda bu adla bir klasör olsa da yok sayılır.
  - Klasör adı küçük harf, rakam ve tireden oluşur (`ornek-kule`). Afiş isteğe bağlıdır: klasöre `afis.webp` ya da `afis.png` koyulursa salonda görünür.
  - Dış klasördeki dosyalar önbelleğe alınmaz: oyun dosyasını düzenleyip sahneyi yenilemek yeter.
  - Klasörün yeri `BEQO_OYUNLAR` ortam değişkeniyle değiştirilebilir (geliştirirken depodaki `oyunlar/` klasörünü göstermek için).
- Olay akışı: `GET /akis?sahne=<yol>` (Server-Sent Events: `olay`, `durum`, `ayar`, `kanal`).
- Ayar ve kayıt: `/api/ayar`, `/api/kayit?ad=…`. Bunlar Windows'ta AppData'da saklanır, exe klasöründe tutulmaz.
- Euler Stream imza anahtarı isteğe bağlıdır: exe'nin yanındaki `euler-anahtari.txt` dosyasından ya da `BEQO_IMZA` ortam değişkeninden okunur. **Koda gömülmez.**

Ayrıntılar için `../docs/OYUN-API.md` dosyasına bak.
