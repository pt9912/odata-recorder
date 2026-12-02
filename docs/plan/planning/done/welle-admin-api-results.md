# Welle welle-admin-api — Admin-API und Authentisierung — Closure-Notiz

> **Zitier-Form** *(bleibt stehen — Norm, kein Ausfüll-Hinweis).* Dieses
> Artefakt friert ein; was es zitiert, bewegt sich weiter. Deshalb: **Kennung,
> nicht Adresse** — `slice-<Kennung>` statt seines Lifecycle-Pfads, `make <target>`
> statt eines Links auf die Sensor-Datei, eine Baseline-Stelle als
> `v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt> statt als Link
> (Baseline-Regelwerk `grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt). Adoptierter Tag: `v6.18.1`.

**Welle:** welle-admin-api
**Abschluss:** 2026-11-29
**Verantwortlich:** pt9912

## Was wurde geliefert?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — *was gelernt wurde*: geliefert · was
funktionierte · was anders lief. Mit ID-Bezug, wo es einen gibt.

24 Slices der Welle, alle in `done/`: `slice-inspection-use-case`, `slice-inspection-coverage-diagnose`, `slice-admin-listener-token`, `slice-admin-rahmen`, `slice-admin-authentisierung`, `slice-admin-lebenszyklus`, `slice-admin-fehlerabbildung`, `slice-admin-abweisen-audit`, `slice-admin-tls`, `slice-admin-sessions`, `slice-admin-sessions-beenden`, `slice-admin-inspektion`, `slice-admin-imports`, `slice-admin-imports-audit`, `slice-admin-workspaces`, `slice-admin-workspaces-audit`, `slice-token-datei-wettlauf`, `slice-test-security`, `slice-bootstrap-m6-endpunkte`, `slice-bootstrap-m6-listener`, `slice-bootstrap-m6-transport`, `slice-bootstrap-m6`, `slice-admin-tls-betrieb`, `slice-admin-abweisen-begrenzen`. Die Welle trägt den Meilenstein M6.

- **Admin-Listener** in jedem Modus, Loopback als Default, Token-Datei, Bearer-Token mit `ODR-E2101`, TLS und Start-Prüfung außerhalb von Loopback (`LH-FA-13`, `LH-QA-04`, `LH-RB-02`).
- **17 Endpunkte unter `/__admin` und `GET /healthz`:** Sessions, Exchanges, Coverage, Diagnose, Imports, Workspaces, Reset, Snapshots und Restore (`LH-FA-13`, `LH-FA-18`, `LH-FA-09`, `LH-FA-10`, `LH-FA-11`), mit `InspectionUseCase`.
- **Audit** je Schreibendpunkt und beim Abweisen, die Einträge des Abweisens begrenzt auf 20 je 60 s (`LH-RB-04`).
- **Composition Root** mit M6-Test (`TestM6Rundlauf`, `TestM6AbweisungOhneAenderung`) und Stufe `TestE2EAdmin`; Handbuch-Kapitel *Admin-Schnittstelle* und *TLS der Admin-Schnittstelle*.
- **Sicherheitsnachweis** `make test-security` in der Gate-Kette (`LH-QA-04`).
- **M6 erreicht.**

**Benannte Grenzen:** fehlerhafte Admin-Anfragen mit gültigem Token am Programm in drei Formen (vom Owner anerkannt); `LH-FA-09` und `LH-FA-10` nicht in jedem Kriterium über den Admin-Listener; kein Zugriff von einem anderen Host; begrenzt sind die Audit-Einträge des Abweisens, nicht die Fehlversuche selbst; im Handbuch kein gebundenes Beispiel für den Admin-Listener (`SPEC-200` Nr. 6 d). Grenzen je Anforderung: [Beleg-Stand zur Erstabnahme](../beleg-erstabnahme.md).

## Was hat funktioniert?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3.

