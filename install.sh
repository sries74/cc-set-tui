#!/bin/bash
set -e
echo "Building cc-set-tui..."
go build -o cc-set-tui .
mkdir -p ~/bin
cp cc-set-tui ~/bin/
chmod +x ~/bin/cc-set-tui
echo "Done. Installed to ~/bin/cc-set-tui"
echo "Make sure ~/bin is in your PATH."
