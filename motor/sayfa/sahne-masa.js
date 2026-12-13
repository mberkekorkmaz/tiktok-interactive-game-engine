// Kendi oyunlarımız için uzak masa: sahnedeki #panel uygulamanın Kumanda sayfasında görünür (masa.html, masa.js).
// Öğe, en yakın kimlikli atadan (id ya da data-id) göreli yolla bulunur: liste kaymışsa yanlış satıra basılmaz.
window.BeqoMasa = {
  kur(panel, s) {
    if (!window.BroadcastChannel) return;
    const kanal = new BroadcastChannel('beqo-masa');
    let son = '', sonStil = 0, goren = 0, sabit = true;
    const stil = () => [...document.querySelectorAll('style')].map(x => x.textContent).join('\n');
    function kopya() {
      const k = panel.cloneNode(true), a = panel.querySelectorAll('input,textarea,select'), b = k.querySelectorAll('input,textarea,select');
      a.forEach((e, i) => { const y = b[i]; if (e.type === 'checkbox' || e.type === 'radio') y.toggleAttribute('checked', e.checked); else y.setAttribute('value', e.value); if (e.tagName === 'TEXTAREA') y.textContent = e.value; });
      return k.innerHTML;
    }
    function bul(h) {
      let kok = panel;
      if (h.id) kok = document.getElementById(h.id);
      else if (h.veri) kok = [...panel.querySelectorAll('[data-id]')].find(e => e.dataset.id === h.veri && (!h.liste || e.parentElement.id === h.liste));
      if (!kok || (kok !== panel && !panel.contains(kok))) return null;
      let e = kok;
      for (const i of h.yol) e = e && e.children[i];
      if (e && e.tagName === h.etiket) return e;
      return [...kok.querySelectorAll(h.etiket)].find(x => h.yazi && x.textContent.slice(0, 60) === h.yazi) || null;
    }
    kanal.onmessage = ev => {
      const m = ev.data;
      if (m.t === 'selam') { goren = performance.now(); if (m.tam) { son = ''; sabit = true; } return; }
      if (m.t === 'kip') return s.kip(!!m.deneme);
      if (m.t === 'kapat') return window.close();
      const e = m.h && bul(m.h);
      if (!e) return;
      if (m.t === 'tik') e.click();
      else if (m.t === 'deger') { if (e.type === 'checkbox' || e.type === 'radio') e.checked = m.v; else e.value = m.v; e.dispatchEvent(new Event(m.olay, { bubbles: true })); }
      else if (m.t === 'enter') e.dispatchEvent(new Event('change', { bubbles: true }));
      setTimeout(yolla, 30);
    };
    function yolla() {
      if (performance.now() - goren > 4000) return;
      const n = document.querySelectorAll('style').length;
      if (sabit || n !== sonStil) { sabit = false; sonStil = n; kanal.postMessage({ t: 'tam', stil: stil(), ikon: '', deneme: s.deneme }); }
      const h = kopya(), imza = JSON.stringify(panel.dataset) + h;
      if (imza !== son) { son = imza; kanal.postMessage({ t: 'ic', html: h, veri: { ...panel.dataset } }); }
    }
    setInterval(yolla, 220);
  }
};
