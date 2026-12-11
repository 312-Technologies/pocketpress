const views = {
  dashboard: {
    src: document.getElementById('tour-image').src,
    description: 'See recent drafts, upcoming posts and publishing activity in one place.',
    alt: 'PocketPress dashboard with recent posts and drafts'
  },
  media: {
    src: 'assets/media.webp',
    description: 'Find an image in your media library and edit it before publishing.',
    alt: 'PocketPress media library with uploads organized into folders'
  },
  editor: {
    src: 'assets/editor.webp',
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

const chapters = Array.from(buttons);
let viewTransition;
function showView(button) {
  if (button.getAttribute('aria-pressed') === 'true') return;
  const name = button.dataset.view;
  const view = views[name];
  for (const choice of chapters) choice.setAttribute('aria-pressed', String(choice === button));
  image.alt = view.alt;
  image.src = view.src;
  description.textContent = view.description;
  viewTransition?.cancel();
  if (motion?.matches && image.animate) {
    viewTransition = image.animate(
      [{ opacity: 0.3, transform: 'translate(0, 15px) scale(.98)' }, { opacity: 1, transform: 'none' }],
      { duration: 480, easing: 'cubic-bezier(.16,.85,.23,1)' }
    );
  }
}

for (const button of chapters) {
  button.addEventListener('click', () => showView(button));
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
const previewDialog = document.getElementById('preview-dialog');
const reader = document.getElementById('reader-scene');
const editor = document.getElementById('editor-scene');
let visible = true;
let sceneTimer;
function showScene(name) {
  stage.dataset.scene = name;
  reader.inert = name !== 'published';
  editor.inert = name !== 'editor';
}
function syncPlayback() {
  clearTimeout(sceneTimer);
  if (motion?.matches && visible && !document.hidden && !previewDialog.open) {
    if (stage.querySelector('.product-window:hover, .product-window:focus-within')) return;
    sceneTimer = setTimeout(() => {
      showScene(stage.dataset.scene === 'editor' ? 'published' : 'editor');
      syncPlayback();
    }, 9000);
  }
}
const previewWindow = stage.querySelector('.product-window');
for (const event of ['pointerenter', 'pointerleave', 'focusin']) {
  previewWindow.addEventListener(event, syncPlayback);
}

previewWindow.addEventListener('focusout', () => requestAnimationFrame(syncPlayback));

motion?.addEventListener('change', syncPlayback);
if ('IntersectionObserver' in window) {
  new IntersectionObserver(([entry]) => {
    visible = entry.isIntersecting;
    syncPlayback();
  }).observe(opening);
}
document.addEventListener('visibilitychange', syncPlayback);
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
    document.getElementById(choice.getAttribute('aria-controls')).inert = !active;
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
    await navigator.clipboard.writeText(prompt.content.textContent);
    document.getElementById('prompt-file').hidden = true;
    feedback.textContent = 'Copied.';
  } catch {
    const range = document.createRange();
    feedback.textContent = 'Clipboard unavailable.';
    document.getElementById('prompt-file').hidden = false;
  }
});

const detail = previewDialog.querySelector('.preview-detail');
for (const opener of document.querySelectorAll('[data-expand]')) {
  opener.addEventListener('click', () => {
    const fromTour = opener.dataset.expand === 'tour';
    const showReader = !fromTour && stage.dataset.scene === 'published';
    document.getElementById('dialog-title').textContent = fromTour
      ? image.alt
      : showReader ? 'Example blog preview' : 'Post editor';
    const content = showReader ? reader : fromTour ? image : editor.querySelector('img');
    const copy = content.cloneNode(true);
    copy.removeAttribute('id');
    copy.removeAttribute('inert');
    copy.removeAttribute('loading');
    copy.querySelector('.scene-zoom')?.remove();
    detail.replaceChildren(copy);
    previewDialog.showModal();
    syncPlayback();
  });
}
previewDialog.addEventListener('close', () => {
  detail.replaceChildren();
  syncPlayback();
});
