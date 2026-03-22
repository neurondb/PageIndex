# Configuration

PageIndex combines **compile-time defaults** with **per-call functional options** (`With*` functions). This page lists every knob and how it maps to JSON / env / YAML-oriented names used inside `internal/config`.

> [!IMPORTANT]
> **`BuildFromPDF` / `BuildFromMarkdown` do not automatically read `PAGEINDEX_*` environment variables or a `config.yaml` file.** They load defaults via `config.NewLoader().Load(nil)` and then apply your `pageindex.With*` options. Environment variable names below are honored when code uses `Loader.LoadFromEnv()` (for example in tests or a custom entrypoint inside this module).

## Table of contents

- [Precedence](#precedence)
- [Defaults](#defaults)
- [Functional options (public API)](#functional-options-public-api)
- [Environment variables (`internal/config`)](#environment-variables-internalconfig)
- [YAML (`internal/config`)](#yaml-internalconfig)
- [LLM environment](#llm-environment)

## Precedence

For the **documented public API** (`BuildFromPDF`, `BuildFromMarkdown`):

1. **Functional options** — highest priority (only specified fields are overridden).
2. **Built-in defaults** — from `internal/config/defaults.go`.

For a **custom** `config.Loader` inside this repository:

1. Start from `NewLoader()` defaults.
2. Optionally `LoadFromYAML(path)` then `LoadFromEnv()` (order up to your caller).
3. Pass merged `*config.Options` into `pageindex.NewBuilder`.

## Defaults

Defined in [`internal/config/defaults.go`](../internal/config/defaults.go):

| Key | Constant / default | Meaning |
|-----|-------------------|---------|
| `model` | `gpt-4o-2024-11-20` | Default LLM model id |
| `toc_check_page_num` | `20` | PDF: initial TOC search window (pages) |
| `max_page_num_each_node` | `10` | PDF: max pages grouped per node |
| `max_token_num_each_node` | `20000` | PDF: token budget per node |
| `if_add_node_id` | `true` | Generate `node_id` fields |
| `if_add_node_summary` | `true` | LLM summaries per node |
| `if_add_doc_description` | `false` | LLM document description |
| `if_add_node_text` | `false` | Attach full text to nodes |
| `pdf_parser` | `PyPDF2` | Parser backend label (see `internal/pdf`) |
| `if_thinning` | `false` | Markdown tree thinning |
| `min_token_threshold` | `5000` | Thinning threshold (tokens) |
| `summary_token_threshold` | `200` | Below this, text may be used as summary without LLM |

## Functional options (public API)

| Go option | Config key |
|-----------|------------|
| `WithModel` | `model` |
| `WithTOCCheckPages` | `toc_check_page_num` |
| `WithMaxPagesPerNode` | `max_page_num_each_node` |
| `WithMaxTokensPerNode` | `max_token_num_each_node` |
| `WithAddNodeID` | `if_add_node_id` |
| `WithAddNodeSummary` | `if_add_node_summary` |
| `WithAddDocDescription` | `if_add_doc_description` |
| `WithAddNodeText` | `if_add_node_text` |
| `WithThinning` | `if_thinning` |
| `WithMinTokenThreshold` | `min_token_threshold` |
| `WithSummaryTokenThreshold` | `summary_token_threshold` |

There is **no** exported `WithPDFParser` today; change `pdf_parser` only via custom `config.Options` when using `NewBuilder` inside this module.

## Environment variables (`internal/config`)

Mapped in [`internal/config/config.go`](../internal/config/config.go) (`LoadFromEnv`):

| Variable | Config key |
|----------|------------|
| `PAGEINDEX_MODEL` | `model` |
| `PAGEINDEX_TOC_CHECK_PAGE_NUM` | `toc_check_page_num` |
| `PAGEINDEX_MAX_PAGE_NUM_EACH_NODE` | `max_page_num_each_node` |
| `PAGEINDEX_MAX_TOKEN_NUM_EACH_NODE` | `max_token_num_each_node` |
| `PAGEINDEX_IF_ADD_NODE_ID` | `if_add_node_id` |
| `PAGEINDEX_IF_ADD_NODE_SUMMARY` | `if_add_node_summary` |
| `PAGEINDEX_IF_ADD_DOC_DESCRIPTION` | `if_add_doc_description` |
| `PAGEINDEX_IF_ADD_NODE_TEXT` | `if_add_node_text` |
| `PAGEINDEX_PDF_PARSER` | `pdf_parser` |
| `PAGEINDEX_IF_THINNING` | `if_thinning` |
| `PAGEINDEX_MIN_TOKEN_THRESHOLD` | `min_token_threshold` |
| `PAGEINDEX_SUMMARY_TOKEN_THRESHOLD` | `summary_token_threshold` |

Boolean-like strings accept `yes`, `true`, `1` (case-insensitive) per loader logic.

## YAML (`internal/config`)

Example `config.yaml` (schema matches keys above):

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

Load with `Loader.LoadFromYAML("config.yaml")` before `Load(nil)` when building custom tooling **inside** this module.

## LLM environment

Provider clients read standard vendor variables, for example:

| Variable | Used for |
|----------|----------|
| `OPENAI_API_KEY` | OpenAI / GPT models |
| `ANTHROPIC_API_KEY` | Anthropic / Claude models |

See [`internal/llm/factory.go`](../internal/llm/factory.go) for selection logic.

---

## See also

- [Getting started](getting-started.md) · [API](api.md) · [CLI source](../cmd/pageindex/main.go)

---

**Copyright © 2024–2026 [NeuronDB](https://neurondb.ai).** All rights reserved.
