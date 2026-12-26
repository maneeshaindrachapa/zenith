#!/bin/sh
set -eu

hook="$(dirname "$0")/../.githooks/commit-msg"
message_file="$(mktemp)"
trap 'rm -f "$message_file"' 0
trap 'exit 1' HUP INT TERM

for message in \
	'feat: add config loader' \
	'fix(mapper): reject invalid values' \
	'feat!: change the public API' \
	'refactor(codec)!: change codec interface' \
	'docs: simplify the README' \
	'ci: run race tests' \
	'build: update dependencies' \
	'perf: improve decoding speed' \
	'style: format source files' \
	'revert: undo codec change' \
	"Merge branch 'feature'" \
	'Revert "feat: add config loader"' \
	'fixup! feat: add config loader' \
	'squash! feat: add config loader' \
	'amend! feat: add config loader'
do
	printf '%s\n\nCommit body.\n' "$message" > "$message_file"
	if ! sh "$hook" "$message_file"; then
		printf 'Expected commit message to be accepted: %s\n' "$message" >&2
		exit 1
	fi
done

for message in \
	'' \
	'add config loader' \
	'unknown: add config loader' \
	'feat(): add config loader' \
	'feat: ' \
	'feat:    ' \
	'feat:add config loader'
do
	printf '%s\n' "$message" > "$message_file"
	if sh "$hook" "$message_file" > /dev/null 2>&1; then
		printf 'Expected commit message to be rejected: %s\n' "$message" >&2
		exit 1
	fi
done

printf 'Commit message hook tests passed.\n'
