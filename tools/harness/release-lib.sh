#!/usr/bin/env bash
# tools/harness/release-lib.sh — gemeinsame Funktionen der Release-Skripte (SPEC-218), nur zum Einlesen mit `source`.
# Die Skripte laufen auf dem Runner des Workflows `release`; sie tragen keinen Test in `make gates` (ADR-0035).

REGEX_TAG='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-((0|[1-9][0-9]*)|[0-9]*[A-Za-z-][0-9A-Za-z-]*)(\.((0|[1-9][0-9]*)|[0-9]*[A-Za-z-][0-9A-Za-z-]*))*)?$'
GHCR_IMAGE=${GHCR_IMAGE:-ghcr.io/pt9912/odata-recorder}
HUB_IMAGE=${HUB_IMAGE:-docker.io/pt9912/odata-recorder}
TAP_REPO=${TAP_REPO:-pt9912/homebrew-odata-recorder}
STATUS_DATEI=${STATUS_DATEI:-${RUNNER_TEMP:-/tmp}/release-status}

# status hält fest, was schon veröffentlicht ist (SPEC-218 Nr. 7 a).
status() {
	printf '%s\n' "$1" >>"$STATUS_DATEI"
}

# rot meldet den Grund $1 samt dem Stand der Veröffentlichung und endet mit 1 (SPEC-218 Nr. 4, 7 a).
rot() {
	{
		echo "release: rot: $1"
		if [ -s "$STATUS_DATEI" ]; then
			echo "release: Release unvollständig, schon veröffentlicht:"
			sed 's/^/  - /' "$STATUS_DATEI"
		elif [ -n "${RELEASE_BEREITS:-}" ]; then
			echo "release: Release unvollständig, schon veröffentlicht: $RELEASE_BEREITS"
		else
			echo "release: nichts veröffentlicht"
		fi
	} >&2
	if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
		{
			echo "### release rot"
			echo "$1"
			if [ -s "$STATUS_DATEI" ]; then
				echo
				echo "Release unvollständig; schon veröffentlicht:"
				sed 's/^/- /' "$STATUS_DATEI"
			elif [ -n "${RELEASE_BEREITS:-}" ]; then
				echo
				echo "Release unvollständig; schon veröffentlicht: $RELEASE_BEREITS"
			else
				echo "Nichts veröffentlicht."
			fi
		} >>"$GITHUB_STEP_SUMMARY"
	fi
	exit 1
}

# askpass legt in $1 ein Skript ab, das das Token des Tap aus der Umgebung liest; das Geheimnis steht in keinem Argument und keiner Datei.
askpass() {
	printf '#!/bin/sh\nprintf "%%s\\n" "$HOMEBREW_TAP_GITHUB_TOKEN"\n' >"$1"
	chmod 700 "$1"
}

# index_digest nennt den Digest des Index $1 (Registry mit Tag oder Digest); leer und Exit 1, wenn er nicht lesbar ist.
index_digest() {
	local d
	d=$(docker buildx imagetools inspect "$1" --format '{{.Manifest.Digest}}' 2>/dev/null) || return 1
	[[ "$d" =~ ^sha256:[0-9a-f]{64}$ ]] || return 1
	printf '%s\n' "$d"
}