- **Schnitt vor dem Code** (`SPEC-128` Nr. 1): Token-Authentisierung, Sessions, Imports, Workspaces, Inspektion und Composition Root liefen als Teile nacheinander, je einzeln lieferbar (Drift-Log der Roadmap).
- **Verträge vor dem Code:** die Antworten und Fehler der Endpunkte stehen in der Spezifikation (`SPEC-292`, `SPEC-293`, `SPEC-297`, `SPEC-298`); Rückgaben zu Randformen gingen an den Architect und nicht in den Code.
- **Admin-Dienste ohne Listener:** Rahmen, Endpunkte und TLS-Funktionen entstanden bei unverändertem Binary; der Composition Root hat sie danach in vier Teilen sichtbar gemacht.

## Was ging anders als geplant?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — jede Zeile möglichst mit der Konsequenz,
die daraus schon gezogen wurde (Folge-Slice, Spec-Version).

- **Start vor dem Welle-Trigger:** die Welle ist über Ausnahmen je Slice gebaut worden; ihr Start-Trigger (`welle-betrieb` in `done/`) trat erst nach ihrem letzten Slice ein. Der User hat die Ausnahmen bestätigt, für `slice-bootstrap-m6-listener` rückwirkend.
- **Aus 8 geplanten Slices (Stand 2026-10-30) wurden 24:** die Schätzungen lagen mehrfach weit über der Schnittgrenze.
- **Zwei Fixes kamen dazu:** `slice-token-datei-wettlauf` (`make test` unter Last rot) und `slice-admin-abweisen-begrenzen` (Einträge des Abweisens ohne Grenze; Entscheidung des Users, `SPEC-301`).
- **Wächter fertiger Slices verboten die Verdrahtung:** vier Tests verlangten ein unverändertes Binary und verboten `src/bootstrap` den Import von `admin`; `slice-admin-tls-betrieb` wurde dafür abgetrennt, `slice-bootstrap-m6-endpunkte` hat die Wächter durch Fänger der Verdrahtung ersetzt.
- **`LH-FA-14` bei vollem Speicher** ließ sich nicht je Austausch markieren. *Konsequenz:* Entscheidung des Owners, Lastenheft 0.10.0.

## Messpunkte der Größenmarke

Regeln dieser Sektion: `SPEC-128` Nr. 9 — Auslastung gleich Messung am Ende geteilt durch die Marke; über 1,00 oder unter 0,45 meldet der Planner dem Architect. *S* die Schätzung, *E* die Messung am Ende, beide aus den Plänen der Slices (bei der Closure abgelesen, nicht neu gemessen).

| Slice | *S* | Marke | *E* | *E* ÷ *S* | *E* ÷ Marke |
|---|---|---|---|---|---|
| `slice-inspection-use-case` | 1845 | 2500 | 1408 | 0,76 | 0,56 |
| `slice-inspection-coverage-diagnose` | 2155 | 3000 | 1725 | 0,80 | 0,58 |
| `slice-admin-listener-token` | 2080 | 2900 | 1512 | 0,73 | 0,52 |
| `slice-admin-rahmen` | 1750 | 2400 | 1785 | 1,02 | 0,74 |
| `slice-admin-authentisierung` | 1860 | 2600 | 1537 | 0,83 | 0,59 |
| `slice-admin-lebenszyklus` | 1955 | 2700 | 2396 | 1,23 | 0,89 |
| `slice-admin-fehlerabbildung` | 1510 | 2100 | 1888 | 1,25 | 0,90 |
| `slice-admin-abweisen-audit` | 1095 | 1500 | 1485 | 1,36 | 0,99 |
| `slice-admin-tls` | 1410 | 2000 | 1182 | 0,84 | 0,59 |
| `slice-admin-sessions` | 2110 | 2900 | 2150 | 1,02 | 0,74 |
| `slice-admin-sessions-beenden` | 1580 | 2200 | 1458 | 0,92 | 0,66 |
| `slice-admin-inspektion` | 2025 | 2800 | 2608 | 1,29 | 0,93 |
| `slice-admin-imports` | 1735 | 2400 | 2477 | 1,43 | 1,03 |
| `slice-admin-imports-audit` | 755 | 1100 | 1075 | 1,42 | 0,98 |
| `slice-admin-workspaces` | 2005 | 2800 | 2882 | 1,44 | 1,03 |
| `slice-admin-workspaces-audit` | 775 | 1100 | 1091 | 1,41 | 0,99 |
| `slice-token-datei-wettlauf` | 605 | 900 | 505 | 0,83 | 0,56 |
| `slice-test-security` | 2160 | 3000 | 1825 | 0,84 | 0,61 |
| `slice-bootstrap-m6-endpunkte` | 840 | 1200 | 1188 | 1,41 | 0,99 |
| `slice-bootstrap-m6-listener` | 2215 | 3000 | 2309 | 1,04 | 0,77 |
| `slice-bootstrap-m6-transport` | 810 | 1000 | 1199 | 1,48 | 1,20 |
| `slice-bootstrap-m6` | 766 | 1100 | 1498 | 1,96 | 1,36 |
| `slice-admin-tls-betrieb` | 775 | 1100 | 855 | 1,10 | 0,78 |
| `slice-admin-abweisen-begrenzen` | 1755 | 2400 | 1151 | 0,66 | 0,48 |

