// HEDİYE PANOSU: sahnede "hangi hediye ne yapar" kartları. Bütün oyunlarda çalışır (sahne.js yükler), oyunun
// çizimine dokunmaz: sahne tuvalinin üstüne kendi şeffaf tuvalini koyar. Kartlar oyunun kademelerinden (oyun.json)
// ve motorun hediye kataloğundan (/api/hediyeler) gelir; hangi hediyenin gösterileceği panelin Hediyeler sayfasından seçilir.
// Ayar: genel.hediyePano = { acik, yer: 'sag' | 'sol' }, genel.hediyeSecim = { <oyun>: { <kademe min>: <hediye id> } }.
// Tek dosyalık sürümlerde (motorsuz) window.BEQO_HEDIYE = { oyun, kademe } verilir; liste yerleşik temel listedir.
(() => {
  if (window.__hediyePano || window.HEDIYE_PANO_YOK) return; window.__hediyePano = 1; // HEDIYE_PANO_YOK: oyun kendi kartlarını çiziyor
  const TEMEL = [['Rose', 1], ['TikTok', 1], ['GG', 1], ['Ice Cream Cone', 1], ['Heart Me', 1], ['Finger Heart', 5], ['Rosa', 10], ['Perfume', 20], ['Doughnut', 30],
    ['Hand Hearts', 100], ['Confetti', 100], ['Corgi', 299], ['Money Gun', 500], ['Swan', 699], ['Train', 899], ['Galaxy', 1000], ['Fireworks', 1088], ['Interstellar', 10000], ['Lion', 29999]]
    .map(([ad, jeton]) => ({ id: 't:' + ad, ad, jeton, resim: false }));
  // aynı jetonda öne çıkan, herkesin tanıdığı hediyeler
  const TANIDIK = ['rose', 'gül', 'finger heart', 'parmak kalp', 'rosa', 'doughnut', 'donut', 'hand hearts', 'kalpli eller', 'elle kalp', 'confetti', 'konfeti', 'money gun', 'para tabancası', 'galaxy', 'galaksi', 'lion', 'aslan'];
  const B = window.BEQO_HEDIYE || null, motor = !B && !!window.Beqo && /^https?:/.test(location.protocol);
  const oyun = B ? B.oyun : decodeURIComponent((location.pathname.match(/\/oyunlar\/([^/]+)/) || [])[1] || '');
  let kademe = B ? B.kademe : null, liste = TEMEL, pano = { acik: true, yer: 'sag' }, secim = {}, cv = null, c = null, kart = [], imz = '';
  const resim = new Map();
  function resimAl(h) {
    if (!h.resim || !motor) return null; let r = resim.get(h.id);
    if (!r) { r = new Image(); r.onload = () => { imz = ''; }; r.src = '/api/hediye-resim?id=' + encodeURIComponent(h.id); resim.set(h.id, r); }
    return r.complete && r.naturalWidth ? r : null;
  }
  // her kademe için gösterilecek hediye: seçilen, yoksa o aralıkta en ucuz (tanıdık olan önde)
  function sec() {
    if (!kademe || !kademe.length) return [];
    const k = [...kademe].sort((a, b) => a.min - b.min);
    return k.map((x, i) => {
      const ust = i + 1 < k.length ? k[i + 1].min : Infinity, s = secim[x.min];
      let h = s && liste.find(g => g.id === s);
      if (!h) {
        let l = liste.filter(g => g.jeton >= x.min && g.jeton < ust); if (!l.length) l = liste.filter(g => g.jeton >= x.min);
        const en = l.length ? l[0].jeton : 0, ayni = l.filter(g => g.jeton === en);
        h = (ayni.map(g => [TANIDIK.indexOf(String(g.ad).toLocaleLowerCase('tr')), g]).filter(x => x[0] >= 0).sort((a, b) => a[0] - b[0])[0] || [])[1] || ayni[0] || null;
      }
      return { k: x, h };
    });
  }
  function kur() {
    const ev = document.getElementById('sahne') instanceof HTMLCanvasElement ? document.getElementById('sahne') : document.getElementById('tuval') || [...document.querySelectorAll('canvas')].sort((a, b) => b.clientWidth * b.clientHeight - a.clientWidth * a.clientHeight)[0];
    if (!ev) return null;
    if (!cv) { cv = document.createElement('canvas'); cv.id = 'hediye-pano'; cv.setAttribute('aria-hidden', 'true'); cv.style.cssText = 'position:fixed;pointer-events:none;z-index:50'; document.body.appendChild(cv); c = cv.getContext('2d'); }
    return ev;
  }
  const yuv = (x, y, w, h, r) => { c.beginPath(); c.roundRect ? c.roundRect(x, y, w, h, r) : c.rect(x, y, w, h); };
  const kes = (s, w) => { s = String(s); if (c.measureText(s).width <= w) return s; while (s.length > 1 && c.measureText(s + '…').width > w) s = s.slice(0, -1); return s + '…'; };
  const FONT = 'Poppins, Rubik, "Segoe UI", system-ui, sans-serif';
  function kutu(x, y, s, ad) { // resmi henüz yoksa: renkli hediye kutusu
    let h = 7; for (const ch of String(ad)) h = (h * 31 + ch.charCodeAt(0)) >>> 0; const renk = ['#ff5a7a', '#ffb02e', '#5bc8ff', '#a77bff', '#3ecf8e', '#ff7a3d'][h % 6];
    c.fillStyle = renk; yuv(x + s * .12, y + s * .38, s * .76, s * .52, s * .08); c.fill(); c.fillStyle = 'rgba(255,255,255,.25)'; c.fillRect(x + s * .12, y + s * .38, s * .76, s * .1);
    c.fillStyle = renk; yuv(x + s * .06, y + s * .26, s * .88, s * .16, s * .05); c.fill();
    c.fillStyle = '#fff'; c.fillRect(x + s * .45, y + s * .26, s * .1, s * .64); c.beginPath(); c.ellipse(x + s * .38, y + s * .2, s * .12, s * .08, -.5, 0, 7); c.ellipse(x + s * .62, y + s * .2, s * .12, s * .08, .5, 0, 7); c.fill();
  }
  function ciz() {
    const ev = kur(); if (!ev) return;
    const r = ev.getBoundingClientRect(), d = Math.min(2, devicePixelRatio || 1);
    const goster = pano.acik !== false && kart.length && r.width > 40;
    const yeni = [r.left, r.top, r.width, r.height, d, goster, pano.yer, kart.map(x => (x.h ? x.h.id + (resimAl(x.h) ? 1 : 0) : '-') + x.k.ad).join()].join('|');
    if (yeni === imz) return; imz = yeni;
    cv.hidden = !goster; if (!goster) return;
    Object.assign(cv.style, { left: r.left + 'px', top: r.top + 'px', width: r.width + 'px', height: r.height + 'px' });
    cv.width = Math.round(r.width * d); cv.height = Math.round(r.height * d);
    const o = cv.width / 720; c.setTransform(o, 0, 0, o, 0, 0); c.clearRect(0, 0, 720, 1280);
    const n = kart.length, h = n > 5 ? 64 : 72, w = 206, ara = 6, x = pano.yer === 'sol' ? 10 : 720 - w - 10;
    const y0 = Math.max(430, Math.min(500, 870 - n * (h + ara)));
    c.font = '700 15px ' + FONT; const bw = c.measureText('HEDİYELER').width + 24;
    c.fillStyle = 'rgba(255,210,74,.95)'; yuv(pano.yer === 'sol' ? x : x + w - bw, y0 - 34, bw, 28, 14); c.fill(); c.fillStyle = '#231a08'; c.textBaseline = 'middle'; c.textAlign = 'center'; c.fillText('HEDİYELER', (pano.yer === 'sol' ? x : x + w - bw) + bw / 2, y0 - 19);
    kart.forEach(({ k, h: g }, i) => {
      const y = y0 + i * (h + ara), s = h - 14;
      c.fillStyle = 'rgba(16,12,30,.8)'; yuv(x, y, w, h, 14); c.fill(); c.strokeStyle = 'rgba(255,255,255,.16)'; c.lineWidth = 1.5; c.stroke();
      const im = g && resimAl(g); if (im) c.drawImage(im, x + 7, y + 7, s, s); else kutu(x + 7, y + 7, s, g ? g.ad : k.ad);
      const tx = x + 14 + s, tw = w - (tx - x) - 8;
      // jeton rozeti
      const jet = g ? g.jeton : k.min, jy = y + h * .32; c.font = '700 16px ' + FONT; const jw = c.measureText(String(jet)).width;
      c.fillStyle = '#ffd24a'; c.beginPath(); c.arc(tx + 8, jy, 8, 0, 7); c.fill(); c.fillStyle = '#b8860b'; c.beginPath(); c.arc(tx + 8, jy, 3.5, 0, 7); c.fill();
      c.textAlign = 'left'; c.fillStyle = '#ffd24a'; c.fillText(jet, tx + 20, jy + 1);
      c.font = '600 14px ' + FONT; c.fillStyle = 'rgba(255,255,255,.75)'; c.fillText(kes(g ? g.ad : '', tw - jw - 30), tx + 27 + jw, jy + 1);
      c.font = '700 18px ' + FONT; c.fillStyle = '#fff'; c.fillText(kes(k.ad, tw), tx, y + h * .7);
    });
  }
  function yenile() { kart = sec(); imz = ''; ciz(); }
  setInterval(ciz, 400); addEventListener('resize', () => { imz = ''; ciz(); });
  if (motor) {
    fetch('oyun.json').then(r => r.json()).then(v => { kademe = v.kademe || []; yenile(); }).catch(() => { });
    const listeAl = () => fetch('/api/hediyeler').then(r => r.json()).then(v => { if (v && v.liste && v.liste.length) { liste = v.liste; yenile(); } }).catch(() => { });
    listeAl(); setInterval(listeAl, 120000);
    Beqo.ayar(a => { const g = (a && a.genel) || {}; pano = { acik: true, yer: 'sag', ...(g.hediyePano || {}) }; secim = (g.hediyeSecim || {})[oyun] || {}; yenile(); });
  } else yenile();
  window.HediyePano = { durum: () => ({ oyun, acik: pano.acik !== false, yer: pano.yer, kart: kart.map(x => ({ kademe: x.k.min, ad: x.k.ad, hediye: x.h && x.h.ad, jeton: x.h && x.h.jeton })) }) };
})();
