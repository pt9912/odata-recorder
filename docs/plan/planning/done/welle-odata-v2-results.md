# Welle welle-odata-v2 — OData V2 als Kompatibilitätsumfang (Kann) — Closure-Notiz

> **Zitier-Form** *(bleibt stehen — Norm, kein Ausfüll-Hinweis).* Dieses
> Artefakt friert ein; was es zitiert, bewegt sich weiter. Deshalb: **Kennung,
> nicht Adresse** — `slice-<Kennung>` statt seines Lifecycle-Pfads, `make <target>`
> statt eines Links auf die Sensor-Datei, eine Baseline-Stelle als
> `v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt> statt als Link
> (Baseline-Regelwerk `grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt). Adoptierter Tag: `v6.18.1`.

**Welle:** welle-odata-v2
**Abschluss:** 2026-12-02
**Verantwortlich:** pt9912

## Was wurde geliefert?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — *was gelernt wurde*: geliefert · was
funktionierte · was anders lief. Mit ID-Bezug, wo es einen gibt.

12 Slices der Welle, alle in `done/`: `slice-v2-metadaten`, `slice-v2-import-codecs`, `slice-v2-payload-lesen`, `slice-v2-payload-schreiben`, `slice-v2-query`, `slice-v2-query-filter`, `slice-v2-bootstrap`, `slice-v2-rundlauf`, `slice-v2-faenger`, `slice-v2-adresse-schluessel`, `slice-v2-funktionsimport`, `slice-v2-fehlerobjekt`. Die Welle trägt keinen Meilenstein (Kann-Umfang).

