#!/bin/sh
# Install BentoPDF Local Host for this user. Original: BentoPDF by Alam, AGPL-3.0.
set -e
cd "$(dirname "$0")"
mkdir -p "$HOME/Applications"
rm -rf "$HOME/Applications/BentoPDF Local Host.app"
cp -R "BentoPDF Local Host.app" "$HOME/Applications/"
# Unsigned build: remove download quarantine only for this app copy.
xattr -dr com.apple.quarantine "$HOME/Applications/BentoPDF Local Host.app" 2>/dev/null || true
echo "Installed to ~/Applications/BentoPDF Local Host.app"
echo "First launch opens the permission tab. After Allow, choose Download or offline component-pack Import in Settings."
open "$HOME/Applications/BentoPDF Local Host.app" || true
