#!/bin/sh
# {{SCRIPT}}
#
# Description:
#   Run every check that a change to sheaf has to pass, and stop at the first
#   one that fails. Each Git host runs this same script, so a check is added
#   here once, and you can run it before you push.
#
# Usage:
#   scripts/{{SCRIPT}} [-h]
#
# Options:
#   -h         Show this help message
#
# Requirements:
#   POSIX sh, sed, basename, dirname, and Go; a C compiler too on Linux, for
#   the race detector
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

echo '==> Format'
unformatted=$(gofmt -l cmd internal)
if [ -n "$unformatted" ]; then
	printf 'Run gofmt -w on:\n%s\n' "$unformatted" >&2
	exit 1
fi

echo '==> Vet'
go vet ./...

echo '==> Test'
# The race detector does not work on every system, OpenBSD among them.
case $(go env GOOS) in
linux) go test -race ./... ;;
*) go test ./... ;;
esac

# Linux has to build sheaf for OpenBSD too. On OpenBSD the steps above did.
if [ "$(go env GOOS)" != openbsd ]; then
	echo '==> Vet and build for OpenBSD'
	GOOS=openbsd GOARCH=amd64 go vet ./...
	GOOS=openbsd GOARCH=amd64 go build ./...
fi

echo '==> The links of the documentation'
go run ./cmd/sheaf check docs

echo 'All checks passed'
