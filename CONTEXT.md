# Context

Pixel Bonsai grows a pixel-art tree in the terminal from the tokens coding agents spend. This page defines the words
the code, tests, and docs use.

## Trees

- **Variety**: a kind of tree with its own drawing, palette, and growth, such as `sakura` or `black-pine`. A
  variety is an `art.Variety`, drawn by one package under `bonsai/`.
- **Age** or **growth**: a tree's maturity, `g`, from 0 (a seed) to 1 (venerable). A drawing is a function of age,
  scale, and moment alone.
- **Stage**: one of the twenty named steps on the **ladder**, from `seed` to `venerable`. Each stage starts at a fixed
  age, and every variety shows something new at each one.
- **View**: which of a variety's two trees the pane shows. The **today** tree grows from the tokens the variety
  received since local midnight; the **lifetime** tree from every token it has received.
- **Signature color**: a color only one variety uses, which makes it recognizable even small.

## Drawing

- **Kit**: the `art` package, the shapes and helpers every variety draws with.
- **Canvas**: the pixels a variety paints, 48 by 30 at scale 1. A scene's canvas reaches past them on every side.
- **Scale**: how many pixels a canvas unit takes, from 0.5 to 5. A larger scale draws more detail, not bigger pixels.
- **Tones**: a run of colors for one material, from deepest shadow to brightest light, the hue shifting along the way.
- **Level**: where on its tones a pixel stands. Shadow and light move the level, so they never leave the palette.
- **Glaze**: a translucent color laid over a pixel, for glows and reflections.
- **Stamp**: a few pixels of leaf, needle, or petal drawn by hand.
- **Clump**: a ball of foliage built from stamps, lit from the upper left. Crowns are built from clumps, and the wind
  moves each one whole.
- **Moment**: the time since the wind began to blow, and any gust on top of it. Moment 0 is a still picture.
- **Air**: what moves around a tree, such as falling petals, drawn after it.
- **Frame**: a finished canvas, the pixels drawn at one age, scale, and moment.
- **Half blocks**: how a frame reaches the terminal, two pixels stacked in each character cell.
- **Contact sheet**: PNG grids and terminal frames of a variety's stages, for reviewing art.

## Scenery

- **Scene**: a tree in its place: the backdrop, the tree and its air, and the light of the hour on them.
- **Backdrop**: what a variety paints behind its tree, from the sky to the boards the pot stands on.
- **Sky**: the colors, light, and darkness of one hour. The lantern lights up as the sky darkens.
- **Glimmer**: the motes of light that climb the tree when tokens arrive.

## Usage

- **Harness**: a coding agent that spends tokens, such as Claude Code or Codex.
- **Source**: where usage comes from: a harness whose logs the bonsai reads natively, or the event feed.
- **Event**: one model call's tokens and when it completed, with a **key** that identifies the call within its
  source, so a retried, resumed, or copied call counts once.
- **Ledger**: one source's events, counted once for each key, at the largest count reported for it, and totaled by
  quarter hour. A ledger reads only what its source added since its last read.
- **Event feed**: JSON lines any harness writes, directly or with `pixel-bonsai record`.

## Garden

- **Garden**: the saved state in the state folder: the selected variety and view, how the pane is dressed, each
  variety's growth, and the daily highs.
- **Daily high**: a source's highest token count for a UTC day. The lifetime total is the sum of the daily highs, so it
  never shrinks when a harness prunes its logs.
- **Accrual**: handing the selected variety the tokens counted since the last accrual. Tokens go only to the variety
  selected when they are counted.
- **Day record**: the day tree's share of each variety's tokens for one local date.

## Pane

- **Pane**: the live view: the selected variety's scene, its tree as large as fits, over the **caption** that names the
  variety, its stage, its tokens, and the view.
- **Bare**: shown without scenery.
- **Still**: shown without motion.
