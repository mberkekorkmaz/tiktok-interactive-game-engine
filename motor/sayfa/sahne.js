// Sahne penceresi: ilk açılışta 9:16 boya gelir, çift tıklayınca tam ekran olur.
if (window.OYUN_KOPRU) {
  addEventListener('load', () => setTimeout(() => { try { const h = Math.min(920, screen.availHeight - 20), ew = outerWidth - innerWidth, eh = outerHeight - innerHeight; if (innerWidth && Math.abs(innerWidth / innerHeight - 9 / 16) > .03 && !document.fullscreenElement) resizeTo(Math.round((h - eh) * 9 / 16) + ew, h); } catch (e) { } }, 60));
  document.getElementById('sahne').addEventListener('dblclick', () => document.fullscreenElement ? document.exitFullscreen() : document.documentElement.requestFullscreen().catch(() => { }));
}
// hediye panosu: "hangi hediye ne yapar" kartları (hediye-pano.js), bütün oyunlarda
{ const s = document.createElement('script'); s.src = '/hediye-pano.js'; document.body.appendChild(s); }