Lesart: vier Slices über 1,00, keiner unter 0,45. Alle vier stehen in den Neurechnungen von `SPEC-128` Nr. 9; deren Ergebnis ist, dass Nr. 2 bleibt. Keine neue Meldung aus dieser Closure.

## Steering-Loop-Einträge

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 (hier stehen **nur** Beobachtungen, die im
Register 3× erreicht haben; jeder Eintrag nennt seine `BEO-<KUERZEL>/<slug>`) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln.

**Lese-Schritt: kein Eintrag über der Schwelle.** Gelesen ist, was seit der Closure von welle-betrieb drei Belege erreicht hat: seither ist keine Datei unter `evidence/` hinzugekommen (`git log` über `observations/`). Das Register führt 115 Verzeichnisse mit 913 Belegen; die 49 über der Schwelle tragen ihren Ausgang aus jener Closure (41 `verkörpert`, 6 `geplant`, 2 `gestrichen`), keines steht ohne. Diese Closure verkörpert keine Regel, entfernt und lockert keine; kein Eintrag trägt deshalb das Feld `liegt in` und den Anker `seit welle-admin-api`.

Was die Welle an Spec-Lücken benannt hat (ohne Register-Schwelle):

- **Spec-Lücke** benannt: die Markierung eines Austauschs, der bei vollem Speicher nicht angehängt wird — aufgelöst über Lastenheft 0.10.0 (`LH-FA-14`).
- **Spec-Lücke** benannt: `LH-FA-18` sagt „nicht autorisierter Admin-Client“, ohne zu sagen, ob das mehr heißt als „ohne gültiges Token“ — **nicht** im Lastenheft aufgelöst; die Spezifikation setzt „ohne gültiges Token“ (`SPEC-297` Nr. 8). Frage an den fachlichen Owner: [Offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 12.
- **Spec-Lücke** benannt: `LH-FA-13.a` nennt keine Begrenzung der Fehlversuche — entschieden ist allein die Begrenzung der Audit-Einträge (User, 2026-11-24; `SPEC-301`); die Fehlversuche selbst sind unbegrenzt.

## Beobachtungs-Register (Zeiger)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register — der Zähler wird **nicht** hier gepflegt; diese
Sektion ist ein Zeiger und trägt keine Daten.

Der Zähler steht in [`../observations/`](../observations/).
Was in dieser Welle **3×** erreicht hat, steht oben unter
*Steering-Loop-Einträge*.

## Folge-Slices

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — **derivativ**: Diese Liste zeigt nur,
das Original ist die Slice-Datei. Jeder genannte Folge-Slice muss als Datei im
Planning-Lifecycle existieren; genannt ohne angelegt ist dieselbe Klasse wie
ein halluziniertes Gate.

- `slice-handbuch-record-replay` (`open/`, `welle-benutzerhandbuch`): Canary-Beleg aus `slice-test-security`.
- `slice-handbuch-abnahme` (`open/`, `welle-benutzerhandbuch`): Sendung zu den README-Dateien aus `slice-bootstrap-m6-listener`.
- `slice-mutationslauf-modulwurzel` (`open/`): Träger der Zeitgrenze der Nullprobe (Register).
- `slice-coverage-gate` (`open/`, `welle-sensoren`): Träger von `BEO-REPO/gegenprobe-haengt-an-der-laufzeit-des-produkts`.

## Bestand in `open/`

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md` — was eine
Closure unverändert überstanden hat, wird bestätigt, konsolidiert oder
abgelehnt. 21 Pläne liegen in `open/`, `next/` ist leer; alle 21 lagen dort
schon bei der Closure von welle-betrieb und sind seither inhaltlich unverändert
(geändert sind allein Verweise). Keiner ist gestartet. Keiner trägt eine
Anforderung, die zur Erstabnahme ohne Beleg ist.

| Pläne | Urteil |
|---|---|
| `slice-batch-changesets`, `slice-expand-bausteine`, `slice-expand-ausfuehrung` (`welle-expand-batch`), `slice-v2-rundlauf` (`welle-odata-v2`) | bestätigt: Soll- und Kann-Umfang laufender Wellen |
| `slice-handbuch-record-replay`, `slice-handbuch-mock`, `slice-handbuch-telemetrie`, `slice-handbuch-abnahme`, `slice-handbuch-etag-zeile` (`welle-benutzerhandbuch`) | bestätigt: die Kapitel stehen aus bzw. die Zeile weicht ab; keine Bedingung von M7 |
| `slice-abdeckung-deklaration`, `slice-coverage-gate`, `slice-groessenmarke-blockpfad`, `slice-worktree-parallel` (`welle-sensoren`) | bestätigt: Träger von Register-Ausgängen bzw. Priorität des Users (zuletzt) |
| `slice-dev-container-geruest`, `slice-dev-container-bau`, `slice-dev-container-start`, `slice-dev-container-zugang`, `slice-dev-container-einlieferung`, `slice-dev-container-lauf`, `slice-dev-container-dokument` (`welle-dev-container`) | bestätigt: die Werkzeug-Welle bleibt (User), zurückgestellt, ohne Meilenstein |
| `slice-mutationslauf-modulwurzel` (ohne Welle) | bestätigt: Träger der Zeitgrenze der Nullprobe (Register) |

Keiner konsolidiert, keiner abgelehnt. Der Bestand ist seit der letzten Closure weder gewachsen noch geschrumpft.

## Verifikation

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 1 — keine Behauptung ohne nachprüfbaren
Anker (Hash, Lauf, Zahl).

Stand: `main` auf `94e536f4`. Der Planner hat in dieser Closure weder `make gates` noch `make gegenproben` noch einen Test gefahren; er hat Läufe und Logs gelesen.

- **Alle Slices der Welle in `done/`:** 24 von 24 der Slice-Liste; kein Plan in `open/`, `next/` oder `in-progress/` nennt die Welle im Feld *Welle*.
- **`make gates` lokal auf `94e536f4`:** grün (Log des Integrationsschritts; `a-check` 0 Befunde, `docs-check` 1507 Dateien ohne Befund, `test-contract`, `test-determinism` mit 100 Läufen und 0 Abweichungen, `test-integration` Stufen 1 bis 11, `test-security`, `test-image`, `zeichen`). **Aus dem Schicht-Cache** (`CACHED`) kamen die Stufen `build`, `test`, `race`, `handbuch`, `katalog` und `lint`; dieser Lauf belegt Tests und Detektor nicht.
- **Tests und Detektor frisch:** CI-Lauf [46282886195](https://github.com/pt9912/odata-recorder/actions/runs/46282886195) (`02253f39`, `success`, frischer Runner; Log gelesen): `pruefung test` ok (269,2 s), `pruefung race` ok (565,2 s, höchste Zeit je Paket 232,6 s), `katalog` ok, `test-security` grün, `test-determinism` 100 Läufe mit 0 Abweichungen. Von `02253f39` nach `94e536f4` unterscheiden sich `src/`, `tests/`, `tools/`, `Dockerfile`, `harness/mk/`, `Makefile`, `go.mod`, die Konfigurationen der Gates, die Spezifikation und das Handbuch nicht.
- **M6-Test, Import ohne Autorisierung, Begrenzung** (§3 der Welle): `TestM6Rundlauf`, `TestM6AbweisungOhneAenderung` (`tests/integration/m6_test.go`), `TestIM14ImportAutorisierung`, `TestAdminAbweisenBegrenzt`; alle Teil von `make test`, gelaufen im CI-Lauf oben.
- **Sicherheitsnachweis:** `make test-security` grün im lokalen Lauf und in der CI.
- **Handbuch:** führt Admin-Listener, Token, die Schlüssel `ADMIN_*`, `GET /healthz` und die 17 Endpunkte unter `/__admin`, TLS und Fehlercodes (gelesen); `katalog` und `pruefung handbuch` grün im CI-Lauf.
- **`make gegenproben`:** grün für den Stand `f2dc1316` (236 Fälle, 0 rot). Die Prüfsumme der Eingaben am Stand `94e536f4` gleicht dem Stempel (`b011d684…`, mit `tools/harness/gegenproben-eingabe.sh` nachgerechnet); kein neuer Lauf.
- **Frage zur Ausnahme für `slice-bootstrap-m6-listener`:** beantwortet (User, „alle ja“).
- **Trigger-Audit, Carveouts:** 0 offen ([CO-001](../../carveouts/done/CO-001-lasttest-replay-ohne-p95.md) aufgelöst). Kein Gate ist rot.
- **Trigger-Audit, bootstrap-aware Gates:** kein Gate trägt eine Reifestufe; 0 offen.
- **Trigger-Audit, Hard Rules und Adaptionen:** keine Hard Rule trägt einen Auflösungs-Trigger; der Trigger von `MR-001` ist nicht eingetreten (Baseline unverändert, kein Abschnitt für Werkzeugverträge in der Spezifikation).
- **Trigger-Audit, Entscheidungen:** die Welle fügt keine ADR hinzu, und seit dem Audit der Closure von welle-betrieb ist keine ADR inhaltlich geändert; dessen Stand je ADR gilt. Für die Admin-Welle nachgelesen: [ADR-0007](../../adr/0007-race-detektor-im-gate.md) nicht eingetreten (jedes Paket unter 450 s); [ADR-0008](../../adr/0008-blob-bereinigung-im-betrieb-waechter-und-zurueckstellen.md) nicht eingetreten (die Endpunkte bringen `Delete` an die Oberfläche; ein Betrieb, der die Entfernung im Modus `record` braucht, ist nicht beobachtet, und der Planner kennt keinen neuen Schreiber von Blobs mit langem Fenster; gelesen, nicht gemessen); [ADR-0012](../../adr/0012-pruefpakete-unter-tests-als-eigene-schicht-des-architektur-gates.md) nicht eingetreten (`a-check` 0 Befunde).

- **Archivierung:** `make archive-welle WELLE=welle-admin-api KENNUNG=LH-QA-06`, als Werkzeug, kein Handlauf; die Vorschau vor der Ergebnisnotiz meldete allein `[ergebnisnotiz]` und `[kein-plan]`, die Vorschau unmittelbar vor dem Lauf keine Sperre. Zwei Commits: der reine Move (`b014d6a1`) und der Inhalt (`c5bfabb9`: `archiv.zip`, 25 Stubs, 48 Review-Reports entfernt, Verweis-Nachzug). Eingesammelt sind die 24 Slices der Welle und der Welle-Plan, kein wellenloser Slice: `slice-gate-integration-determinism` und `slice-gates-ohne-worktrees` bleiben nach der Grenze des Werkzeugs flach liegen, wie bei der Closure von welle-betrieb (die Vorschau vor der Ergebnisnotiz hatte sie noch als wellenlose Mitglieder gezählt). `make docs-check` danach ohne Befund (1460 Dateien).
- **Drei Paarungen** (nach der Archivierung): *Anker*: kein Eintrag trägt das Feld mit Zielort, nichts zu paaren. *Folge-Slice*: jede in dieser Notiz genannte Slice-Kennung liegt als Datei im Lifecycle (49 von 49). *Register*: die zwei genannten Kennungen `BEO-REPO/…` existieren als Verzeichnis, und alle 115 Verzeichnisse tragen ein nicht leeres `evidence/`.

## Offen nach der Closure

Aus den Plänen der Welle, damit kein Punkt allein im Archiv liegt, dazu ein Punkt aus dem flach liegenden `slice-gates-ohne-worktrees`. Ein Punkt mit Nehmer im Register oder in einem Plan in `open/` steht nicht noch einmal hier.

- **Fachlicher Owner:** der Status des Lastenhefts (Bedingung von M7; er bleibt `Draft`, Entscheidung des Users) und die Frage zu `LH-FA-18` ([Offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 12).
- **User:** [Offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 1 bis 11 (Nr. 11 neu aus dieser Welle: Feld für Baseline und Snapshot im Audit-Eintrag).
- **Architect:** (a) aus `slice-admin-tls-betrieb`: ob die Formen der Authentisierung und die Fehler der Routen auch über TLS zu führen sind (`SPEC-299` Nr. 10 d; am Handle und ohne TLS gefangen) und ob eine Quelltext-Prüfung, dass der Adapter `r.TLS` nicht liest, das Negativ als Klasse fängt; die zwei Rückgaben zum Wortlaut von Planzeilen desselben Slice sind **entfallen** (Planner: der Plan ist Zeitdokument, die Tests führen mehr, als die Zeilen nennen). (b) die Setzungen des Lasttests (`SPEC-216` Nr. 16 g, `BEO-REPO/setzungen-des-lasttests-ungemessen`).
- **Der nächste Slice, der die Datei ändert** (Planner trägt es beim Schnitt ein): Kommentare, die mehr sagen, als der Test fängt (`AGENTS.md` §3.11), in `src/adapters/driving/admin/`: `tokendatei_fenster_test.go` (`eStand`: „jede Zustandsgröße“, drei sind ungeführt), `sessions_body_test.go` (`laengenDerWerte`), `sessions_beenden_test.go` (`TestB3Prozentfolgen`: Prüfgrenze der Stellung), `sessions_beenden_audit_test.go` (`TestN3GleichzeitigeRequests`: der Fänger braucht zwei Prozessoren); in `fehler.go` der Zyklus-Schutz von `findeAuf` an der Adresse statt an Typ und Adresse (akzeptiertes Negativ); in `tools/gegenproben/arbeitsbaeume.go` der Kommentar von `abModuleDateien`.
- **Erledigt, ohne dass ein Plan es nachträgt:** `TestGleichzeitigeSpans` (Rot unter Last, Adresse war dieser Lese-Schritt) ist mit `slice-test-flackern` behoben (`c0b57825`) — Ausgang *entfallen*; der Nachzug zu `SPEC-293` (Text des Query-Fehlers ohne Wert) und die Zeile zum ungültigen Report in `SPEC-297` stehen in der Spezifikation; die Laufzeit von `src/bootstrap` unter dem Detektor trägt `slice-race-laufzeit`.
- **Nach der Closure zu fahren:** `make gates` auf den Commits der Closure (Integrationsschritt).
