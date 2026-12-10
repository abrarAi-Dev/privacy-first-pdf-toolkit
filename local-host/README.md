# BentoPDF Local Host edition v0.3.0

A one-click local edition layer for [BentoPDF by Alam](https://github.com/alam00000/bentopdf).
BentoPDF is the original project. This layer only helps it run from your own computer.
License: AGPL-3.0. Keep creator credit, source link, and license notices.

## Install

Windows 10 or newer: run `BentoPDF-Local-Host-Setup-Slim.exe`. No Node.js needed.
macOS Intel: use the Intel slim zip, minimum macOS 10.13 High Sierra.
macOS Apple Silicon: use the Apple Silicon slim zip, minimum macOS 11 Big Sur.
Unzip, then run `install-macos.sh`, or drag `BentoPDF Local Host.app` to
Applications yourself.

Per-user install, no admin rights. The permission tab asks whether this PC
may be the local host. A Settings shortcut is created even if you say Not now,
so the decision can be changed later in Settings > Local host.

## Get the PDF components: download once, or import offline

The slim installer is small, so the BentoPDF files (about 220 MB) arrive one
of two ways, your choice in Settings after you allow local hosting:

1. **Download components** (needs internet once): downloads the pinned
   BentoPDF dist and WASM/English OCR files from upstream/official sources,
   verifies SHA-256 checksums, then runs localhost-only offline.
2. **Import component pack** (no internet on this PC): bring the pack on a
   USB stick. Pick `BentoPDF-Components-v0.3.0.zip`, or select all its
   `.part-00`, `.part-01` ... pieces together in Settings. Every file is
   checksum-verified on this PC before anything installs. A wrong or damaged
   pack is rejected with a plain message.

Nothing downloads or imports until you press one of those buttons.

## What it does

- Serves BentoPDF only at a private `127.0.0.1` address. Other computers
  on the network cannot reach it.
- Permission tab on install or first launch: Allow local host or Not now.
- Settings > Local host to change the decision later, pick Light, Balanced,
  or Best speed, see storage used, and clear cache/temp.
- Uses local storage for cache/temp and available RAM through parallel
  browser workers where BentoPDF supports them. The browser and operating
  system still cap RAM and storage.
- Everyday office tools run locally: Sign PDF (draw, type, or upload a
  signature picture), PDF Editor (add pictures), Form Filler and Form
  Creator, OCR PDF (English included offline), Merge, Split, Organize,
  Compress, Sanitize, Add Watermark, Compare PDFs, Protect PDF. Settings
  has a plain guide for each, including how to hide sensitive parts safely
  (cover, then Flatten or Rasterize, then check the saved copy).
- Optional Google Drive/email linking with a setup wizard in Settings:
  paste your own free Google OAuth client ID (Desktop app type), sign in on
  Google's page with PKCE, disconnect revokes access. Only the client ID is
  stored on this PC. No password is ever asked for or stored. Local editing
  works fully without sign-in.

## Install warnings and checksums

Windows SmartScreen or macOS Gatekeeper may warn on first run. Trusted
Windows code signing and Apple notarization need paid certificates, and this
free build does not have them, so the warning may remain. The Apple Silicon
app carries an ad-hoc signature (built into Go binaries); that is not Apple
notarization and does not remove Gatekeeper warnings for downloaded apps.

Verify your download against `SHA256SUMS-v0.3.0.txt` from the release page:
Windows PowerShell: `Get-FileHash .\BentoPDF-Local-Host-Setup-Slim.exe`
macOS: `shasum -a 256 <file>`
The result must match exactly. If it does not, delete the file and download
again. On macOS, right-click the app, choose Open, then confirm; the install
script removes the download quarantine flag only for this app copy, after you
choose to run it. Never turn off SmartScreen or Gatekeeper computer-wide.

## Plain limits

Strong free local editor for everyday office work. Not full Adobe Acrobat
Pro parity: complex text reflow, print preflight, deep accessibility,
collaboration, and enterprise features can still differ. Some optional
online features, extra OCR languages, and some fonts may still load from
the internet. Google linking needs your own free OAuth client ID from the
Settings wizard steps; until then it stays off and local editing is unaffected.
