#!/bin/bash
# Prepend the standard PageIndex file header to Go sources that lack it.
set -euo pipefail

HEADER='// Copyright © 2024–2026 PageIndex contributors.
// SPDX-License-Identifier: MIT

'

while IFS= read -r -d '' file; do
  if head -n 1 "$file" | grep -q '^// Copyright © 2024–2026 PageIndex contributors\.'; then
    echo "skip $file (header present)"
    continue
  fi
  tmp="${file}.tmp.$$"
  printf '%s\n' "$HEADER" > "$tmp"
  cat "$file" >> "$tmp"
  mv "$tmp" "$file"
  echo "header -> $file"
done < <(find . -name '*.go' -type f ! -path './.git/*' -print0)

echo "done"
