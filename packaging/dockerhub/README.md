# Docker-Hub-Darstellung

Quelle für die Darstellung von [`pt9912/odata-recorder`](https://hub.docker.com/r/pt9912/odata-recorder) auf Docker Hub (Repository vom User am 2026-12-02 angelegt).
Der Workflow `release` setzt diese Felder nicht; der Workflow `hub-description` überträgt sie ([Release-Ablauf](../../docs/maintainer/releasing.md), Vertrag `SPEC-218` Nr. 15).

| Feld auf Docker Hub | Quelle | Grenze | Stand |
|---|---|---|---|
| Kurzbeschreibung | [`description.txt`](description.txt), erste Zeile, Englisch | 100 Zeichen (97) | **bestätigt** vom User am 2026-12-02; Workflow `hub-description` |
| Übersicht | [`overview.md`](overview.md), Englisch, Markdown, ohne Versionsnummer | 25.000 Zeichen | geschrieben; Workflow `hub-description` |

Der Workflow [`hub-description`](../../.github/workflows/hub-description.yml) und das Skript [`tools/harness/hub-beschreibung.sh`](../../tools/harness/hub-beschreibung.sh) setzen beide Felder in einem Lauf, wenn sich etwas unter `packaging/dockerhub/` auf `main` ändert, und auf Anstoß von Hand: auf GitHub *Actions* → *hub-description* → *Run workflow* (Zweig `main`).
Der Lauf prüft die Längen, meldet sich mit `DOCKERHUB_USERNAME` und `DOCKERHUB_TOKEN` an, setzt beide Felder, verlangt HTTP 200 und liest die Seite danach öffentlich gegen; weicht sie von den Dateien ab, ist er rot.

Ungeprüft bis zum ersten Lauf: die Antwort der Hub-API (Anmeldung, `PATCH`, Gegenlesen) und ob das Token Schreibrecht auf die Beschreibung hat; im Vorbild `d-check` scheiterte der Lauf an einem Token mit Scope *Read, Write* statt *Read, Write, Delete*.
Kein Gate prüft Länge oder Inhalt der Dateien vor dem Lauf.
