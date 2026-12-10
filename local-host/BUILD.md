# Build v0.3.0 packages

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
4. After the person allows local hosting, Settings offers two choices:
   Download components once (pinned BentoPDF dist 2.8.12 plus PyMuPDF,
   Ghostscript, CoherentPDF, Tesseract worker/core, English OCR from
   upstream/official sources, SHA-256 verified), or Import component pack
   offline from USB. Nothing downloads automatically.

## Component pack (offline path)

Zip the seven pinned component files under components/ with their upstream
file names (dist-2.8.12.zip, pymupdf-wasm-0.11.16.tgz, gs-wasm-0.1.1.tgz,
coherentpdf-2.5.5.tgz, tesseract.js-7.0.0.tgz, tesseract.js-core-7.0.0.tgz,
eng.traineddata.gz), store-only. Split into 35 MB .part-00, .part-01 ...
pieces so each release asset stays under 40 MB. Settings import joins the
parts, verifies every SHA-256 against the pinned list, and installs.
Publish SHA256SUMS for the parts plus plain join/import instructions.

## Signing

Free build: no trusted Windows signing, no Apple notarization (both need
paid certificates), so SmartScreen/Gatekeeper may warn. Go ad-hoc signs the
Apple Silicon binary; that is not notarization. Publish SHA256SUMS and
plain verify instructions with every release.
