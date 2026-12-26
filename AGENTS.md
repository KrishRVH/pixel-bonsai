# Agent Guide

Read `CONTEXT.md` first. Then read the docs that own the change before changing architecture or domain language:
`README.md` for what people see, `docs/harnesses.md` for the usage sources, and `docs/integrations.md` for the contracts
other programs rely on.

## Commands

Tasks are the project's interface. `mise run test`, `mise run lint`, and `mise run standards:check` mean the same
thing in every project, whichever toolchain does the work, and each task holds what its workflow needs: flags, order,
environment, and prerequisites. Run `mise tasks` and read the definitions of the tasks you use.

- `mise install` installs the pinned tools. When an install needs network, run it and report that.
- `mise run standards` applies the available autofixes.
- `mise run standards:check` is the gate; run it before handoff. The project has no CI: the gate runs locally.
- `mise run release vX.Y.Z NOTES.md` publishes a release from `main`: it runs the gate, then pushes `main` and the
  tag. Run it only when the owner asks. Write the notes in `.scratch/` for people who use the bonsai: one plain line
  for each change they would notice, under `## Breaking`, `## New`, and `## Fixed`, and no empty headings. GitHub
  adds the link to the full changelog.

Choose each command by what it does:

- A task covers the workflow: run the task.
- A workflow no task covers yet, such as a command line a doc tells readers to type, is a missing task: extend an
  existing task or add one. A task earns its name with a verb every project shares or with knowledge the caller would
  otherwise carry. Its body is the toolchain's own command line, and `depends` composes it with other tasks.
- Everything else runs as itself: `git`, `rg`, `tokei`, standalone scripts, mise's own commands such as `mise lock`,
  and one-off toolchain commands for focused diagnosis.

A shell without mise activation, such as an agent shell, changes how a one-off toolchain command starts and nothing
else: `mise exec -- <command>`. The config supplies the tools and versions.

## Project map

| Path | Owns |
| --- | --- |
| `main.go` | The process: signals, environment, and exit code. |
| `internal/cli` | The commands and their flags, behind `cli.App`, which holds everything the process provides. |
| `art` | The drawing kit and the ladder of stages. Public, so programs can draw trees. |
| `bonsai` | The varieties in switch order and the curves from tokens to age. |
| `bonsai/<variety>` | One variety's drawing. |
| `internal/usage` | Reading usage: one file per harness, the JSONL tailer, the SQLite reader, the event feed, and the ledgers. |
| `internal/scene` | A tree in its place: its backdrop, the light of the hour, the lantern, and the glimmer of new growth. |
| `internal/garden` | The saved state and the rules for handing tokens to varieties. |
| `internal/pane` | The live view: the caption, input, the run loop, and how the tree reacts to tokens. |
| `internal/term` | The terminal on each system: raw input, size, and reads that time out. |
| `internal/ansi` | Color modes, half-block output, and the screen that writes only the cells that changed. |
| `internal/state` | The state folder on each system, file locks, and atomic writes. |
| `internal/sheet` | Contact sheets. |

## Drawing rules

The bar for the art is the best hand-drawn pixel art in games. Metal Slug 3, Street Fighter III: 3rd Strike, Owlboy,
Castlevania: Symphony of the Night, and The King of Fighters XIII weigh most. Take their craft: hue-shifted palettes,
clustered pixels, layered scenery, and small living details. Leave their subject: the bonsai is calm, with no
fighting-game language or effects.

A tree is a pure function of its age, scale, and moment, and a backdrop of its sky and size. The same inputs give the
same pixels on every call, so a frame never flickers. Builds for different processors can differ in a rare edge pixel,
because the Go compiler may fuse a multiply and an add on processors such as arm64.

- Take texture from `art.Noise` with a salt, never from random state. Prefer `art.Grain`, `art.Cluster`, and
  `art.Plate`, which cluster: a lone pixel of noise reads as dirt.
