# PageIndex

[![CI](https://github.com/neurondb/PageIndex/actions/workflows/ci.yml/badge.svg)](https://github.com/neurondb/PageIndex/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/neurondb/pageindex.svg)](https://pkg.go.dev/github.com/neurondb/pageindex/pkg/pageindex)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go)](https://go.dev/dl/)
[![NeuronDB](https://img.shields.io/badge/NeuronDB-neurondb.ai-111827)](https://neurondb.ai)

**PageIndex** is a **[NeuronDB](https://neurondb.ai)** library and CLI for **vectorless**, **reasoning-friendly** document structure: hierarchical indexing (table-of-contents style) from **PDF** and **Markdown**, with optional **LLM** help for TOC repair, summaries, descriptions, and **tree search**.

| | |
|---|---|
| **Repository** | [github.com/neurondb/PageIndex](https://github.com/neurondb/PageIndex) |
| **Go module** | `github.com/neurondb/pageindex` (import this path in code) |
| **Scope** | Standalone repo and release cycle — not the NeuronDB database server |

Inspired by the [PageIndex](https://github.com/VectifyAI/PageIndex) line of work.

---

## Table of contents

- [Features](#features)
- [Requirements](#requirements)
- [Install](#install)
- [Quick start](#quick-start)
- [Documentation](#documentation)
- [Ecosystem](#ecosystem)
- [Configuration](#configuration-summary)
- [Architecture](#architecture-overview)
- [Development](#development)
- [Contributing & community](#contributing--community)
- [License](#license)

---

## Features

- **PDF** — Text extraction (MuPDF via [go-fitz](https://github.com/gen2brain/go-fitz)), TOC detection, verification/repair, hierarchical tree
- **Markdown** — Heading-based tree, optional **thinning** for large docs
- **LLM** — OpenAI and Anthropic via a unified client with retries
- **Token counting** — [tiktoken-go](https://github.com/pkoukk/tiktoken-go) for budgets and thinning
- **Tree search** — `TreeSearch` / `TreeSearchWithPreference` over the built structure
- **CLI** — `pageindex` binary for batch JSON export
- **Public API** — Stable surface in [`pkg/pageindex`](pkg/pageindex); implementation in `internal/*`

---

## Requirements

| | |
|---|---|
| **Go** | **1.26.1+** ([`go.mod`](go.mod)) |
| **LLM features** | `OPENAI_API_KEY` and/or `ANTHROPIC_API_KEY` (provider inferred from model id) |
| **MuPDF (runtime)** | Default PDF path loads MuPDF. With **`-tags=nocgo`** (e.g. shared-library / c-shared builds), **`libmupdf.so`** must be available at runtime (`LD_LIBRARY_PATH` or system loader path). |

---

## Install

### As a Go module (recommended for apps)

```bash
go get github.com/neurondb/pageindex@latest
```

```go
import "github.com/neurondb/pageindex/pkg/pageindex"
```

### CLI from source

```bash
go install github.com/neurondb/pageindex/cmd/pageindex@latest
```

### Clone and build locally

```bash
git clone https://github.com/neurondb/PageIndex.git
cd PageIndex
make build
# binary: ./bin/pageindex
```

Prebuilt CLI binaries may be attached to [GitHub Releases](https://github.com/neurondb/PageIndex/releases) when published.

---

## Quick start

### CLI

```bash
export OPENAI_API_KEY="your-key"
./bin/pageindex --pdf_path ./document.pdf \
  --model gpt-4o-2024-11-20 \
  --toc-check-pages 20 \
  --if-add-node-summary yes \
  --output-dir ./results
```

Output: `results/<name>_structure.json`.

### Library

```go
doc, err := pageindex.BuildFromPDF("report.pdf",
    pageindex.WithModel("gpt-4o-2024-11-20"),
    pageindex.WithAddNodeSummary(true),
)
```

More examples: [docs/examples.md](docs/examples.md) and [examples/](examples/).

---

## Documentation

| Doc | Description |
|-----|-------------|
| [docs/getting-started.md](docs/getting-started.md) | Prerequisites, install, first run |
| [docs/configuration.md](docs/configuration.md) | Defaults, options, env vars, YAML |
| [docs/api.md](docs/api.md) | Public Go API |
| [docs/architecture.md](docs/architecture.md) | Packages, data flow |
| [docs/examples.md](docs/examples.md) | Patterns and recipes |
| [docs/contributing.md](docs/contributing.md) | PRs and dev workflow |

**Also:** [CHANGELOG.md](CHANGELOG.md) · [SUPPORT.md](SUPPORT.md) · [SECURITY.md](SECURITY.md) · [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) · [LICENSE](LICENSE)

---

## Ecosystem

| Project | Role |
|---------|------|
| **[pg_pageindex](https://github.com/neurondb/pg_pageindex)** | PostgreSQL extension calling this library via a Go c-shared bridge (SQL functions for build, tree search, helpers). |

---

## Configuration (summary)

- **Library:** defaults from `internal/config`, overridden by **`pageindex.With*`** options — see [docs/configuration.md](docs/configuration.md).
- **CLI:** flags override defaults for that run — see [cmd/pageindex/main.go](cmd/pageindex/main.go).

---

## Architecture overview

```mermaid
flowchart TB
  subgraph clients [Clients]
    CLI[CLI_cmd_pageindex]
    APP[Your_Go_app]
  end

  subgraph public [Public_API]
    PKG[pkg_pageindex]
  end

  subgraph internal [Internal]
    CFG[config]
    PDF[pdf]
    MD[markdown]
    TOC[toc]
    TOK[tokenizer]
    LLM[llm]
  end

  CLI --> PKG
  APP --> PKG
  PKG --> CFG
  PKG --> PDF
  PKG --> MD
  PKG --> TOC
  PKG --> TOK
  PKG --> LLM
```

Details: [docs/architecture.md](docs/architecture.md).

---

## Development

```bash
make build           # bin/pageindex
make test            # go test ./...
make test-coverage   # coverage.out + HTML
make fmt && make vet && make test
```

Optional: `make install-git-hooks` — strips accidental `Made-with:` lines from commit messages ([scripts/git-hooks/commit-msg](scripts/git-hooks/commit-msg)).

---

## Contributing & community

See **[CONTRIBUTING.md](CONTRIBUTING.md)** and **[docs/contributing.md](docs/contributing.md)**.  
**Support:** [SUPPORT.md](SUPPORT.md) · **Security:** [SECURITY.md](SECURITY.md) (no public issues for undisclosed vulnerabilities).

---

## License

This project is licensed under the **MIT License** — see [LICENSE](LICENSE).

---

**Copyright © 2024–2026 [NeuronDB](https://neurondb.ai).** All rights reserved.
