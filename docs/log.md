# Directory Update Log

## 2026-08-24

- **Authored `docs/` as an OKF v0.2 bundle** (`agent:dave`). Six concepts spanning Architecture, Process, and Reference types. Each concept has `generated` (by + at), `verified` (one entry), frontmatter `tags`, and (where applicable) a `sources` array pointing at the relevant external reference.
- **Replaced README.md with a contributor front page** that points into `docs/`. The repo is now the docs/ namespace; SKILL.md is the consumer doc (shipped in the archive); README.md is the repo entry point (not shipped).
- **No source changes.** This commit is docs-only.

## 2026-08-24

- **Restructured build artifact layout** (`agent:dave`). The build pipeline now stages everything into `dist/` and packs it flat.
  - **`dist/` is now committed in part**: `dist/scripts/legacy/` (deprecated bash validators) is checked in; `dist/scripts/okf-*` (per-platform Go binaries) are gitignored.
  - **`src/scripts/legacy/` moved to `dist/scripts/legacy/`**: the bash scripts are no longer Go source-adjacent; they live next to the binaries they parallel because that's where the archive stages them.
  - **`src/scripts/build-archive.sh`**: builds into `dist/scripts/`, copies `SKILL.md` to `dist/`, and packs `(cd dist && tar -czf ../<name>.tar.gz .)` for a flat archive.
  - **Makefile**: `BIN_DIR=build` → `DIST=dist`; targets now write to `dist/scripts/`. `make clean` removes only the built binaries (`dist/scripts/okf-*`), preserving `dist/scripts/legacy/`.
  - **`release.yml`**: cross-compile step outputs to `dist/scripts/`; pack step uses the same flat-from-dist flow as the local script.
  - **Archive layout**: now flat (`SKILL.md` + `scripts/...` at the root of the archive) instead of nested under `okf-builder_<ver>_<os>_<arch>/`.
- **Updated `.gitignore`**: dropped the `dist/`, `build/`, `out/` blanket ignores; added `dist/scripts/okf-*` so only the per-platform binaries are kept out.
- **Updated docs**: `docs/architecture.md` (top-level layout shows `dist/`), `docs/building.md` (Makefile targets now `dist/scripts/`), `docs/release.md` (flat archive + the source-mapping table).
- **No source code changes** to `src/cmd/` or `src/internal/`. No spec changes. Pure build-pipeline + docs.

## 2026-08-24

- **Updated README.md to document `dist/`** (`agent:dave`).
  - Quick-version snippet: `./build/okf-validate` → `./dist/scripts/okf-validate`; build target note `build/` → `dist/scripts/`.
  - Repository layout tree now shows `dist/` with per-subdir status (tracked vs. gitignored).
  - `src/` subtree expanded so readers see `cmd/`, `internal/`, `scripts/` instead of one opaque line.
  - Consumer install instructions rewritten: archive is flat (`SKILL.md` + `scripts/` at root), so the right command is `tar -xzf <tarball> -C ~/.openclaw/workspace/skills/okf-builder`. Removed the obsolete 'drop okf-builder_<ver>_<os>_<arch>/ into skills dir' wording.
  - Added 'Why is dist/ partly tracked?' callout below the layout tree so readers don't get confused by the mixed committed/gitignored state.
- **No source changes, no release republish** — README is not shipped in the archive.

## 2026-08-24

- **Repositioned README + GitHub About as 'skill for authoring/validating docs'** (`agent:dave`).
  - New GitHub About: 'Agent Skills toolchain for OKF (Open Knowledge Format) knowledge catalogs — author, validate, and migrate bundles of markdown + YAML frontmatter that humans and agents can both read. Ships as a skill for Claude Code and OpenClaw.' — drops the v0.1 version reference (was stale; we ship v0.2) and the 'Claude API' runtime claim (not in our README).
  - README intro now leads with what OKF is and what this skill does for it (author/validate/migrate/read catalogs), not 'Go toolchain for v0.2'.
  - Spec version moved out of the lead and into a dedicated 'Spec compatibility: OKF v0.2' callout below the intro — visible but not in the headline.
- **No source changes, no release republish** — README and About are not shipped in the archive (which contains only SKILL.md + scripts/).
