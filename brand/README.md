# Logo

The plsremind logo is a speech bubble with "pls" in it. The wordmark puts "remind" next to it.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="export/wordmark-dark.svg">
  <img alt="plsremind" src="export/wordmark.svg" width="400">
</picture>

## Files

| File | Use |
|---|---|
| `export/icon.svg`, `export/icon-512.png` | the mark on its own |
| `export/favicon-32.png` | favicon at 32 px |
| `export/favicon-16.png`, `export/icon-small.svg` | favicon at 16 px: the bubble with three dots, since "pls" can't be read that small |
| `export/icon-180.png`, `export/icon-192.png` | touch and app icons |
| `export/avatar.svg`, `export/avatar-1024.png` | avatar for the Discord bot and other places that crop to a circle |
| `export/avatar-180.png` | apple-touch-icon: iOS puts transparent icons on black, the avatar is opaque |
| `export/avatar-animated.gif` | the avatar animated for the Discord bot: the bubble rings, a check is drawn, "pls" comes back; 2048 px, loops |
| `export/banner-animated.gif` | profile banner for the Discord bot: "pls" bubbles pile up until a check wipes them away; 1200 × 480 px, loops |
| `export/wordmark.svg`, `export/wordmark@2x.png` | wordmark on light backgrounds |
| `export/wordmark-dark.svg`, `export/wordmark-dark@2x.png` | wordmark on dark backgrounds |

Every export has a transparent background except the avatar.

## Colours

| | |
|---|---|
| Indigo `#5b5bf0` | the bubble, on light and dark backgrounds |
| White `#ffffff` | "pls" in the bubble |
| Ink `#18181b` | "remind" on light backgrounds |
| Light `#f4f4f5` | "remind" on dark backgrounds |

The avatar swaps the bubble and the background: a white bubble with "pls" in indigo on an indigo square.

## Editing

The animated avatar comes from `plsremind-avatar.ecproj`, edited in EffectCraft: a composition `avatar` with named
layers (`Hintergrund`, `Blase`, the precomposition `pls` with `p`, `l` and `s`, `Haken`, `Schwingungen`) and markers
for its three parts. Its first and last frames are the static avatar, so the loop has no seam. Its shapes are copies
of `export/avatar.svg`, not linked to the VectorCraft file. After changing the bubble or the letters in VectorCraft,
run `./export.sh` to update `export/avatar.svg`, paste the new shapes into the EffectCraft project and save it, then
run `./export.sh` again so the GIF comes from the updated project. `check.py` compares the animation's first frame
with `avatar-1024.png` within a tolerance: it fails when more than 1 % of the pixels differ by more than 48 in a
colour channel. That catches moved or missing shapes, not small colour shifts, so it does not replace the update.

The banner comes from `plsremind-banner.ecproj`: the composition `Kaskade` places twenty copies of the precomposition
`Nerv-Blase`, then `Wisch-Haken` and `done`. The bottom left of the banner stays calm because Discord puts the avatar
there.

`plsremind-logo.vectorcraft` is the source, with one artboard per variant. Edit it in VectorCraft, then
regenerate and check the exports:

```sh
./export.sh
python3 check.py
```

`export.sh` needs `vectorcraft-cli`, `effectcraft-cli` and Python 3, `check.py` only Python 3. The letters are outlines set in Inter Display Black
([Inter 4.1](https://github.com/rsms/inter/releases/tag/v4.1)); the font is only needed to set new text.

In the icon the bubble and the letters are separate shapes, named `bubble`, `p`, `l` and `s`. The SVGs keep
these names as ids.
