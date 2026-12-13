// KULE KUR: Beqo motoru için örnek oyun. Yeni oyunlar bu dosyanın kalıbıyla yazılır.
// Kurallar:
//   yorum   → yazanın adıyla kuleye bir blok (aynı kişi 4 saniyede bir)
//   beğeni  → havai fişek çubuğu dolar; her 300 beğenide gökyüzünde fişek
//   hediye  → 1+ jeton altın blok, 10+ üç altın blok, 100+ roket (10 kat)
//   takip / paylaşım → kulenin tepesine yıldız
// Çizim alanı her zaman 720 × 1280 (9:16). Kabuk ekran boyuna kendisi ölçekler.
(() => {
  const K = Kabuk({ anahtar: 'kule', yol: 'ornek-kule', kayit: 'kule-v1' });
  const W = 720, H = 1280, BLOK = 46;
  const RENK = ['#d97757', '#e8a37f', '#6a9bcc', '#788c5d', '#c46686', '#bcd1ca', '#d4a27f'];

  // OYUN DURUMU (U): kayıt dışı her şey yayın sonunda sıfırlanır
  const U = {
    bloklar: [],              // { ad, id, renk, altin, x, y (düşerken), oturdu }
    kisiler: new Map(),       // id → { ad, blok, jeton }
    son: new Map(),           // id → son yorum zamanı (spam süzgeci)
    begeni: 0, rekor: 0, yildiz: 0,
    fisekler: [], kam: 0, zaman: 0
  };
  const kat = () => U.bloklar.length;

  function blokKoy(k, altin, kac = 1) {
    for (let i = 0; i < kac; i++) {
      U.bloklar.push({ ad: K.ad(k), id: String(k.id), renk: RENK[U.bloklar.length % RENK.length], altin, x: (Math.random() - .5) * 18, d: -300 - i * 90 });
    }
    const p = U.kisiler.get(String(k.id)) || { ad: k.ad, blok: 0, jeton: 0 };
    p.ad = k.ad; p.blok += kac; U.kisiler.set(String(k.id), p);
    if (kat() > U.rekor) { if (U.rekor && Math.floor(kat() / 25) > Math.floor(U.rekor / 25)) K.duyuru('YENİ REKOR!', kat() + ' kat', true); U.rekor = kat(); }
  }

  function fisek() {
    for (let i = 0; i < 3; i++) U.fisekler.push({ x: 120 + Math.random() * 480, y: 200 + Math.random() * 300, t: -i * .25, renk: RENK[(Math.random() * RENK.length) | 0] });
    Ses.efekt('fisek');
  }

  // motordan gelen her olay buraya düşer (çıkarılan kişiler Kabuk'ta zaten elenir)
  function isle(o) {
    const k = o.kisi, id = String(k.id);
    if (o.tur === 'yorum') {
      if (!K.temiz(o.metin || '')) return;
      if (U.zaman - (U.son.get(id) || -99) < 4) return;
      U.son.set(id, U.zaman); blokKoy(k, false); Ses.efekt('blok');
    } else if (o.tur === 'begeni') {
      U.begeni += o.adet || 1;
      while (U.begeni >= 300) { U.begeni -= 300; fisek(); }
    } else if (o.tur === 'hediye') {
      const j = o.jeton || 1, p = U.kisiler.get(id);
      if (j >= 100) { blokKoy(k, true, 10); K.duyuru(K.ad(k), 'ROKET! +10 kat', true); Ses.efekt('roket'); K.kaydet(K.ad(k) + ' roket attı'); }
      else if (j >= 10) { blokKoy(k, true, 3); Ses.efekt('altin'); K.kaydet(K.ad(k) + ' üç altın blok koydu'); }
      else { blokKoy(k, true, 1); Ses.efekt('altin'); }
      U.kisiler.get(id).jeton += j;
      K.sakla();
    } else if (o.tur === 'takip' || o.tur === 'paylasim') {
      U.yildiz = Math.min(U.yildiz + 1, 30); K.duyuru(K.ad(k), o.tur === 'takip' ? 'takip etti, yıldız!' : 'paylaştı, yıldız!');
    }
  }

  function ilerle(dt) {
    U.zaman += dt;
    for (const b of U.bloklar) if (b.d < 0) b.d = Math.min(0, b.d + dt * 900);
    const hedef = Math.max(0, kat() * BLOK - 700);
    U.kam += (hedef - U.kam) * Math.min(1, dt * 3);
    for (const f of U.fisekler) f.t += dt;
    U.fisekler = U.fisekler.filter(f => f.t < 1.6);
  }

  function ciz(c, t, dt, S) {
    // gökyüzü
    const g = c.createLinearGradient(0, 0, 0, H); g.addColorStop(0, '#1f2a44'); g.addColorStop(1, '#3b2f3a');
    c.fillStyle = g; c.fillRect(0, 0, W, H);
    // fişekler
    for (const f of U.fisekler) if (f.t > 0) {
      c.globalAlpha = Math.max(0, 1 - f.t / 1.6); c.fillStyle = f.renk;
      for (let i = 0; i < 18; i++) { const a = i / 18 * Math.PI * 2, r = f.t * 160; c.beginPath(); c.arc(f.x + Math.cos(a) * r, f.y + Math.sin(a) * r + f.t * f.t * 40, 5, 0, 7); c.fill(); }
      c.globalAlpha = 1;
    }
    // zemin ve kule
    const zemin = H - 150 + U.kam;
    c.fillStyle = '#2b2a27'; c.fillRect(0, zemin, W, H);
    c.font = '700 22px Poppins'; c.textAlign = 'center'; c.textBaseline = 'middle';
    U.bloklar.forEach((b, i) => {
      const y = zemin - (i + 1) * BLOK + b.d; if (y > H || y < -BLOK) return;
      const x = W / 2 - 150 + b.x + Math.sin(t * 1.3 + i * .4) * Math.min(6, i * .05);
      c.fillStyle = b.altin ? '#f2b632' : b.renk; c.beginPath(); c.roundRect(x, y, 300, BLOK - 4, 10); c.fill();
      if (b.altin) { c.fillStyle = 'rgba(255,255,255,.35)'; c.fillRect(x + 10, y + 6, 280, 6); }
      c.fillStyle = '#1f1e1c'; c.fillText(b.ad.length > 18 ? b.ad.slice(0, 17) + '…' : b.ad, x + 150, y + BLOK / 2 - 2);
    });
    // tepe yıldızları
    if (U.yildiz) { const y = zemin - kat() * BLOK - 40; c.font = '40px serif'; for (let i = 0; i < Math.min(U.yildiz, 7); i++) c.fillText('⭐', W / 2 + (i - (Math.min(U.yildiz, 7) - 1) / 2) * 46, y + Math.sin(t * 3 + i) * 5); }
    // üst bilgi
    c.fillStyle = 'rgba(31,30,28,.75)'; c.beginPath(); c.roundRect(24, 24, W - 48, 120, 22); c.fill();
    c.fillStyle = '#faf9f5'; c.textAlign = 'left'; c.font = '40px Archivo'; c.fillText('KULE KUR', 50, 66);
    c.font = '500 22px Poppins'; c.fillStyle = '#b8b5a9'; c.fillText('Yorum yaz, kuleye adınla blok koy!', 50, 110);
    c.textAlign = 'right'; c.font = '700 44px Poppins'; c.fillStyle = '#e8a37f'; c.fillText(kat() + ' kat', W - 50, 70);
    c.font = '500 20px Poppins'; c.fillStyle = '#b8b5a9'; c.fillText('rekor ' + U.rekor, W - 50, 112);
    // alt şerit: beğeni çubuğu (kule yükselince blokların üstünde kalır)
    c.fillStyle = 'rgba(31,30,28,.92)'; c.fillRect(0, H - 104, W, 104);
    c.fillStyle = '#b8b5a9'; c.font = '500 18px Poppins'; c.textAlign = 'left'; c.fillText('Beğeni: her 300 beğenide havai fişek', 24, H - 80);
    c.fillStyle = '#30302d'; c.fillRect(24, H - 60, W - 48, 18); c.fillStyle = '#d97757'; c.fillRect(24, H - 60, (W - 48) * U.begeni / 300, 18);
    // duyuru (Kabuk K.duyuru ile gelir)
    if (S.mesaj) {
      const m = S.mesaj, a = Math.min(1, m.t * 4, (m.sure - m.t) * 4);
      c.globalAlpha = a; c.fillStyle = 'rgba(217,119,87,.95)'; c.beginPath(); c.roundRect(60, 420, W - 120, m.buyuk ? 190 : 130, 26); c.fill();
      c.fillStyle = '#1f1e1c'; c.textAlign = 'center'; c.font = (m.buyuk ? '52px' : '38px') + ' Archivo'; c.fillText(String(m.yazi).slice(0, 18), W / 2, 485);
      if (m.alt) { c.font = '700 28px Poppins'; c.fillText(m.alt, W / 2, m.buyuk ? 560 : 520); }
      c.globalAlpha = 1;
    }
    if (K.DENEME) { c.textAlign = 'center'; c.font = '700 20px Poppins'; c.fillStyle = '#e8a37f'; c.textAlign = 'right'; c.fillText('DENEME', W - 24, H - 80); }
  }

  // deneme kipinde uydurma kalabalık
  const ADLAR = ['zeyno.47', 'mert.can', 'elif_naz', 'pınar34', 'ozan', 'berfin', 'hasan.usta', 'sude_nur', 'efe', 'cansu.x', 'burak55', 'kerem'];
  let sahteT = 0; const kim = () => { const n = ADLAR[(Math.random() * ADLAR.length) | 0]; return { id: 'sahte:' + n, ad: n }; };
  function sahte(dt) {
    if ((sahteT -= dt) > 0) return; sahteT = .6 + Math.random() * 1.2; const r = Math.random();
    if (r < .7) K.isle({ tur: 'yorum', kisi: kim(), metin: 'selam', deneme: true });
    else if (r < .93) K.isle({ tur: 'begeni', kisi: kim(), adet: 15, deneme: true });
    else K.isle({ tur: 'hediye', kisi: kim(), jeton: [1, 1, 5, 10, 100][(Math.random() * 5) | 0], deneme: true });
  }

  // kumanda paneli (uygulamanın Kumanda sayfasında görünür)
  function masaYaz() {
    K.yaz('o-kat', kat()); K.yaz('o-rekor', U.rekor); K.yaz('o-kisi', U.kisiler.size); K.yaz('o-begeni', Math.round(U.begeni / 3) + '%');
    const l = [...U.kisiler].sort((a, b) => b[1].blok - a[1].blok).slice(0, 15);
    K.liste('liste', l.length ? l.map(([id, p]) => `<li data-id="${K.esc(id)}" data-ad="${K.esc(p.ad)}"><span class="ad${K.gizli(id) ? ' gz' : ''}">${K.esc(p.ad)}</span><b>${p.blok}</b><span class="is"><button type="button" data-is="gizle">${K.gizli(id) ? 'Göster' : 'Gizle'}</button><button type="button" data-is="cikar">Çıkar</button></span></li>`).join('') : '<li class="bos">Henüz blok yok.</li>');
  }
  function tikla(b) {
    if (b.id === 'yik') { U.bloklar = []; U.kisiler.clear(); U.yildiz = 0; K.kaydet('Kule yıkıldı'); }
    else if (b.id === 'dn-yorum') K.isle({ tur: 'yorum', kisi: kim(), metin: 'deneme', deneme: true });
    else if (b.id === 'dn-beg') K.isle({ tur: 'begeni', kisi: kim(), adet: 100, deneme: true });
    else if (b.dataset.j) K.isle({ tur: 'hediye', kisi: kim(), jeton: +b.dataset.j, deneme: true });
  }

  K.basla({
    S: {}, isle, ilerle, ciz, sahte, masaYaz, tikla,
    kayit: () => ({ rekor: U.rekor }),                       // yayından yayına kalan tek şey: rekor
    yukle: v => { if (!v || typeof v.rekor !== 'number') return false; U.rekor = v.rekor; return true; },
    tohum: () => { for (let i = 0; i < 6; i++) blokKoy(kim(), i === 3); },
    sifirla: () => { U.rekor = kat(); K.kaydet('Rekor sıfırlandı'); }
  });
})();
