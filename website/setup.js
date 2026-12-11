(() => {
  const form = document.getElementById('dokploy-install');
  const hostInput = document.getElementById('install-host');
  const output = document.getElementById('install-package');
  const ownerCode = document.getElementById('owner-code');
  const status = document.getElementById('install-status');
  const generate = form.querySelector('[type=submit]');
  let importData = '';

  hostInput.addEventListener('input', () => hostInput.setCustomValidity(''));
  form.addEventListener('submit', async event => {
    event.preventDefault();
    if (generate.disabled) return;
    const host = hostInput.value.trim().toLowerCase();
    const label = /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/;
    if (host.length > 253 || !host.includes('.') || !host.split('.').every(part => label.test(part))) {
      hostInput.setCustomValidity('Enter a domain such as press.example.com.');
      hostInput.reportValidity();
      return;
    }

    generate.disabled = true;
    hostInput.readOnly = true;
    try {
      let compose = document.getElementById('install-compose')?.content.textContent;
      if (!compose) {
        const response = await fetch('../docs/examples/dokploy.compose.yaml');
        if (!response.ok) throw new Error('Compose template unavailable');
        compose = await response.text();
      }
      const bytes = crypto.getRandomValues(new Uint8Array(32));
      const token = Array.from(bytes, byte => byte.toString(16).padStart(2, '0')).join('');
      // Dokploy generates the durable application keys on the operator's server.
      const config = [
        '[variables]',
        'app_secret = "${hash:64}"',
        'encryption_key = "${hash:64}"',
        '[config]',
        'env = [',
        `  "PP_PUBLIC_URL=https://${host}",`,
        '  "PP_APP_SECRET=${app_secret}",',
        '  "PP_ENCRYPTION_KEY=${encryption_key}",',
        `  "PP_SETUP_TOKEN=${token}",`,
        ']',
        '[[config.domains]]',
        'serviceName = "pocketpress"',
        `host = "${host}"`,
        'port = 8090',
        'https = true',
        'certificateType = "letsencrypt"'
      ].join('\n');
      importData = btoa(Array.from(new TextEncoder().encode(JSON.stringify({ compose, config })), b => String.fromCharCode(b)).join(''));
      ownerCode.value = token;
      document.getElementById('open-install').href = `https://${host}/setup`;
      output.hidden = false;
      generate.hidden = true;
      status.textContent = 'Your installation is ready.';
    } catch {
      generate.disabled = false;
      hostInput.readOnly = false;
      status.textContent = 'Could not prepare this installation. Reload the page and try again.';
    }
  });

  async function copy(value, message) {
    if (!value) return;
    try {
      await navigator.clipboard.writeText(value);
      status.textContent = message;
    } catch {
      window.prompt('Select and copy the value below.', value);
    }
  }
  document.getElementById('copy-import').addEventListener('click', () => copy(importData, 'Dokploy configuration copied.'));
  document.getElementById('copy-owner-code').addEventListener('click', () => copy(ownerCode.value, 'Setup code copied.'));
})();
