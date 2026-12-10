# BentoPDF Local Host edition

A small local edition layer for [BentoPDF by Alam](https://github.com/alam00000/bentopdf).
BentoPDF is the original project. This layer only helps it run from your own computer.
License: AGPL-3.0. Keep creator credit, source link, and license notices.

## What this adds

- An installer permission tab: **Use this PC as the local host?**
- Plain storage and memory wording: local cache and temp files, available RAM
  through parallel browser workers, best speed without uploading PDFs.
- **Allow local host** or **Not now**, plus an optional start-at-sign-in checkbox.
- A permanent **Settings > Local host** page, so a denial can be changed later
  without reinstalling. The same page can turn local hosting off again.
- A tiny dependency-free Node server bound only to `127.0.0.1`. Other computers
  on the network cannot reach it.
- Performance modes: Light, Balanced, Best speed.
- Storage view and Clear cache/temp button.
- Windows per-user installer and uninstaller. No admin rights for localhost mode.
  A Settings shortcut is installed even after a denial.

Folder access stays separate. The tool only reads or saves in folders you pick.
It never scans your whole drive.

## Run it

```bash
node local-host/setup-dist.js   # download Alam's prebuilt dist zip, once
node local-host/server.js       # then open http://127.0.0.1:8080
```

Settings page: http://127.0.0.1:8080/local-host

Windows installer:

```powershell
powershell -ExecutionPolicy Bypass -File local-host\install-windows.ps1
```

Node.js LTS is required for the local server. It is free.

## Everyday PDF editor checklist

Based on BentoPDF's own tool set, this local edition is aimed at complete
everyday office editing on your own computer, free instead of a paid editor:

- View, search, zoom, and navigate PDFs
- Merge, split, extract, delete, rotate, reorder, and duplicate pages
- Annotate, highlight, comment, draw shapes, and add images
- Edit existing PDF text where BentoPDF supports it
- Fill forms and create fillable forms
- Sign PDFs and validate signatures
- Insert a signature image or picture picked from your own system, place and
  resize it on the page, then save or export. Files stay local, and folder
  access is only for files you pick. In BentoPDF this is the Sign PDF tool
  (draw, type, or upload your signature) and the PDF Editor image tools.
- Compress, protect, unlock, watermark, number pages, and add headers/footers
- Convert PDF to and from common office and image formats
- OCR scanned pages where the bundled OCR files are present
- Compare PDFs, view metadata, and manage attachments
- Measure distance, perimeter, and area in the editor

## Optional Drive and email linking

Online only, and never required. Settings includes Google Drive and email
identity linking hooks using OAuth sign-in in the browser. No password is
collected or stored. Requested scopes stay least-privilege: `openid`, `email`,
and `drive.file` (files opened or saved with this tool). Files upload or share
only when the person explicitly chooses. Disconnect is in Settings, and access
can also be revoked in the Google account.

Exact setup still needed for a live connection: create a Google Cloud OAuth
client, add the localhost redirect URI, and set `GOOGLE_OAUTH_CLIENT_ID` for
the local server. Without that, the connect buttons stay disabled and the
status says not configured. This build does not fake a working Drive or email
integration. The local editor keeps working offline and without sign-in.

## Honest Adobe gap note

This is a strong free local editor for everyday office work. It is not a claim
of full Adobe Acrobat Pro parity. Advanced areas can still differ, including
complex text reflow in difficult documents, print preflight, deep accessibility
tagging and checking, cloud collaboration and review workflows, enterprise
admin controls, and some digital-signature or standards workflows. For those,
check the exact document before relying on any free tool.

## Honest local limits

- Localhost alone does not grant unlimited RAM or storage. The browser and
  operating system cap both. Best speed means using what the PC can safely give.
- Full offline use needs the built `dist/` files plus bundled WASM/OCR files
  served from the same localhost address. The setup step downloads Alam's
  prebuilt dist zip. Some advanced tools may still load WASM from a CDN unless
  an air-gapped bundle is prepared with upstream's documented process.
- Sharing with other PCs is not included. That would need a separate permission,
  HTTPS, and office IT approval.
