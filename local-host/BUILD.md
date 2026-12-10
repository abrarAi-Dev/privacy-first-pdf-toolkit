# Build v0.2.0 packages

Original: BentoPDF by Alam, https://github.com/alam00000/bentopdf, AGPL-3.0.

Use Go 1.20.14 for the oldest targets: Windows 7+, macOS 10.13+ Intel.
Apple Silicon needs macOS 11+.

1. Download Alam's prebuilt dist zip from the upstream releases and unzip
   it as dist/. Add PyMuPDF, Ghostscript, CoherentPDF, and Tesseract
   packages under dist/wasm/ as described in README.md.
2. Build launcher for windows/amd64, darwin/amd64, darwin/arm64.
3. Windows: zip launcher exe + dist/ + local-host scripts as
   installer/payload.zip, then build installer for windows/amd64.
   That output is BentoPDF-Local-Host-Setup.exe.
4. macOS: put darwin launcher in BentoPDF Local Host.app/Contents/MacOS/,
   dist/ in Contents/Resources/, set LSMinimumSystemVersion in Info.plist
   (10.13 Intel, 11.0 Apple Silicon), zip with install-macos.sh.

Builds are unsigned. SmartScreen/Gatekeeper may warn on first run.
