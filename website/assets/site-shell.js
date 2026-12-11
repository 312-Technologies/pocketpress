(() => {
  const opening = document.querySelector('.opening');
  const motion = window.matchMedia('(prefers-reduced-motion: no-preference)');
  let visible = true;
  const ribbonCanvas = document.getElementById('ribbons');
  const context = ribbonCanvas.getContext('2d');
  const ribbonContext = context?.createConicGradient ? context : null;
  if (!ribbonContext) ribbonCanvas.hidden = true;
  // Each shaft has a different angle, opening and intensity.
  const shafts = [
    [-.82, .13, .12], [-.72, .052, .26], [-.67, .023, .16],
    [-.53, .11, .33], [-.47, .038, .24], [-.36, .07, .19],
    [-.25, .026, .18], [-.18, .10, .14], [.04, .07, .12]
  ];
  let ribbonFrame;
  let ribbonTime = 0;
  let previousPaint;
  let ribbonTravel = 0;

  function paintRibbons() {
    const ctx = ribbonContext;
    if (!ctx) return;
    const w = ribbonCanvas.width;
    const h = ribbonCanvas.height;
    ctx.fillStyle = '#050505';
    ctx.fillRect(0, 0, w, h);
    const x = w * (.89 + .018 * Math.sin(ribbonTime / 16000));
    const y = -h * (.68 - ribbonTravel * .05);
    ctx.save();
    ctx.translate(x, y);
    ctx.globalCompositeOperation = 'lighter';
    for (const [i, [angle, width, intensity]] of shafts.entries()) {
      const sway = .017 * Math.sin(ribbonTime / 6600 + i * .79);
      const center = Math.PI / 2 - angle + sway;
      const gradient = ctx.createConicGradient(center - width, 0, 0);
      const arc = width / Math.PI;
      gradient.addColorStop(0, 'transparent');
      gradient.addColorStop(arc * .42, 'rgba(132, 132, 132, ' + intensity + ')');
      gradient.addColorStop(arc * .57, 'rgba(200, 200, 200, ' + intensity + ')');
      gradient.addColorStop(arc, 'transparent');
      gradient.addColorStop(1, 'transparent');
      ctx.fillStyle = gradient;
      ctx.fillRect(-x, -y, w, h);
    }
    ctx.restore();
    const mist = ctx.createRadialGradient(x, 0, 0, x, 0, w * .86);
    mist.addColorStop(0, '#95959536');
    mist.addColorStop(.52, '#39393915');
    mist.addColorStop(1, 'transparent');
    ctx.fillStyle = mist;
    ctx.fillRect(0, 0, w, h);
  }

  function animateRibbons(time) {
    previousPaint ??= time;
    const delta = time - previousPaint;
    if (delta >= 60) {
      ribbonTime += Math.min(delta, 120);
      previousPaint = time;
      paintRibbons();
    }
    ribbonFrame = requestAnimationFrame(animateRibbons);
  }

  const mast = document.querySelector('.mast');
  let scrollFrame = 0;
  function updateScroll() {
    scrollFrame = 0;
    mast.classList.toggle('scrolled', window.scrollY > 2);
    if (motion?.matches && visible) {
      const bounds = opening.getBoundingClientRect();
      ribbonTravel = Math.min(1, Math.max(0, -bounds.top / bounds.height));
    }
  }
  function scheduleScroll() {
    if (!scrollFrame) scrollFrame = requestAnimationFrame(updateScroll);
  }
  window.addEventListener('scroll', scheduleScroll, { passive: true });
  window.addEventListener('resize', scheduleScroll);

  const dialog = document.getElementById('preview-dialog');
  function syncRibbons() {
    cancelAnimationFrame(ribbonFrame);
    previousPaint = undefined;
    if (ribbonContext && motion.matches && visible && !document.hidden && !dialog?.open) {
      ribbonFrame = requestAnimationFrame(animateRibbons);
    }
  }
  if ('IntersectionObserver' in window) {
    new IntersectionObserver(([entry]) => {
      visible = entry.isIntersecting;
      syncRibbons();
    }).observe(opening);
  }
  if (dialog) new MutationObserver(syncRibbons).observe(dialog, { attributes: true, attributeFilter: ['open'] });
  motion.addEventListener('change', syncRibbons);
  document.addEventListener('visibilitychange', syncRibbons);
  paintRibbons();
  updateScroll();
  syncRibbons();

  const menus = Array.from(document.querySelectorAll('.nav-menu'));
  const hoverPointer = window.matchMedia('(any-hover: hover)');
  let hoverOpened;
  let closeTimer;
  function setMenuOpen(menu, open) {
    const panel = menu.querySelector('.mega-panel');
    if ((menu.open && !panel.inert) === open) return;
    const running = panel.getAnimations?.().find(animation => animation.id === 'mega-menu');
    panel.inert = !open;
    if (!motion.matches || !panel.animate) {
      running?.cancel();
      menu.open = open;
      return;
    }
    menu.open = true;
    if (running) {
      running.reverse();
      return;
    }

    const duration = 180;
    const animation = panel.animate([
      { opacity: 0, transform: 'translateY(-5px)' },
      { opacity: 1, transform: 'translateY(0)' }
    ], { id: 'mega-menu', duration, easing: 'ease-out', fill: 'both' });
    if (!open) {
      animation.currentTime = duration;
      animation.playbackRate = -1;
    }
    animation.onfinish = () => {
      menu.open = !panel.inert;
      animation.cancel();
    };
  }
  function closeMenus(except) {
    clearTimeout(closeTimer);
    for (const menu of menus) {
      if (menu !== except) setMenuOpen(menu, false);
    }
    if (hoverOpened !== except) hoverOpened = null;
  }
  for (const menu of menus) {
    const summary = menu.querySelector('summary');
    menu.addEventListener('pointerenter', event => {
      if (event.pointerType === 'touch' || !hoverPointer.matches) return;
      closeMenus(menu);
      if (!menu.open || menu.querySelector('.mega-panel').inert) {
        setMenuOpen(menu, true);
        hoverOpened = menu;
      }
    });
    menu.addEventListener('pointerleave', event => {
      if (event.pointerType === 'touch' || !hoverPointer.matches) return;
      closeTimer = setTimeout(() => {
        if (!menu.querySelector('.mega-panel :focus')) {
          setMenuOpen(menu, false);
          if (hoverOpened === menu) hoverOpened = null;
        }
      }, 180);
    });
    summary.addEventListener('click', event => {
      closeMenus(menu);
      event.preventDefault();
      if (!(event.detail > 0 && hoverOpened === menu)) {
        setMenuOpen(menu, !menu.open || menu.querySelector('.mega-panel').inert);
      }
      hoverOpened = null;
    });
  }
  document.addEventListener('click', event => {
    if (!event.target.closest('.nav-menu') || event.target.closest('.mega-panel a')) closeMenus();
  });
  document.addEventListener('focusin', event => closeMenus(event.target.closest('.nav-menu')));
  document.addEventListener('keydown', event => {
    if (event.key !== 'Escape') return;
    const active = menus.find(menu => menu.open && !menu.querySelector('.mega-panel').inert);
    if (active) {
      setMenuOpen(active, false);
      active.querySelector('summary').focus();
    }
  });
})();
