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
    #!/usr/bin/env bash
    set -euo pipefail
    fail=0
    for e in {{examples}}; do
        out=$(mktemp -d)
        rm -rf examples/$e/resources
        (cd examples/$e && hugo --minify -d "$out")
        python3 bin/verify.py "$out" || fail=1
        rm -rf "$out"
    done
    exit $fail
