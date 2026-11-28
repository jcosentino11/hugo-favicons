default:
    @just --list

examples := "papermod blowfish coder stack congo"

tidy:
    #!/usr/bin/env bash
    set -euo pipefail
    for e in {{examples}}; do
        (cd examples/$e && hugo mod tidy)
    done

test: tidy
    go test -count=1 ./...
