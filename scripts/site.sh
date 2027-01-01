#!/bin/sh
# {{SCRIPT}}
#
# Description:
#   Build the documentation of sheaf as a website, in docs/public. Each Git
#   host runs this same script, and then publishes that folder.
#
# Usage:
#   scripts/{{SCRIPT}} [-hi]
#
# Options:
#   -h         Show this help message
#   -i         Install what draws the diagrams and the equations first. For a
#              host's Debian machine only, as root
#
# Environment:
#   CI         The hosts set it. Chromium then runs without its sandbox, which
#              does not work in their containers
#   GITHUB_STEP_SUMMARY  A file that gets a summary in Markdown. GitHub sets it
#
# Requirements:
#   POSIX sh, sed, basename, dirname, mktemp, find, du, cut, tr, Go,
#   mmdc, and pandoc; for -i, apt-get and the network
#
# Exit codes:
#   0  The site is in docs/public, or help displayed
#   1  The build failed, a program is missing, or invalid usage

set -eu

mermaid_version=12.2.0

usage() {
	sed -n '2,/^$/s/^#[[:space:]]\{0,1\}//p' "$0" |
		sed "s/{{SCRIPT}}/$(basename "$0")/g"
}

# ==== Options ====

install_tools=

while getopts ':hi' opt; do
	case $opt in
	h)
		usage
		exit 0
		;;
	i) install_tools=yes ;;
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

# ==== Tools ====

if [ -n "$install_tools" ]; then
	echo '==> 📦 Install the Tools'
	apt-get update -qq
	# The fonts are for the text in diagrams, Arabic and emoji too
	apt-get install -y -qq --no-install-recommends \
		chromium pandoc fonts-noto-core fonts-noto-color-emoji
	if ! command -v npm >/dev/null; then
		apt-get install -y -qq --no-install-recommends nodejs npm
	fi
	# Debian's Chromium is used, so no other one is downloaded
	PUPPETEER_SKIP_DOWNLOAD=true npm install --global --no-fund --no-audit \
		"@mermaid-js/mermaid-cli@$mermaid_version"
	PUPPETEER_EXECUTABLE_PATH=$(command -v chromium)
	export PUPPETEER_EXECUTABLE_PATH
fi

# Without them sheaf only warns, and the site would show code in their place
for tool in mmdc pandoc; do
	if ! command -v "$tool" >/dev/null; then
		echo "$tool is missing" >&2
		exit 1
	fi
done

# ==== Build ====

# In a container Chromium needs --no-sandbox, and mmdc takes that only from a
# file. So a small mmdc that adds the file comes first on the PATH.
if [ -n "${CI:-}" ]; then
	temp_dir=$(mktemp -d)
	trap 'rm -rf "$temp_dir"' EXIT
	trap 'exit 1' HUP INT TERM
	echo '{"args": ["--no-sandbox"]}' >"$temp_dir/puppeteer.json"
	cat >"$temp_dir/mmdc" <<-EOF
		#!/bin/sh
		exec "$(command -v mmdc)" -p "$temp_dir/puppeteer.json" "\$@"
	EOF
	chmod 755 "$temp_dir/mmdc"
	PATH=$temp_dir:$PATH
fi

echo '==> 🏗️ Build the Site'
# The repository can belong to another user in a container, and Go would stop
# at that when it asks Git for the version
GOFLAGS=-buildvcs=false go run ./cmd/sheaf build docs

pages=$(find docs/public -name '*.html' | wc -l | tr -d ' ')
size=$(du -sh docs/public | cut -f 1)
echo "✅ The site is in docs/public: $pages pages, $size"

# GitHub shows what is in this file, as Markdown, on the page of the run
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
	cat >>"$GITHUB_STEP_SUMMARY" <<-EOF
		### 🌍 Documentation

		| Pages | Size |
		| ---: | ---: |
		| 📄 $pages | 💾 $size |
	EOF
fi
