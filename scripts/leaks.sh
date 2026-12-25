#!/usr/bin/env bash
# Leak check. Fails when the repository carries something that looks like a
# secret or like someone's infrastructure: an address, a host name, an
# identifier.
#
# Two sets of rules run over each place: the scanner's built-in secret rules,
# and the allowlist rules in .gitleaks.toml. Four places are checked: the
# working tree, the history, the commit messages and the addresses of the
# authors of commits that are not on a remote yet.
#
# Nothing can silence a finding from inside the change: inline "allow"
# comments are ignored and an ignore file is refused.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

gitleaks="${GITLEAKS:-.bin/gitleaks}"
failed=0

if [ -e .gitleaksignore ]; then
	echo "error: .gitleaksignore is not allowed; a harmless host goes into the allowlist in .gitleaks.toml" >&2
	exit 2
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

printf '[extend]\nuseDefault = true\n' >"$work/builtin.toml"

# scan <place> <gitleaks arguments...>
scan() {
	local place="$1" config
	shift

	echo "leaks: checking $place"
	for config in "$work/builtin.toml" .gitleaks.toml; do
		if ! "$gitleaks" "$@" --config "$config" --ignore-gitleaks-allow \
			--gitleaks-ignore-path "$work/no-ignore-file" --no-banner --redact --verbose; then
			echo "leaks: found in $place" >&2
			failed=1
		fi
	done
}

# The working tree: what git tracks plus new files it does not ignore.
mkdir "$work/tree"
git ls-files -co --exclude-standard -z | while IFS= read -r -d '' file; do
	[ -f "$file" ] || continue
	mkdir -p "$work/tree/$(dirname "$file")"
	cp "$file" "$work/tree/$file"
done
scan "working tree" dir "$work/tree"

if git rev-parse --verify --quiet HEAD >/dev/null; then
	scan "history" git .

	# Messages go through a text file so that every rule applies to them. The
	# address in a trailer such as Signed-off-by is the contributor's own
	# choice and is left out.
	mkdir "$work/messages"
	git log --format=%B |
		sed -E 's/^([A-Za-z-]+-by: .*)<[^>]*>[[:space:]]*$/\1/' >"$work/messages/commit-messages.txt"
	scan "commit messages" dir "$work/messages"

	# A commit made with a personal address publishes that address for good.
	# Only commits that are not on a remote yet are checked: the rest is
	# already public. CI skips this: contributors may use their own address.
	if [ -z "${CI:-}" ]; then
		echo "leaks: checking author email"
		exposed="$(git log HEAD --not --remotes --format='%h %ae %ce' |
			awk '{ for (i = 2; i <= 3; i++) if ($i !~ /@users\.noreply\.github\.com$/ && $i != "noreply@github.com") { print $1; next } }')"
		if [ -n "$exposed" ]; then
			echo "leaks: found in author email: unpublished commits made without a GitHub noreply address:" >&2
			echo "$exposed" >&2
			failed=1
		fi
	fi
fi

exit "$failed"
