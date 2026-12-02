#!/usr/bin/env bash
# tools/harness/release-lib.sh — gemeinsame Funktionen der Release-Skripte (SPEC-218), nur zum Einlesen mit `source`.
# Die Skripte laufen auf dem Runner des Workflows `release`; sie tragen keinen Test in `make gates` (ADR-0035).

REGEX_TAG='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-((0|[1-9][0-9]*)|[0-9]*[A-Za-z-][0-9A-Za-z-]*)(\.((0|[1-9][0-9]*)|[0-9]*[A-Za-z-][0-9A-Za-z-]*))*)?$'
GHCR_IMAGE=${GHCR_IMAGE:-ghcr.io/pt9912/odata-recorder}
HUB_IMAGE=${HUB_IMAGE:-docker.io/pt9912/odata-recorder}
TAP_REPO=${TAP_REPO:-pt9912/homebrew-odata-recorder}
STATUS_DATEI=${STATUS_DATEI:-${RUNNER_TEMP:-/tmp}/release-status}
# WIEDERHOLUNG ist 1, sobald dieser Lauf einen Bestand aus einem früheren Lauf vorgefunden hat (SPEC-218 Nr. 7 b).
WIEDERHOLUNG=0

# status hält fest, was schon veröffentlicht ist (SPEC-218 Nr. 7 a).
status() {
	printf '%s\n' "$1" >>"$STATUS_DATEI"
}

# stand schreibt den Satz zur Veröffentlichung, eine Zeile je Aussage, nach der Standardausgabe.
stand() {
	if [ -s "$STATUS_DATEI" ]; then
		echo "Release unvollständig, schon veröffentlicht:"
		sed 's/^/  - /' "$STATUS_DATEI"
	fi
	if [ -n "${RELEASE_BEREITS:-}" ]; then
		echo "Release unvollständig, schon veröffentlicht: $RELEASE_BEREITS"
	fi
	if [ "$WIEDERHOLUNG" = 1 ]; then
		echo "Release unvollständig: Teile aus einem früheren Lauf sind bereits veröffentlicht (mindestens $GHCR_IMAGE; weitere Kanäle nicht gelesen)"
	fi
	if [ ! -s "$STATUS_DATEI" ] && [ -z "${RELEASE_BEREITS:-}" ] && [ "$WIEDERHOLUNG" != 1 ]; then
		echo "Nichts veröffentlicht"
	fi
}

# rot meldet den Grund $1 samt dem Stand der Veröffentlichung und endet mit 1 (SPEC-218 Nr. 4, 7 a).
rot() {
	{
		echo "release: rot: $1"
		stand | sed 's/^/release: /'
	} >&2
	if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
		{
			echo "### release rot"
			echo "$1"
			echo
			stand
		} >>"$GITHUB_STEP_SUMMARY"
	fi
	exit 1
}

# anmelden meldet an ghcr.io (Argument ghcr) oder zusätzlich an Docker Hub (Argument beide) an; die Passwörter allein über die
# Standardeingabe, aus GHCR_TOKEN, GITHUB_ACTOR, DOCKERHUB_USERNAME und DOCKERHUB_TOKEN der Umgebung. Jeder Job meldet selbst an.
anmelden() {
	printf '%s' "${GHCR_TOKEN:?Token des Laufs für ghcr.io fehlt}" | docker login ghcr.io -u "${GITHUB_ACTOR:?GITHUB_ACTOR fehlt}" --password-stdin >/dev/null ||
		rot "Anmeldung an ghcr.io gescheitert"
	[ "${1:-}" = beide ] || return 0
	printf '%s' "${DOCKERHUB_TOKEN:?Geheimnis DOCKERHUB_TOKEN nicht gesetzt}" | docker login docker.io -u "${DOCKERHUB_USERNAME:?Geheimnis DOCKERHUB_USERNAME nicht gesetzt}" --password-stdin >/dev/null ||
		rot "Anmeldung an Docker Hub gescheitert"
}

# askpass legt in $1 ein Skript ab, das das Token des Tap aus der Umgebung liest; das Geheimnis steht in keinem Argument und keiner Datei.
askpass() {
	printf '#!/bin/sh\nprintf "%%s\\n" "$HOMEBREW_TAP_GITHUB_TOKEN"\n' >"$1"
	chmod 700 "$1"
}

# index_digest nennt den Digest des Index $1 (Registry mit Tag oder Digest). Exit 0: Digest gelesen. Exit 1: die Registry meldet, dass es
# ihn nicht gibt (manifest unknown, not found, 404). Exit 2: jeder andere Fehler (Netz, Ratenlimit, Anmeldung, unlesbare Antwort);
# der Aufrufer wertet ihn rot, nie als „nicht vorhanden“.
index_digest() {
	local d fehler
	fehler=$(mktemp)
	if d=$(docker buildx imagetools inspect "$1" --format '{{.Manifest.Digest}}' 2>"$fehler"); then
		rm -f "$fehler"
		[[ "$d" =~ ^sha256:[0-9a-f]{64}$ ]] || return 2
		printf '%s\n' "$d"
		return 0
	fi
	if grep -qiE 'manifest unknown|not found|404|name unknown' "$fehler"; then
		rm -f "$fehler"
		return 1
	fi
	cat "$fehler" >&2
	rm -f "$fehler"
	return 2
}
