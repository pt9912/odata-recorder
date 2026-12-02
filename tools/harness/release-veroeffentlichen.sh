#!/usr/bin/env bash
# tools/harness/release-veroeffentlichen.sh — Image des Release bauen, prüfen und veröffentlichen (SPEC-218 Nr. 5 b, d, 6 a, b, 7 b).
# Aufruf: release-veroeffentlichen.sh <VERSION> <stabil|vorab> <Verzeichnis der Binaries>
# Voraussetzung: angemeldet bei ghcr.io und Docker Hub, QEMU für arm64 registriert, Builder $BUILDER (docker-container) angelegt,
# Binaries und SHA256SUMS von `make release-binaries` im Verzeichnis. Schreibt `digest=` nach $GITHUB_OUTPUT.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=release-lib.sh
source "$here/release-lib.sh"

version=${1:?Aufruf: <VERSION> <stabil|vorab> <Verzeichnis>}
art=${2:?}
bins=${3:?}
BUILDER=${BUILDER:-release}
tag="v$version"
arbeit=$(mktemp -d)
trap 'rm -rf "$arbeit"' EXIT
plattformen="linux/amd64 linux/arm64"

# Nr. 5 d: die zwei Linux-Binaries sind byte-gleich dem Binary der Plattform im Image; ein Bau mit Export, noch nichts veröffentlicht.
docker buildx build --builder "$BUILDER" --target image --build-arg "VERSION=$version" --platform "${plattformen// /,}" \
	--output "type=local,dest=$arbeit/lokal" . || rot "Bau des Image gescheitert"
for p in $plattformen; do
	arch=${p#linux/}
	cmp -s "$arbeit/lokal/linux_$arch/odata-recorder" "$bins/odata-recorder-linux-$arch" ||
		rot "Binary im Image $p ungleich odata-recorder-linux-$arch"
done

# gegenprobe prüft den Index $1 (Digest): genau zwei Plattformen, je Plattform Label version und Binary des Baus (Nr. 6 a).
gegenprobe() {
	local roh n p arch id label
	roh=$(docker buildx imagetools inspect "$GHCR_IMAGE@$1" --raw) || rot "Index $1 nicht lesbar"
	n=$(printf '%s' "$roh" | grep -o '"architecture"' | wc -l)
	[ "$n" -eq 2 ] || rot "Index $1 trägt $n statt 2 Plattformen"
	for p in $plattformen; do
		arch=${p#linux/}
		printf '%s' "$roh" | tr -d ' \n' | grep -q "\"architecture\":\"$arch\",\"os\":\"linux\"\|\"os\":\"linux\",\"architecture\":\"$arch\"" ||
			rot "Index $1 trägt $p nicht"
		docker pull --quiet --platform "$p" "$GHCR_IMAGE@$1" >/dev/null || rot "Pull von $p aus $1 gescheitert"
		id=$(docker create --platform "$p" "$GHCR_IMAGE@$1") || rot "create $p gescheitert"
		label=$(docker inspect --format '{{index .Config.Labels "org.opencontainers.image.version"}}' "$id")
		docker cp "$id:/odata-recorder" "$arbeit/prob-$arch" >/dev/null || { docker rm "$id" >/dev/null; rot "cp $p gescheitert"; }
		docker rm "$id" >/dev/null
		[ "$label" = "$version" ] || rot "Label version $label gleich nicht $version in $p"
		cmp -s "$arbeit/prob-$arch" "$bins/odata-recorder-linux-$arch" || rot "Binary im Index $p ungleich dem Bau dieses Laufs"
	done
}

# setze_tag setzt $2 an $1 (Registry) auf den Index $3; ein v-Tag auf anderem Digest ist rot (Nr. 7 c), `latest` rückt nach.
setze_tag() {
	local vorhanden rc=0
	vorhanden=$(index_digest "$1:$2") || rc=$?
	case $rc in
	0)
		[ "$vorhanden" != "$3" ] || return 0
		[ "$2" = latest ] || rot "$1:$2 steht auf $vorhanden, nicht auf $3; ein Tag wird nie verschoben"
		;;
	1) ;;
	*) rot "Abfrage von $1:$2 gescheitert (kein „nicht gefunden“); nichts wird geschrieben" ;;
	esac
	docker buildx imagetools create -t "$1:$2" "$GHCR_IMAGE@$3" || rot "Tag $2 auf $1 gescheitert"
}

rc=0
digest=$(index_digest "$GHCR_IMAGE:$tag") || rc=$?
[ "$rc" -le 1 ] || rot "Abfrage von $GHCR_IMAGE:$tag gescheitert (kein „nicht gefunden“); nichts wird geschrieben"
if [ "$rc" -eq 0 ]; then
	# Nr. 7 b: Wiederholung; nichts wird neu gepusht, der vorhandene Index wird gegen den Bau geprüft.
	WIEDERHOLUNG=1
	echo "release: $GHCR_IMAGE:$tag besteht ($digest); Wiederholung"
	gegenprobe "$digest"
else
	docker buildx build --builder "$BUILDER" --target image --build-arg "VERSION=$version" --platform "${plattformen// /,}" \
		--provenance=false --sbom=false --metadata-file "$arbeit/meta.json" \
		--output "type=image,name=$GHCR_IMAGE,push-by-digest=true,name-canonical=true,push=true" . ||
		rot "Push des Index nach ghcr.io gescheitert"
	digest=$(sed -n 's/.*"containerimage.digest": *"\(sha256:[0-9a-f]\{64\}\)".*/\1/p' "$arbeit/meta.json")
	[[ "$digest" =~ ^sha256:[0-9a-f]{64}$ ]] || rot "Digest des gepushten Index nicht lesbar"
	status "ghcr.io: Index $digest ohne Tag"
	gegenprobe "$digest"
fi

# Nr. 6 a: erst nach der Gegenprobe die Tags.
setze_tag "$GHCR_IMAGE" "$tag" "$digest"
[ "$art" != stabil ] || setze_tag "$GHCR_IMAGE" latest "$digest"
status "ghcr.io: $tag auf $digest (latest nur bei stabilem Tag)"

# Nr. 6 b: Kopie nach Docker Hub, danach beide Digests lesen und vergleichen.
setze_tag "$HUB_IMAGE" "$tag" "$digest"
[ "$art" != stabil ] || setze_tag "$HUB_IMAGE" latest "$digest"
ghcr=$(index_digest "$GHCR_IMAGE:$tag") || rot "Digest von ghcr.io leer gelesen (ungeprüft)"
hub=$(index_digest "$HUB_IMAGE:$tag") || rot "Digest von Docker Hub leer gelesen (ungeprüft)"
[ "$ghcr" = "$hub" ] || rot "Digest ghcr.io $ghcr verschieden von Docker Hub $hub"
status "Docker Hub: $tag auf $hub"

echo "release: Index $digest auf ghcr.io und Docker Hub"
if [ -n "${GITHUB_OUTPUT:-}" ]; then
	echo "digest=$digest" >>"$GITHUB_OUTPUT"
fi
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
	{
		echo "### Image"
		echo "Index-Digest (Pin für beide Registries): \`$digest\`"
	} >>"$GITHUB_STEP_SUMMARY"
fi