- **Ein als V2 deklarierter Dienst** (`SERVICE_ODATA_VERSION=2.0` oder `odata_version` in `SERVICES_FILE`) wird über einen Satz von Codecs je Version verarbeitet: Metadaten (EDMX/CSDL V2) mit Validierungsbericht, Leser der Antworten mit der Hülle `d` beim Import, Schreiber der Antworten im Mock, Pfad, Optionen und `$filter` des dokumentierten Umfangs (`LH-FA-17`, `LH-FA-17.a`).
- **Das V4-Modell bleibt unberührt**, kein Service-Modell mischt V2 und V4; die Erweiterung des Modells um versionsneutrale Elemente entscheidet [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (ersetzt [ADR-0011](../../adr/README.md)).
- **Leeres Ergebnis** im Format von V2, **nicht unterstützte Eigenschaft** als expliziter Kompatibilitätsfehler `ODR-E6006`, `GET` und `HEAD` auf einen Funktionsimport als `501` `ODR-E6001`, Fehlerantworten unter dem Root eines V2-Service in der Form von V2 (`LH-FA-17`, `LH-QA-05`, `LH-RB-01`).
- **`__metadata.uri`** mit Schlüsseln vom Typ `Edm.Guid` und `Edm.DateTime` in der Literalform der V2-URL.
- **Rundlauf** gegen einen Referenzdienst V2 (Aufzeichnung, Import, Workspace, Mock) und Kapitel *OData V2* im Handbuch mit gebundenem Beispiel.

**Benannte Grenzen:** SAP-Erweiterungen, Mutationen, Ausführung von Funktionsimporten und `$expand` für V2 sind außerhalb (§6 der Welle; die Erweiterung tragen `welle-odata-v2-iam` und `welle-odata-v2-schreiben`). Die Fehlerantwort folgt dem Vertrag, nicht der Form des Herstellers (Nr. 55 der [offenen Entscheidungen](../observations/BEO-REPO/fehlerantwort-der-version-2-0-weicht-vom-dienst-des-herstellers-ab/observation.md), beim User, nicht blockierend); ein Funktionsimport an Version `4.0` bleibt `404` (Nr. 54, ebenda, nicht blockierend).

## Was hat funktioniert?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3.

- **Trigger je Slice statt je Welle:** Leser, Parser und Metadaten liefen auf der ADR und der Spezifikation allein, vor `welle-mock` in `done/`; der Test über beide Seiten lag gesammelt im Rundlauf.
- **Schnitt vor dem Code** (`SPEC-128` Nr. 1): die Nutzlast in `slice-v2-payload-lesen` und `slice-v2-payload-schreiben`, `slice-v2-query` in Pfad und `$filter`, die Schlussverdrahtung in `slice-v2-bootstrap` (Teil A) und `slice-v2-rundlauf` (Teil B); keine Marke wurde überschritten (Messpunkte unten).
- **Der Rundlauf fand, was die Parser-Slices nicht sahen:** drei Befunde am Produkt (Adresse, Funktionsimport, Fehlerform) wurden je ein kleiner Fix-Slice mit eigener Entscheidung, statt den Rundlauf aufzublähen.

## Was ging anders als geplant?

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 — jede Zeile möglichst mit der Konsequenz,
die daraus schon gezogen wurde (Folge-Slice, Spec-Version).

- **Aus 4 geplanten Slices (Stand 2026-10-30) wurden 12:** zwei Schnitte nach [ADR-0011](../../adr/README.md), ein Schnitt der Schlussverdrahtung, ein Nachzug der Fänger (`slice-v2-faenger`) und drei Fixes aus dem Rundlauf (Drift-Log der Roadmap).
- **Das Modell musste doch wachsen:** der IAM-Bedarf (Funktionen des Filters) verfehlte eine Bedingung von [ADR-0011](../../adr/README.md). *Konsequenz:* [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) `Accepted`; die Umsetzung trägt `welle-odata-v2-iam`.
- **Der Abgleich mit dem Handbuch des Herstellers kam nach dem Code:** er stellte Nr. 43 bis 50 der offenen Entscheidungen; Nr. 43, 44, 45 und 16 sind beantwortet, ihre Träger liegen (`slice-v2-fehlerobjekt`, `slice-metadata-xml-typen`, `slice-v2-query-plus`).
- **Merge nach `main` an `Accepted` gekoppelt:** der Funktionsimport änderte den Lesepfad des Mock, den der Lasttest `abnahme` gemessen hat; der Merge wartete auf die Entscheidung des Users.

## Messpunkte der Größenmarke

Regeln dieser Sektion: `SPEC-128` Nr. 9 — Auslastung gleich Messung am Ende geteilt durch die Marke; über 1,00 oder unter 0,45 meldet der Planner dem Architect. *S* die Schätzung, *E* die Messung am Ende, beide aus den Plänen der Slices (bei der Closure abgelesen, nicht neu gemessen).

| Slice | *S* | Marke | *E* | *E* ÷ *S* | *E* ÷ Marke |
|---|---|---|---|---|---|
| `slice-v2-metadaten` | 6070 | 8200 | 4962 | 0,82 | 0,61 |
| `slice-v2-import-codecs` | 1045 | 1500 | 758 | 0,73 | 0,51 |
| `slice-v2-payload-lesen` | 5970 | 8100 | 4085 | 0,68 | 0,50 |
| `slice-v2-payload-schreiben` | 4300 | 5900 | 3293 | 0,77 | 0,56 |
| `slice-v2-query` | 5130 | 7000 | 3781 | 0,74 | 0,54 |
| `slice-v2-query-filter` | 3370 | 4600 | 2546 | 0,76 | 0,55 |
| `slice-v2-bootstrap` | 2120 | 2900 | 1917 | 0,90 | 0,66 |
| `slice-v2-rundlauf` | 2005 | 2800 | 2042 | 1,02 | 0,73 |
| `slice-v2-faenger` | 720 | 1000 | 467 | 0,65 | 0,47 |
| `slice-v2-adresse-schluessel` | 1320 | 1800 | 949 | 0,72 | 0,53 |
| `slice-v2-funktionsimport` | 930 | 1200 | 698 | 0,75 | 0,58 |
| `slice-v2-fehlerobjekt` | 1125 | 1600 | 740 | 0,66 | 0,46 |

Lesart: kein Slice über 1,00 oder unter 0,45 der Marke; keine Meldung an den Architect. *E* ÷ *S* liegt bei elf von zwölf zwischen 0,65 und 0,90: die Formel überschätzt diese Slices wie die in `BEO-REPO/schaetzformel-ueberschaetzt-den-slice` (verkörpert in `SPEC-128` Nr. 2 und 10 a); kein neuer Befund.

## Steering-Loop-Einträge

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 3 (hier stehen **nur** Beobachtungen, die im
Register 3× erreicht haben; jeder Eintrag nennt seine `BEO-<KUERZEL>/<slug>`) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln (Feld
und Zielort auf **einer** Zeile, Sektionsangabe innerhalb der Backticks; die
**Spec-Lücke** trägt statt `liegt in` ihre `LH-*`-ID — das ist kein Versehen).

Lese-Schritt: 60 Beobachtungen haben 3× erreicht (gezählt: Verzeichnisse mit mindestens drei Dateien in `evidence/`; 128 Verzeichnisse mit 1022 Belegen am Tag der Closure, bei der Closure von welle-admin-api waren es 115 mit 913 und 49 über der Schwelle). Neu über der Schwelle und ohne Ausgang waren 9; nach diesem Lese-Schritt tragen alle 60 zusammen 48 `verkörpert`, 8 `geplant`, 2 `gestrichen` und 2 stehen begründet ohne Ausgang (unten). Verkörpert ist allein, was ohne Code geht: Regeln in einer Command-, einer Rollen- und einer Planungsdatei; **kein Gate behauptet eine davon**. `AGENTS.md` und `.harness/skills/reviewer.md` stehen auf ihrer Größengrenze ([ADR-0010](../../adr/0010-groesse-der-guide-dateien-als-gate.md)) und sind unverändert; keine Grenze ist angehoben oder gesenkt, keine Regel entfernt oder gelockert.

- **Regel** ergänzt: bleibt eine Mutation grün, weil ein zweiter Wächter denselben Fehler fängt, nennt die Zeile *Zusage · Fänger* beide Wächter, die Folge je Wächter und das Paar als Fänger; sonst MEDIUM
  — liegt in `.claude/agents/reviewer.md`.
  Auslöser: `BEO-REPO/aequivalente-mutation-hinter-doppeltem-waechter` (3×: `slice-v4-schreiber-marker-text`, `slice-test-security`, `slice-v2-faenger`).
- **Regel** ergänzt: der Reviewer liest einen Satz des Handbuchs im Diff gegen die Bedingung im Code (Modus, Version); ist er breiter, ist das ein Befund
  — liegt in `.claude/agents/reviewer.md`.
  Auslöser: `BEO-REPO/handbuch-satz-breiter-als-das-verhalten` (3×: `slice-redaction-http10`, `slice-v2-funktionsimport`, `slice-v2-schreib-replay`).
- **Command** ergänzt: entscheidet der Vertrag eine Randform mit einer Folge, die der Betreiber sieht, nennt die DoD den Satz des Handbuchs mit seiner Bedingung oder „kein Satz“ mit Grund; der Satz ist nicht breiter als der Vertrag
  — liegt in `.claude/commands/plan-welle.md`.
  Auslöser: `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (9×: `slice-admin-abweisen-begrenzen`, `slice-handbuch-mock`, `slice-handbuch-record-replay`, `slice-redaction-body-links`, `slice-redaction-header-query`, `slice-redaction-http10`, `slice-redaction-orte`, `slice-redaction-restformen`, `slice-v2-schreib-replay`); dieselbe Stelle trägt die Planungsseite von `BEO-REPO/handbuch-satz-breiter-als-das-verhalten`.
- **Command** ergänzt: erfüllt ein Slice ein Ergebnis des Lastenhefts über eine Regel der Spezifikation, bildet §6 die Menge der Eingabeformen aus der Grammatik der Quelle, nicht aus dem Wortlaut der Regel; eine Form außerhalb geht vor dem Code an den Architect
  — liegt in `.claude/commands/plan-welle.md`.
  Auslöser: `BEO-REPO/klartext-form-ausserhalb-des-regelwortlauts-erst-an-der-probe` (4×: `slice-redaction-body-links`, `slice-redaction-header-query`, `slice-redaction-http10`, `slice-redaction-restformen`).
- **Command** ergänzt: eine Folge im Betrieb einer Härtung, deren Maß kein Lauf dieses Repos misst, steht in §6 mit Adresse (Frage an den User oder akzeptiertes Negativ mit Grund)
  — liegt in `.claude/commands/plan-welle.md`.
  Auslöser: `BEO-REPO/mass-einer-haertungsfolge-ungemessen` (3×: `slice-redaction-body-links`, `slice-redaction-http10`, `slice-redaction-raute`).
- **Regel** ergänzt: eine Frage an den Owner nennt jeden Fall, für den der Vertrag die Antwort tragen soll; ein ungenannter bleibt im Vertrag offen und steht nicht als geltend im Handbuch
  — liegt in `.claude/commands/plan-welle.md`.
  Auslöser: `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×: `slice-abnahme-belege`, `slice-redaction-body-links`, `slice-redaction-restformen`).
