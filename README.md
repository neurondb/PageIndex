# PageIndex

[![CI](https://github.com/neurondb/PageIndex/actions/workflows/ci.yml/badge.svg)](https://github.com/neurondb/PageIndex/actions/workflows/ci.yml)
[![pkg.go.dev](https://pkg.go.dev/badge/github.com/neurondb/pageindex.svg)](https://pkg.go.dev/github.com/neurondb/pageindex/pkg/pageindex)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26.1+-00ADD8?logo=go&logoColor=white)](https://go.dev/dl/)
[![Release](https://img.shields.io/badge/release-1.0.0-555555.svg)](CHANGELOG.md)

Go library and command-line tool that turns **PDF** and **Markdown** files into a **hierarchical document tree** (outline / TOC semantics). Structure is derived from layout and headings; optional **LLM** calls refine the TOC, attach summaries, and power **tree-scoped search**. No vector index and no embedding step—useful when you want an interpretable skeleton of the document rather than chunk-and-embed RAG. The project name reflects the same structural-indexing idea explored in other open work; this repository is maintained on its own schedule with a distinct Go API.[^lineage]

| | |
|:---|:---|
| **Module** | [`github.com/neurondb/pageindex`](https://github.com/neurondb/pageindex) · see [`go.mod`](go.mod) |
| **Source** | [`github.com/neurondb/PageIndex`](https://github.com/neurondb/PageIndex) |
| **CLI** | `pageindex` → JSON tree on disk ([`cmd/pageindex`](cmd/pageindex)) |
| **Stable API** | `BuildFromPDF`, `BuildFromMarkdown`, `Document`, `Node`, `With*`, `TreeSearch*` ([details](docs/api.md)) |

---

### Contents

- [Capabilities](#capabilities)
- [Requirements](#requirements)
- [Install](#install)
- [Usage](#usage)
- [Configuration](#configuration)
- [Repository layout](#repository-layout)
- [Data flow](#data-flow)
- [Documentation](#documentation)
- [Development](#development)
- [Contributing](#contributing)
- [License](#license)

---

## Capabilities

| Area | Behavior |
|:-----|:-----------|
| **PDF** | Text via [go-fitz](https://github.com/gen2brain/go-fitz) (MuPDF). TOC detection, verification/repair, tree assembly. |
| **Markdown** | Heading hierarchy; optional **thinning** for very large trees (token-aware). |
| **LLM** | OpenAI and Anthropic clients with retries; model chosen per call / config. |
| **Tokens** | [tiktoken-go](https://github.com/pkoukk/tiktoken-go) for budgets and thinning thresholds. |
| **Search** | `TreeSearch`, `TreeSearchWithPreference` run over an already-built `Document`. |
| **Output** | `Document` / JSON serialization; CLI writes `*_structure.json` under `--output-dir`. |

> [!NOTE]
> Semantic versioning applies to the symbols listed in [`docs/api.md`](docs/api.md) and [`pkg/pageindex/doc.go`](pkg/pageindex/doc.go). Prefer the package entrypoints over lower-level builders unless you need them.

---

## Requirements

| Prerequisite | Detail |
|:-------------|:-------|
| **Go** | **1.26.1+** (toolchain in [`go.mod`](go.mod)). |
| **LLM** | Set `OPENAI_API_KEY` and/or `ANTHROPIC_API_KEY` when using models; provider is inferred from the model id. |
| **MuPDF at runtime** | Default builds link MuPDF for PDF I/O. |

> [!IMPORTANT]
> Builds with **`-tags=nocgo`** (e.g. some shared-library / c-shared workflows) expect **`libmupdf.so`** on the loader path (`LD_LIBRARY_PATH` or system dirs). Without it, PDF paths fail at runtime even if the binary links.

---

## Install

**As a dependency**

```bash
go get github.com/neurondb/pageindex@latest
```

```go
import "github.com/neurondb/pageindex/pkg/pageindex"
```

**CLI (install from module)**

```bash
go install github.com/neurondb/pageindex/cmd/pageindex@latest
```

**From a git clone**

```bash
git clone https://github.com/neurondb/PageIndex.git
cd PageIndex
make build   # ./bin/pageindex
```

<details>
<summary>Version string</summary>

The library exposes [`pageindex.Version`](pkg/pageindex/version.go). The binary prints it with `-version`.

```bash
./bin/pageindex -version
```

</details>

Release artifacts (when published): [Releases](https://github.com/neurondb/PageIndex/releases).

---

## Usage

**CLI** — one of `--pdf_path` or `--md_path`; optional flags mirror common `With*` options (see [`cmd/pageindex/main.go`](cmd/pageindex/main.go)).

```bash
export OPENAI_API_KEY="…"
./bin/pageindex \
  --pdf_path ./report.pdf \
  --model gpt-4o-2024-11-20 \
  --toc-check-pages 20 \
  --if-add-node-summary yes \
  --output-dir ./results
```

Writes `results/<stem>_structure.json`.

**Library**

```go
doc, err := pageindex.BuildFromPDF("report.pdf",
	pageindex.WithModel("gpt-4o-2024-11-20"),
	pageindex.WithAddNodeSummary(true),
)
if err != nil {
	// handle: I/O, PDF, TOC, LLM, config
}
_ = doc.Structure // root nodes
```

Further patterns: [`docs/examples.md`](docs/examples.md), [`examples/`](examples/).

---

## Configuration

| Layer | Mechanism |
|:------|:----------|
| **Library** | Functional options (`pageindex.With…`) override defaults loaded from env (`PAGEINDEX_*`) and optional YAML; see [`docs/configuration.md`](docs/configuration.md). |
| **CLI** | Flags apply per invocation; same semantics as the high-level options. |

---

## Repository layout

| Path | Role |
|:-----|:-----|
| [`pkg/pageindex`](pkg/pageindex) | Public API and types |
| [`internal/pdf`](internal/pdf), [`internal/markdown`](internal/markdown), [`internal/toc`](internal/toc) | Parsers and TOC logic |
| [`internal/llm`](internal/llm) | Provider clients |
| [`internal/config`](internal/config) | Defaults and config load |
| [`cmd/pageindex`](cmd/pageindex) | CLI entrypoint |
| [`docs/`](docs/) | Long-form guides |

---

## Data flow

```mermaid
flowchart LR
  subgraph in["Input"]
    P[PDF file]
    M[Markdown file]
  end

  subgraph api["pkg/pageindex"]
    E[BuildFromPDF / BuildFromMarkdown]
  end

  subgraph core["Processing"]
    CFG[config]
    PDF[pdf + toc]
    MD[markdown]
    TOK[tokenizer]
    LLM[llm]
  end

  subgraph out["Output"]
    D[Document tree]
    J[JSON / files]
  end

  P --> E
  M --> E
  E --> CFG
  E --> PDF
  E --> MD
  E --> TOK
  E --> LLM
  E --> D
  D --> J
```

Narrative breakdown: [`docs/architecture.md`](docs/architecture.md).

---

## Documentation

| Document | Purpose |
|:---------|:--------|
| [Getting started](docs/getting-started.md) | Environment, first build, first run |
| [Configuration](docs/configuration.md) | Env vars, YAML, option reference |
| [API reference](docs/api.md) | Exported symbols and stability |
| [Architecture](docs/architecture.md) | Package boundaries and pipelines |
| [Examples](docs/examples.md) | Recipes |
| [Contributing](docs/contributing.md) | PR workflow |

Meta: [CHANGELOG](CHANGELOG.md) · [Support](SUPPORT.md) · [Security](SECURITY.md) · [Code of conduct](CODE_OF_CONDUCT.md)

---

## Development

```bash
make build          # ./bin/pageindex
make test           # go test ./...
make test-coverage  # coverage.out + HTML report
make fmt && make vet && make test
```

Optional: `make install-git-hooks` registers [`scripts/git-hooks/commit-msg`](scripts/git-hooks/commit-msg) (strips accidental `Made-with:` trailer lines).

---

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) and [docs/contributing.md](docs/contributing.md). Security-sensitive reports belong in [SECURITY.md](SECURITY.md), not public issues.

---

## License

Distributed under the [MIT License](LICENSE).

---

**Copyright © 2024–2026 PageIndex contributors.**

[^lineage]: Example lineage: [VectifyAI/PageIndex](https://github.com/VectifyAI/PageIndex). Not affiliated; implementation and versioning here are independent.
