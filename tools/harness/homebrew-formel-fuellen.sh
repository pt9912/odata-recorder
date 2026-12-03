#!/usr/bin/env bash
# tools/harness/homebrew-formel-fuellen.sh — füllt die Vorlage der Formel aus Tag, Version (Tag ohne `v`) und den vier Digests von SHA256SUMS (SPEC-218 Nr. 5 e).
# Fehlt ein Digest oder ist er kein Hex aus 64 Zeichen, bricht es ab, bevor es schreibt.
# Aufruf: homebrew-formel-fuellen.sh <Tag> <SHA256SUMS> <Vorlage> <Ziel>
set -euo pipefail

tag=${1:-}
sums=${2:-}
vorlage=${3:-}
ziel=${4:-}
[ -n "$tag" ] && [ -n "$sums" ] && [ -n "$vorlage" ] && [ -n "$ziel" ] || {
	echo "homebrew-formel-fuellen: Aufruf: <Tag> <SHA256SUMS> <Vorlage> <Ziel>" >&2
	exit 2
}
[ -f "$sums" ] || { echo "homebrew-formel-fuellen: $sums fehlt" >&2; exit 2; }
[ -f "$vorlage" ] || { echo "homebrew-formel-fuellen: $vorlage fehlt" >&2; exit 2; }

digest() { awk -v n="odata-recorder-$1" '$2 == n { print $1 }' "$sums"; }

for p in darwin-amd64 darwin-arm64 linux-amd64 linux-arm64; do
	[[ "$(digest "$p")" =~ ^[0-9a-f]{64}$ ]] || {
		echo "homebrew-formel-fuellen: kein gültiger Digest für odata-recorder-$p; nichts geschrieben" >&2
		exit 1
	}
done

sed \
	-e "s/__VERSION__/${tag#v}/g" \
	-e "s/__TAG__/$tag/g" \
	-e "s/__SHA256_DARWIN_AMD64__/$(digest darwin-amd64)/g" \
	-e "s/__SHA256_DARWIN_ARM64__/$(digest darwin-arm64)/g" \
	-e "s/__SHA256_LINUX_AMD64__/$(digest linux-amd64)/g" \
	-e "s/__SHA256_LINUX_ARM64__/$(digest linux-arm64)/g" \
	"$vorlage" >"$ziel"
echo "homebrew-formel-fuellen: $ziel geschrieben ($tag, vier Digests)"
