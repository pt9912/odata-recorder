#!/usr/bin/env bash
# tools/harness/release-veroeffentlichen.sh — Index aus den zwei Einzel-Images prüfen und veröffentlichen (SPEC-218 Nr. 5 d, 6 a, b, 7 b).
# Aufruf: release-veroeffentlichen.sh <VERSION> <stabil|vorab> <Verzeichnis der Binaries> <Digest linux/amd64> <Digest linux/arm64>
# Voraussetzung: Umgebung GHCR_TOKEN, GITHUB_ACTOR, DOCKERHUB_USERNAME, DOCKERHUB_TOKEN (Anmeldung an beiden Registries), Binaries und SHA256SUMS von `make release-binaries` im Verzeichnis, die zwei
# Digests aus `release-bild-push.sh` (bei einer Wiederholung leer). Nichts wird gebaut oder ausgeführt. Schreibt `digest=` nach $GITHUB_OUTPUT.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=release-lib.sh
source "$here/release-lib.sh"

version=${1:?Aufruf: <VERSION> <stabil|vorab> <Verzeichnis> <Digest amd64> <Digest arm64>}
art=${2:?}
bins=${3:?}
einzel_amd64=${4-}
einzel_arm64=${5-}
tag="v$version"
arbeit=$(mktemp -d)
trap 'rm -rf "$arbeit"' EXIT
plattformen="linux/amd64 linux/arm64"
anmelden beide

# pruefe_plattform prüft das Image $2 (Registry mit Digest) der Plattform $1: Label version und Binary gleich dem Bau dieses Laufs
# (Nr. 5 d, 6 a). `docker create` und `docker cp` führen nichts aus.
pruefe_plattform() {
	local p=$1 ref=$2 arch id label
	arch=${p#linux/}
	docker pull --quiet --platform "$p" "$ref" >/dev/null || rot "Pull von $p aus $ref gescheitert"
	id=$(docker create --platform "$p" "$ref") || rot "create $p gescheitert"
	label=$(docker inspect --format '{{index .Config.Labels "org.opencontainers.image.version"}}' "$id")
	docker cp "$id:/odata-recorder" "$arbeit/prob-$arch" >/dev/null || { docker rm "$id" >/dev/null; rot "cp $p gescheitert"; }
	docker rm "$id" >/dev/null
	[ "$label" = "$version" ] || rot "Label version $label gleich nicht $version in $p"
	cmp -s "$arbeit/prob-$arch" "$bins/odata-recorder-linux-$arch" || rot "Binary im Image $p ungleich dem Bau dieses Laufs"
}

# pruefe_index prüft die rohe Form $2 eines Index (Name $1): genau zwei Plattformen, linux/amd64 und linux/arm64.
pruefe_index() {
	local n p arch
	n=$(printf '%s' "$2" | grep -o '"architecture"' | wc -l)
	[ "$n" -eq 2 ] || rot "Index $1 trägt $n statt 2 Plattformen"
	for p in $plattformen; do
		arch=${p#linux/}
		printf '%s' "$2" | tr -d ' \n' | grep -q "\"architecture\":\"$arch\",\"os\":\"linux\"\|\"os\":\"linux\",\"architecture\":\"$arch\"" ||
			rot "Index $1 trägt $p nicht"
	done
}

# index_plattformen liest den Index $1 (Digest) auf ghcr.io ohne Pull und setzt D_amd64 und D_arm64 auf die Digests seiner zwei
# Plattform-Manifeste; jede andere Zusammensetzung (Zahl, Plattform, Digest ohne sha256) ist rot. Nie wird der Digest des Index selbst
# gezogen: ein Pull desselben Index-Digests für zwei Plattformen scheitert im klassischen Speicher des Docker-Daemons mit
# „cannot overwrite digest“ (rc.2, Job veroeffentlichen).
index_plattformen() {
	local liste p d n
	liste=$(docker buildx imagetools inspect "$GHCR_IMAGE@$1" \
		--format '{{range .Manifest.Manifests}}{{.Platform.OS}}/{{.Platform.Architecture}} {{.Digest}}{{"\n"}}{{end}}') ||
		rot "Index $1 nicht lesbar"
	n=$(printf '%s\n' "$liste" | grep -c . || true)
	[ "$n" -eq 2 ] || rot "Index $1 trägt $n statt 2 Plattformen"
	for p in $plattformen; do
		d=$(printf '%s\n' "$liste" | awk -v p="$p" '$1 == p { print $2 }')
		[[ "$d" =~ ^sha256:[0-9a-f]{64}$ ]] || rot "Index $1 trägt $p nicht (oder ohne gültigen Digest)"
		printf -v "D_${p#linux/}" '%s' "$d"
	done
}

# gegenprobe prüft den Index $1 (Digest) auf ghcr.io (Nr. 6 a): zwei Plattformen. Ist $2 `gleich`, müssen ihre Digests die zwei Einzel-Images
# dieses Laufs sein, die vor dem Tag geprüft sind (kein zweiter Pull). Sonst (Wiederholung) wird jedes Plattform-Manifest einzeln geprüft:
# Label und Binary des Baus, je ein Pull eines eigenen Digests.
gegenprobe() {
	index_plattformen "$1"
	if [ "${2:-}" = gleich ]; then
		[ "$D_amd64" = "$einzel_amd64" ] || rot "Index $1 trägt für linux/amd64 $D_amd64, nicht das geprüfte Image $einzel_amd64"
		[ "$D_arm64" = "$einzel_arm64" ] || rot "Index $1 trägt für linux/arm64 $D_arm64, nicht das geprüfte Image $einzel_arm64"
		return 0
	fi
	pruefe_plattform linux/amd64 "$GHCR_IMAGE@$D_amd64"
	pruefe_plattform linux/arm64 "$GHCR_IMAGE@$D_arm64"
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
	for d in "$einzel_amd64" "$einzel_arm64"; do
		[[ "$d" =~ ^sha256:[0-9a-f]{64}$ ]] || rot "Digest '$d' eines Einzel-Image fehlt oder ist kein sha256 (Bau-Job ohne Ergebnis)"
	done
	status "ghcr.io: Image linux/amd64 $einzel_amd64 und linux/arm64 $einzel_arm64 ohne Tag"
	# Vor dem Tag: beide Einzel-Images geprüft, der Index als Trockenlauf auf zwei Plattformen (ein Index ohne Tag lässt sich nicht pushen).
	pruefe_plattform linux/amd64 "$GHCR_IMAGE@$einzel_amd64"
	pruefe_plattform linux/arm64 "$GHCR_IMAGE@$einzel_arm64"
	roh=$(docker buildx imagetools create --dry-run "$GHCR_IMAGE@$einzel_amd64" "$GHCR_IMAGE@$einzel_arm64") ||
		rot "Index aus den Einzel-Images nicht zusammensetzbar"
	pruefe_index "Trockenlauf" "$roh"
	docker buildx imagetools create -t "$GHCR_IMAGE:$tag" "$GHCR_IMAGE@$einzel_amd64" "$GHCR_IMAGE@$einzel_arm64" ||
		rot "Index nach ghcr.io gescheitert"
	digest=$(index_digest "$GHCR_IMAGE:$tag") || rot "Digest von $GHCR_IMAGE:$tag nach dem Anlegen nicht lesbar"
	status "ghcr.io: $tag auf Index $digest"
	gegenprobe "$digest" gleich
fi

# Nr. 6 a: der Tag steht (im frischen Lauf mit dem Index), bei stabilem Tag rückt `latest` nach.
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
