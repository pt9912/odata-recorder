# odata-recorder

[English](README.md) · **Deutsch**

> **Zeichnet die Kommunikation zwischen Ihrem OData-Client und einem OData-Dienst auf, spielt sie ohne Dienst reproduzierbar wieder ab und stellt daraus einen zustandsbehafteten OData-Mockdienst bereit.**

## Was ist odata-recorder?

`odata-recorder` ist ein Werkzeug für Softwareentwickler und Testautomatisierung.
Es vermittelt zwischen einem OData-Client und einem bestehenden OData-Dienst,
zeichnet die HTTP/OData-Austausche in Recording-Sessions auf und gibt sie später
deterministisch wieder. Auf Grundlage der Metadaten und der aufgezeichneten Daten
stellt es außerdem einen lokal veränderbaren Mockdienst bereit, mit
CRUD-Operationen, Abfrageoptionen, isolierten Workspaces und Snapshots.
Integrationstests laufen so ohne dauerhaft erreichbaren Produktiv- oder
Testserver. Es richtet sich an Entwickler, Tester und CI-Systeme. Der erste
Abnahmeumfang ist OData V4 mit JSON und XML-Metadaten. Die Anforderungen stehen im
[Lastenheft](spec/lastenheft.md).

## Was kann ich damit tun?

Sie können eine veröffentlichte Version installieren (siehe unten) oder das
Binary mit `make build` aus dem Quellstand bauen (Image `odata-recorder:build`)
und mit dem Kommando `start` starten; `version` gibt die Version aus. Es bietet:

- die Betriebsarten `record` (an den Upstream weiterleiten und aufzeichnen),
  `replay` (aus den Aufzeichnungen antworten), `mock` (CRUD und Abfrageoptionen
  auf importierten Daten) und `hybrid` (zuerst der Mock, Aufzeichnungen oder
  Upstream nur, wo Sie es freigeben);
- eine Admin-Schnittstelle für Sessions, Imports, Workspaces und Snapshots;
- HTTPS für den Dienst und für die Admin-Schnittstelle.

OData V4 ist der volle Umfang. Für OData V2 laufen die Modi `record`, `replay`
und `mock` lesend, mit Grenzen: Der Mock weist Schreibzugriffe mit `ODR-E6006`
(HTTP 501) ab, der Modus `hybrid` startet bei einem Service der Version 2.0
nicht, und `$expand`, die Ausführung von Funktionsimporten und Folgeseiten des
Paging liegen außerhalb des Umfangs. Die Einzelheiten nennt das Kapitel
„OData V2“ des Benutzerhandbuchs.

Die Bedienung beschreibt das [Benutzerhandbuch](docs/user/benutzerhandbuch.md).
Die Erstabnahme gegen die Anforderungen ist erteilt.

Installation mit Homebrew (Linux und macOS):

```sh
brew install pt9912/odata-recorder/odata-recorder
```

Wer den Tap zuerst einbindet und die Formel mit dem Kurznamen installiert,
muss ihn vorher freigeben; sonst lehnt Homebrew die Formel ab (`untrusted tap`):

```sh
brew tap pt9912/odata-recorder
brew trust pt9912/odata-recorder
brew install odata-recorder
```

Das Image gibt es auf `ghcr.io/pt9912/odata-recorder` und
`docker.io/pt9912/odata-recorder`, je Version mit dem Tag `vX.Y.Z` (zum Beispiel
`v1.0.0`); `latest` zeigt auf eine stabile Version. Binaries für Linux und macOS
(`amd64`, `arm64`) mit `SHA256SUMS` hängen an den
[GitHub-Releases](https://github.com/pt9912/odata-recorder/releases). Wie ein
Release entsteht: [`docs/maintainer/releasing.md`](docs/maintainer/releasing.md).

Das [Lastenheft](spec/lastenheft.md) (abgenommen) legt die Anforderungen mit
Akzeptanzkriterien fest, die [Spezifikation](spec/spezifikation.md) die
technischen Details und die [Architektur](spec/architecture.md) die Komponenten.
`make help` zeigt alle Targets.

## Warum odata-recorder?

Integrationstests gegen OData-Dienste brauchen häufig einen erreichbaren Dienst
mit passendem Datenbestand. Das macht lokale Umgebungen und CI-Läufe aufwendig,
langsam und schwer reproduzierbar, und Tests können den Dienst unbeabsichtigt
verändern. Für viele dieser Tests ist nicht der Dienst der Gegenstand, sondern das
aus Sicht des Clients beobachtbare Verhalten. Genau dieses Verhalten zeichnet
`odata-recorder` auf und macht es offline wiederholbar.

## Kerngedanke

Eine Aufzeichnung enthält nicht zwingend einen vollständigen Datenbestand. Der
Recorder täuscht keine Vollständigkeit vor: Unvollständige Abdeckung bleibt
erkennbar, und ein Speicherfehler wird gemeldet statt als erfolgreiche Aufzeichnung
ausgegeben. Eine vollständige Simulation beliebiger Geschäftslogik wird nicht
verlangt.

## Was macht es vertrauenswürdig?

- **Prozess:** [`AGENTS.md`](AGENTS.md) (Hard Rules: die Regeln, die jede Änderung einhalten muss), [`harness/README.md`](harness/README.md) (Source Precedence: welche Quelle bei Konflikt gewinnt, und die Gates).
- **Verträge:** [`spec/lastenheft.md`](spec/lastenheft.md) (`LH-*`-IDs mit Akzeptanzkriterien), danach [`spec/spezifikation.md`](spec/spezifikation.md) und [`spec/architecture.md`](spec/architecture.md).
- **Gates:** `make gates` führt die Gates aus; welche es sind und was jedes prüft, steht in [`harness/README.md` §Sensors](harness/README.md#sensors-feedback-gates).
- **Auditierbarkeit:** Entscheidungen in [`docs/plan/adr/`](docs/plan/adr/), Planung in [`docs/plan/planning/`](docs/plan/planning/).
- **Rückverfolgbarkeit:** `make doc-trace` gibt die Requirements Traceability Matrix aus (Anforderung, Entscheidungen, Slices); sie ist ein Bericht und kein Gate.

## Lizenz

[MIT](LICENSE)
