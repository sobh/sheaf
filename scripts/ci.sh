#!/bin/sh
# {{SCRIPT}}
#
# Description:
#   Run every check that a change to sheaf has to pass, and say at the end
#   which of them failed. Each Git host runs this same script, so a check is
#   added here once, and you can run it before you push.
#
# Usage:
#   scripts/{{SCRIPT}} [-h]
#
# Options:
#   -h         Show this help message
#
# Environment:
#   GITHUB_STEP_SUMMARY  A file that gets a summary in Markdown. GitHub sets it
#
# Requirements:
#   POSIX sh, sed, basename, dirname, tail, mktemp, date with +%s, and Go; a C
#   compiler too on Linux, for the race detector
#
# Exit codes:
#   0  Every check passed, or help displayed
#   1  A check failed, or invalid usage

set -eu

usage() {
	sed -n '2,/^$/s/^#[[:space:]]\{0,1\}//p' "$0" |
		sed "s/{{SCRIPT}}/$(basename "$0")/g"
}

while getopts ':h' opt; do
	case $opt in
	h)
		usage
		exit 0
		;;
	*)
		printf 'Unknown option: -%s\n' "$OPTARG" >&2
		usage >&2
		exit 1
		;;
	esac
done
shift "$((OPTIND - 1))"

if [ "$#" -gt 0 ]; then
	echo 'Expected no arguments' >&2
	usage >&2
	exit 1
fi

cd "$(dirname "$0")/.."

# ==== Helpers ====

failed=
failures=
log=$(mktemp)
trap 'rm -f "$log"' EXIT
trap 'exit 1' HUP INT TERM

# GitHub shows what is in this file, as Markdown, on the page of the run. It
# is not set elsewhere, and then there is no summary.
summarize() {
	if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
		printf '%s\n' "$@" >>"$GITHUB_STEP_SUMMARY"
	fi
}

# check TITLE COMMAND...: run the command, and note how it went
check() {
	title=$1
	shift
	echo "==> $title"
	started=$(date +%s)
	if "$@" >"$log" 2>&1; then
		result='✅ Passed'
	else
		result='❌ Failed'
		failed="$failed
  $title"
		# The end of what it printed, for the summary
		failures="$failures
#### $title

\`\`\`text
$(tail -n 60 "$log")
\`\`\`
"
	fi
	seconds=$(($(date +%s) - started))
	cat "$log"
	echo "$result in $seconds s"
	summarize "| $title | $result | $seconds s |"
}

# ==== Checks ====

format() {
	unformatted=$(gofmt -l cmd internal) || return 1
	if [ -n "$unformatted" ]; then
		printf 'Run gofmt -w on:\n%s\n' "$unformatted"
		return 1
	fi
}

# The race detector does not work on every system, OpenBSD among them
run_tests() {
	case $(go env GOOS) in
	linux) go test -race ./... ;;
	*) go test ./... ;;
	esac
}

build_for_openbsd() {
	GOOS=openbsd GOARCH=amd64 go vet ./... &&
		GOOS=openbsd GOARCH=amd64 go build ./...
}

summarize '### 🧪 Checks' '' '| Check | Result | Time |' '| --- | --- | ---: |'

check '🎨 Format' format
check '🔍 Vet' go vet ./...
check '🧪 Tests' run_tests
# On OpenBSD the checks above did this
if [ "$(go env GOOS)" != openbsd ]; then
	check '🐡 Build for OpenBSD' build_for_openbsd
fi
check '🔗 Links of the Documentation' go run ./cmd/sheaf check docs

# ==== Result ====

summarize '' "🐹 $(go env GOVERSION) on $(go env GOOS)/$(go env GOARCH)"

if [ -n "$failed" ]; then
	summarize '' '### 🩺 What Failed' "$failures"
	printf '\n❌ Failed:%s\n' "$failed" >&2
	exit 1
fi

echo '✅ All checks passed'
