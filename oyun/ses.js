// SES: Kule Kur'un müziği ve efektleri. Hepsi Web Audio ile kodla üretilir, ses dosyası yok (telif derdi yok).
// Kabuk şunları çağırır: Ses.baslat(), Ses.hazir(), Ses.hacim(muzik, efekt), Ses.muzikKapat(bool).
// Oyun şunu çağırır: Ses.efekt('blok' | 'altin' | 'roket' | 'fisek').
window.Ses = (() => {
  let a = null, muz, ef, kapali = false, hac = [.55, .8], adim = 0, sonraki = 0;
  const f = n => 440 * Math.pow(2, (n - 69) / 12);
  const EZGI = [60, -1, 64, -1, 67, -1, 64, -1, 62, -1, 65, -1, 69, -1, 65, -1, 64, -1, 67, -1, 72, -1, 67, -1, 65, -1, 62, -1, 60, -1, -1, -1];
  const BAS = [48, 48, 50, 50, 52, 52, 50, 50];
  function ton(z, fr, s, v, tip, yol, fr2) {
    const o = a.createOscillator(), g = a.createGain(); o.type = tip; o.frequency.setValueAtTime(fr, z);
    if (fr2) o.frequency.exponentialRampToValueAtTime(fr2, z + s);
    g.gain.setValueAtTime(.0001, z); g.gain.exponentialRampToValueAtTime(v, z + .01); g.gain.exponentialRampToValueAtTime(.0001, z + s);
    o.connect(g); g.connect(yol); o.start(z); o.stop(z + s + .03);
  }
  function hacimUygula() { if (!a) return; muz.gain.value = kapali ? 0 : hac[0] * .5; ef.gain.value = hac[1]; }
  function cal() {
    if (!a) return; const s8 = 60 / 104 / 2;
    while (sonraki < a.currentTime + .2) {
      const i = adim % 32, n = EZGI[i];
      if (n > 0) ton(sonraki, f(n), s8 * 1.6, .07, 'triangle', muz);
      if (i % 4 === 0) ton(sonraki, f(BAS[(i / 4) % 8]), s8 * 3.5, .09, 'sine', muz);
      sonraki += s8; adim++;
    }
  }
  return {
    baslat() {
      if (a) { if (a.state === 'suspended') a.resume(); return; }
      try { a = new (window.AudioContext || window.webkitAudioContext)(); } catch (e) { return; }
      muz = a.createGain(); ef = a.createGain(); muz.connect(a.destination); ef.connect(a.destination);
      hacimUygula(); sonraki = a.currentTime + .1; setInterval(cal, 60);
    },
    hazir: () => !!a && a.state === 'running',
    hacim(m, e) { hac = [m, e]; hacimUygula(); },
    muzikKapat(v) { kapali = !!v; hacimUygula(); },
    efekt(tur) {
      if (!a || a.state !== 'running') return; const z = a.currentTime;
      if (tur === 'blok') ton(z, 520, .12, .25, 'square', ef, 260);
      else if (tur === 'altin') { ton(z, 880, .18, .22, 'triangle', ef); ton(z + .07, 1320, .25, .2, 'triangle', ef); }
      else if (tur === 'roket') ton(z, 120, .9, .35, 'sawtooth', ef, 1400);
      else if (tur === 'fisek') for (let i = 0; i < 5; i++) ton(z + i * .06, 600 + Math.random() * 900, .3, .12, 'sine', ef, 200);
    }
  };
})();
