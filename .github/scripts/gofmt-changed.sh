#!/usr/bin/env bash
# gofmt-changed.sh — fail only on formatting this branch introduced.
#
# The tree still carries pre-existing gofmt debt (files that gofmt would rewrite
# at HEAD), so a whole-repository check would be red for reasons no author can
# fix inside their own change. A file that was already unformatted at the base
# revision is reported as a warning and skipped; a file that was clean at base
# and is dirty now fails the job.
set -euo pipefail

base="${1:?usage: gofmt-changed.sh <base-ref>}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

fail=0
mapfile -t files < <(git diff --name-only --diff-filter=ACMR "${base}...HEAD" -- '*.go')
for f in "${files[@]}"; do
  [ -f "$f" ] || continue
  if [ -z "$(gofmt -l "$f")" ]; then
    continue
  fi
  if git cat-file -e "${base}:${f}" 2>/dev/null; then
    git show "${base}:${f}" > "$tmp/prev.go"
    if [ -n "$(gofmt -l "$tmp/prev.go")" ]; then
      echo "::warning file=${f}::already unformatted at ${base}; skipped"
      continue
    fi
  fi
  echo "::error file=${f}::gofmt needed"
  fail=1
done

if [ "$fail" -eq 0 ]; then
  echo "gofmt: ok"
fi
exit "$fail"
