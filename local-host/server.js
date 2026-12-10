// BentoPDF Local Host edition server.
// Original project: BentoPDF by Alam, https://github.com/alam00000/bentopdf
// License: AGPL-3.0. This file only serves the built BentoPDF files locally.
//
// Plain idea: bind to 127.0.0.1 only, serve dist/ when present, send the
// cross-origin isolation headers BentoPDF needs, and keep a tiny settings
// file so the person can change their local-host decision later.
'use strict';

const http = require('http');
const fs = require('fs');
const path = require('path');
const os = require('os');

const ROOT = path.resolve(__dirname, '..');
const DIST = process.env.BENTOPDF_DIST || path.join(ROOT, 'dist');
const DATA_DIR = process.env.BENTOPDF_DATA_DIR ||
  path.join(os.homedir(), '.bentopdf-local-host');
const CACHE_DIR = path.join(DATA_DIR, 'cache');
const TEMP_DIR = path.join(DATA_DIR, 'temp');
const SETTINGS_FILE = path.join(DATA_DIR, 'settings.json');
const SETTINGS_PAGE = path.join(__dirname, 'settings.html');

const DEFAULTS = {
  localHost: null, // null = not asked yet, true = allowed, false = denied
  performance: 'balanced', // light | balanced | best
  startAtSignIn: false,
  port: 8080,
};

function ensureDirs() {
  for (const dir of [DATA_DIR, CACHE_DIR, TEMP_DIR]) {
    fs.mkdirSync(dir, { recursive: true });
  }
}

function loadSettings() {
  ensureDirs();
  try {
    return { ...DEFAULTS, ...JSON.parse(fs.readFileSync(SETTINGS_FILE, 'utf8')) };
  } catch {
    return { ...DEFAULTS };
  }
}

function saveSettings(next) {
  ensureDirs();
  const clean = {
    localHost: next.localHost === true ? true : next.localHost === false ? false : null,
    performance: ['light', 'balanced', 'best'].includes(next.performance)
      ? next.performance : 'balanced',
    startAtSignIn: next.startAtSignIn === true,
    port: Number.isInteger(next.port) && next.port > 1024 && next.port < 65536
      ? next.port : DEFAULTS.port,
  };
  fs.writeFileSync(SETTINGS_FILE, JSON.stringify(clean, null, 2) + '\n');
  return clean;
}

function dirSize(dir) {
  let total = 0;
  try {
    for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
      const full = path.join(dir, entry.name);
      total += entry.isDirectory() ? dirSize(full) : fs.statSync(full).size;
    }
  } catch { /* missing folder counts as zero */ }
  return total;
}

function clearDir(dir) {
  ensureDirs();
  for (const entry of fs.readdirSync(dir)) {
    fs.rmSync(path.join(dir, entry), { recursive: true, force: true });
  }
}

const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json',
  '.wasm': 'application/wasm',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.ico': 'image/x-icon',
  '.txt': 'text/plain; charset=utf-8',
  '.gz': 'application/gzip',
};

function send(res, status, body, type) {
  res.writeHead(status, {
    'Content-Type': type || 'application/json',
    // Cross-origin isolation: needed for SharedArrayBuffer (LibreOffice WASM).
    'Cross-Origin-Opener-Policy': 'same-origin',
    'Cross-Origin-Embedder-Policy': 'require-corp',
    'Cross-Origin-Resource-Policy': 'same-origin',
    'X-Content-Type-Options': 'nosniff',
    'Cache-Control': 'no-store',
  });
  res.end(body);
}

function sendJson(res, status, value) {
  send(res, status, JSON.stringify(value), 'application/json');
}

function readBody(req) {
  return new Promise((resolve) => {
    let data = '';
    req.on('data', (chunk) => { data += chunk; if (data.length > 65536) req.destroy(); });
    req.on('end', () => {
      try { resolve(JSON.parse(data || '{}')); } catch { resolve({}); }
    });
  });
}