- **Spec-Lücke** benannt: die Spezifikation beschrieb Antworttypen (`text/plain` bei `/$count`, Atom, `text/xml` bei `/$metadata`), die ihre eigene Typregel des Recorders verwarf — aufgelöst für `text/plain` über `SPEC-118` Nr. 11 und für Atom über `SPEC-170` Nr. 6, für jeden XML-Typ an `/$metadata` über die Antwort des Users zu Nr. 44 und 16 der [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) (`LH-FA-17`, `LH-FA-06`); Ausgang `geplant`, Träger `slice-metadata-xml-typen` (`in-progress/`).
  Auslöser: `BEO-REPO/spezifikation-verbietet-den-antworttyp-die-sie-selbst-nennt` (3×: `slice-m2-referenzdienst`, `slice-handbuch-record-replay`, `slice-v2-rundlauf`).

Begründet ohne Ausgang (beide Vorschläge eines Code-Slice liegen beim User, unten *Offen nach der Closure*; eine Slice-Datei gibt es nicht):

| Beobachtung | Belege | Grund |
|---|---|---|
| `schwerer-lauf-ohne-die-sperre` | 3 (`slice-handbuch-record-replay`, `slice-redaction-http10`, `slice-test-fake-uhr`) | Die Regel steht schon als Prosa (Übergangsregeln Nr. 1) und hielt dreimal nicht; eine zweite Prosa ersetzt keinen Sensor. Der Sensor im Command-Guard (`SPEC-214`) braucht Code. |
| `form-eines-behobenen-flackerns-steht-in-weiteren-tests` | 3 (`slice-handbuch-telemetrie`, `slice-test-aufnahme-zaehlung`, `slice-test-flackern`) | Die Behebung ist eine Änderung an Tests; keine Regel ohne Code trägt sie. Der Auslöser für einen Folge-Slice (erstes Rot an einer der benannten Stellen) steht weiter in der `state.md`. |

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

