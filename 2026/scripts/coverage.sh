#!/usr/bin/env bash
# coverage.sh -- statement coverage of each day's solution on its real input.
#
# Run from the year directory: bash scripts/coverage.sh [days...]
# Builds each day with `go build -cover`, runs it once on input.txt and
# prints a markdown table of the statements actually executed.

set -euo pipefail

days=("$@")
if [ ${#days[@]} -eq 0 ]; then
	days=(1 2 3 4 5 6 7 8 9 10 11 12)
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "| Day       | Statements | Run | Coverage |"
echo "|:----------|-----------:|----:|---------:|"

total=0
hit=0
for d in "${days[@]}"; do
	mkdir -p "$tmp/$d/cov"
	(cd "$d" && GO111MODULE=off go build -cover -o "$tmp/$d/bin" .)
	GOCOVERDIR="$tmp/$d/cov" "$tmp/$d/bin" < "$d/input.txt" > /dev/null
	go tool covdata textfmt -i "$tmp/$d/cov" -o "$tmp/$d/profile.txt"

	# Each profile line ends with "<statements> <count>".
	read -r n c < <(awk 'NR > 1 { n += $(NF-1); if ($NF > 0) c += $(NF-1) } END { print n+0, c+0 }' "$tmp/$d/profile.txt")
	total=$((total + n))
	hit=$((hit + c))
	awk -v d="$d" -v n="$n" -v c="$c" 'BEGIN { printf "| %-9s | %10d | %3d | %7.1f%% |\n", d, n, c, 100 * c / n }'
done

awk -v n="$total" -v c="$hit" 'BEGIN { printf "| **Total** | **%d** | **%d** | **%.1f%%** |\n", n, c, 100 * c / n }'
