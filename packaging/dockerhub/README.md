# Docker-Hub-Darstellung

Quelle für die Darstellung von [`pt9912/odata-recorder`](https://hub.docker.com/r/pt9912/odata-recorder) auf Docker Hub (Repository vom User am 2026-12-02 angelegt).
Der Workflow `release` setzt diese Felder nicht; der Maintainer überträgt sie von Hand ([ADR-0034](../../docs/plan/adr/0034-release-bei-tag-push-image-binaries-homebrew.md), [Release-Ablauf](../../docs/maintainer/releasing.md)).

| Feld auf Docker Hub | Quelle | Grenze | Stand |
|---|---|---|---|
| Kurzbeschreibung | [`description.txt`](description.txt), erste Zeile, Englisch | 100 Zeichen (97) | **bestätigt** vom User am 2026-12-02; auf der Docker-Hub-Seite von Hand zu setzen, nicht geprüft |
| Übersicht | nach [`README.md`](../../README.md), ohne Versionsnummer | 25.000 Zeichen | nicht geschrieben |

Die Kurzbeschreibung ist bestätigt; ob sie auf Docker Hub schon gesetzt ist, ist nicht geprüft, der Maintainer setzt sie von Hand.
Kein Gate prüft Länge oder Inhalt der Datei.