Diese Closure legt keinen Folge-Slice an. Die Erweiterung des V2-Umfangs tragen die Wellen `welle-odata-v2-iam` und `welle-odata-v2-schreiben`, deren Slices schon im Lifecycle liegen; mit dieser Closure ist der Trigger von `welle-odata-v2-schreiben` eingetreten, der von `welle-odata-v2-iam` wartet noch auf `slice-metadata-xml-typen` (`in-progress/`).

- `slice-metadata-xml-typen` (`in-progress/`, ohne Welle): Träger von `BEO-REPO/spezifikation-verbietet-den-antworttyp-die-sie-selbst-nennt` (Rest am Bestand).

## Verifikation

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Schritt 1 — keine Behauptung ohne nachprüfbaren
Anker (Hash, Lauf, Zahl).

Stand: `main` auf `c7155e2e`. Der Planner hat in dieser Closure weder `make gates` noch `make gegenproben` noch einen Test gefahren; die Läufe stammen aus dem Integrationsschritt, gelesen sind Stempel, Historie und die Liste der CI-Läufe.

- **Alle Slices der Welle in `done/`:** 12 von 12 der Slice-Liste; kein Plan in `open/`, `next/` oder `in-progress/` nennt die Welle im Feld *Welle*.
- **`make gates` lokal auf `c7155e2e`:** grün (Nachweis `.harness/state/gates-passed.head` gleich `c7155e2e`, Lauf des Integrationsschritts). Welche Stufen aus dem Schicht-Cache kamen, hat der Planner nicht gelesen; Tests und Detektor frisch belegt allein die CI (nächster Punkt).
- **CI:** der Lauf [46789442933](https://github.com/pt9912/odata-recorder/actions/runs/46789442933) auf `c7155e2e` lief bei der Closure noch; er ist der erste mit dem Code von `slice-v2-fehlerobjekt` und `slice-race-laufzeit-modell` (Unterschied zum letzten grünen Lauf [46761978495](https://github.com/pt9912/odata-recorder/actions/runs/46761978495) auf `3f863dea`: `src/`, `tests/integration/`, Spezifikation, Handbuch). Wird er rot, schließt diese Notiz nicht still: der Orchestrator trägt das Ergebnis nach.
- **`make gegenproben`:** grün auf `500dc292` (240 Fälle, 0 rot; Stempel `36455a15`); von `500dc292` nach `c7155e2e` ändern sich allein `docs/plan/` und der Stempel.
- **Rundlauf** (§3 der Welle): `TestV2Aufzeichnung`, `TestV2Import`, `TestV2Abfragen`, `TestV2Leer`, `TestV2Kompat`, `TestV2Funktionsimport` und die übrigen Tests in `tests/integration/v2_rundlauf_test.go`, dazu `TestV2NebenV4` (`v2_mehrere_test.go`); Teil von `make test`.
- **V4 wie vorher:** `TestM3` (`tests/integration/m3_test.go`) ist seit vor der Welle unverändert und Teil von `make test`. Dass jeder Test aus `welle-mock` textgleich blieb, ist nicht gezählt; die Pläne tragen es je Slice (etwa `slice-v2-import-codecs` §6: V4-Tests textgleich, *nicht eingetreten*).
- **Handbuch:** Kapitel *OData V2* (gelesen), Zeilen `SERVICE_ODATA_VERSION` und `ODR-E6006`; `make katalog-check` und `make handbuch-check` sind Teil von `make gates`.
- **Trigger-Audit, Carveouts:** 0 offen aus dieser Welle. [CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md) (Race-Gate in der CI) ist aktiv, gehört aber nicht zur Welle: sein Folge-Slice `slice-race-laufzeit-modell` ist ohne Welle, sein Auflösungs-Trigger ist der erste Lauf der CI auf `main` nach dessen Merge, also der Lauf oben. Kein Gate ist rot.
- **Trigger-Audit, bootstrap-aware Gates:** kein Gate trägt eine Reifestufe; 0 offen.
- **Trigger-Audit, Entscheidungen:** [ADR-0011](../../adr/README.md) ist ersetzt (sein Trigger trat ein, Folge-Entscheidung [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) `Accepted`). Der Re-Evaluierungs-Trigger von [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) ist nicht eingetreten: V2 bleibt Kann-Umfang, keine dritte Version, kein Service mit zwei Versionen, `4.0` bekommt die Funktionen des Filters nicht; das erste Element nach dieser Entscheidung baut `slice-v2-filter-funktionen-modell` in `welle-odata-v2-iam`. Der Trigger von `MR-001` ist nicht eingetreten.
- **Archivierung:** **nicht gefahren.** Die Vorschau (`ai-harness-init archive-welle --vorschau welle-odata-v2`) zählt 13 Mitglieder statt 12: das Werkzeug nimmt `slice-v2-schreib-replay` (Welle `welle-odata-v2-schreiben`, noch offen) mit, weil sein Feld *Welle* die Kennung als Präfix trägt (Probe in einer Kopie des Repos: mit anderem Namen im Feld zählt die Vorschau 12 Mitglieder und 17 fremde). Ein Lauf archivierte einen Slice einer offenen Welle. Nach dem Move der Welle-Datei steht allein die Sperre `[haenger]`: 50 Verweise aus 41 Belegen unter `observations/` nennen einen Review-Report dieser Slices als Pfad (behoben in dieser Closure ist einer, in `aequivalente-mutation-hinter-doppeltem-waechter`); `[ergebnisnotiz]` und `[kein-plan]` sind mit dieser Notiz und dem Move gefallen. Adresse: der User (Werkzeug außerhalb des Repos; Archivierung nach einem Fix oder nach der Closure von `welle-odata-v2-schreiben`).
- **Drei Paarungen:** *Anker*: die Zielorte `.claude/agents/reviewer.md` und `.claude/commands/plan-welle.md` existieren und tragen `seit welle-odata-v2`. *Folge-Slice*: jede in dieser Notiz genannte Slice-Kennung liegt als Datei im Lifecycle. *Register*: die elf genannten Kennungen `BEO-REPO/…` existieren als Verzeichnis, und alle 128 Verzeichnisse tragen ein nicht leeres `evidence/`.

## Offen nach der Closure

- **User, nicht blockierend:** [Nr. 54](../observations/BEO-REPO/funktionsimport-am-mock-der-version-4-0-ergibt-404-statt-501/observation.md) (Funktionsimport an `4.0`) und [Nr. 55](../observations/BEO-REPO/fehlerantwort-der-version-2-0-weicht-vom-dienst-des-herstellers-ab/observation.md) (Form der Fehlerantwort gegen die des Herstellers) der offenen Entscheidungen.
- **User, Vorschläge eines Code-Slice (ohne Slice-Datei):** (a) Sensor im Command-Guard gegen einen schweren Lauf ohne die Sperre (`BEO-REPO/schwerer-lauf-ohne-die-sperre`); (b) die Form des behobenen Flackerns in den benannten Nachbartests ändern, nur Tests (`BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests`); (c) ein Sensor, der die Felder der Zeile `SERVICES_FILE` und die Schlüssel der Konfiguration im Handbuch gegen den Leser der Konfiguration prüft (Rückgabe aus `slice-v2-bootstrap` §6, Adresse User und Planner; zugleich ein Teil von `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`).
- **User:** die Archivierung dieser Welle (oben, *Archivierung*): vor einem Lauf das Werkzeug oder die Zuordnung von `slice-v2-schreib-replay` klären und die 50 Pfade auf Review-Reports in den Belegen als Kennung schreiben (`BEO-REPO/verweis-auf-review-report-sperrt-die-archivierung`).
- **Erledigt, ohne dass ein Plan es nachträgt:** die Zeile *Stand* von `SPEC-200` nennt elf Beispiel-Dateien (Rückgabe aus `slice-v2-rundlauf` §6) — Ausgang *entfallen*.
- **Nach der Closure zu fahren:** `make gates` auf den Commits der Closure (Integrationsschritt); das Ergebnis des CI-Laufs auf `c7155e2e`.
