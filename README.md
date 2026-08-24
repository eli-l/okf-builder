# okf-builder

A [Go toolchain](https://go.dev) for working with **OKF (Open Knowledge Format) v0.2** bundles — directories of markdown files with YAML frontmatter that capture knowledge (metadata, context, and curated insight around data and systems) in a form that is both human- and agent-friendly.

The four pre-compiled binaries (`okf-validate`, `okf-regenerate-index`, `okf-check-links`, `okf-migrate-v01-to-v02`) ship as an [Agent Skills](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/overview)-compatible package for [Claude Code](https://code.claude.com/docs/en/skills), the [OpenClaw](https://github.com/openclaw/openclaw) workspace, and any other Agent Skills runtime.

> 📖 OKF spec: [GoogleCloudPlatform/knowledge-catalog — `okf/SPEC.md`](https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md)

## For consumers of the skill

You probably want the published archive, not this repo:

```bash
gh release download v0.2.0-alpha --repo eli-l/okf-builder \
  --pattern 'okf-builder_*_linux_amd64.tar.gz'
```

Then untar and drop `okf-builder_<ver>_<os>_<arch>/` into your runtime's skills directory (for OpenClaw: `~/.openclaw/workspace/skills/`). The archive contains `SKILL.md` plus the four binaries in `scripts/`.

See the [release page](https://github.com/eli-l/okf-builder/releases) for the latest tag and download links.

## For contributors

This repo is the home of the Go source, the CI/release pipelines, the example bundle, and contributor documentation.

| If you want to… | Read |
|---|---|
| Understand how the code is organized | [`docs/architecture.md`](./docs/architecture.md) |
| Build and test locally | [`docs/building.md`](./docs/building.md) |
| Add a test, understand the test patterns | [`docs/testing.md`](./docs/testing.md) |
| Ship a release, tag a version | [`docs/release.md`](./docs/release.md) |
| Open a PR, follow the contribution conventions | [`docs/contributing.md`](./docs/contributing.md) |
| Hit a wall, debug a weird issue | [`docs/gotchas.md`](./docs/gotchas.md) |

`docs/` is itself an [OKF v0.2](https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md) bundle — it's validated by the same `okf-validate` binary the toolchain ships. Each doc is a typed concept with `generated`/`verified` frontmatter.

The quick version:

```bash
make                    # build all four binaries into build/
make test               # go test ./... from src/
./build/okf-validate examples/example-bundle   # sanity-check the sample bundle
```

## Repository layout (top-level)

```
okf-builder/
├── SKILL.md            # Skill consumer doc (shipped in the release archive)
├── README.md           # This file
├── LICENSE             # MIT
├── Makefile            # Local dev: build, test, vet, fmt, clean
├── docs/               # Contributor docs (an OKF bundle — see docs/index.md)
├── examples/example-bundle/   # v0.2-conformant sample for manual testing
├── src/                # Go module (cmd/ + internal/ + scripts/)
└── .github/workflows/  # ci.yml + release.yml
```

## License

MIT — see [`LICENSE`](./LICENSE).
