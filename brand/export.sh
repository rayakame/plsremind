#!/bin/sh
set -eu
cd "$(dirname "$0")"
src=plsremind-logo.vectorcraft
mkdir -p export

# Artboards: 0 icon (512), 1 icon-small (64), 2 wordmark, 3 wordmark-dark, 4 avatar (1024).
svg() {
  vectorcraft-cli convert "$src" "export/$1" --artboard "$2" --outline-text >/dev/null
  # Vectorcraft writes every layer into each artboard's SVG, the others as empty groups.
  python3 -c 'import re, sys; p = sys.argv[1]; s = open(p).read()
open(p, "w").write(re.sub(r"\n\s*<g id=\"[^\"]*\">\s*</g>", "", s))' "export/$1"
}
png() { vectorcraft-cli convert "$src" "export/$1" --artboard "$2" --scale "$3" >/dev/null; }

svg icon.svg 0
svg icon-small.svg 1
svg wordmark.svg 2
svg wordmark-dark.svg 3
svg avatar.svg 4

png favicon-16.png 1 0.25
png favicon-32.png 0 0.0625
png icon-180.png 0 0.3515625
png icon-192.png 0 0.375
png icon-512.png 0 1
png avatar-1024.png 4 1
png avatar-180.png 4 0.17578125
png wordmark@2x.png 2 2
png wordmark-dark@2x.png 3 2

effectcraft-cli --project plsremind-avatar.ecproj render --comp avatar --out export/avatar-animated.gif --format gif --resolution 2 >/dev/null
effectcraft-cli --project plsremind-banner.ecproj render --comp Kaskade --out export/banner-animated.gif --format gif --resolution full >/dev/null