- Paint with tones and a level, and darken with `Canvas.Dim`, so shadow stays on the hand-picked palette. Keep
  `Canvas.Shine` for things that give their own light.
- Light comes from the upper left, everywhere.
- Build foliage from clumps, back to front, dark to light, with gaps that show wood or sky. Move a clump whole with
  `Canvas.Sway`: a pixel that moves alone looks like static.
- Everything that moves comes back to where it stood, with calm between gusts. In calm air a tree draws its still
  picture, which the scene keeps from frame to frame; what moves without wind goes in the variety's `Air`.
- Mute a backdrop with `Sky.Lit` by its distance, so the tree keeps the strongest contrast in the picture.
- Never range over a map in drawing code; Go randomizes the order. Keep pixels in a slice.
- Round with `math.RoundToEven`, as the kit does.
- Key features to stages with `art.From`, `art.During`, `art.Since`, `art.Steps`, and `art.Lerp`, not raw ages.
- A shape option left at zero takes the kit's default. Pass `art.NoJitter` for no dither.
- Work in canvas units, 48 by 30, and let the canvas turn them into pixels at its scale.

## Change the art

1. Edit the variety's package under `bonsai/`.
2. Look at the result: `mise run sheets <variety>` writes PNG contact sheets of every stage, the reference day and
   lifetime trees, four scales, and the scenery from dawn to night to `artifacts/sheets`. To see it move, run
   `go run . render --variety <variety> --growth 0.9 --scenery --scale 3 --zoom 3 --format gif`.
3. Run `mise run test`. The conformance tests in `bonsai/bonsai_test.go` hold every variety to the same bar: each
   stage shows something new, pixels stay on the canvas and repeat exactly, a larger scale draws more detail, the tree
   grows with age, only wind moves it, varieties stay distinct, and each shows its signature color small.
4. Run `mise run docs:images` to redraw the README's pictures.

## Add a variety

1. Create `bonsai/<name>/`, with a `Variety()` that returns an `art.Variety`: a slug ID, a display name, an icon, the
   signature colors, and the functions that draw the tree, the air around it, and its backdrop. Start from the variety
   closest to the new one.
2. Add it to `bonsai.Varieties()` at its place in the switch order.
3. Run the conformance tests and look at the sheets.
4. Add it to the `docs:images` task, the row of trees in `README.md`, and the `--variety` row in
   `docs/integrations.md`.

## Add a harness

1. Add `internal/usage/<harness>.go`. For JSONL logs, write a function that finds the files and a `lineParser` that
   turns a line into an `event`; the tailer reads only new lines. For a SQLite database, write the function and a
   `table`, whose query selects a mark and a JSON record for each row past the last mark, as `goose.go` does. For any
   other store, implement `reader`. Choose the event key so that a retried, resumed, forked, or copied call keeps its
   key. The ledger counts each key once, at its largest count.
2. Add it to `usage.New`. The order there is the order `doctor` reports.
3. Add a fixture test to `internal/usage/usage_test.go`, and a seed line to `FuzzParsers`.
4. Add it to the table in `docs/harnesses.md`, its name to the list in `README.md`, and its environment variables to
   `docs/integrations.md`.

A harness that does not keep local logs reports through the event feed instead; it needs no code here.

## Leave It Current

The repository holds current contracts: the code, the tests that defend it, and the docs that explain it. Git holds
history. Apart from the documented contracts in `docs/integrations.md`, the project makes no compatibility promise:
no shims, aliases, deprecations, dual code paths, format migrations, or version-numbered names.

- Supersede rather than accumulate. Rename in place, replace a format, and delete the old reader with its fixtures
  and tests in the same change.
- A change that makes something obsolete removes it: functions and exports nothing calls, config keys nothing reads,
  tests of retired behavior, and docs that describe it.
- Shipped code has no test-only branches, alternate rules, or test-only diagnostic surfaces. A seam that production
  also uses, such as `cli.App` or `pane.Terminal`, is fine.
