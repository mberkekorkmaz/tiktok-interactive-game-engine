// OYUN KABUĞU: kendi oyunlarımızın ortak işleri. Kip (canlı, deneme, önizleme, tek sayfa), motora bağlanma,
// küfür ve gizli ad süzgeci, sahne duyuruları, ses ayarları (müzik, efekt, müzik kapalı), kayıt, döngü ve masa.
//   const K = Kabuk({ anahtar: 'garaj', yol: 'garaj', kayit: 'garaj-v1', tek: !!window.GARAJ_TEK });
//   K.basla({ isle, ilerle, ciz, sahte, masaYaz, kayit, yukle, tohum, sifirla });
window.Kabuk = function (o) {
  const q = location.search, TEK = !!o.tek, VITRIN = q === '?vitrin' || TEK, DENEME = q === '?deneme' || VITRIN, KOPRU = !VITRIN;
  const $ = i => document.getElementById(i), P = $('panel'), cv = $('sahne'), c = cv.getContext('2d');
  const sade = s => String(s).toLocaleLowerCase('tr').replace(/0/g, 'o').replace(/1/g, 'i').replace(/3/g, 'e').replace(/4/g, 'a').replace(/5/g, 's').replace(/[^a-zçğıöşü\s]/g, '').replace(/(.)\1{2,}/g, '$1');
  const KUFUR = ['amk', 'aq', 'amına', 'amcık', 'orospu', 'piç', 'siktir', 'sikeyim', 'sikerim', 'yarrak', 'yarak', 'göt', 'ibne', 'kahpe', 'pezevenk', 'gavat'];
  const sinir = (v, d, x, y) => Number.isFinite(+v) && v !== '' && v !== null && v !== undefined ? Math.max(x, Math.min(y, Math.round(+v))) : d;
  const esc = s => String(s).replace(/[&<>"']/g, x => '&#' + x.charCodeAt(0) + ';');
  let A = {}, yasak = KUFUR, gizli = new Set(), cikan = new Map(), oto = true, sifirT = 0, mesaj = null, H = {};
  const mesajlar = [], gunluk = [];
  let dzT = 0, dzV = null; const diskeYaz = v => { if (!KOPRU) return; dzV = v; if (dzT) return; dzT = setTimeout(() => { dzT = 0; fetch('/api/kayit?ad=' + encodeURIComponent(o.kayit), { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(dzV) }).catch(() => { }); }, 1500); };
    const K = {
    TEK, VITRIN, DENEME, KOPRU, $, P, c, sade, sinir, esc,
    get A() { return A; }, get ayar() { return A[o.anahtar] || {}; }, get oto() { return oto; }, set oto(v) { oto = v; },
    temiz: s => !sade(s).split(/\s+/).some(w => yasak.some(y => w === y || (y.length > 3 && w.startsWith(y)))),
    gizli: id => gizli.has(String(id)), cikti: id => cikan.has(String(id)),
    ad(k) { return !k ? '' : gizli.has(String(k.id)) || !K.temiz(k.ad) ? (o.anonim || 'izleyici') : k.ad; },
    duyuru(yazi, alt, buyuk, sure = 2.4) { if (mesajlar.length > 4 && !buyuk) return; mesajlar.push({ yazi, alt, buyuk, sure, t: 0 }); },
    sustur() { mesajlar.length = 0; },
    kaydet(yazi) { gunluk.unshift({ t: Date.now(), yazi }); gunluk.length = Math.min(gunluk.length, 40); },
    gunluk,
    // oyunun kendi ayarı: canlıda motora yazılır, bütün pencereler aynı ayarı görür
    ayarla(v) { const yeni = { ...K.ayar, ...v }; if (KOPRU) Beqo.ayarla({ [o.anahtar]: yeni }); else ayarUygula({ ...A, [o.anahtar]: yeni }); },
    genel(v) { const g = { ...(A.genel || {}), ...v }; if (KOPRU) Beqo.ayarla({ genel: g }); else ayarUygula({ ...A, genel: g }); },
    genelAl: () => (A && A.genel) || {}, // genel ayarı oku (müzik, hediye seçimi...)
    sakla() { if (DENEME && !TEK) return; const v = { ...H.kayit(), _t: Date.now() }; try { localStorage.setItem(o.kayit, JSON.stringify(v)); } catch (e) { } diskeYaz(v); },
    sil() { try { localStorage.removeItem(o.kayit); } catch (e) { } },
    liste(id, html) { const e = $(id); if (e && e.dataset.h !== html) { e.innerHTML = html; e.dataset.h = html; } },
    yaz(id, v) { const e = $(id); if (e && e.textContent !== String(v)) e.textContent = v; },
    sifirMi: () => Date.now() < sifirT
  };
  function ayarUygula(a) {
    A = a || {}; const d = K.ayar;
    if (window.Ses) { Ses.hacim(sinir(d.muzik, 55, 0, 100) / 100, sinir(d.efekt, 80, 0, 100) / 100); Ses.muzikKapat(!!(A.genel && A.genel.muzikKapali)); }
    yasak = KUFUR.concat(String(d.yasak || '').split(/[\s,;]+/).map(sade).filter(x => x.length > 1));
    gizli = new Set((d.gizli || []).map(x => String(x.id))); cikan = new Map((d.cikan || []).map(x => [String(x.id), x.ad]));
    if (P) {
      for (const [i, v] of [['a-muzik', sinir(d.muzik, 55, 0, 100)], ['a-efekt', sinir(d.efekt, 80, 0, 100)], ['a-yasak', d.yasak || '']]) if ($(i) && document.activeElement !== $(i)) $(i).value = v;
      if ($('a-muzikac')) $('a-muzikac').checked = !(A.genel && A.genel.muzikKapali);
    }
    if (H.ayar) H.ayar(d, A);
  }
  K.ayarUygula = ayarUygula;
  if (P) {
    P.addEventListener('change', e => {
      const i = e.target, v = i.value;
      if (i.id === 'a-muzik' || i.id === 'a-efekt') K.ayarla({ [i.id.slice(2)]: sinir(v, 60, 0, 100) });
      else if (i.id === 'a-muzikac') K.genel({ muzikKapali: !i.checked });
      else if (i.id === 'a-yasak') K.ayarla({ yasak: v.slice(0, 4000) });
      else if (i.id === 'dn-oto') oto = i.checked;
      else if (H.degisti) H.degisti(i, v);
    });
    P.addEventListener('input', e => { const i = e.target, d = K.ayar; if (window.Ses && (i.id === 'a-muzik' || i.id === 'a-efekt')) Ses.hacim((i.id === 'a-muzik' ? +i.value : sinir(d.muzik, 55, 0, 100)) / 100, (i.id === 'a-efekt' ? +i.value : sinir(d.efekt, 80, 0, 100)) / 100); });
    P.addEventListener('click', e => {
      const b = e.target.closest('button'); if (!b) return; const li = b.closest('li[data-id]');
      if (li && b.dataset.is === 'gizle') { const d = K.ayar, id = li.dataset.id, n = li.dataset.ad || ''; K.ayarla({ gizli: gizli.has(id) ? (d.gizli || []).filter(x => String(x.id) !== id) : [...(d.gizli || []), { id, ad: n }].slice(-300) }); }
      else if (li && b.dataset.is === 'cikar') { const d = K.ayar, id = li.dataset.id; K.ayarla({ cikan: [...(d.cikan || []).filter(x => String(x.id) !== id), { id, ad: li.dataset.ad || '' }].slice(-300) }); }
      else if (li && b.dataset.is === 'geri') K.ayarla({ cikan: (K.ayar.cikan || []).filter(x => String(x.id) !== li.dataset.id) });
      else if (b.id === 'sifirla') { if (Date.now() < sifirT) { sifirT = 0; H.sifirla(); K.sil(); K.sustur(); } else sifirT = Date.now() + 4000; }
      else if (H.tikla) H.tikla(b, li);
      masaYaz();
    });
  }
  function masaYaz() {
    if (!P) return;
    if (H.masaYaz) H.masaYaz();
    const cl = [...cikan].map(([i, n]) => `<li data-id="${esc(i)}" data-ad="${esc(n)}"><span>${esc(n)}</span><button type="button" data-is="geri">Geri al</button></li>`).join('') || '<li class="bos">Kimse çıkarılmadı.</li>';
    K.liste('cikan-l', cl);
    K.liste('gunluk', gunluk.length ? gunluk.slice(0, 14).map(x => `<li><small>${new Date(x.t).toLocaleTimeString('tr-TR', { hour: '2-digit', minute: '2-digit' })}</small><span>${esc(x.yazi)}</span></li>`).join('') : '<li class="bos">Henüz bir şey olmadı.</li>');
    if ($('deneme-kutu')) $('deneme-kutu').hidden = !DENEME; if ($('dn-oto')) $('dn-oto').checked = oto;
    if ($('sifirla')) $('sifirla').textContent = Date.now() < sifirT ? 'Emin misin? Bir daha bas' : $('sifirla').dataset.yazi || 'Sıfırla';
    P.dataset.kip = DENEME ? 'deneme' : 'canli';
  }
  K.masaYaz = masaYaz;
  const kip = d => { if (kip.git) return; kip.git = 1; setTimeout(() => location.replace(location.pathname + (d ? '?deneme' : '?canli')), 60); };
  function bitir(x) { try { if (x) sessionStorage.setItem('beqo-bekleyen', JSON.stringify([...JSON.parse(sessionStorage.getItem('beqo-bekleyen') || '[]'), x].slice(-50))); } catch (e) { } kip(false); }
  let ol = 1;
  function boyut() { const d = Math.min(2, devicePixelRatio || 1), yan = TEK && matchMedia('(min-aspect-ratio:1/1) and (min-width:760px)').matches ? 324 : 0, h = Math.min(innerHeight, (innerWidth - yan) * 16 / 9), w = h * 9 / 16; cv.style.width = w + 'px'; cv.style.height = h + 'px'; cv.width = Math.round(w * d); cv.height = Math.round(h * d); ol = cv.width / 720; }
  K.isle = x => { if (!x || !x.kisi || cikan.has(String(x.kisi.id))) return; H.isle(x); };
  K.basla = h => {
    H = h; const S = h.S || {}; let son = performance.now(), masaT = 0, saklaT = 0;
    function tik() {
      const z = performance.now(), dt = Math.min(1, (z - son) / 1000); son = z;
      for (let r = dt; r > 0; r -= .1) h.ilerle(Math.min(.1, r)); if (DENEME && oto && h.sahte) h.sahte(dt);
      if (!mesaj && mesajlar.length) mesaj = mesajlar.shift(); if (mesaj && (mesaj.t += dt) >= mesaj.sure) mesaj = null; S.mesaj = mesaj;
      c.setTransform(ol, 0, 0, ol, 0, 0); h.ciz(c, z / 1000, Math.min(dt, .1), S);
      if ((masaT -= dt) < 0) { masaT = .4; masaYaz(); } if ((saklaT -= dt) < 0) { saklaT = 6; K.sakla(); }
    }
    const don = () => { tik(); requestAnimationFrame(don); };
    setInterval(() => { if (performance.now() - son > 400) tik(); }, 250); // pencere küçültülse de oyun ilerler
    let bt; addEventListener('resize', () => { clearTimeout(bt); bt = setTimeout(boyut, 60); });
    Promise.all(['40px Archivo', '700 20px Poppins', '500 20px Poppins'].map(x => document.fonts.load(x, 'Şğİ'))).catch(() => { }).then(() => {
      boyut(); ayarUygula({});
      let v = null; if (!DENEME || TEK) try { v = JSON.parse(localStorage.getItem(o.kayit)); } catch (e) { }
      const yuklendi = v && h.yukle(v); if (!yuklendi && DENEME && h.tohum) h.tohum();
      // asıl kopya motorun diskinde: daha yeniyse onu yükle, yoksa tarayıcıdakini diske taşı
      if (KOPRU && !DENEME) fetch('/api/kayit?ad=' + encodeURIComponent(o.kayit)).then(r => r.status === 200 ? r.json() : null).then(d => {
        if (d && (!v || (d._t || 0) > (v._t || 0))) { if (h.yukle(d)) try { localStorage.setItem(o.kayit, JSON.stringify(d)); } catch (e) { } }
        else if (v && !d) diskeYaz(v);
      }).catch(() => { });
      if (KOPRU) {
        Beqo.ayar(ayarUygula);
        Beqo.durum(d => { if (DENEME && d.kaynak === 'bagli') bitir(); });
        Beqo.dinle('*', x => { if (!x.kisi) return; if (!!x.deneme !== DENEME) { if (DENEME) bitir(x); return; } K.isle(x); });
        Beqo.baglan(o.yol);
        try { const l = JSON.parse(sessionStorage.getItem('beqo-bekleyen') || '[]'); sessionStorage.removeItem('beqo-bekleyen'); for (const x of l) if (!x.deneme) K.isle(x); } catch (e) { }
        if (P) BeqoMasa.kur(P, { deneme: DENEME, kip });
        const ac = $('ac'), bak = () => { if (ac) ac.hidden = Ses.hazir(); }; Ses.baslat(); setTimeout(bak, 800); addEventListener('pointerdown', () => { Ses.baslat(); setTimeout(bak, 200); });
      }
      K.sustur(); masaYaz(); son = performance.now(); don();
    });
  };
  return K;
};