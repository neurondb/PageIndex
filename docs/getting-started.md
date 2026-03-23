# Getting started with PageIndex

This guide walks you from zero to a working **PDF** or **Markdown** tree build using the PageIndex Go module.

## Table of contents

- [Prerequisites](#prerequisites)
- [Install](#install)
- [API keys](#api-keys)
- [CLI quick start](#cli-quick-start)
- [Library quick start](#library-quick-start)
- [Next steps](#next-steps)
- [Common issues](#common-issues)

## Prerequisites

- [x] **Go 1.26.1+** ([`go.mod`](../go.mod))
- [x] **Git** and **Make** (optional but recommended)
- [x] For LLM features: **OpenAI** and/or **Anthropic** API access

## Install

### From a local clone

```bash
git clone https://github.com/neurondb/PageIndex.git
cd PageIndex
make build
```

Binary output: `bin/pageindex`.

### Use as a Go dependency

In your module:

```bash
go get github.com/neurondb/pageindex@latest
```

Import path:

```go
import "github.com/neurondb/pageindex/pkg/pageindex"
```

## API keys

Set one or both (depending on model):

```bash
export OPENAI_API_KEY="sk-..."
# and/or
export ANTHROPIC_API_KEY="sk-ant-..."
```

> [!WARNING]
> Never commit API keys. Use your shell profile, CI secrets, or a secrets manager.

Markdown **without** summaries can often run without keys; PDF processing and most LLM-augmented paths require a key.

## CLI quick start

### PDF

```bash
export OPENAI_API_KEY="your-key"
./bin/pageindex \
  --pdf_path ./document.pdf \
  --model gpt-4o-2024-11-20 \
  --toc-check-pages 20 \
  --if-add-node-summary yes \
  --output-dir ./results
```

Output: `./results/<basename>_structure.json`.

### Markdown (structure-focused)

```bash
./bin/pageindex \
  --md_path ./README.md \
  --if-add-node-id yes \
  --if-add-node-summary no \
  --output-dir ./results
```

### Markdown with thinning and summaries

```bash
export OPENAI_API_KEY="your-key"
./bin/pageindex \
  --md_path ./large-doc.md \
  --model gpt-4o-2024-11-20 \
  --if-thinning yes \
  --thinning-threshold 5000 \
  --if-add-node-summary yes \
  --output-dir ./results
```

Full flag reference: [`cmd/pageindex/main.go`](../cmd/pageindex/main.go).

## Library quick start

Run the bundled examples:

```bash
cd examples/simple && go run . ../../README.md
cd ../pdf && go run . /path/to/file.pdf
cd ../markdown && go run . /path/to/file.md
```

Minimal code:

```go
package main

import (
    "fmt"
    "log"

    "github.com/neurondb/pageindex/pkg/pageindex"
)

func main() {
    doc, err := pageindex.BuildFromMarkdown("note.md",
        pageindex.WithAddNodeID(true),
        pageindex.WithAddNodeSummary(false),
    )
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(doc.DocName, len(doc.Structure))
}
```

## Next steps

| Topic | Document |
|--------|----------|
| All public functions and types | [api.md](api.md) |
| Options, defaults, env var names | [configuration.md](configuration.md) |
| More patterns and JSON | [examples.md](examples.md) |
| How packages fit together | [architecture.md](architecture.md) |

## Common issues

<details>
<summary><strong>“No API key” / LLM client errors</strong></summary>

Confirm `OPENAI_API_KEY` or `ANTHROPIC_API_KEY` is exported in the same shell that runs the binary or `go run`. Match the model family to the provider.

</details>

<details>
<summary><strong>PDF fails to open</strong></summary>

Check the path, file permissions, and that the file is a valid PDF. Some scanned PDFs may need OCR outside PageIndex.

</details>

<details>
<summary><strong>Empty or shallow structure</strong></summary>

Try adjusting `--toc-check-pages`, enable summaries for richer node labels, or inspect raw JSON output to see what the pipeline produced.

</details>

---

**Copyright © 2024–2026 [NeuronDB](https://neurondb.ai).** All rights reserved.
