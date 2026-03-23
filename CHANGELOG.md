# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html) where applicable.

## [Unreleased]

### Added

- [SUPPORT.md](SUPPORT.md) for questions, bugs, and ecosystem pointers (e.g. pg_pageindex).
- [`.github/ISSUE_TEMPLATE/config.yml`](.github/ISSUE_TEMPLATE/config.yml) with security advisory link.
- Dependabot updates for **GitHub Actions** as well as Go modules.
- [`.golangci.yml`](.golangci.yml) (govet-only; expand linters over time).
- [`.editorconfig`](.editorconfig) for consistent basic editor defaults.
- Documentation suite under `docs/` (`getting-started`, `configuration`, `api`, `architecture`, `examples`, `contributing`) with README cross-links.
- `make install-git-hooks` and `scripts/git-hooks/commit-msg` to strip `Made-with:` lines from commit messages (opt-in per clone).
- `scripts/git-initial-commit-message.txt` template for amending the initial import commit message.

### Changed

- **README:** table of contents, requirements (Go, MuPDF/`libmupdf`, API keys), `go install` / `go get` install paths, ecosystem table (PostgreSQL extension), CI badge, canonical repo URL [github.com/neurondb/PageIndex](https://github.com/neurondb/PageIndex).
- **CI:** single Go version aligned with `go.mod` (1.26.1), coverage artifact upload, optional Codecov (no failure without token), `golangci-lint-action` v6 with `latest` binary, explicit workflow permissions.
- **Issue templates:** `description` field for GitHub’s template picker; **SECURITY** advisory link uses `PageIndex` repo path.
- **docs/getting-started.md** / **docs/contributing.md:** clone URL and `cd PageIndex` after clone.

### Changed (earlier)

- Root `CONTRIBUTING.md` now points to the full guide in `docs/contributing.md`.
- README and architecture docs: state PageIndex as a **NeuronDB product** in a **standalone repository** (not the NeuronDB database server or in-core module); keep the Go **module** path `github.com/neurondb/pageindex` for this library only.
- Restore **NeuronDB** copyright and contact details across `LICENSE`, docs, `CODE_OF_CONDUCT.md`, and `SECURITY.md`.
- **CONTRIBUTING** / **docs/contributing.md:** link to [SUPPORT.md](SUPPORT.md).

## [1.0.0] - 2025-03-20

### Added

- Go implementation of PageIndex-style hierarchical indexing for PDF and Markdown.
- PDF pipeline with text extraction (MuPDF via go-fitz), TOC detection, extraction, and verification.
- Markdown pipeline with heading-based structure and optional tree thinning.
- LLM integration for OpenAI and Anthropic models with retry logic.
- Token counting via tiktoken-go.
- Public API: `BuildFromPDF`, `BuildFromMarkdown`, `TreeSearch`, `TreeSearchWithPreference`, functional options.
- CLI (`cmd/pageindex`) emitting JSON document trees.
- Example programs under `examples/`.
- Configuration defaults and `internal/config` loader (defaults, environment mapping, YAML helpers).

### Technical

- **Go:** 1.26.1+ (see `go.mod`).
- Module path: `github.com/neurondb/pageindex`.

---

**Copyright © 2024–2026 [NeuronDB](https://neurondb.ai).** All rights reserved.
