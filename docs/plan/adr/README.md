# ADR-Index — OData Recorder

> **Derivativ:** Quelle der Wahrheit sind die ADR-Dateien; dieser Index ist
> eine Bequemlichkeits-Sicht — bei jedem neuen/akzeptierten ADR mitziehen.

| ID | Titel | Status | Bezug |
|---|---|---|---|
| [ADR-0001](0001-implementierungssprache-go.md) | Go als Implementierungssprache | Accepted | `LH-QA-06`, `LH-RB-03` |
| [ADR-0002](0002-architektur-gate-a-check.md) | Architektur-Gate mit a-check | Accepted | `LH-QA-06` |
| [ADR-0003](0003-lint-profil-golangci.md) | Lint-Profil mit golangci-lint | Accepted | — |
| [ADR-0004](0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md) | Verträge der Harness-Werkzeuge im Ordner harness | Accepted | `LH-QA-06` |
| [ADR-0005](0005-gegenproben-ausserhalb-der-gate-kette.md) | Gegenproben außerhalb der Gate-Kette, nur bei geänderter Eingabe | Accepted | — |
| [ADR-0006](0006-sqlite-bibliothek-ohne-native-abhaengigkeit.md) | SQLite-Bibliothek ohne native Abhängigkeit | Accepted | — |
| [ADR-0007](0007-race-detektor-im-gate.md) | Race-Detektor im Gate | Accepted | `LH-QA-03`, `LH-QA-06` |
| [ADR-0008](0008-blob-bereinigung-im-betrieb-waechter-und-zurueckstellen.md) | Blob-Bereinigung im laufenden Betrieb mit Wächter und Zurückstellen | Accepted | `LH-RB-04`, `LH-FA-03`, `LH-QA-03` |
| [ADR-0009](0009-groessenmarke-als-gate-mit-messung-durch-den-host.md) | Größenmarke als Gate, der Host misst, ein Programm im Container urteilt | Accepted | `LH-QA-06` |
| [ADR-0010](0010-groesse-der-guide-dateien-als-gate.md) | Größe der Guide-Dateien als Gate, Grenze auf dem Ist-Stand | Accepted | `LH-QA-06` |
| [ADR-0011](0011-versionierter-adapter-fuer-odata-v2.md) | Versionierter Adapter für OData V2: versionsneutrale Ports, Implementierung je Version, ein Satz je Service | Superseded by [ADR-0014](0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) | `LH-FA-17`, `LH-RB-01`, `LH-QA-05` |
| [ADR-0012](0012-pruefpakete-unter-tests-als-eigene-schicht-des-architektur-gates.md) | Prüfpakete unter tests/ als eigene Schicht des Architektur-Gates | Accepted | `LH-QA-06` |
| [ADR-0013](0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md) | Zeitbudget der Gegenproben als Soll mit Messvorschrift, Frist je Fall bleibt die Schwelle | Superseded by [ADR-0033](0033-gegenproben-ohne-image-export-soll-bleibt.md) | `LH-QA-06` |
| [ADR-0014](0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) | Versionierter Adapter für OData V2, das Modell wächst um versionsneutrale Elemente, die der V2-Umfang verlangt (ersetzt [ADR-0011](0011-versionierter-adapter-fuer-odata-v2.md)) | Accepted | `LH-FA-17`, `LH-FA-08`, `LH-RB-01`, `LH-QA-02` |
| [ADR-0030](0030-eingecheckte-gate-staempel-mit-voller-gegenprobe.md) | Je Gate ein eingecheckter Stempel über seine Eingaben, `make gates-voll` als Gegenprobe | Proposed | `LH-QA-06` |
| [ADR-0031](0031-arbeitscontainer-mit-eigenem-daemon-privilegiert-unter-festen-limits.md) | Arbeitscontainer: privilegiert mit eigenem Docker-Daemon, feste Limits, eigenes Netz, kein Zugriff auf Daemon und Dateien des Hosts | Accepted | `LH-QA-06`, `LH-RB-03` |
| [ADR-0032](0032-schluesselverwaltung-des-arbeitscontainers.md) | Schlüsselverwaltung des Arbeitscontainers: Entwickler erzeugt das Paar, Host-Schlüssel stabil im Zustand, Dienst nur auf der Schleife des Hosts | Accepted | `LH-RB-04`, `LH-RB-03` |
| [ADR-0033](0033-gegenproben-ohne-image-export-soll-bleibt.md) | Gegenproben ohne Image-Export, das Soll von 120 s bleibt (ersetzt [ADR-0013](0013-zeitbudget-der-gegenproben-als-soll-mit-messvorschrift.md)) | Accepted | `LH-QA-06` |
| [ADR-0034](0034-release-bei-tag-push-image-binaries-homebrew.md) | Release bei Tag-Push: eigener Workflow prüft und veröffentlicht Image (ghcr.io, Docker Hub), Binaries und Homebrew-Formel | Accepted; die Prüfung durch ein Programm mit Gate ersetzt [ADR-0035](0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md), die Emulation von `arm64` ersetzt [ADR-0036](0036-release-baut-jede-plattform-nativ-ohne-qemu.md) | `LH-RB-03`, `LH-QA-06` |
| [ADR-0035](0035-release-vorpruefung-als-shell-ohne-programm-und-gate.md) | Vorprüfung des Release als Shell im Workflow, ohne eigenes Programm und Gate (ersetzt [ADR-0034](0034-release-bei-tag-push-image-binaries-homebrew.md) allein in diesem Punkt) | Accepted | `LH-RB-03` |
| [ADR-0036](0036-release-baut-jede-plattform-nativ-ohne-qemu.md) | Das Release baut und prüft jede Plattform nativ auf einem Runner ihrer Architektur, ohne QEMU (ersetzt [ADR-0034](0034-release-bei-tag-push-image-binaries-homebrew.md) allein in der Emulation von `arm64`) | Accepted | `LH-RB-03`, `LH-QA-06` |
| [ADR-0037](0037-einstellungen-und-verwaltung-auch-per-kommandozeile.md) | Jede Einstellung und jeder Verwaltungsvorgang gehen auch über Kommandos und Optionen (Tabelle, Eigenbau-Parser, Admin-Client im Paket cli; Lastenheft-Vorschlag offen) | Proposed | `LH-FA-13`, `LH-QA-05`, `LH-QA-04`, `LH-RB-04` |

## Konventionen

- ADRs sind nach `Accepted` **immutable** (siehe Baseline-Regelwerk `modul-04-adrs.md`).
- Schärfungen entstehen als neue ADR mit `Supersedes ADR-NNNN`.
- Bei `Accepted`: diesen Index aktualisieren (Status, Datum).
- Jede ADR deklariert im `**Schärft:**`-Feld *aufwärts*, welche Spec-Stelle
  sie verbindlich macht; Prozess-ADRs ohne Spec-Stratum tragen `—`.
