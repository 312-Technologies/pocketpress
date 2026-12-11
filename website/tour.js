const views = {
  editor: {
    src: document.getElementById('tour-image').src,
    description: 'Write in rich text, share a draft preview, and choose when your story goes live.',
    alt: 'PocketPress post editor showing a draft and its publishing controls'
  },
  calendar: {
    src: 'assets/calendar.webp',
    description: 'Plan upcoming posts and see which days already have a post scheduled.',
    alt: 'PocketPress publishing calendar with scheduled posts arranged by date'
  },
  agents: {
    src: 'assets/agents.webp',
    description: 'Give agents scoped credentials to prepare drafts and submit them for editorial review.',
    alt: 'PocketPress agent settings showing credentials and their assigned permissions'
  }
};

const tour = document.querySelector('[data-tour]');
const motion = window.matchMedia?.('(prefers-reduced-motion: no-preference)');
const buttons = tour.querySelectorAll('button[data-view]');
const image = document.getElementById('tour-image');
const description = document.getElementById('tour-description');

const titles = { editor: 'Post editor', calendar: 'Publishing calendar', agents: 'Agent access' };
const chapters = Array.from(buttons);
const scrollTour = window.matchMedia?.('(min-width: 800px) and (min-height: 540px) and (prefers-reduced-motion: no-preference)');
let viewTransition;
function showView(button) {
  if (button.getAttribute('aria-pressed') === 'true') return;
  const name = button.dataset.view;
  const view = views[name];
  for (const choice of chapters) choice.setAttribute('aria-pressed', String(choice === button));
  image.alt = view.alt;
  image.src = view.src;
  description.textContent = view.description;
  document.getElementById('view-title').textContent = titles[name];
  viewTransition?.cancel();
  if (motion?.matches && image.animate) {
    viewTransition = image.animate(
      [{ opacity: 0.3, transform: 'translate(0, 15px) scale(.98)' }, { opacity: 1, transform: 'none' }],
      { duration: 480, easing: 'cubic-bezier(.16,.85,.23,1)' }
    );
  }
}

function chapterDistance() {
  return Math.max(1, tour.offsetHeight - tour.querySelector('.tour-sticky').offsetHeight - 80);
}
for (const [index, button] of chapters.entries()) {
  button.addEventListener('click', () => {
    if (scrollTour?.matches) {
      const start = scrollY + tour.getBoundingClientRect().top - 85;
      window.scrollTo({ top: start + chapterDistance() * index / (chapters.length - 1), behavior: 'smooth' });
      return;
    }
    showView(button);
  });
}

const copyButton = document.getElementById('copy-command');
const copyStatus = document.getElementById('copy-status');
let resetFeedback;
copyButton.addEventListener('click', async () => {
  const code = copyButton.querySelector('code');
  try {
    await navigator.clipboard.writeText('./pocketpress serve');
    code.textContent = 'Copied';
    copyStatus.textContent = 'Command copied to clipboard.';
    clearTimeout(resetFeedback);
    resetFeedback = setTimeout(() => { code.textContent = './pocketpress serve'; }, 1400);
  } catch {
    const range = document.createRange();
    range.selectNodeContents(code);
    const selection = window.getSelection();
    selection.removeAllRanges();
    selection.addRange(range);
    copyStatus.textContent = 'Command selected. Use your keyboard to copy.';
  }
});

motion?.addEventListener('change', () => {
  if (!motion.matches) viewTransition?.cancel();
});

if ('IntersectionObserver' in window) {
  const reveal = new IntersectionObserver(entries => {
    for (const entry of entries) {
      if (!entry.isIntersecting) continue;
      entry.target.classList.add('in-view');
      reveal.unobserve(entry.target);
    }
  });
  for (const section of document.querySelectorAll('.section-title, .catalogue-heading, .feature-family, .details > div, .terminal, .origins p')) {
    reveal.observe(section);
  }
}

const stage = document.querySelector('.stage');
const opening = document.querySelector('.opening');
const sceneButtons = Array.from(document.querySelectorAll('[data-scene-choice]'));
const playback = document.getElementById('playback');
const previewDialog = document.getElementById('preview-dialog');
const reader = document.getElementById('reader-scene');
const editor = document.getElementById('editor-scene');
let paused = !motion?.matches;
let visible = true;
let sceneTimer;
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

function showScene(name) {
  stage.dataset.scene = name;
  reader.inert = name !== 'published';
  editor.inert = name !== 'editor';
  for (const button of sceneButtons) button.setAttribute('aria-pressed', String(button.dataset.sceneChoice === name));
}
function syncPlayback() {
  clearTimeout(sceneTimer);
  cancelAnimationFrame(ribbonFrame);
  previousPaint = undefined;
  playback.setAttribute('aria-label', paused ? 'Play scene animation' : 'Pause scene animation');
  playback.firstElementChild.textContent = paused ? '▷' : 'Ⅱ';
  if (!paused && visible && !document.hidden && !previewDialog.open) {
    if (ribbonContext && motion?.matches) ribbonFrame = requestAnimationFrame(animateRibbons);
    sceneTimer = setTimeout(() => {
      showScene(stage.dataset.scene === 'editor' ? 'published' : 'editor');
      syncPlayback();
    }, 9000);
  }
}
playback.addEventListener('click', () => { paused = !paused; syncPlayback(); });
for (const button of sceneButtons) {
  button.addEventListener('click', () => {
    showScene(button.dataset.sceneChoice);
    paused = true;
    syncPlayback();
  });
}

