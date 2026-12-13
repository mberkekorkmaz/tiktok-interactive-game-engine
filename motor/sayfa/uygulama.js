// Uygulama penceresi: oyun kitaplığı, kumanda (açık oyunun masası), yayın bağlantısı, ayarlar.
(() => {
  const $ = i => document.getElementById(i), say = n => (n || 0).toLocaleString('tr-TR'), el = (t, s, y) => { const e = document.createElement(t); if (s) e.className = s; if (y !== undefined) e.textContent = y; return e; };
  let durum = {}, ayar = {}, oyunlar = [], sayfa = '', secili = '', aciliyor = '', acT = 0, deneme = false, otoBaktı = false;
  const S = { yorum: 0, begeni: 0, takip: 0, jeton: 0 };
  const HAL = {
    'motor-kapali': ['hata', 'Motor kapalı', 'BASLAT.bat’ı çalıştır, sonra bu sayfayı yenile.'], yok: ['', 'Yayına bağlı değil', 'Kullanıcı adını yaz, “Bağlan”a bas.'], aciliyor: ['bekle', 'TikTok penceresi açılıyor', 'Birkaç saniye sürer.'],
    sayfa: ['bekle', 'Yayın sayfası açıldı', 'İlk olay bekleniyor, yarım dakika sürebilir.'], bak: ['bekle', 'Yayın bekleniyor', 'Yayının açık görünmüyor. Açılınca kendiliğinden bağlanır. Yayın açıksa TikTok penceresine ve yazdığın ada bak.'],
    dogrula: ['hata', 'TikTok senden bir adım istiyor', 'TikTok penceresinde giriş ya da doğrulama var. Bir kez sen geç, gerisi kendiliğinden gelir.'], bagli: ['ok', 'Yayın bağlı', 'Yorum, beğeni ve hediyeler oyuna gidiyor.'],
    koptu: ['bekle', 'Bağlantı koptu', 'Kendiliğinden yeniden bağlanıyor.'], kapandi: ['hata', 'TikTok penceresi kapandı', 'Devam etmek için yeniden bağlan.'], bitti: ['bekle', 'Yayın bitti', 'Yeni yayın açınca kendiliğinden bağlanır.'], 'tarayici-yok': ['hata', 'Edge ya da Chrome bulunamadı', 'Microsoft Edge’i kurup yeniden dene.'], hata: ['hata', 'TikTok penceresi açılamadı', 'Açık kalan TikTok penceresini kapatıp yeniden bağlan. Sürerse aşağıdan motoru sına.']
  };
  const oyun = id => oyunlar.find(o => o.id === id);
  function git(s) { if (s === 'kumanda' && !durum.sahne) s = 'oyunlar'; sayfa = s; for (const x of document.querySelectorAll('main>section')) x.hidden = x.id !== s; for (const b of document.querySelectorAll('aside button[data-s]')) if (b.id !== 'hat') { b.classList.toggle('sec', b.dataset.s === s); b.dataset.s === s ? b.setAttribute('aria-current', 'page') : b.removeAttribute('aria-current'); } document.querySelector('main').scrollTop = 0; vitrin(); }
  document.addEventListener('click', e => { const b = e.target.closest('[data-s],[data-git]'); if (b) git(b.dataset.s || b.dataset.git); });

  /* kitaplık: önizleme yalnız kitaplık açıkken ve sahne kapalıyken çalışır */
  let vt; function vitrin() { const t = $('tel'), ac = sayfa === 'oyunlar' && !durum.sahne && !aciliyor ? secili : ''; if (t.dataset.id === ac) return; t.dataset.id = ac; t.replaceChildren(); clearTimeout(vt); if (secili) { const o = oyun(secili); t.style.backgroundImage = o && o.afis ? 'url(/oyunlar/' + secili + '/' + o.afis + ')' : o && o.dis ? 'none' : 'url(/afis/' + secili + '.webp)'; } if (ac) vt = setTimeout(() => { const f = el('iframe'); f.tabIndex = -1; f.title = 'Oyunun önizlemesi'; f.style.opacity = 0; f.onload = () => setTimeout(() => { f.style.opacity = 1; }, 500); f.src = '/oyunlar/' + ac + '/?vitrin#yayin'; t.append(f); }, 350); }
  function sec(id) { secili = id; const o = oyun(id); for (const b of $('liste').children) b.setAttribute('aria-pressed', b.dataset.id === id); $('d-ad').textContent = o.ad; $('d-kisa').textContent = o.kisa; dugme(); vitrin(); }
  function dugme() { const acik = durum.sahne === secili; for (const b of $('liste').children) b.classList.toggle('acik', b.dataset.id === durum.sahne); $('d-ac').disabled = !!aciliyor; $('d-ac').textContent = aciliyor ? 'Sahne açılıyor…' : acik ? 'Kumandaya git' : durum.sahne ? 'Bu oyuna geç' : 'Oyunu aç'; $('d-not').textContent = !acik && durum.sahne && oyun(durum.sahne) ? 'Şu an açık: ' + oyun(durum.sahne).ad : ''; }
  const bekle = ms => new Promise(r => setTimeout(r, ms));
  async function ac(id) {
    if (durum.sahne === id) return git('kumanda'); if (aciliyor) return; aciliyor = id; dugme(); vitrin(); clearTimeout(acT);
    // localhost kipi: sahne tarayıcının küçük penceresinde açılır; açık bir sahne varsa aynı pencere yeni oyuna geçer
    const w = window.open('/oyunlar/' + id + '/', 'beqo-sahne', 'popup=yes,width=468,height=832');
    if (!w) { aciliyor = ''; dugme(); $('d-not').textContent = 'Tarayıcı açılır pencereyi engelledi. Adres çubuğundaki uyarıdan bu siteye izin ver ya da “Sahne linkini kopyala” ile sekmede aç.'; return; }
    $('d-not').textContent = '';
    acT = setTimeout(() => { aciliyor = ''; dugme(); vitrin(); if (!durum.sahne) $('d-not').textContent = 'Sahne açılmadı. Yeniden dene.'; }, 15000);
  }
  $('d-link').onclick = async () => { const u = location.origin + '/oyunlar/' + secili + '/'; try { await navigator.clipboard.writeText(u); $('d-not').textContent = 'Kopyalandı: ' + u + ' · OBS ya da TikTok LIVE Studio’da tarayıcı kaynağı olarak ekleyebilirsin.'; } catch (e) { $('d-not').textContent = u; } };
  $('liste').onclick = e => { const b = e.target.closest('button'); if (b) sec(b.dataset.id); }; $('liste').ondblclick = e => { const b = e.target.closest('button'); if (b) ac(b.dataset.id); }; $('d-ac').onclick = () => ac(secili);

  /* kumanda */
  const masaya = m => { const k = new BroadcastChannel('beqo-masa'); k.postMessage(m); setTimeout(() => k.close(), 300); };
  function kipYaz(d) { deneme = d; $('kip-c').setAttribute('aria-pressed', !d); $('kip-d').setAttribute('aria-pressed', d); uyari(); }
  function uyari() { const b = durum.kaynak === 'bagli'; $('u-yayin').hidden = b && !deneme; $('u-y').textContent = deneme ? 'Deneme açık: sahnedeki izleyiciler uydurma. Yayına bağlanınca kendiliğinden kapanır.' : (HAL[durum.kaynak] || HAL.yok)[1] + '. Sahne, izleyicilerin gelene kadar boş durur.'; $('u-d').hidden = deneme; }
  $('kip-c').onclick = () => deneme && kipGec(false); $('kip-d').onclick = () => { if (durum.kaynak === 'bagli') { $('u-yayin').hidden = false; $('u-y').textContent = 'Yayına bağlıyken deneme açılmaz: uydurma izleyiciler yayında görünürdü.'; return; } if (!deneme) kipGec(true); };
  function kipGec(d) { kipYaz(d); masaya({ t: 'kip', deneme: d }); masaYeni(); }
  const masaYeni = () => $('masa').contentWindow.postMessage({ beqo: 'yeni' }, location.origin);
  addEventListener('message', e => { if (e.origin === location.origin && e.data && e.data.beqo === 'kip') kipYaz(e.data.deneme); });
  $('k-kapat').onclick = () => masaya({ t: 'kapat' });

  /* motorun hâli */
  let sahneT; Beqo.durum(d => {
    const once = durum.sahne; clearTimeout(sahneT);
    if (once && !d.sahne && d.kaynak !== 'motor-kapali' && !d._son) { durum = { ...d, sahne: once }; sahneT = setTimeout(() => isle({ ...d, sahne: '' }, once), 2500); yaz(durum); if (aciliyor) { clearTimeout(sahneT); isle(d, once); } return; } // sahne yenileniyor olabilir
    isle(d, once);
  });
  function isle(d, once) { durum = d; yaz(d); if (d.sahne && d.sahne !== once) { aciliyor = ''; clearTimeout(acT); const o = oyun(d.sahne); $('k-ad').textContent = o ? o.ad : ''; if ($('masa').src.endsWith('masa.html')) masaYeni(); else $('masa').src = '/masa.html'; if (o) sec(d.sahne); git('kumanda'); } if (!d.sahne && once && sayfa === 'kumanda') git('oyunlar'); if (oyunlar.length) dugme(); vitrin(); }
  function yaz(d) {
    const h = HAL[d.kaynak] || HAL.yok; $('hat').dataset.k = h[0]; $('hat-y').textContent = h[1]; $('hat-a').textContent = d.hesap ? '@' + d.hesap : 'Bağlanmak için tıkla'; $('h-n').dataset.k = h[0]; $('h-b').textContent = h[1] + (d.kaynak === 'bagli' && d.hesap ? ': @' + d.hesap : ''); $('h-p').textContent = h[2] + (d.kaynak === 'bagli' && d.izleyici ? ' Şu an ' + say(d.izleyici) + ' izleyici.' : '');
    $('kes').hidden = ['yok', 'kapandi', 'tarayici-yok', 'hata', 'motor-kapali', undefined].includes(d.kaynak); $('surum').textContent = d.surum || ''; $('n-kum').hidden = !d.sahne; uyari(); otoBak();
  }
  $('bag').onsubmit = async e => { e.preventDefault(); const r = await Beqo.istek('/api/baglan', $('ad').value).catch(() => null); $('bag-h').textContent = !r ? 'Uygulamaya ulaşılamadı.' : r.ok ? '' : 'Kullanıcı adı geçersiz. Yalnız harf, rakam, nokta ve alt çizgi olur.'; if (r && r.ok) Beqo.ayarla({ hesap: $('ad').value.trim() }); };
  $('kes').onclick = () => Beqo.istek('/api/kes', '');
  $('sina-d').onclick = async () => { const b = $('sina-d'); b.disabled = true; b.textContent = 'Sınanıyor…'; $('sina').replaceChildren(); const l = await Beqo.istek('/api/sina', '').then(r => r.json()).catch(() => [{ ad: 'Uygulamaya ulaşılamadı' }]); $('sina').replaceChildren(...l.map(x => { const i = el('li', x.tamam ? '' : 'x'), s = el('span', '', x.ad); if (x.not) s.append(el('small', '', ' ' + x.not)); i.append(s); return i; })); const iyi = l.every(x => x.tamam); $('sina').append(el('li', iyi ? '' : 'x', iyi ? 'Motor bu bilgisayarda çalışıyor.' : 'Bir adım geçmedi. Tanı metnini kopyalayıp bana gönder.')); b.disabled = false; b.textContent = 'Yeniden sına'; };
  $('tani-d').onclick = async () => { try { const t = await fetch('/api/tani').then(r => r.text()); await navigator.clipboard.writeText(t); $('tani-n').textContent = 'Kopyalandı, bana yapıştırabilirsin.'; } catch (e) { $('tani-n').textContent = 'Kopyalanamadı, yeniden dene.'; } };

  const TUR = { yorum: 'Yorum', hediye: 'Hediye', begeni: 'Beğeni', takip: 'Takip', paylasim: 'Paylaşım', katilim: 'Katıldı', abone: 'Abone' };
  Beqo.dinle('*', o => {
    if (!TUR[o.tur] || o.deneme) return; if (o.tur === 'hediye') S.jeton += o.jeton || 0; else if (o.tur in S) S[o.tur] += o.tur === 'begeni' ? o.adet : 1; for (const a in S) $('s-' + a).textContent = say(S[a]);
    const l = el('li', o.tur), g = el('span'), u = $('akis2'), b = u.querySelector('.bos'); g.append(el('b', '', o.kisi.ad), o.tur === 'yorum' ? ' ' + o.metin : o.tur === 'hediye' ? ' ' + (o.hediye || 'hediye') + (o.adet > 1 ? ' ×' + o.adet : '') + ', ' + say(o.jeton) + ' jeton' : o.tur === 'begeni' ? ' ' + o.adet : ''); l.append(el('small', '', TUR[o.tur]), g); if (b) b.remove(); u.prepend(l); while (u.children.length > 80) u.lastChild.remove();
  });

  /* ayarlar */
  const muzikYaz = () => { const k = !!(ayar.genel && ayar.genel.muzikKapali); $('k-muzik').textContent = k ? 'Müzik: kapalı' : 'Müzik: açık'; $('k-muzik').setAttribute('aria-pressed', !k); $('a-muzik').checked = !k; };
  const muzikAyarla = kapali => { ayar = { ...ayar, genel: { ...(ayar.genel || {}), muzikKapali: kapali } }; muzikYaz(); Beqo.ayarla({ genel: ayar.genel }); };
  $('k-muzik').onclick = () => muzikAyarla(!(ayar.genel && ayar.genel.muzikKapali)); $('a-muzik').onchange = e => muzikAyarla(!e.target.checked);
  Beqo.ayar(a => { ayar = a; muzikYaz(); setTimeout(hdCiz); if (!$('ad').value) $('ad').value = a.hesap || ''; $('a-oto').checked = !!a.oto; otoBak(); });
  $('a-oto').onchange = e => Beqo.ayarla({ oto: e.target.checked });
  function otoBak() { if (otoBaktı || !durum.kaynak || durum.kaynak === 'motor-kapali' || ayar.hesap === undefined && ayar.oto === undefined) return; otoBaktı = true; if (ayar.oto && ayar.hesap && durum.kaynak === 'yok') Beqo.istek('/api/baglan', ayar.hesap); }
  /* hediyeler: TikTok hediye kataloğu, oyunların kademeleri, ekrandaki kartların ayarı */
  const TANIDIK = ['rose', 'gül', 'finger heart', 'parmak kalp', 'rosa', 'doughnut', 'donut', 'hand hearts', 'kalpli eller', 'elle kalp', 'confetti', 'konfeti', 'money gun', 'para tabancası', 'galaxy', 'galaksi', 'lion', 'aslan'];
  const KUTU = 'data:image/svg+xml,' + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#e3b04b" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="10" width="16" height="10" rx="2"/><path d="M3 7h18v3H3zM12 7v13M12 7c-1.5-3-5-3.5-5-1.5S10 7 12 7zM12 7c1.5-3 5-3.5 5-1.5S14 7 12 7z"/></svg>');
  let hd = { liste: [], kaynak: '' }, hdOyun = '', hdAra = '';
  const resimEl = h => { const i = el('img', 'hr'); i.alt = ''; i.loading = 'lazy'; i.src = h && h.resim ? '/api/hediye-resim?id=' + encodeURIComponent(h.id) : KUTU; i.onerror = () => { i.onerror = null; i.src = KUTU; }; return i; };
  const genel = () => ayar.genel || {}, pano = () => ({ acik: true, yer: 'sag', ...(genel().hediyePano || {}) });
  const genelYaz = v => { ayar = { ...ayar, genel: { ...genel(), ...v } }; Beqo.ayarla({ genel: ayar.genel }); hdCiz(); };
  function aralik(k, i) { const s = [...k].sort((a, b) => a.min - b.min); return [s[i].min, i + 1 < s.length ? s[i + 1].min : Infinity]; }
  function hdSecili(oyunId, k, i) {
    const [alt, ust] = aralik(k, i), sec = ((genel().hediyeSecim || {})[oyunId] || {})[alt], L = hd.liste;
    let h = sec && L.find(g => g.id === sec); if (h) return { h, el: true };
    let l = L.filter(g => g.jeton >= alt && g.jeton < ust); if (!l.length) l = L.filter(g => g.jeton >= alt);
    const en = l.length ? l[0].jeton : 0, ayni = l.filter(g => g.jeton === en);
    return { h: (ayni.map(g => [TANIDIK.indexOf(String(g.ad).toLocaleLowerCase('tr')), g]).filter(x => x[0] >= 0).sort((a, b) => a[0] - b[0])[0] || [])[1] || ayni[0] || null, el: false };
  }
  function hdCiz() {
    if (!$('hd-oyun')) return; const p = pano();
    $('hd-acik').checked = p.acik !== false; $('hd-sol').setAttribute('aria-pressed', p.yer === 'sol'); $('hd-sag').setAttribute('aria-pressed', p.yer !== 'sol');
    $('hd-kay').textContent = hd.kaynak === 'tiktok' ? 'TikTok’un güncel hediye listesi' + (hd.cekim ? ' · ' + new Date(hd.cekim).toLocaleString('tr-TR', { dateStyle: 'short', timeStyle: 'short' }) : '') + '. Yayına bağlandıkça kendiliğinden yenilenir.' : hd.kaynak === 'yayin' ? 'Yayında gelen hediyelerden öğrenilen liste. Tam liste yayına bağlanınca TikTok’tan alınır.' : 'Yaklaşık liste. Yayına bir kez bağlanınca TikTok’un güncel listesi ve hediye resimleri gelir.';
    const o = oyun(hdOyun), k = (o && o.kademe) || [], s = [...k].sort((a, b) => a.min - b.min);
    $('hd-kademe').replaceChildren(...(s.length ? s.map((x, i) => {
      const [alt, ust] = aralik(k, i), { h, el: elle } = hdSecili(hdOyun, k, i), li = el('li'), m = el('div'), b = el('button', 'd k', 'Değiştir');
      m.append(el('b', '', x.ad), el('small', '', (x.etki ? x.etki + ' · ' : '') + alt + (ust === Infinity ? '+ jeton' : '–' + (ust - 1) + ' jeton')), el('small', 'jt', h ? h.ad + ' · ' + say(h.jeton) + ' jeton' + (elle ? ' (senin seçimin)' : '') : 'Bu aralıkta hediye yok'));
      b.onclick = () => hdSecAc(o, k, i); li.append(resimEl(h), m, b); return li;
    }) : [el('li', 'bos', 'Bu oyunun hediye kademesi yok.')]));
    const q = hdAra.trim().toLocaleLowerCase('tr'), L = hd.liste.filter(g => !q || String(g.ad).toLocaleLowerCase('tr').includes(q) || String(g.jeton) === q);
    $('hd-say').textContent = '(' + say(hd.liste.length) + ')';
    const html = L.slice(0, 600).map(g => g.id).join(); if ($('hd-liste').dataset.h !== html) { $('hd-liste').dataset.h = html; $('hd-liste').replaceChildren(...L.slice(0, 600).map(g => { const li = el('li'); li.append(resimEl(g), el('span', '', g.ad), el('span', 'jt', say(g.jeton))); return li; })); }
  }
  function hdSecAc(o, k, i) {
    const [alt, ust] = aralik(k, i), x = [...k].sort((a, b) => a.min - b.min)[i], d = $('hd-sec'), sec = ((genel().hediyeSecim || {})[o.id] || {})[alt];
    $('hd-sec-b').textContent = o.ad + ': ' + x.ad; $('hd-sec-p').textContent = 'Ekranda gösterilecek hediyeyi seç (' + alt + (ust === Infinity ? '+' : '–' + (ust - 1)) + ' jeton).';
    const l = hd.liste.filter(g => g.jeton >= alt && g.jeton < ust);
    $('hd-sec-l').replaceChildren(...(l.length ? l.map(g => { const li = el('li', g.id === sec ? 'sec' : ''); li.tabIndex = 0; li.append(resimEl(g), el('span', '', g.ad), el('span', 'jt', say(g.jeton))); li.onclick = li.onkeydown = e => { if (e.type === 'keydown' && e.key !== 'Enter') return; hdSecYaz(o.id, alt, g.id); d.close(); }; return li; }) : [el('li', 'bos', 'Listede bu aralıkta hediye yok.')]));
    $('hd-oto').onclick = () => { hdSecYaz(o.id, alt, null); d.close(); }; d.showModal();
  }
  function hdSecYaz(id, alt, hid) { const t = { ...(genel().hediyeSecim || {}) }, o = { ...(t[id] || {}) }; if (hid) o[alt] = hid; else delete o[alt]; t[id] = o; genelYaz({ hediyeSecim: t }); }
  $('hd-kapat').onclick = () => $('hd-sec').close();
  $('hd-acik').onchange = e => genelYaz({ hediyePano: { ...pano(), acik: e.target.checked } });
  $('hd-sol').onclick = () => genelYaz({ hediyePano: { ...pano(), yer: 'sol' } }); $('hd-sag').onclick = () => genelYaz({ hediyePano: { ...pano(), yer: 'sag' } });
  $('hd-oyun').onchange = e => { hdOyun = e.target.value; hdCiz(); };
  $('hd-ara').oninput = e => { hdAra = e.target.value; hdCiz(); };
  const hdAl = () => fetch('/api/hediyeler').then(r => r.json()).then(v => { hd = v; hdCiz(); }).catch(() => { });
  hdAl(); setInterval(() => { if (sayfa === 'hediyeler') hdAl(); }, 30000);
  document.querySelector('aside [data-s=hediyeler]').addEventListener('click', hdAl);
  function hdOyunlar() { $('hd-oyun').replaceChildren(...oyunlar.filter(o => (o.kademe || []).length).map(o => { const x = el('option', '', o.ad); x.value = o.id; return x; })); hdOyun = durum.sahne && oyun(durum.sahne) ? durum.sahne : (oyunlar[0] || {}).id; $('hd-oyun').value = hdOyun; hdCiz(); }

  git('oyunlar'); fetch('/api/oyunlar').then(r => r.json()).then(l => { oyunlar = l; $('liste').replaceChildren(...l.map(o => { const b = el('button'), i = el('img'); b.dataset.id = o.id; i.src = o.afis ? '/oyunlar/' + o.id + '/' + o.afis : o.dis ? '/maskot.svg' : '/afis/' + o.id + '.webp'; i.onerror = () => { i.onerror = null; i.src = '/maskot.svg'; }; i.alt = ''; b.append(i, el('b', '', o.ad)); return b; })); if (l.length) sec(durum.sahne || l[0].id); hdOyunlar(); Beqo.baglan(); });
})();
