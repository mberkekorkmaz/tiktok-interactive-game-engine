// Beqo motoru, sayfa kitaplığı. Uygulama ve bütün oyunlar yalnız bunu kullanır.
//   Beqo.baglan('borek')          olay hattını açar (sahne penceresi oyun adını verir, uygulama vermez)
//   Beqo.dinle('hediye', f)       yorum, hediye, begeni, takip, paylasim, katilim, abone, izleyici, '*'
//   Beqo.durum(f) · Beqo.ayar(f)  motorun hâli ve kayıtlı ayarlar; her değişince çağrılır
//   Beqo.kanal(f) · Beqo.yolla(v) pencereler arası ileti
//   Beqo.deneme('gift', {...})    gerçek olayla aynı yoldan geçen deneme olayı
// Aynı olay iki kez gelirse (yeniden bağlanma) bir kez verilir.
window.Beqo = (() => {
  const L = { olay: {}, durum: [], ayar: [], kanal: [] };
  let sonNo = 0, hal = { kaynak: 'motor-kapali', sahne: '' }, ayar = {}, acik = false;
  const ver = (l, v) => l.forEach(f => { try { f(v); } catch (h) { console.error(h); } });
  const at = (yol, v) => fetch(yol, { method: 'POST', body: typeof v === 'string' ? v : JSON.stringify(v) });
  return {
    baglan(sahne) {
      const k = new EventSource('/akis' + (sahne ? '?sahne=' + sahne : ''));
      k.addEventListener('olay', e => {
        const o = JSON.parse(e.data);
        if (o.no <= sonNo) return;
        sonNo = o.no;
        ver([...(L.olay[o.tur] || []), ...(L.olay['*'] || [])], o);
      });
      k.addEventListener('durum', e => ver(L.durum, hal = JSON.parse(e.data)));
      k.addEventListener('ayar', e => { acik = true; ver(L.ayar, ayar = JSON.parse(e.data)); });
      k.addEventListener('kanal', e => ver(L.kanal, JSON.parse(e.data)));
      k.onerror = () => ver(L.durum, hal = { ...hal, kaynak: 'motor-kapali', sahne: '' });
    },
    dinle: (tur, f) => { (L.olay[tur] = L.olay[tur] || []).push(f); },
    durum: f => { L.durum.push(f); f(hal); },
    ayar: f => { L.ayar.push(f); if (acik) f(ayar); },
    kanal: f => { L.kanal.push(f); },
    yolla: v => at('/api/kanal', v).catch(() => { }),
    ayarla: v => at('/api/ayar', v),
    istek: at,
    ver: o => ver([...(L.olay[o.tur] || []), ...(L.olay['*'] || [])], o),
    deneme: (event, data) => at('/api/deneme', { event, data })
  };
})();
