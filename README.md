# PageIndex

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26.1-00ADD8?logo=go)](https://go.dev/dl/)
[![Go Reference](https://pkg.go.dev/badge/github.com/neurondb/pageindex.svg)](https://pkg.go.dev/github.com/neurondb/pageindex/pkg/pageindex)
[![NeuronDB](https://img.shields.io/badge/NeuronDB-neurondb.ai-111827)](https://neurondb.ai)

**PageIndex** is a **[NeuronDB](https://neurondb.ai) product**: a Go **library and CLI** for **vectorless**, **reasoning-friendly** document structure—hierarchical indexing (table-of-contents style) from **PDF** and **Markdown**, with optional **LLM** assistance for TOC repair, summaries, descriptions, and **tree search**.

It is inspired by the [PageIndex](https://github.com/VectifyAI/PageIndex) line of work.  This repository is **standalone** (its own codebase and release cycle); it is **not** the NeuronDB database server, a PostgreSQL extension, or another in-tree **module** of the core NeuronDB product.  Use the Go import path **`github.com/neurondb/pageindex`** only for this library.

---

## Documentation

| Guide | Description |
|-------|-------------|
| [docs/getting-started.md](docs/getting-started.md) | Prerequisites, install, first PDF/Markdown run |
| [docs/configuration.md](docs/configuration.md) | Defaults, options, env var names, YAML schema |
| [docs/api.md](docs/api.md) | Public Go API (`pkg/pageindex`) |
| [docs/architecture.md](docs/architecture.md) | Codebase layout, data flow, internal packages |
| [docs/examples.md](docs/examples.md) | Patterns, CLI recipes, sample programs |
| [docs/contributing.md](docs/contributing.md) | Development workflow and PR guidelines |

**Also:** [CHANGELOG.md](CHANGELOG.md) · [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) · [SECURITY.md](SECURITY.md) · [LICENSE](LICENSE)

---

## Features

- [x] **PDF** — Text extraction, TOC detection, verification/repair, hierarchical tree
- [x] **Markdown** — Heading-based tree, optional **thinning** for large docs
- [x] **LLM** — OpenAI (GPT) and Anthropic (Claude) via unified client; retries
- [x] **Token counting** — tiktoken-go for budgets / thinning
- [x] **Tree search** — `TreeSearch` / `TreeSearchWithPreference` over the built structure
- [x] **CLI** — `pageindex` binary for batch JSON export
- [x] **Clean architecture** — `pkg/pageindex` public surface, `internal/*` implementation

---

## Quick start

### CLI

```bash
git clone https://github.com/neurondb/pageindex.git
cd pageindex
make build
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
import "github.com/neurondb/pageindex/pkg/pageindex"

doc, err := pageindex.BuildFromPDF("report.pdf",
    pageindex.WithModel("gpt-4o-2024-11-20"),
    pageindex.WithAddNodeSummary(true),
)
```

More samples: [docs/examples.md](docs/examples.md) and [examples/](examples/).

---

## Configuration (summary)

- **Public API:** defaults from `internal/config` + **`pageindex.With*`** functional options (see [docs/configuration.md](docs/configuration.md)).
- **CLI:** non-empty flags override defaults for that run; see [cmd/pageindex/main.go](cmd/pageindex/main.go).
- **LLM keys:** `OPENAI_API_KEY` / `ANTHROPIC_API_KEY` (provider depends on model name).

<details>
<summary>Example YAML keys (for custom loaders inside this module)</summary>

```yaml
model: "gpt-4o-2024-11-20"
toc_check_page_num: 20
max_page_num_each_node: 10
max_token_num_each_node: 20000
if_add_node_id: true
if_add_node_summary: true
if_add_doc_description: false
if_add_node_text: false
pdf_parser: "PyPDF2"
if_thinning: false
min_token_threshold: 5000
summary_token_threshold: 200
```

</details>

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

See [docs/architecture.md](docs/architecture.md) for sequence diagrams and package responsibilities.

---

## Development

```bash
make build          # bin/pageindex
make test           # go test ./...
make test-coverage  # coverage report
make fmt && make vet && make test
```

Contributors: [docs/contributing.md](docs/contributing.md).  Run `make install-git-hooks` to strip accidental `Made-with:` lines from commits.

---

## License

This project is licensed under the **MIT License** — see [LICENSE](LICENSE).

---

**Copyright © 2024–2026 [NeuronDB](https://neurondb.ai).** All rights reserved.
