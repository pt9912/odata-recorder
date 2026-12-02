#!/usr/bin/env bash
# tools/harness/release-bild-push.sh — das Image einer Plattform nativ bauen und ohne Tag per Digest nach ghcr.io schieben (SPEC-218 Nr. 5 b, 6 a).
# Aufruf: release-bild-push.sh <VERSION> <linux/amd64|linux/arm64>
# Voraussetzung: der Runner hat die Plattform selbst (keine Emulation); Umgebung GHCR_TOKEN, GITHUB_ACTOR, BUILDKIT_IMAGE (per Digest).
# Besteht der Tag v<VERSION> schon auf ghcr.io, wird nicht gepusht (Wiederholung, Nr. 7 b). Schreibt `digest=` (leer bei Wiederholung)
# nach $GITHUB_OUTPUT. Der Index entsteht erst im Job `veroeffentlichen`.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=release-lib.sh
source "$here/release-lib.sh"

version=${1:?Aufruf: <VERSION> <linux/amd64|linux/arm64>}
plattform=${2:?}
case $plattform in
linux/amd64 | linux/arm64) ;;
*) echo "release-bild-push: Plattform $plattform unbekannt" >&2; exit 2 ;;
esac
BUILDER=${BUILDER:-release}
tag="v$version"
arbeit=$(mktemp -d)
trap 'rm -rf "$arbeit"' EXIT

[ "$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')" = "${plattform#linux/}" ] ||
	rot "Runner ist nicht $plattform (kein Bau unter Emulation)"
anmelden ghcr

rc=0
index_digest "$GHCR_IMAGE:$tag" >/dev/null || rc=$?
[ "$rc" -le 1 ] || rot "Abfrage von $GHCR_IMAGE:$tag gescheitert (kein „nicht gefunden“); nichts wird geschrieben"
if [ "$rc" -eq 0 ]; then
	WIEDERHOLUNG=1
	echo "release: $GHCR_IMAGE:$tag besteht; $plattform wird nicht neu gepusht"
	[ -z "${GITHUB_OUTPUT:-}" ] || echo "digest=" >>"$GITHUB_OUTPUT"
	exit 0
fi

docker buildx create --name "$BUILDER" --driver docker-container --driver-opt "image=${BUILDKIT_IMAGE:?BUILDKIT_IMAGE fehlt}" >/dev/null &&
	docker buildx inspect "$BUILDER" --bootstrap >/dev/null || rot "Builder gescheitert"
docker buildx build --builder "$BUILDER" --target image --build-arg "VERSION=$version" --platform "$plattform" \
	--provenance=false --sbom=false --metadata-file "$arbeit/meta.json" \
	--output "type=image,name=$GHCR_IMAGE,push-by-digest=true,name-canonical=true,push=true" . ||
	rot "Bau und Push von $plattform nach ghcr.io gescheitert"
digest=$(sed -n 's/.*"containerimage.digest": *"\(sha256:[0-9a-f]\{64\}\)".*/\1/p' "$arbeit/meta.json")
[[ "$digest" =~ ^sha256:[0-9a-f]{64}$ ]] || rot "Digest von $plattform nicht lesbar"
status "ghcr.io: Image $plattform $digest ohne Tag"
echo "release: $plattform $digest (ohne Tag)"
[ -z "${GITHUB_OUTPUT:-}" ] || echo "digest=$digest" >>"$GITHUB_OUTPUT"
