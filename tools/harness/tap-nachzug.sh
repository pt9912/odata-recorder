#!/usr/bin/env bash
# tools/harness/tap-nachzug.sh — zieht die Formel des Release in den Tap nach (SPEC-218 Nr. 6 d): lädt das Asset odata-recorder.rb des
# Tags, prüft vier URLs mit diesem Tag, schreibt Formula/odata-recorder.rb und pusht nur bei Änderung.
# Umgebung: TAG, HOMEBREW_TAP_GITHUB_TOKEN, GH_TOKEN und GH_REPO (gh), optional TAP_REPO.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=release-lib.sh
source "$here/release-lib.sh"

: "${TAG:?tap-nachzug: TAG fehlt}"
: "${HOMEBREW_TAP_GITHUB_TOKEN:?tap-nachzug: HOMEBREW_TAP_GITHUB_TOKEN fehlt}"

arbeit=$(mktemp -d)
trap 'rm -rf "$arbeit"' EXIT

gh release download "$TAG" --pattern odata-recorder.rb --dir "$arbeit" || rot "Formel aus dem Release $TAG nicht ladbar; Tap nicht geschrieben"
urls=$(grep -E '^[[:space:]]*url[[:space:]]' "$arbeit/odata-recorder.rb" || true)
gesamt=$(printf '%s\n' "$urls" | grep -c . || true)
passend=$(printf '%s\n' "$urls" | grep -cF "/releases/download/$TAG/" || true)
[ "$gesamt" -eq 4 ] && [ "$passend" -eq 4 ] ||
	rot "die Formel trägt nicht vier URLs mit $TAG ($gesamt Zeilen, $passend mit $TAG); Tap nicht geschrieben"

! grep -q '__' "$arbeit/odata-recorder.rb" || rot "die Formel trägt einen nicht ersetzten Platzhalter; Tap nicht geschrieben"
gh release download "$TAG" --pattern SHA256SUMS --dir "$arbeit" || rot "SHA256SUMS aus dem Release $TAG nicht ladbar; Tap nicht geschrieben"
for p in darwin-amd64 darwin-arm64 linux-amd64 linux-arm64; do
	d=$(awk -v n="odata-recorder-$p" '$2 == n { print $1 }' "$arbeit/SHA256SUMS")
	[[ "$d" =~ ^[0-9a-f]{64}$ ]] && grep -qF "sha256 \"$d\"" "$arbeit/odata-recorder.rb" ||
		rot "der Digest von odata-recorder-$p in der Formel ist nicht der aus SHA256SUMS; Tap nicht geschrieben"
done

askpass "$arbeit/askpass"
export GIT_ASKPASS="$arbeit/askpass" GIT_TERMINAL_PROMPT=0
git clone --quiet --depth 1 "https://x-access-token@github.com/$TAP_REPO.git" "$arbeit/tap" || rot "Klon des Tap gescheitert"
mkdir -p "$arbeit/tap/Formula"
cp "$arbeit/odata-recorder.rb" "$arbeit/tap/Formula/odata-recorder.rb"
cd "$arbeit/tap"
if [ -z "$(git status --porcelain Formula/odata-recorder.rb)" ]; then
	echo "tap-nachzug: der Tap steht schon auf $TAG; nichts zu tun"
	exit 0
fi
git add Formula/odata-recorder.rb
git -c user.name="github-actions[bot]" -c user.email="41898282+github-actions[bot]@users.noreply.github.com" \
	commit --quiet -m "odata-recorder ${TAG#v}"
git push --quiet origin HEAD || rot "Push in den Tap gescheitert"
echo "tap-nachzug: $TAP_REPO auf $TAG"
