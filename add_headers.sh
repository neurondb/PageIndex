#!/bin/bash
# Script to add standard headers to all Go files

HEADER_TEMPLATE='/*-------------------------------------------------------------------------
 *
 * FILENAME
 *    DESCRIPTION
 *
 * Copyright (c) 2024-2026, neurondb, Inc. <support@neurondb.ai>
 *
 * IDENTIFICATION
 *    FILEPATH
 *
 *-------------------------------------------------------------------------
 */'

find . -name "*.go" -type f ! -path "./.git/*" | while read -r file; do
    # Check if header already exists
    if head -n 1 "$file" | grep -q "^-/\*-------------------------------------------------------------------------"; then
        echo "Skipping $file (header already exists)"
        continue
    fi
    
    # Get filename and path
    filename=$(basename "$file")
    filepath=$(echo "$file" | sed 's|^\./||')
    
    # Generate description based on filename
    case "$filename" in
        main.go)
            if [[ "$filepath" == *"cmd"* ]]; then
                desc="PageIndex CLI entry point"
            else
                desc="Main entry point"
            fi
            ;;
        builder.go)
            desc="Document builder for processing PDF and Markdown files"
            ;;
        pageindex.go)
            desc="Public API for PageIndex library"
            ;;
        *.test.go)
            desc="Tests for $(basename "$file" .test.go)"
            ;;
        *)
            desc="$(echo "$filename" | sed 's/\.go$//' | sed 's/_/ /g' | sed 's/\b\(.\)/\u\1/g')"
            ;;
    esac
    
    # Create header
    header=$(echo "$HEADER_TEMPLATE" | sed "s|FILENAME|$filename|g" | sed "s|DESCRIPTION|$desc|g" | sed "s|FILEPATH|$filepath|g")
    
    # Create temp file with header + original content
    {
        echo "$header"
        echo ""
        cat "$file"
    } > "$file.tmp"
    
    mv "$file.tmp" "$file"
    echo "Added header to $file"
done

echo "Done adding headers to all Go files"