const mast = document.querySelector('.mast');
const collage = document.querySelector('.workspace-collage');
let scrollFrame = 0;
function updateScroll() {
  scrollFrame = 0;
  mast.classList.toggle('scrolled', window.scrollY > 2);
  if (motion?.matches && visible) {
    const bounds = opening.getBoundingClientRect();
    ribbonTravel = Math.min(1, Math.max(0, -bounds.top / bounds.height));
  }
  if (motion?.matches) {
    const rect = collage.getBoundingClientRect();
    if (rect.top < innerHeight && rect.bottom > 0) {
      const spread = (innerHeight - rect.top) / (innerHeight + rect.height);
      collage.style.setProperty('--spread', spread.toFixed(3));
    }
  } else {
    collage.style.removeProperty('--spread');
  }
  if (scrollTour?.matches) {
    const progress = (85 - tour.getBoundingClientRect().top) / chapterDistance();
    const chapter = Math.max(0, Math.min(chapters.length - 1, Math.round(progress * (chapters.length - 1))));
    showView(chapters[chapter]);
  }
}
function scheduleScroll() {
  if (!scrollFrame) scrollFrame = requestAnimationFrame(updateScroll);
}
function updateLayout() {
  tour.classList.toggle('scroll-tour', Boolean(scrollTour?.matches));
  updateScroll();
}
window.addEventListener('scroll', scheduleScroll, { passive: true });
window.addEventListener('resize', scheduleScroll);
scrollTour?.addEventListener('change', updateLayout);
motion?.addEventListener('change', () => {
  paused = !motion.matches;
  syncPlayback();
});
if ('IntersectionObserver' in window) {
  new IntersectionObserver(([entry]) => {
    visible = entry.isIntersecting;
    syncPlayback();
  }).observe(opening);
}
document.addEventListener('visibilitychange', syncPlayback);
paintRibbons();
updateLayout();
syncPlayback();

const routes = document.querySelector('.routes');
const guide = routes.querySelector('.framework-guide');
const guideBase = guide.href.split('#')[0];
const anchors = { next: 'nextjs-app-router', astro: 'astro', svelte: 'sveltekit' };
for (const button of routes.querySelectorAll('button')) {
  button.addEventListener('click', () => {
    const framework = button.dataset.framework;
    routes.dataset.framework = framework;
    for (const choice of routes.querySelectorAll('button')) {
      choice.setAttribute('aria-pressed', String(choice === button));
    }
    guide.href = guideBase + '#' + anchors[framework];
    guide.textContent = 'Read the ' + button.textContent + ' guide';
  });
}

const audienceTabs = Array.from(document.querySelectorAll('.audience-tabs [role="tab"]'));
function selectAudience(tab) {
  for (const choice of audienceTabs) {
    const active = choice === tab;
    choice.setAttribute('aria-selected', String(active));
    choice.tabIndex = active ? 0 : -1;
    document.getElementById(choice.getAttribute('aria-controls')).hidden = !active;
  }
}
audienceTabs.forEach((tab, index) => {
  tab.addEventListener('click', () => selectAudience(tab));
  tab.addEventListener('keydown', event => {
    const last = audienceTabs.length - 1;
    const target = { ArrowRight: (index + 1) % audienceTabs.length,
      ArrowLeft: (index + last) % audienceTabs.length, Home: 0, End: last }[event.key];
    if (target === undefined) return;
    event.preventDefault();
    selectAudience(audienceTabs[target]);
    audienceTabs[target].focus();
  });
});
document.getElementById('copy-prompt').addEventListener('click', async () => {
  const prompt = document.getElementById('build-prompt');
  const feedback = document.getElementById('prompt-feedback');
  try {
    await navigator.clipboard.writeText(prompt.textContent);
    feedback.textContent = 'Copied.';
  } catch {
    const range = document.createRange();
    range.selectNodeContents(prompt);
    const selection = window.getSelection();
    selection.removeAllRanges();
    selection.addRange(range);
    feedback.textContent = 'Prompt selected. Use your keyboard to copy.';
  }
});

const detail = previewDialog.querySelector('.preview-detail');
for (const opener of document.querySelectorAll('[data-expand]')) {
  opener.addEventListener('click', () => {
    const fromTour = opener.dataset.expand === 'tour';
    const showReader = !fromTour && stage.dataset.scene === 'published';
    document.getElementById('dialog-title').textContent = fromTour
      ? document.getElementById('view-title').textContent
      : showReader ? 'Example blog preview' : 'Post editor';
    const content = showReader ? reader : fromTour ? image : editor.querySelector('img');
    const copy = content.cloneNode(true);
    copy.removeAttribute('id');
    copy.removeAttribute('inert');
    copy.removeAttribute('loading');
    detail.replaceChildren(copy);
    previewDialog.showModal();
    syncPlayback();
  });
}
previewDialog.addEventListener('close', () => {
  detail.replaceChildren();
  syncPlayback();
});

const menus = Array.from(document.querySelectorAll('.nav-menu'));
function closeMenus(except) {
  for (const menu of menus) {
    if (menu !== except) menu.open = false;
  }
}
for (const menu of menus) {
  menu.querySelector('summary').addEventListener('click', () => closeMenus(menu));
}
document.addEventListener('click', event => {
  if (!event.target.closest('.nav-menu') || event.target.closest('.mega-panel a')) closeMenus();
});
document.addEventListener('focusin', event => closeMenus(event.target.closest('.nav-menu')));
document.addEventListener('keydown', event => {
  if (event.key !== 'Escape') return;
  const active = menus.find(menu => menu.open);
  if (active) {
    active.open = false;
    active.querySelector('summary').focus();
  }
});
