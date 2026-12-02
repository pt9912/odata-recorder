#!/usr/bin/env bash
# tools/harness/release-github.sh — GitHub-Release am Tag anlegen oder fortsetzen (SPEC-218 Nr. 5 e, 6 c, 7 b).
# Aufruf: release-github.sh <Tag> <stabil|vorab> <Index-Digest> <Verzeichnis der Binaries>
# Umgebung: GH_TOKEN, GH_REPO (gh). Bei stabilem Tag füllt es die Formel aus Vorlage und SHA256SUMS und legt sie als Asset bei.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=release-lib.sh
source "$here/release-lib.sh"

tag=${1:?Aufruf: <Tag> <stabil|vorab> <Digest> <Verzeichnis>}
art=${2:?}
digest=${3:?}
bins=${4:?}
version=${tag#v}
notiz="docs/maintainer/release-notizen/$tag.md"
[ -s "$notiz" ] || rot "Notiz $notiz fehlt"

assets=(odata-recorder-linux-amd64 odata-recorder-linux-arm64 odata-recorder-darwin-amd64 odata-recorder-darwin-arm64 SHA256SUMS)
if [ "$art" = stabil ]; then
	"$here/homebrew-formel-fuellen.sh" "$tag" "$bins/SHA256SUMS" packaging/homebrew-tap/odata-recorder.rb.tmpl "$bins/odata-recorder.rb" ||
		rot "Formel nicht gefüllt"
	assets+=(odata-recorder.rb)
fi

arbeit=$(mktemp -d)
trap 'rm -rf "$arbeit"' EXIT
{
	cat "$notiz"
	printf '\n## Image\n\nPin für `%s` und `%s`: `%s`\n' "$GHCR_IMAGE" "$HUB_IMAGE" "$digest"
} >"$arbeit/notiz.md"

if gh release view "$tag" >/dev/null 2>&1; then
	# Nr. 7 b: ein bestehendes Release wird weiterverwendet; ein Asset gleichen Namens mit anderem Digest ist rot.
	WIEDERHOLUNG=1
	vorhanden=$(gh release view "$tag" --json assets -q '.assets[].name')
	for a in "${assets[@]}"; do
		if grep -qxF "$a" <<<"$vorhanden"; then
			gh release download "$tag" --pattern "$a" --dir "$arbeit/alt" >/dev/null || rot "Asset $a nicht ladbar"
			cmp -s "$arbeit/alt/$a" "$bins/$a" || rot "Asset $a des Release $tag hat einen anderen Digest"
		else
			gh release upload "$tag" "$bins/$a" || rot "Upload von $a gescheitert"
		fi
	done
else
	flags=(--verify-tag --title "odata-recorder $tag" --notes-file "$arbeit/notiz.md")
	[ "$art" = stabil ] || flags+=(--prerelease)
	files=()
	for a in "${assets[@]}"; do files+=("$bins/$a"); done
	gh release create "$tag" "${files[@]}" "${flags[@]}" || rot "Release $tag nicht angelegt"
fi
status "GitHub-Release $tag mit ${#assets[@]} Assets"
echo "release: GitHub-Release $tag bereit"