function status(port) {
  const settings = loadSettings();
  const distReady = fs.existsSync(path.join(DIST, 'index.html'));
  return {
    ok: true,
    app: 'BentoPDF Local Host edition',
    original: 'BentoPDF by Alam',
    source: 'https://github.com/alam00000/bentopdf',
    license: 'AGPL-3.0',
    address: `http://127.0.0.1:${port}`,
    bind: '127.0.0.1',
    port,
    distReady,
    offlineNote: distReady
      ? 'Built files found. Full offline still needs bundled WASM/OCR files served from this same address.'
      : 'No dist/ build found yet. Run the setup step to download or build BentoPDF files.',
    settings,
    storage: {
      dataDir: DATA_DIR,
      cacheBytes: dirSize(CACHE_DIR),
      tempBytes: dirSize(TEMP_DIR),
    },
    accountLinking: {
      // Optional online-only Google Drive / email identity linking.
      // No password is collected or stored. Real OAuth needs a Google OAuth
      // client ID configured by the owner; without it, buttons stay disabled.
      configured: Boolean(process.env.GOOGLE_OAUTH_CLIENT_ID),
      connected: false,
      scopes: ['openid', 'email', 'https://www.googleapis.com/auth/drive.file'],
      note: process.env.GOOGLE_OAUTH_CLIENT_ID
        ? 'OAuth client configured. Connect opens Google sign-in in the browser. Files upload only when you choose.'
        : 'Not configured: set GOOGLE_OAUTH_CLIENT_ID from a Google Cloud OAuth client to enable Drive/email linking. Local editing works without it.',
    },
    memory: {
      note: 'The browser and operating system cap RAM use. Best speed uses parallel workers where BentoPDF supports them.',
      performance: settings.performance,
      parallelWorkers: settings.performance !== 'light',
    },
  };
}

function serveFile(res, filePath) {
  fs.readFile(filePath, (err, data) => {
    if (err) return sendJson(res, 404, { ok: false, error: 'Not found' });
    send(res, 200, data, MIME[path.extname(filePath).toLowerCase()] || 'application/octet-stream');
  });
}

function makeServer(getPort) {
  return http.createServer(async (req, res) => {
    const url = new URL(req.url, 'http://127.0.0.1');
    const route = url.pathname;

    if (route === '/local-host' || route === '/local-host/') {
      return serveFile(res, SETTINGS_PAGE);
    }
    if (route === '/api/local-host/status' && req.method === 'GET') {
      return sendJson(res, 200, status(getPort()));
    }
    if (route === '/api/local-host/test' && req.method === 'GET') {
      const s = status(getPort());
      return sendJson(res, 200, { ok: true, test: 'passed', address: s.address, distReady: s.distReady });
    }
    if (route === '/api/local-host/settings' && req.method === 'POST') {
      const body = await readBody(req);
      const saved = saveSettings({ ...loadSettings(), ...body });
      return sendJson(res, 200, { ok: true, settings: saved, note: 'Saved. Restart the local host to apply a port change.' });
    }
    if (route === '/api/local-host/clear-cache' && req.method === 'POST') {
      clearDir(CACHE_DIR);
      clearDir(TEMP_DIR);
      return sendJson(res, 200, { ok: true, storage: status(getPort()).storage });
    }
    if (route === '/api/local-host/accounts/disconnect' && req.method === 'POST') {
      // Local disconnect only. Token revocation happens in the Google account.
      return sendJson(res, 200, { ok: true, connected: false, note: 'Local link removed. Revoke in Google account settings if previously connected.' });
    }
    if (route.startsWith('/api/')) {
      return sendJson(res, 404, { ok: false, error: 'Unknown local API route' });
    }

    // Static BentoPDF files from dist/, with path traversal blocked.
    const wanted = route === '/' ? 'index.html' : decodeURIComponent(route.slice(1));
    const filePath = path.resolve(DIST, wanted);
    if (!filePath.startsWith(path.resolve(DIST) + path.sep) && filePath !== path.join(DIST, 'index.html')) {
      return sendJson(res, 403, { ok: false, error: 'Blocked path' });
    }
    if (fs.existsSync(filePath) && fs.statSync(filePath).isFile()) {
      return serveFile(res, filePath);
    }
    // Friendly first page when the build has not been downloaded yet.
    if (route === '/') return serveFile(res, SETTINGS_PAGE);
    return sendJson(res, 404, { ok: false, error: 'Not found. If this is a BentoPDF tool page, run setup to fetch the dist build.' });
  });
}

function listen(server, port) {
  return new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(port, '127.0.0.1', () => resolve(server.address().port));
  });
}

async function start() {
  const settings = loadSettings();
  let port = Number(process.env.PORT) || settings.port || DEFAULTS.port;
  let server = makeServer(() => port);
  try {
    port = await listen(server, port);
  } catch (err) {
    if (err.code !== 'EADDRINUSE') throw err;
    server = makeServer(() => port);
    port = await listen(server, 0); // free local port fallback
  }
  console.log(`BentoPDF Local Host: http://127.0.0.1:${port}`);
  console.log(`Settings: http://127.0.0.1:${port}/local-host`);
  console.log('Bound to 127.0.0.1 only. Other computers cannot reach it.');
  return { server, port };
}

if (require.main === module) {
  start().catch((err) => { console.error(err); process.exit(1); });
}

module.exports = { start, loadSettings, saveSettings, status };
