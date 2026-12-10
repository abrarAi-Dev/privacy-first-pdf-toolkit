# Build v0.2.0 packages

Original: BentoPDF by Alam, https://github.com/alam00000/bentopdf, AGPL-3.0.

Use Go 1.20.14 for the oldest targets: Windows, macOS 10.13+ Intel.
Apple Silicon needs macOS 11+.

## Slim packages (under 40 MB)

1. Build launcher for windows/amd64, darwin/amd64, darwin/arm64.
   Do not bundle dist/ or WASM files.
2. Windows: zip launcher exe + README/LICENSE + local-host scripts as
   installer/payload.zip, then build installer for windows/amd64.
   Output: BentoPDF-Local-Host-Setup-Slim.exe.
3. macOS: put darwin launcher in BentoPDF Local Host.app/Contents/MacOS/,
   README/LICENSE in Contents/Resources/, set LSMinimumSystemVersion in
   Info.plist (10.13 Intel, 11.0 Apple Silicon), zip with install-macos.sh.
4. On first run, after the person allows local hosting, launcher downloads
   pinned BentoPDF dist 2.8.12 plus PyMuPDF, Ghostscript, CoherentPDF,
   Tesseract worker/core, and English OCR data from upstream/official
   sources into local app data, verifies SHA-256, then serves localhost-only.
   If download fails, Settings shows Retry. Not offline-ready before that.

## Large offline packages

Bundle Alam's prebuilt dist/ plus WASM/OCR under dist/wasm/ in the Windows
payload or macOS app Resources. These are about 212-213 MB and remain the
no-download option where available.

Builds are unsigned. SmartScreen/Gatekeeper may warn on first run.
