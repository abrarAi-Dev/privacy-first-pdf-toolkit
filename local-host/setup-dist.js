// Download the prebuilt BentoPDF dist zip from the original project releases.
// Original: BentoPDF by Alam, https://github.com/alam00000/bentopdf, AGPL-3.0.
// This only fetches Alam's published build. It does not change BentoPDF code.
'use strict';

const fs = require('fs');
const path = require('path');
const { execFileSync } = require('child_process');

const ROOT = path.resolve(__dirname, '..');
const DIST = path.join(ROOT, 'dist');
const API = 'https://api.github.com/repos/alam00000/bentopdf/releases/latest';

async function main() {
  const res = await fetch(API, { headers: { 'User-Agent': 'bentopdf-local-host' } });
  if (!res.ok) throw new Error(`GitHub release check failed: ${res.status}`);
  const release = await res.json();
  const asset = (release.assets || []).find((a) => /^dist-.*\.zip$/i.test(a.name));
  if (!asset) {
    console.log(`No dist zip asset found in ${release.tag_name}.`);
    console.log('Build from source instead: npm install && npm run build');
    process.exit(2);
  }
  console.log(`Downloading ${asset.name} from BentoPDF ${release.tag_name}...`);
  const zipRes = await fetch(asset.browser_download_url);
  if (!zipRes.ok) throw new Error(`Download failed: ${zipRes.status}`);
  const zipPath = path.join(ROOT, asset.name);
  fs.writeFileSync(zipPath, Buffer.from(await zipRes.arrayBuffer()));
  fs.mkdirSync(DIST, { recursive: true });
  execFileSync('tar', ['-xf', zipPath, '-C', DIST], { stdio: 'inherit' });
  fs.rmSync(zipPath, { force: true });
  // Some zips nest a dist folder inside. Flatten one level when needed.
  const nested = fs.readdirSync(DIST)
    .map((name) => path.join(DIST, name))
    .find((p) => fs.statSync(p).isDirectory() && fs.existsSync(path.join(p, 'index.html')));
  if (nested && !fs.existsSync(path.join(DIST, 'index.html'))) {
    for (const name of fs.readdirSync(nested)) {
      fs.renameSync(path.join(nested, name), path.join(DIST, name));
    }
    fs.rmdirSync(nested);
  }
  console.log(fs.existsSync(path.join(DIST, 'index.html'))
    ? 'dist/ is ready. Start with: node local-host/server.js'
    : 'Download finished but dist/index.html was not found. Check the zip layout.');
}

main().catch((err) => { console.error(err.message); process.exit(1); });
