# PageIndex examples

Patterns for using PageIndex from Go and from the CLI. Authoritative sample programs live under [`examples/`](../examples/).

## Table of contents

- [Repository examples](#repository-examples)
- [Serialize `Document` to JSON](#serialize-document-to-json)
- [PDF with summaries](#pdf-with-summaries)
- [Markdown with thinning](#markdown-with-thinning)
- [Tree search](#tree-search)
- [CLI recipes](#cli-recipes)
- [Error handling](#error-handling)

## Repository examples

| Directory | Run | Purpose |
|-----------|-----|---------|
| [`examples/simple`](../examples/simple) | `go run . <file.md>` | Minimal Markdown build, no extra deps in sample |
| [`examples/pdf`](../examples/pdf) | `go run . <file.pdf>` | PDF with several `With*` options |
| [`examples/markdown`](../examples/markdown) | `go run . <file.md>` | Markdown with thinning and summaries |

```bash
cd examples/simple
go run . ../../README.md
```

## Serialize `Document` to JSON

```go
package main

import (
    "encoding/json"
    "log"
    "os"

    "github.com/neurondb/pageindex/pkg/pageindex"
)

func main() {
    doc, err := pageindex.BuildFromMarkdown("input.md",
        pageindex.WithAddNodeID(true),
    )
    if err != nil {
        log.Fatal(err)
    }
    enc := json.NewEncoder(os.Stdout)
    enc.SetIndent("", "  ")
    _ = enc.Encode(doc)
}
```

## PDF with summaries

```go
doc, err := pageindex.BuildFromPDF(
    "annual-report.pdf",
    pageindex.WithModel("gpt-4o-2024-11-20"),
    pageindex.WithTOCCheckPages(30),
    pageindex.WithAddNodeID(true),
    pageindex.WithAddNodeSummary(true),
    pageindex.WithAddDocDescription(true),
    pageindex.WithAddNodeText(false),
)
if err != nil {
    log.Fatal(err)
}
```

## Markdown with thinning

```go
doc, err := pageindex.BuildFromMarkdown(
    "manual.md",
    pageindex.WithModel("gpt-4o-2024-11-20"),
    pageindex.WithThinning(true),
    pageindex.WithMinTokenThreshold(5000),
    pageindex.WithAddNodeID(true),
    pageindex.WithAddNodeSummary(true),
)
```

## Tree search

```go
nodes, err := pageindex.TreeSearch(
    doc,
    "Where is the risk factors discussion?",
    pageindex.WithSearchModel("gpt-4o-2024-11-20"),
    pageindex.WithMaxNodes(5),
)
if err != nil {
    log.Fatal(err)
}
for _, n := range nodes {
    log.Println(n.NodeID, n.Title)
}
```

With domain preference:

```go
nodes, err := pageindex.TreeSearchWithPreference(
    doc,
    "capital requirements",
    "Prefer sections that cite regulatory frameworks and footnotes.",
    pageindex.WithMaxNodes(5),
)
```

## CLI recipes

**PDF → JSON file** (same as [getting-started.md](getting-started.md)):

```bash
./bin/pageindex --pdf_path ./doc.pdf \
  --model gpt-4o-2024-11-20 \
  --toc-check-pages 20 \
  --if-add-node-summary yes \
  --output-dir ./out
```

**Markdown → JSON** with explicit flags:

```bash
./bin/pageindex --md_path ./doc.md \
  --if-add-node-id yes \
  --if-thinning yes \
  --thinning-threshold 8000 \
  --output-dir ./out
```

## Error handling

```go
doc, err := pageindex.BuildFromPDF(path, opts...)
if err != nil {
    // log.Fatalf, return wrapped error, or retry depending on policy
    var msg string
    if os.IsNotExist(err) {
        msg = "input file missing"
    } else {
        msg = "build failed"
    }
    return fmt.Errorf("%s: %w", msg, err)
}
```

> [!TIP]
> Wrap errors with `%w` when propagating so callers can use `errors.Is` / `errors.As` where supported.

---

## See also

- [API reference](api.md) · [Configuration](configuration.md) · [Architecture](architecture.md)

---

**Copyright © 2024–2026 [NeuronDB](https://neurondb.ai).** All rights reserved.
