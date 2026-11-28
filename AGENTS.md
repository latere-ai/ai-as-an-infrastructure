# AI as an Infrastructure

A technical book, written design-first. The spine is the lifecycle of
a capability, from compute to a deployed and governed behavior. See `README.md`
for the part list and `CONVENTIONS.md` for how chapters are written.

Released under latere.ai. The text (`en/`, `zh/`, `refs/`, `glossary.yml`) is
licensed CC BY-NC-SA 4.0 (`LICENSE-TEXT`); the code is MIT (`LICENSE`), and
every Go file carries the SPDX notice the license gate checks.

## Layout

- Content is markdown in two language trees: `en/<part>/NN-slug.qmd` and the `zh/` twin,
  with the same chapter paths and `{#sec-...}` labels under each. `en/book.yml`
  and `zh/book.yml` are the chapter/part manifests read by the custom reader.
- The site is a **custom React + Bun reader** in `app/`. It
  compiles the `.qmd` content (markdown, KaTeX math, citations from
  `refs/*.bib`, `@sec`/`@fig` cross-refs, graphviz, figure modules, callouts,
  runnable/viz) to static HTML in `_book/{en,zh}`. See `app/src/pipeline/`.

## Authoring philosophy

Read [`CONVENTIONS.md`](CONVENTIONS.md) before writing. A chapter starts from
something the reader already has, follows one concrete case, gives every rule
the failure it prevents, tells the history where it explains the design, and
leaves the reader able to say why the thing is built this way. Each idea has
one home chapter; other chapters point to it. The file also names the
patterns to cut: lists in place of explanation, rules without reasons,
definitions by negation, formulas that restate a sentence, coined labels, and
closing checklists. A chapter marks open debates in a "what's contested" box
and marks a choice forced by the layer beneath it with a "constraint arrow".
History comes from primary sources, code stays minimal and is cited as
`symbol, path`, and each chapter closes with Further reading.

Facts that age (model names, prices, scores, deadlines) live in dated
"As of <Month Year>" blocks. Change a block's month only when its claims were
checked against their sources that month, and move the chapter's date in
`app/src/data/review-dates.json` with it. `field/YYYY-MM` is the monthly
State of the Field page; a past edition is never revised.

## Build and verify

- `make dev` runs the reader dev server (`app/`, hot client rebuild).
- `make build` builds both languages into `_book/{en,zh}` (Bun SSG). `_book` is
  generated output, NOT committed (gitignored): it is compiled inside the Docker
  build and embedded into the Go server binary, so there is no vendored HTML.
- `make serve` builds `_book` then runs the production Go server (`main.go`),
  which embeds `_book` (`//go:embed`) and serves it on :8080. `make test` runs
  the server's routing-contract tests (redirects, canonicalization, caching).
- `make og` regenerates the English social-share cards into `app/static/og/`
  (Open Graph / Twitter cards, one 1200x630 PNG per chapter; on demand; slow,
  headless Chrome). These ARE committed (source assets); `make build` copies
  them into `_book/og/` and warns (does not fail) if a referenced card is
  missing. Re-run and commit after adding or retitling a chapter.
- The build is the test: `make build` must compile both books. CI (`book.yml`)
  runs the Bun build and its tests, then `go test`; a broken build is a broken
  commit.
- `cd app && bun test` checks structure, en/zh parity, rendering, runnable
  cells, citations, and links, not wording. Do not add tests that pin phrases,
  heading text, or sentence order; a prose edit should need no test edit.

## Writing conventions

- No em dashes. Use commas, periods, or colons. No filler, no intensifiers.
- The zh side is written from the meaning, not sentence by sentence, and
  follows the project glossary: code, symbols, math, URLs, and author names
  byte-verbatim.
- `python3 tools/prose-metrics.py [part]` prints per-chapter counts of the
  patterns CONVENTIONS.md names. It is a comparison aid, not a gate.

## Deploy

The book deploys to `aaai.latere.ai` as a single self-contained Go binary
(scratch image, the whole book embedded) behind the shared K8s ingress. The
multi-stage `Dockerfile` compiles `_book` from source and embeds it into the
binary; no vendored HTML. A push to `main` builds this image in the shared
bar (the image gate). A deploy is a version tag: `go tool lateregate release vX.Y.Z`
moves the `Unreleased` notes in `CHANGELOG.md` under the version, commits,
tags, and pushes; `release.yml` then builds the image, applies `deploy/prod/`
to the `latere` namespace, smokes the live book, and publishes the GitHub
release. `deploy/publish.sh` applies the same overlay by hand. The DNS record
for `aaai.latere.ai` and the marketing site's header link are managed outside
this repository.

## Commits

- Commit message style: `scope: lowercase description`.
- Commit often, one intended diff at a time. Work on `main` directly.
- If you didn't add a test, you didn't fix a bug. Every bug fix includes a
  reproducible test that fails without the fix and passes with it.
