# PageIndex architecture

This document describes the layout of the **PageIndex** codebase: CLI, public Go
API (`pkg/pageindex`), and `internal/*` packages.  PageIndex is a **NeuronDB**
product shipped as a **standalone repository**; it is not the NeuronDB database
server or an in-core extension.  In Go terms the code is published as the
**module** `github.com/neurondb/pageindex` (`go.mod`).

## Table of contents

- [Goals](#goals)
- [Repository layout](#repository-layout)
- [High-level system view](#high-level-system-view)
- [Build pipeline (conceptual)](#build-pipeline-conceptual)
- [Internal packages](#internal-packages)
- [Dependencies](#dependencies)

## Goals

- **Vectorless structure**: Build a hierarchical document tree (TOC / headings) without embeddings.
- **Optional LLM**: TOC repair, summaries, descriptions, and tree search use pluggable LLM clients.
- **Clear boundaries**: `pkg/pageindex` is the stable surface; `internal/*` is implementation detail.

## Repository layout

| Path | Responsibility |
|------|----------------|
| [`cmd/pageindex/`](../cmd/pageindex) | CLI: flags, file validation, JSON output |
| [`pkg/pageindex/`](../pkg/pageindex) | Public API: `BuildFromPDF`, `BuildFromMarkdown`, `TreeSearch`, types, options |
| [`internal/config/`](../internal/config) | Defaults, env key mapping, optional YAML loading helpers |
| [`internal/pdf/`](../internal/pdf) | PDF text extraction / page helpers |
| [`internal/markdown/`](../internal/markdown) | Markdown parsing and structure extraction |
| [`internal/toc/`](../internal/toc) | TOC detection, transformation, verification |
| [`internal/tree/`](../internal/tree) | Tree utilities used during build |
| [`internal/tokenizer/`](../internal/tokenizer) | Token counting (tiktoken-go) |
| [`internal/llm/`](../internal/llm) | LLM client abstraction (OpenAI, Anthropic) and retries |
| [`internal/logger/`](../internal/logger) | Structured / JSON logging helpers |
| [`examples/`](../examples) | Small programs demonstrating the API |

## High-level system view

```mermaid
flowchart LR
  subgraph entrypoints [Entrypoints]
    CLI[cmd_pageindex]
    LIB[pkg_pageindex]
  end

  subgraph core [Core]
    B[Builder]
    CFG[internal_config]
  end

  subgraph io [Input]
    PDF[PDF_file]
    MD[Markdown_file]
  end

  subgraph engines [Engines]
    PDFE[internal_pdf]
    MDE[internal_markdown]
    TOC[internal_toc]
    TOK[internal_tokenizer]
  end

  subgraph ai [Optional_LLM]
    LLM[internal_llm]
  end

  CLI --> LIB
  LIB --> B
  B --> CFG
  B --> PDFE
  B --> MDE
  B --> TOC
  B --> TOK
  TOC --> LLM
  B --> LLM
  PDF --> PDFE
  MD --> MDE
```

## Build pipeline (conceptual)

### PDF

```mermaid
sequenceDiagram
  participant Caller
  participant API as pkg_pageindex
  participant Builder
  participant PDF as internal_pdf
  participant TOC as internal_toc
  participant LLM as internal_llm

  Caller->>API: BuildFromPDF path opts
  API->>Builder: NewBuilder cfg
  Builder->>PDF: Open or extract text pages
  Builder->>TOC: Detect or infer structure
  TOC->>LLM: Optional repair or generation
  LLM-->>TOC: Structured hints
  TOC-->>Builder: Normalized TOC items
  Builder-->>API: Document
  API-->>Caller: Document error
```

### Markdown

```mermaid
sequenceDiagram
  participant Caller
  participant API as pkg_pageindex
  participant Builder
  participant MD as internal_markdown
  participant LLM as internal_llm

  Caller->>API: BuildFromMarkdown path opts
  API->>Builder: NewBuilder cfg
  Builder->>MD: Parse headings and content
  MD-->>Builder: Node candidates
  opt Summaries or description
    Builder->>LLM: Completion requests
    LLM-->>Builder: Text fields
  end
  Builder-->>API: Document
  API-->>Caller: Document error
```

### Tree search

`TreeSearch` serializes the current `Structure` to JSON inside a prompt, asks the model for relevant `node_id` values, then resolves IDs to `*Node` in memory (see [`search.go`](../pkg/pageindex/search.go)).

## Internal packages

| Package | Role |
|---------|------|
| `internal/config` | Default model and limits; maps `PAGEINDEX_*` env names for `Loader` (see [configuration.md](configuration.md)) |
| `internal/pdf` | PDF backend selection (e.g. PyPDF2-compatible path naming in config) |
| `internal/toc` | TOC finding, extraction, verification, meta-processing |
| `internal/markdown` | Heading tree, thinning hooks |
| `internal/tree` | Structure post-processing helpers |
| `internal/tokenizer` | Token estimates for splitting / thinning |
| `internal/llm` | Provider selection by model string, retries, request/response handling |
| `internal/logger` | Logging for long-running or diagnostic flows |

## Dependencies

Key Go modules (see `go.mod`):

- `github.com/gen2brain/go-fitz` — PDF rendering / text via MuPDF
- `github.com/pkoukk/tiktoken-go` — token counting
- `gopkg.in/yaml.v3` — YAML parsing for configuration loaders

---

## See also

- [API reference](api.md) · [Configuration](configuration.md) · [Getting started](getting-started.md)

---

**Copyright © 2024–2026 [NeuronDB](https://neurondb.ai).** All rights reserved.
