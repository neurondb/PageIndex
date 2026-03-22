# PageIndex Go API reference

This document describes the stable, exported API of [`github.com/neurondb/pageindex`](https://github.com/neurondb/pageindex) (`pkg/pageindex`).

> [!TIP]
> Package overview and stability notes also appear in Go doc comments in [`pkg/pageindex/doc.go`](../pkg/pageindex/doc.go).

## Table of contents

- [Stability](#stability)
- [Core entrypoints](#core-entrypoints)
- [Functional options](#functional-options)
- [Types](#types)
- [Tree search](#tree-search)
- [Advanced: Builder](#advanced-builder)
- [Working with the tree](#working-with-the-tree)
- [Errors and LLM usage](#errors-and-llm-usage)

## Stability

The following are treated as **stable** for semantic versioning purposes (see `doc.go`):

| Symbol | Role |
|--------|------|
| `BuildFromPDF`, `BuildFromMarkdown` | Build a `Document` from a file |
| `Document`, `Node` | Result model |
| `Option`, `Options`, `With*` | Configuration via functional options |
| `TreeSearch`, `TreeSearchWithPreference` | LLM-assisted retrieval over the tree |
| `SearchOption`, `SearchOptions`, `WithSearchModel`, `WithMaxNodes` | Search configuration |

Other exported symbols (for example `Builder`, `NewBuilder`) may evolve more freely; prefer the entrypoint functions when possible.

## Core entrypoints

### `BuildFromPDF`

```go
func BuildFromPDF(path string, opts ...Option) (*Document, error)
```

Processes a PDF at `path`: detects or infers structure (table of contents), builds a hierarchical tree, and optionally adds node IDs, per-node summaries, full node text, and a document-level description using an LLM when those features are enabled.

**Parameters**

| Name | Type | Description |
|------|------|-------------|
| `path` | `string` | Filesystem path to a `.pdf` file |
| `opts` | `...Option` | Functional options (see below); override defaults |

**Returns**

- `*Document` on success.
- `error` on I/O, PDF parse, TOC/LLM, or configuration failures.

### `BuildFromMarkdown`

```go
func BuildFromMarkdown(path string, opts ...Option) (*Document, error)
```

Processes Markdown: headings define hierarchy. Supports optional tree thinning and optional LLM summaries/description when enabled.

**Parameters**

| Name | Type | Description |
|------|------|-------------|
| `path` | `string` | Path to `.md` / `.markdown` |
| `opts` | `...Option` | Functional options |

**Returns**

- `*Document` on success, or `error`.

<details>
<summary>Minimal examples</summary>

```go
doc, err := pageindex.BuildFromPDF("report.pdf",
    pageindex.WithModel("gpt-4o-2024-11-20"),
    pageindex.WithTOCCheckPages(20),
    pageindex.WithAddNodeSummary(true),
)
```

```go
doc, err := pageindex.BuildFromMarkdown("guide.md",
    pageindex.WithAddNodeID(true),
    pageindex.WithAddNodeSummary(false),
)
```

</details>

## Functional options

`Option` is `func(*Options)`. Apply zero or more `With*` functions after the path argument.

| Constructor | Field | Purpose |
|-------------|-------|---------|
| `WithModel(string)` | `Model` | LLM model id (drives provider selection in `internal/llm`) |
| `WithTOCCheckPages(int)` | `TOCCheckPageNum` | Pages scanned for TOC (PDF) |
| `WithMaxPagesPerNode(int)` | `MaxPageNumEachNode` | Page budget per node (PDF) |
| `WithMaxTokensPerNode(int)` | `MaxTokenNumEachNode` | Token budget per node (PDF) |
| `WithAddNodeID(bool)` | `IfAddNodeID` | Assign stable node IDs |
| `WithAddNodeSummary(bool)` | `IfAddNodeSummary` | LLM summaries per node |
| `WithAddDocDescription(bool)` | `IfAddDocDescription` | LLM document description |
| `WithAddNodeText(bool)` | `IfAddNodeText` | Attach full text spans to nodes |
| `WithThinning(bool)` | `IfThinning` | Markdown tree thinning |
| `WithMinTokenThreshold(int)` | `MinTokenThreshold` | Thinning threshold (tokens) |
| `WithSummaryTokenThreshold(int)` | `SummaryTokenThreshold` | Below this, text may be reused as summary without an LLM call |

> [!NOTE]
> There is no exported `WithPDFParser` today; PDF backend selection uses package defaults (see [configuration.md](configuration.md)).

Default values for unspecified options come from `internal/config` defaults when `BuildFrom*` runs (see [configuration.md](configuration.md)).

## Types

### `Document`

```go
type Document struct {
    DocName        string  `json:"doc_name"`
    DocDescription string  `json:"doc_description,omitempty"`
    Structure      []*Node `json:"structure"`
}
```

### `Node`

```go
type Node struct {
    Title         string  `json:"title"`
    NodeID        string  `json:"node_id,omitempty"`
    StartIndex    int     `json:"start_index,omitempty"`
    EndIndex      int     `json:"end_index,omitempty"`
    Summary       string  `json:"summary,omitempty"`
    PrefixSummary string  `json:"prefix_summary,omitempty"`
    Text          string  `json:"text,omitempty"`
    LineNum       int     `json:"line_num,omitempty"`
    Nodes         []*Node `json:"nodes,omitempty"`
}
```

- For PDFs, `StartIndex` / `EndIndex` are **1-based** page ranges when present.
- For Markdown, `LineNum` may be set for heading-derived nodes.
- Children live in `Nodes` (recursive tree).

## Tree search

### `TreeSearch`

```go
func TreeSearch(doc *Document, query string, opts ...SearchOption) ([]*Node, error)
```

Sends a prompt to the configured LLM with a JSON serialization of `doc.Structure`, asks for the most relevant `node_id` values, resolves them to `*Node` pointers, and returns up to `MaxNodes` results (default **10**). Default search model: `gpt-4o-2024-11-20` unless overridden.

### `TreeSearchWithPreference`

```go
func TreeSearchWithPreference(doc *Document, query, preference string, opts ...SearchOption) ([]*Node, error)
```

Same as `TreeSearch`, but includes an extra **expert preference** string in the prompt (domain hints, section bias, etc.).

### Search options

| Constructor | Field | Default |
|-------------|-------|---------|
| `WithSearchModel(string)` | `Model` | `gpt-4o-2024-11-20` |
| `WithMaxNodes(int)` | `MaxNodes` | `10` |

## Advanced: Builder

```go
type Builder struct { /* ... */ }

func NewBuilder(cfg *config.Options) (*Builder, error)

func (b *Builder) BuildFromPDF(path string) (*Document, error)
func (b *Builder) BuildFromMarkdown(path string) (*Document, error)
```

`NewBuilder` accepts `*config.Options` from `internal/config`. This is useful **inside this module** or when you need the same builder configuration repeatedly. Most callers should use `BuildFromPDF` / `BuildFromMarkdown` instead.

> [!IMPORTANT]
> `internal/config` is not importable from external modules (Go `internal` rule). Third-party code should rely on `BuildFrom*` and functional options only.

## Working with the tree

Exported helpers like “flatten all nodes” may live in `internal/tree` and are **not** part of the stable public API. Typical patterns:

- Traverse `doc.Structure` recursively via `node.Nodes`.
- Serialize with `encoding/json` for storage or downstream RAG pipelines.
- Use `TreeSearch` / `TreeSearchWithPreference` for LLM-guided section picking.

## Errors and LLM usage

- PDF and most Markdown paths that call the LLM require a valid API key in the environment (e.g. `OPENAI_API_KEY` or `ANTHROPIC_API_KEY`) depending on model family.
- Markdown with summaries and descriptions disabled may avoid LLM calls where the implementation allows; behavior is documented in code paths inside `Builder`.
- Errors from the LLM client, JSON parsing, or file I/O are returned as standard Go `error` values; wrap with `%w` is used in several call sites for `errors.Unwrap` support.

---

## See also

- [Getting started](getting-started.md) · [Configuration](configuration.md) · [Examples](examples.md) · [Architecture](architecture.md)

---

**Copyright © 2024–2026 [NeuronDB](https://neurondb.ai).** All rights reserved.
