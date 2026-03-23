# Contributing to PageIndex

Thank you for your interest in contributing to PageIndex. This guide covers development workflow, style, and review expectations.

> [!NOTE]
> Community standards: please read [CODE_OF_CONDUCT.md](../CODE_OF_CONDUCT.md) before participating. For security-sensitive issues, see [SECURITY.md](../SECURITY.md). For general help, see [SUPPORT.md](../SUPPORT.md).

## Table of contents

- [How to contribute](#how-to-contribute)
- [Development setup](#development-setup)
- [Build, test, and quality](#build-test-and-quality)
- [Code style](#code-style)
- [Commit messages](#commit-messages)
- [Documentation](#documentation)
- [Pull requests](#pull-requests)

## How to contribute

### Reporting bugs

- Use the GitHub issue tracker.
- Include a clear title, steps to reproduce, expected vs actual behavior.
- Note OS, Go version (`go version`), and relevant API keys / models (never paste secrets).

### Suggesting enhancements

- Open an issue describing the use case and proposed behavior.
- Link to related docs: [Getting started](getting-started.md), [API](api.md), [Architecture](architecture.md).

### Pull requests

1. Fork the repository and create a feature branch (`feature/short-description`).
2. Make focused changes; add or update tests where appropriate.
3. Run `make check` (or at least `make fmt`, `make vet`, `make test`).
4. Update user-facing documentation ([README.md](../README.md) and files under `docs/` as needed).
5. Open a PR with a clear description and references to issues.

## Development setup

| Requirement | Notes |
|-------------|--------|
| Go | **1.26.1+** (see `go.mod`) |
| Make | Used by the project `Makefile` |
| LLM API | `OPENAI_API_KEY` and/or `ANTHROPIC_API_KEY` for PDF / summarization / search paths |

Clone and verify:

```bash
git clone https://github.com/neurondb/PageIndex.git
cd PageIndex
go mod download
```

## Build, test, and quality

```bash
make build           # CLI binary -> bin/pageindex
make test            # all packages
make test-coverage   # coverage.out + coverage.html
make fmt             # go fmt / gofmt -s
make vet             # go vet ./...
make check           # fmt + vet + test
make build-all       # cross-compile binaries (linux/darwin/windows)
```

## Code style

- Run `gofmt` / `make fmt` before committing.
- Follow standard Go naming and package layout.
- Document exported symbols (see [API](api.md) and `pkg/pageindex/doc.go`).
- Prefer small, testable functions; keep `internal/` boundaries clear.

### File headers

Go sources in this repository use a standard file header (copyright and identification block). New files should follow the same pattern as existing `.go` files.

## Commit messages

**Never** add tool attribution trailers (for example `Made-with: Cursor`) or
`Co-authored-by: Cursor` lines to commit messages.

Enable the repo **commit-msg** hook once so accidental `Made-with:` lines are
removed automatically:

```bash
make install-git-hooks
```

This sets `core.hooksPath` to `scripts/git-hooks` for this clone only.

To refresh the **initial import** commit subject and body (and drop any stale
`Made-with:` line), from the branch tip:

```bash
git commit --amend -F scripts/git-initial-commit-message.txt
```

Use only when rewriting unpublished history.

Conventional commit prefixes help changelog and review:

| Prefix | Use |
|--------|-----|
| `feat:` | New feature |
| `fix:` | Bug fix |
| `docs:` | Documentation only |
| `test:` | Tests |
| `refactor:` | Behavior-preserving refactor |
| `chore:` | Tooling, deps, misc |

## Documentation

- User-facing changes: update [README.md](../README.md) and the relevant `docs/*.md` file.
- Release notes: update [CHANGELOG.md](../CHANGELOG.md) under the appropriate version.
- Deep dives: prefer `docs/architecture.md` or `docs/api.md` over duplicating long sections in the README.

## Pull requests

- Keep PRs reviewable in size.
- Ensure CI-relevant commands pass locally (`make check`).
- Respond to review feedback; maintainers may request tests or doc updates.

---

**Copyright © 2024–2026 [NeuronDB](https://neurondb.ai).** All rights reserved.