- Proof lives in the gate. Back each lasting claim with a test in `standards:check`. A one-off diagnostic leaves with
  the question it answered, and its result goes in the commit message.
- Keep task notes in `.scratch/` and run output in `artifacts/`. Both stay untracked. Do not commit briefs, plans,
  handoffs, research, reports, or dated audits.
- `mise run hygiene` enforces the mechanical part and prints the tree's size by category. Explain growth that the
  change does not account for.

## Principles

- Complexity is the enemy; see [grugbrain.dev](https://grugbrain.dev/). Prefer boring, obvious code with local state,
  explicit side effects, and direct data flow. Small duplication beats premature indirection.
- Build deep modules with small interfaces. Change a feature's behavior, state, and tests together.
- Respect Chesterton fences. Understand why code exists before deleting or replacing it.
- Name things for what they do in the domain, in `CONTEXT.md` vocabulary.
- Comments explain a current invariant, a non-obvious algorithm, a trust boundary, or a public interface.
- Optimize only what a measurement shows matters. `mise run go:bench` measures drawing and reading usage.

## Go

- Prefer concrete types and direct calls. Define small interfaces where a consumer needs substitution.
- Pass dependencies explicitly. Keep I/O at boundaries; avoid mutable package state and hidden initialization.
- Take `context.Context` first for cancellable operations. Every goroutine needs an owner, a stopping condition, and a
  way for its owner to wait for it.
- Return errors with useful operation context, wrapped for `errors.Is` and `errors.As`, and handle each once.
- Keep resource cleanup next to acquisition. Check errors from writes and closes when they can affect correctness.
- The project's Go dialect rejects two features the compiler accepts. `boringlint/noiterator` rejects
  range-over-function iterators: `iter` imports, the construct, and iterator-shaped declarations.
  `boringlint/nogenericmethod` rejects generic methods, declared or selected from a dependency. Methods on generic types
  that use only the receiver's type parameters, and package-level generic functions, stay allowed. Materialize an
  iterator a dependency returns at the call boundary, for example with `slices.Collect`.
- Read `.golangci.yml` for the enforced diagnostics. Fix the cause before adding a specific, reasoned `nolint`.
- Test observable behavior with table-driven cases where inputs are peers. Prefer real boundaries, such as temporary
  folders, and narrow fakes. Fuzz parsers of untrusted input.
- Code for one system goes in a file with a build constraint, as in `internal/term` and `internal/state`. The gate
  also vets the Windows and macOS builds; `mise run go:vet:cross` runs that check alone.

## Documentation

- Docs explain current behavior and design constraints. Update the owning page when the contract changes. State each
  policy once and link to it elsewhere.
- Write in the present tense. Do not date text or narrate history.
- Follow the [Google developer documentation style guide](https://developers.google.com/style).

## Testing

- A test earns its place by defending behavior, an invariant, a failure mode, or a trust boundary that types and the
  gate do not already enforce.
- A meaningful assertion fails for a concrete production defect and stays valid through behavior-preserving
  refactors. For a bug, reproduce it with a failing test before the fix when practical.
- Test counts and coverage percentages are not goals. They measure the code that exists and cannot see a distinction
  the code never draws. For each fact an outcome depends on, test two cases that differ only in that fact.

## Git

- Commit to `main`; the project uses no branches or pull requests.
- Keep generated and local-only files out of commits.
- Follow [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/#specification). Keep the subject
  under 72 characters, imperative, lowercase, and without ending punctuation. Add a body only when it explains the
  problem, the reason, or a material consequence.

## Handoff

- Get an independent read-only agent review of the actual diff for non-trivial behavior and architecture changes.
  Verify material findings before acting on them.
- Report the checked revision, behavior proved, commands run and their results, skipped checks and why, remaining
  findings, and tree growth the change does not explain.
