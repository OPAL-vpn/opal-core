#!/usr/bin/env bash
# Prints a short report on a change, for the reviewer: how large it is, which
# layers it touches and whether it touches files that decide what gets
# checked. It informs and never fails the build.
#
# usage: pr-report.sh <base-ref>
set -euo pipefail

base="${1:?usage: pr-report.sh <base-ref>}"
limit=500

cd "$(git rev-parse --show-toplevel)"

echo "### Change report"
echo

if ! git rev-parse --verify --quiet "$base^{commit}" >/dev/null; then
	echo "Report unavailable: the base $base was not found."
	exit 0
fi

# change <git diff arguments...> compares with the base. A rename is shown as a
# deletion and an addition, so that moving a protected file away still counts
# as touching it. Names are printed as they are. Attributes are read from an
# empty tree: a .gitattributes file could mark code as binary and hide it.
no_attributes="$(git hash-object -t tree /dev/null)"
change() {
	git --attr-source="$no_attributes" -c core.quotePath=false diff --no-renames "$base...HEAD" "$@"
}

files="$(change --name-only)"

# go.sum is generated, so it does not count towards the size.
lines="$(change --numstat -- . ':(exclude)go.sum' |
	awk '{ n += $1 + $2 } END { print n + 0 }')"

layers="$(printf '%s\n' "$files" | awk '
	/_test\.go$/ || /^test\//  { seen["tests"] = 1; next }
	/^internal\/domain\//      { seen["domain"] = 1; next }
	/^internal\/app\//         { seen["app"] = 1; next }
	/^internal\/ports\//       { seen["ports"] = 1; next }
	/^internal\/adapters\//    { seen["adapters"] = 1; next }
	/^cmd\//                   { seen["cmd"] = 1; next }
	/\.md$/ || /^docs\//       { seen["docs"] = 1; next }
	NF                         { seen["other"] = 1 }
	END {
		n = split("domain app ports adapters cmd tests docs other", order, " ")
		for (i = 1; i <= n; i++) if (order[i] in seen) out = out (out ? ", " : "") order[i]
		print (out ? out : "none")
	}')"

# The base branch decides what is protected: a change cannot lift the
# protection from itself by editing the code owners file.
owners="$(git show "$base:.github/CODEOWNERS" 2>/dev/null || cat .github/CODEOWNERS 2>/dev/null || true)"

protected=""
while read -r pattern _; do
	case "$pattern" in '' | '#'*) continue ;; esac
	path="${pattern#/}"
	while IFS= read -r file; do
		case "$pattern" in
		*/) [ "${file#"$path"}" != "$file" ] || continue ;;
		*) [ "$file" = "$path" ] || continue ;;
		esac
		protected="$protected${protected:+, }$pattern"
		break
	done <<<"$files"
done <<<"$owners"

# Every added comment that switches a linter off deserves a look.
suppressions="$(change -- '*.go' | grep -c -E '^\+.*//[[:space:]]*nolint' || true)"

# A test that disappears takes its promise with it.
removed="$(change -- '*_test.go' | grep -c -E '^-func (Test|Fuzz)' || true)"

echo "Changed lines: $lines"
echo "Layers touched: $layers"
echo "Protected paths touched: ${protected:-none}"
echo "Linter suppressions added: $suppressions"
echo "Tests removed or renamed: $removed"

if [ "$lines" -gt "$limit" ]; then
	echo "::warning::This change is $lines lines; consider a stack of pull requests."
fi
