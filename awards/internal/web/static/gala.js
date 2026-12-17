// The gala's slides: one at a time; → / Space / click next, ← back, Home / End, F full screen. The slide's number in
// the address, so a reload stays put. Without a script every slide shows, one under the other.
(() => {
  const slides = [...document.querySelectorAll('.slide')], count = document.querySelector('.count');
  let i = 0;
  const show = n => {
    i = Math.max(0, Math.min(slides.length - 1, n));
    slides.forEach((s, k) => { s.hidden = k !== i; });
    count.textContent = `${i + 1} / ${slides.length}`;
    history.replaceState(null, '', `#${i + 1}`);
  };
  document.body.classList.add('js');
  document.addEventListener('keydown', e => {
    if (e.altKey || e.ctrlKey || e.metaKey) return;
    const k = e.key;
    if (k === 'ArrowRight' || k === 'ArrowDown' || k === 'PageDown' || k === ' ' || k === 'Enter') show(i + 1);
    else if (k === 'ArrowLeft' || k === 'ArrowUp' || k === 'PageUp' || k === 'Backspace') show(i - 1);
    else if (k === 'Home') show(0);
    else if (k === 'End') show(slides.length - 1);
    else if (k === 'f' || k === 'F') document.fullscreenElement ? document.exitFullscreen() : document.documentElement.requestFullscreen();
    else return;
    e.preventDefault();
  });
  document.addEventListener('click', e => show(e.clientX < innerWidth / 4 ? i - 1 : i + 1));
  show(parseInt(location.hash.slice(1), 10) - 1 || 0);
})();
