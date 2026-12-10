# BentoPDF Local Host edition v0.2.0

A one-click local edition layer for [BentoPDF by Alam](https://github.com/alam00000/bentopdf).
BentoPDF is the original project. This layer only helps it run from your own computer.
License: AGPL-3.0. Keep creator credit, source link, and license notices.

## Install

Windows 10 or newer: run `BentoPDF-Local-Host-Setup-Slim.exe`. No Node.js needed.
This slim installer is under 40 MB. After you allow local hosting, first run
downloads the BentoPDF dist and WASM/English OCR components (about 220 MB)
from upstream/official sources into local app data, verifies SHA-256
checksums, then runs localhost-only offline. If the download fails, Settings
shows a plain retry message. It is not offline-ready before download finishes.
Per-user install, no admin rights. The permission tab asks whether this PC
may be the local host. A Settings shortcut is created even if you say Not now,
so the decision can be changed later in Settings > Local host.

macOS Intel: use the Intel slim zip. Minimum macOS 10.13 High Sierra.
macOS Apple Silicon: use the Apple Silicon slim zip. Minimum macOS 11 Big Sur.
Same slim first-run download applies on macOS after you allow local hosting.
Unzip, then run `install-macos.sh`, or drag `BentoPDF Local Host.app` to
Applications yourself. These builds are not signed or notarized by Apple.
Gatekeeper may warn on first open: right-click the app, choose Open, then
confirm. The install script removes the download quarantine flag only for
this app copy, after you choose to run it.

## What it does

- Serves BentoPDF only at a private `127.0.0.1` address. Other computers
  on the network cannot reach it.
- Permission tab on install or first launch: Allow local host or Not now.
- Settings > Local host to change the decision later, pick Light, Balanced,
  or Best speed, see storage used, and clear cache/temp.
- Uses local storage for cache/temp and available RAM through parallel
  browser workers where BentoPDF supports them. The browser and operating
  system still cap RAM and storage.
- Insert signatures and pictures picked from your own system in the Sign PDF
  and PDF Editor tools, place and resize them, then save or export. Files
  stay local. Folder access is only for files you pick.
- Optional online Drive/email linking hooks in Settings. Live connection
  still needs a Google Cloud OAuth client (`GOOGLE_OAUTH_CLIENT_ID`).
  No password is collected. Local editing works without sign-in.
- Slim packages do not bundle the large files. After permission, they download
  BentoPDF dist plus PyMuPDF, Ghostscript, CoherentPDF, and English OCR files
  into local app data under `dist/wasm/`, served from the same local address.
  The separate large offline packages remain the no-download option where
  available. In
  BentoPDF Advanced Settings, the local WASM paths are `/wasm/pymupdf/`,
  `/wasm/gs/assets/`, `/wasm/cpdf/dist/`, and OCR worker
  `/wasm/ocr/worker.min.js` with core `/wasm/ocr/core` and language data
  `/wasm/ocr/lang-data`.

## Plain limits

Strong free local editor for everyday office work. Not full Adobe Acrobat
Pro parity: complex text reflow, print preflight, deep accessibility,
collaboration, and enterprise features can still differ. Some optional
online features, extra OCR languages, and some fonts may still load from
the internet. Windows and macOS builds are unsigned, so SmartScreen or
Gatekeeper may warn on first run.
