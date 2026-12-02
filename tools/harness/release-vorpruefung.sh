#!/usr/bin/env bash
# tools/harness/release-vorpruefung.sh — Vorprüfung des Workflows `release` vor jedem Push (SPEC-218 Nr. 4 und 9).
# Aufruf: release-vorpruefung.sh <tag|probe> [<Tag>]
#   tag    Nr. 2 b, c, d, die Geheimnisse, die Anmeldungen, bei stabilem Tag das Schreibrecht auf den Tap
#   probe  nur die Geheimnisse, die Anmeldungen und das Schreibrecht auf den Tap (workflow_dispatch, ohne Tag)
# Umgebung (nur hier, nie als Argument): DOCKERHUB_USERNAME, DOCKERHUB_TOKEN, HOMEBREW_TAP_GITHUB_TOKEN, GHCR_TOKEN, GITHUB_ACTOR.
# Ausgabe `tag=`, `version=` und `stabil=` nach $GITHUB_OUTPUT, wenn gesetzt. Jedes Rot nennt den Satz *nichts veröffentlicht*.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=release-lib.sh
source "$here/release-lib.sh"

modus=${1:-}
tag=${2:-}
case $modus in
tag) [ -n "$tag" ] || { echo "release-vorpruefung: Aufruf: tag <Tag>" >&2; exit 2; } ;;
probe) ;;
*) echo "release-vorpruefung: Aufruf: release-vorpruefung.sh <tag|probe> [<Tag>]" >&2; exit 2 ;;
esac

stabil=true
if [ "$modus" = tag ]; then
	# Nr. 2 b: Form des Tags.
	[[ "$tag" =~ $REGEX_TAG ]] || rot "Tag '$tag' ist kein SemVer-Tag vX.Y.Z[-Vorabteil] (Build-Metadaten mit + sind rot)"
	[[ "$tag" == *-* ]] && stabil=false
	# Nr. 2 c: annotiert und von origin/main erreichbar.
	[ "$(git cat-file -t "refs/tags/$tag" 2>/dev/null)" = tag ] || rot "Tag $tag ist nicht annotiert"
	git rev-parse --verify --quiet origin/main >/dev/null || rot "origin/main fehlt (flacher Klon?)"
	git merge-base --is-ancestor "refs/tags/$tag^{commit}" origin/main || rot "Commit von $tag ist von origin/main nicht erreichbar"
	# Nr. 2 d: die Notiz im getaggten Stand.
	notiz="docs/maintainer/release-notizen/$tag.md"
	[ -s "$notiz" ] || rot "Notiz $notiz fehlt oder ist leer"
	[ "$(head -n 1 "$notiz")" = "# odata-recorder $tag" ] || rot "erste Zeile von $notiz ist nicht '# odata-recorder $tag'"
fi

# Nr. 4 b: die Geheimnisse (das des Tap für einen stabilen Tag, in der Probe immer).
[ -n "${DOCKERHUB_USERNAME:-}" ] || rot "Geheimnis DOCKERHUB_USERNAME nicht gesetzt"
[ -n "${DOCKERHUB_TOKEN:-}" ] || rot "Geheimnis DOCKERHUB_TOKEN nicht gesetzt"
[ -n "${GHCR_TOKEN:-}" ] || rot "Token des Laufs für ghcr.io fehlt"
if [ "$modus" = probe ] || [ "$stabil" = true ]; then
	[ -n "${HOMEBREW_TAP_GITHUB_TOKEN:-}" ] || rot "Geheimnis HOMEBREW_TAP_GITHUB_TOKEN nicht gesetzt"
fi

# Nr. 4 c: Anmeldungen, das Passwort allein über die Standardeingabe.
printf '%s' "$GHCR_TOKEN" | docker login ghcr.io -u "${GITHUB_ACTOR:?GITHUB_ACTOR fehlt}" --password-stdin >/dev/null ||
	rot "Anmeldung an ghcr.io gescheitert"
printf '%s' "$DOCKERHUB_TOKEN" | docker login docker.io -u "$DOCKERHUB_USERNAME" --password-stdin >/dev/null ||
	rot "Anmeldung an Docker Hub gescheitert"

# Nr. 4 d: Schreibrecht auf den Tap.
if [ "$modus" = probe ] || [ "$stabil" = true ]; then
	arbeit=$(mktemp -d)
	trap 'rm -rf "$arbeit"' EXIT
	askpass "$arbeit/askpass"
	export GIT_ASKPASS="$arbeit/askpass" GIT_TERMINAL_PROMPT=0
	git clone --quiet --depth 1 "https://x-access-token@github.com/$TAP_REPO.git" "$arbeit/tap" ||
		rot "Klon des Tap $TAP_REPO gescheitert"
	(cd "$arbeit/tap" && git push --dry-run --quiet origin HEAD) || rot "kein Schreibrecht auf den Tap $TAP_REPO (git push --dry-run)"
fi

version=${tag#v}
echo "release-vorpruefung: grün ($modus${tag:+ $tag}, stabil=$stabil); nichts veröffentlicht"
if [ -n "${GITHUB_OUTPUT:-}" ]; then
	{
		echo "tag=$tag"
		echo "version=$version"
		echo "stabil=$stabil"
	} >>"$GITHUB_OUTPUT"
fi
