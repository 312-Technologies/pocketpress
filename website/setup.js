(() => {
  const generate = document.getElementById('generate-tokens');
  const status = document.getElementById('install-status');
  const hostInput = document.getElementById('install-host');
  let tokens;

  if (!window.isSecureContext || !window.crypto?.getRandomValues) {
    generate.hidden = true;
    document.getElementById('install-secure').hidden = false;
    return;
  }

  function randomToken() {
    const bytes = crypto.getRandomValues(new Uint8Array(32));
    return Array.from(bytes, byte => byte.toString(16).padStart(2, '0')).join('');
  }

  generate.addEventListener('click', () => {
    if (tokens) return;
    tokens = {
      PP_SETUP_TOKEN: randomToken(),
      PP_APP_SECRET: randomToken(),
      PP_ENCRYPTION_KEY: randomToken()
    };
    document.getElementById('install-package').hidden = false;
    generate.hidden = true;
    document.getElementById('copy-env').focus();
    status.textContent = 'Tokens generated in this tab. Save them before closing or reloading.';
  });

  async function copy(value, message) {
    try {
      await navigator.clipboard.writeText(value);
      status.textContent = message;
    } catch {
      window.prompt('Select and copy the value below.', value);
    }
  }

  function environmentLines() {
    return Object.entries(tokens).map(([name, value]) => name + '=' + value);
  }

  document.querySelectorAll('[data-copy]').forEach(button => {
    button.addEventListener('click', () => {
      if (tokens) copy(tokens[button.dataset.copy], button.dataset.copy + ' copied.');
    });
  });
  document.getElementById('copy-env').addEventListener('click', () => {
    if (tokens) copy(environmentLines().join('\n'), 'Environment variables copied.');
  });

  document.getElementById('download-txt').addEventListener('click', () => {
    if (!tokens) return;
    const file = new Blob([environmentLines().join('\n') + '\n'], { type: 'text/plain;charset=utf-8' });
    const objectUrl = URL.createObjectURL(file);
    const link = document.createElement('a');
    link.href = objectUrl;
    link.download = 'pocketpress-secrets.txt';
    document.body.append(link);
    link.click();
    link.remove();
    window.setTimeout(() => URL.revokeObjectURL(objectUrl), 1000);
    status.textContent = 'Keep pocketpress-secrets.txt private. It contains all three secrets.';
  });

  hostInput.addEventListener('input', () => hostInput.setCustomValidity(''));
  document.getElementById('dokploy-install').addEventListener('submit', async event => {
    event.preventDefault();
    if (!tokens) return;
    const host = hostInput.value.trim().toLowerCase();
    const label = /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/;
    if (host.length > 253 || !host.includes('.') || !host.split('.').every(part => label.test(part))) {
      hostInput.setCustomValidity('Enter a domain such as press.example.com.');
      hostInput.reportValidity();
      return;
    }

    try {
      let compose = document.getElementById('install-compose')?.content.textContent;
      if (!compose) {
        const response = await fetch('../docs/examples/dokploy.compose.yaml');
        if (!response.ok) throw new Error('Compose template unavailable');
        compose = await response.text();
      }
      const env = ['PP_PUBLIC_URL=https://' + host, ...environmentLines()];
      const config = [
        '[config]',
        'env = ' + JSON.stringify(env),
        '[[config.domains]]',
        'serviceName = "pocketpress"',
        'host = ' + JSON.stringify(host),
        'port = 8090',
        'https = true',
        'certificateType = "letsencrypt"'
      ].join('\n');
      const data = new TextEncoder().encode(JSON.stringify({ compose, config }));
      await copy(btoa(Array.from(data, b => String.fromCharCode(b)).join('')), 'Dokploy configuration copied.');
    } catch {
      status.textContent = 'Could not load the Compose template. Your tokens are still available.';
    }
  });
})();
