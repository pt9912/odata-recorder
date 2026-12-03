#!/usr/bin/env bash
# tools/harness/hub-beschreibung.sh — setzt Kurzbeschreibung und Übersicht der Docker-Hub-Seite aus packaging/dockerhub/ (SPEC-218 Nr. 15).
# Läuft auf dem Runner des Workflows `hub-description`; ein Test in `make gates` fehlt (ADR-0035, SPEC-218 Nr. 11 p).
# Eingabe allein über die Umgebung: DOCKERHUB_USERNAME und DOCKERHUB_TOKEN (nie als Argument, nie in einer Datei des Arbeitsbaums, nie in der Ausgabe).
# Ablauf: Länge prüfen, Anmeldung (JWT), PATCH mit `description` und `full_description`, Status 200, danach GET und Vergleich mit den Dateien; jedes Rot endet mit 1.
set -euo pipefail
# Zeichen zählen, nicht Bytes (die Längen sind Zeichen).
export LC_ALL=C.UTF-8

HUB_API=${HUB_API:-https://hub.docker.com}
HUB_REPO=${HUB_REPO:-pt9912/odata-recorder}
QUELLE=${QUELLE:-packaging/dockerhub}
GRENZE_KURZ=100
GRENZE_UEBERSICHT=25000

rot() {
	echo "hub-description: rot: $1" >&2
	exit 1
}

[ -n "${DOCKERHUB_USERNAME:-}" ] || rot "DOCKERHUB_USERNAME fehlt"
[ -n "${DOCKERHUB_TOKEN:-}" ] || rot "DOCKERHUB_TOKEN fehlt"
export DOCKERHUB_USERNAME DOCKERHUB_TOKEN

kurz_datei="$QUELLE/description.txt"
uebersicht_datei="$QUELLE/overview.md"
[ -s "$kurz_datei" ] || rot "$kurz_datei fehlt oder ist leer"
[ -s "$uebersicht_datei" ] || rot "$uebersicht_datei fehlt oder ist leer"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# Docker Hub misst Zeichen, nicht Bytes.
head -n 1 "$kurz_datei" | tr -d '\r\n' >"$tmp/kurz.txt"
n=$(LC_ALL=C.UTF-8 wc -m <"$tmp/kurz.txt")
[ "$n" -ge 1 ] || rot "$kurz_datei: erste Zeile leer"
[ "$n" -le "$GRENZE_KURZ" ] || rot "$kurz_datei: $n Zeichen, erlaubt $GRENZE_KURZ"
m=$(LC_ALL=C.UTF-8 wc -m <"$uebersicht_datei")
[ "$m" -le "$GRENZE_UEBERSICHT" ] || rot "$uebersicht_datei: $m Zeichen, erlaubt $GRENZE_UEBERSICHT"

# Anmeldung: das Geheimnis geht aus der Umgebung über stdin in den Body, nicht über ein Argument.
code=$(jq -n '{username: env.DOCKERHUB_USERNAME, password: env.DOCKERHUB_TOKEN}' |
	curl -sS -o "$tmp/login.json" -w '%{http_code}' -H 'Content-Type: application/json' --data-binary @- "$HUB_API/v2/users/login") ||
	rot "Anmeldung: curl gescheitert"
[ "$code" = 200 ] || rot "Anmeldung: HTTP $code (Antwort nicht gezeigt)"
jwt=$(jq -r '.token // empty' "$tmp/login.json")
[ -n "$jwt" ] || rot "Anmeldung: Antwort ohne Token"

# Body als JSON: jq kodiert Anführungszeichen, Umbrüche und Nicht-ASCII.
jq -n --rawfile d "$tmp/kurz.txt" --rawfile f "$uebersicht_datei" '{description: $d, full_description: $f}' >"$tmp/patch.json"

# Der Kopf mit dem Token geht über die Konfiguration auf stdin, nicht über argv.
code=$(printf 'header = "Authorization: JWT %s"\n' "$jwt" |
	curl -sS -K - -X PATCH -o "$tmp/patch-antwort.json" -w '%{http_code}' -H 'Content-Type: application/json' --data-binary @"$tmp/patch.json" "$HUB_API/v2/repositories/$HUB_REPO/") ||
	rot "PATCH: curl gescheitert"
if [ "$code" != 200 ]; then
	meldung=$(jq -r '(.message // .detail // .errinfo // empty) | tostring' "$tmp/patch-antwort.json" 2>/dev/null | head -c 300 || true)
	rot "PATCH: HTTP $code ${meldung:+($meldung) }- Token ohne Schreibrecht auf $HUB_REPO? (Scope read/write/delete nötig)"
fi

# Gegenlesen: die öffentliche Seite, ohne Anmeldung; Zeilenumbrüche am Ende bleiben außer Betracht (die Ersetzung `$(…)` streift sie ab;
# `sub` von jq 1.7 verschiebt bei Nicht-ASCII die Stellen und taugt dafür nicht).
printf '%s' "$(cat "$uebersicht_datei")" >"$tmp/soll-uebersicht.txt"
printf '%s' "$(cat "$tmp/kurz.txt")" >"$tmp/soll-kurz.txt"
gelesen=0
for versuch in 1 2 3; do
	code=$(curl -sS -o "$tmp/get.json" -w '%{http_code}' "$HUB_API/v2/repositories/$HUB_REPO/") || code=0
	if [ "$code" = 200 ]; then
		printf '%s' "$(jq -j '.full_description // ""' "$tmp/get.json")" >"$tmp/ist-uebersicht.txt"
		printf '%s' "$(jq -j '.description // ""' "$tmp/get.json")" >"$tmp/ist-kurz.txt"
		if cmp -s "$tmp/soll-uebersicht.txt" "$tmp/ist-uebersicht.txt" && cmp -s "$tmp/soll-kurz.txt" "$tmp/ist-kurz.txt"; then
			gelesen=1
			break
		fi
	fi
	[ "$versuch" = 3 ] || sleep 3
done
if [ "$gelesen" != 1 ]; then
	echo "hub-description: soll Übersicht $(wc -m <"$tmp/soll-uebersicht.txt") Zeichen sha256 $(sha256sum <"$tmp/soll-uebersicht.txt" | cut -d' ' -f1)" >&2
	if [ -f "$tmp/ist-uebersicht.txt" ]; then
		echo "hub-description: ist  Übersicht $(wc -m <"$tmp/ist-uebersicht.txt") Zeichen sha256 $(sha256sum <"$tmp/ist-uebersicht.txt" | cut -d' ' -f1)" >&2
	fi
	rot "Gegenlesen: die Seite weicht von den Dateien ab (letzter GET: HTTP $code)"
fi

echo "hub-description: gesetzt und gegengelesen für $HUB_REPO: Kurzbeschreibung $(wc -m <"$tmp/soll-kurz.txt") Zeichen, Übersicht $(wc -m <"$tmp/soll-uebersicht.txt") Zeichen, sha256 $(sha256sum <"$tmp/soll-uebersicht.txt" | cut -d' ' -f1)"
