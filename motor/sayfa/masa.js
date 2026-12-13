// Oyunun masası: sahne penceresindeki gerçek masanın kopyası. Burada basılan düğme orada çalışır (oyun-kaynak/cekirdek/js/65-uzak-masa.js).
(() => {
  const K = new BroadcastChannel('beqo-masa'), P = document.getElementById('panel'), B = document.getElementById('bekle'); let bekleyen = null, son = 0, tam = false;
  const selam = () => K.postMessage({ t: 'selam', tam: !tam }); setInterval(selam, 1000); selam();
  // öğe, en yakın kimlikli atadan göreli yolla tarif edilir
  function tarif(e) {
    const yol = []; let a = e; while (a !== P && !a.id && a.dataset.id === undefined) { yol.unshift([...a.parentElement.children].indexOf(a)); a = a.parentElement; }
    const s = e.closest('li,tr,.sl-urun'); return { id: a === P ? '' : a.id, veri: a === P || a.id ? '' : a.dataset.id, liste: a !== P && !a.id ? a.parentElement.id : '', yol, etiket: e.tagName, satir: !!s, yazi: e.textContent.slice(0, 60) };
  }
  const yolla = (t, e, ek) => K.postMessage({ t, h: tarif(e), ...ek });
  P.addEventListener('click', e => {
    const b = e.target.closest('button,summary,a,[role=button],tr[tabindex],label,input[type=checkbox],input[type=radio]'); if (!b || !P.contains(b)) return; if (b.tagName === 'LABEL') return; if (b.type === 'checkbox' || b.type === 'radio') return;
    e.preventDefault(); const d = b.nextElementSibling;
    if (d && d.type === 'file') { const g = document.createElement('input'); g.type = 'file'; g.accept = d.accept; g.onchange = () => g.files[0] && yolla('dosya', d, { ad: g.files[0].name, tip: g.files[0].type, veri: g.files[0] }); g.click(); return; }
    if (!b.disabled) yolla('tik', b);
  });
  P.addEventListener('submit', e => e.preventDefault());
  P.addEventListener('input', e => { const x = e.target; yolla('deger', x, { v: x.type === 'checkbox' || x.type === 'radio' ? x.checked : x.value, olay: 'input' }); });
  P.addEventListener('change', e => { const x = e.target; yolla('deger', x, { v: x.type === 'checkbox' || x.type === 'radio' ? x.checked : x.value, olay: 'change' }); if (x.type === 'range') x.blur(); });
  P.addEventListener('keydown', e => { if (e.key !== 'Enter' || e.target.tagName !== 'INPUT') return; e.preventDefault(); const x = e.target; yolla('deger', x, { v: x.value, olay: 'change' }); yolla('enter', x); x.blur(); });
  // fark: öğeler yerinde kalır, yalnız değişen yazılır (kaydırma, odak ve yazılan yazı bozulmaz)
  const anahtar = n => n.nodeType === 1 ? n.id || n.dataset.id || '' : '';
  function fark(a, b) {
    if (a.nodeType !== 1) { if (a.nodeValue !== b.nodeValue) a.nodeValue = b.nodeValue; return; }
    if (a.id === 'gunluk' && a.matches(':hover')) return; // okunan akış kaymasın
    for (const x of [...a.attributes]) if (!b.hasAttribute(x.name)) a.removeAttribute(x.name);
    for (const x of b.attributes) if (a.getAttribute(x.name) !== x.value) a.setAttribute(x.name, x.value);
    if ('value' in a && a.tagName !== 'BUTTON' && a.tagName !== 'LI' && a !== document.activeElement && b.hasAttribute('value') && a.value !== b.getAttribute('value')) a.value = b.getAttribute('value');
    if (a.type === 'checkbox' || a.type === 'radio') a.checked = b.hasAttribute('checked');
    cocuk(a, b);
  }
  function cocuk(a, b) {
    const eski = new Map(); for (const x of a.childNodes) { const k = anahtar(x); if (k) eski.set(k, x); } let i = 0;
    for (const y of [...b.childNodes]) { const k = anahtar(y), su = a.childNodes[i]; let x = k ? eski.get(k) : su && !anahtar(su) ? su : null; if (x && x.nodeName === y.nodeName) { if (x !== su) a.insertBefore(x, su || null); fark(x, y); } else a.insertBefore(y, su || null); i++; }
    while (a.childNodes.length > i) a.lastChild.remove();
  }
  K.onmessage = e => { const m = e.data; if (m.t === 'tam') { tam = true; document.getElementById('oyun-stil').textContent = m.stil; document.getElementById('ikon').innerHTML = m.ikon; parent.postMessage({ beqo: 'kip', deneme: m.deneme }, location.origin); } else if (m.t === 'ic' && tam) { bekleyen = m; son = Date.now(); requestAnimationFrame(uygula); } };
  function uygula() { const m = bekleyen; if (!m) return; bekleyen = null; const t = document.createElement('template'); t.innerHTML = m.html; for (const a in P.dataset) if (!(a in m.veri)) delete P.dataset[a]; for (const a in m.veri) if (P.dataset[a] !== m.veri[a]) P.dataset[a] = m.veri[a]; cocuk(P, t.content); P.hidden = false; B.hidden = true; }
  addEventListener('message', e => { if (e.origin === location.origin && e.data && e.data.beqo === 'yolla') K.postMessage(e.data.m); if (e.data && e.data.beqo === 'yeni') { tam = false; P.hidden = true; P.replaceChildren(); B.hidden = false; selam(); } });
})();
