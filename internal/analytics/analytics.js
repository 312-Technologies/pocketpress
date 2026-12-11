// PocketPress Analytics. No client-side identifiers or persistent storage.
(() => {
  const script = document.currentScript;
  if (!script || window.__pocketpressAnalytics || navigator.globalPrivacyControl || navigator.doNotTrack === '1') return;
  const endpoint = new URL('/api/v1/analytics/collect', script.src);
  window.__pocketpressAnalytics = true;
  let previous, timer, first = true;
  function collect() {
    if (document.visibilityState !== 'visible' || document.prerendering) return;
    const path = location.pathname.replace(/\/+$/, '') || '/';
    if (path === previous) return;
    previous = path;
    if (/^\/(?:admin|api|preview|setup|login|invite|reset-password)(?:\/|$)/i.test(path) ||
        /(?:^|[?&])(?:preview|preview_token|token|password|code)(?:[=&]|$)/i.test(location.search) ||
        document.querySelector('[data-pp-ignore]')) return;
    let referrer = '';
    if (first && document.referrer) {
      try { referrer = new URL(document.referrer).hostname; } catch {}
    }
    const content = document.querySelector('[data-pp-content-id]')?.dataset.ppContentId ||
      (first ? script.dataset.contentId : '');
    first = false;
    const id = Array.from(crypto.getRandomValues(new Uint8Array(16)), x => x.toString(16).padStart(2, '0')).join('');
    fetch(endpoint, {method: 'POST', credentials: 'omit', keepalive: true, referrerPolicy: 'origin',
      body: JSON.stringify({id, path, referrer, content_id: content})}).catch(() => {});
  }
  function schedule() {
    clearTimeout(timer);
    timer = setTimeout(collect, 60);
  }
  for (const name of ['pushState', 'replaceState']) {
    const original = history[name];
    history[name] = function (...args) {
      const result = original.apply(this, args);
      schedule();
      return result;
    };
  }
  addEventListener('popstate', schedule);
  addEventListener('pageshow', event => { if (event.persisted) previous = undefined; schedule(); });
  document.addEventListener('visibilitychange', schedule);
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', schedule);
  else schedule();
})();
