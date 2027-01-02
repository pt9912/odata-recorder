# Welle welle-odata-v2-schreiben: Schreibzugriff über OData V2 für SAP-SuccessFactors-Connectoren (Muss)

**Lifecycle:** Diese Datei entsteht bei der **Eröffnung** der Welle und liegt
flach unter `docs/plan/planning/`; bei Closure wandert sie per `git mv` nach
`done/` (neben ihre `welle-<Kennung>-results.md`). Der Zustand ist die
Verzeichnis-Position — kein Status-Feld. **Geplante Wellen bekommen noch keine
Datei:** Sie stehen in der Roadmap unter *Nächste Wellen* und nirgends sonst —
zwei Positionen, nicht drei.

**Zielmeilenstein:** M8 (Abnahme von `LH-FA-17`, Muss seit Lastenheft 1.1.0; die Erstabnahme M7 betraf es nicht).

**Verantwortlich:** pt9912. **Datum:** 2026-12-01.

---

## 1. Welle-Ziel

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht.

Ein Connector, der über OData V2 schreibt, lässt sich gegen den Recorder prüfen: Seine schreibenden Anfragen werden aufgezeichnet und je Anfrage mit der zu ihr gehörenden Antwort abgespielt, und ein als V2 deklarierter Dienst im Modus `mock` führt Insert, `MERGE`, Replace (`PUT`), Delete, Upsert und das Setzen von Verknüpfungen im Workspace aus; folgende Lesezugriffe sehen den neuen Zustand, Reset stellt die Baseline her. Was der Mock nicht ausführt, ergibt einen expliziten Fehler und ändert nichts (`LH-FA-17` Negative, `LH-FA-07` Negative, `LH-RB-01`).

**Auftrag:** der User, 2026-12-01 („dann brauchen wir noch den schreibenden Zugriff SF odata v2“; SF ist SAP SuccessFactors), mit Verweisen auf die Hilfeseiten von SAP.

**Lastenheft seit 2026-12-03 (Version 1.1.0, Entscheidung des Owners):** `LH-FA-17` ist Muss, und Zusage h nennt den vollen Umfang des Schreibens: `POST`, `PUT`, `PATCH`, `MERGE`, `DELETE`, Upsert und Verknüpfungen (Navigation im Body, `$links`); Zusage b nennt den Funktionsimport (der Upsert ist einer). Der Umfang dieser Welle ist damit Zusage, kein Vorschlag mehr; was §6 als Ausschluss führt und die Zusagen berührt (der Modus `hybrid` für Version `2.0`, Zeitscheiben und Teilfehler des Upsert) ist dort als Abstand zur Zusage gekennzeichnet und gehört zur Welle `welle-odata-v2-hybrid-funktionen` (Roadmap) oder zu den Antworten in §5. Die Fragen S2 bis S5, S10 und S11 sind Entwurfsentscheidungen unter der Zusage; ihre Empfehlung steht unverändert in §5, der Ausgang bleibt *offen*, die Adresse ist der User.

**Quelle zum Verhalten des fremden Dienstes:** SAP, „SAP SuccessFactors API Reference Guide: OData V2“, Stand 2611, Abschnitte Edit Operations, Working with Links, Batch Operations und die Annotationen. Es ist eine Angabe des Herstellers, an keiner Instanz gemessen, und nicht Teil dieses Repos. Verbindlich ist allein, was der Architect davon in die Spezifikation übernimmt (`LH-FA-17.a`).

**Befund am Bestand** (am Code und an der Spezifikation gelesen, nicht am Binary gemessen):

- Der Satz der Version `2.0` ist nur lesend (`NurLesend` wahr, kein Leser für Client-Bodies); `POST`, `PATCH`, `PUT` und `DELETE` ergeben `ODR-E6006` (`SPEC-175` Nr. 3, `SPEC-192` Nr. 3).
- Der Mock der Version `4.0` führt `POST`, `PATCH`, `PUT` und `DELETE` im Workspace aus (`SPEC-192` bis `SPEC-194`); `MERGE` und den Header `x-http-method` kennt er nicht.
- `record` leitet `x-http-method` an den Upstream weiter. Der Header steht nicht in der Vorgabe von `MATCH_VARY_HEADERS`: ein getunneltes `MERGE` und ein anderes `POST` mit gleicher Adresse und gleichem Body haben im Replay denselben Match-Key (`SPEC-116` Nr. 5).
- Der Upstream-Fallback im Modus `hybrid` entfernt `x-http-method` (`SPEC-284` Nr. 8 c); `hybrid` für Version `2.0` gibt es nicht (`SPEC-110` Nr. 17).
- Ein Body vom Typ `multipart/mixed` (`$batch`) wird nicht gespeichert; der Austausch ist nicht abspielbar, auch ein lesender Batch (`SPEC-118`).
- Das V2-Fehlerobjekt (`error.message.value`) wird heute nie geliefert; der Adapter schreibt in jeder Version das gemeinsame Objekt. Die Lieferung führt [slice-v2-fehlerobjekt](done/slice-v2-fehlerobjekt.md).
- Die Vorgabe von `REDACT_JSON_PATHS` ersetzt `password` in aufgezeichneten JSON-Bodies; im Modus `mock` speichert der Schreibpfad Werte unverändert im Entity-State und in Snapshots (entschieden, `LH-FA-14.a`).

Eine Welle, weil der Closure-Trigger die Schreiboperationen zusammen an einem Bestand beobachtet (schreiben, zurücklesen, zurücksetzen, aufzeichnen und abspielen); keine DoD eines einzelnen Slice trägt das.

**Eine eigene Welle, nicht die Erweiterung von [welle-odata-v2-iam](welle-odata-v2-iam.md):** deren Closure-Trigger beobachtet das Lesen und ist mit den dort geführten Fragen erreichbar. Der Schreibzugriff hängt an anderen Antworten des Users (§5) und an anderen Vorgängern; in derselben Welle wäre ihr Abschluss an diese Antworten gebunden.

## 2. Trigger (Welle startet)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Regeln — ein Trigger ist **beobachtbar** dann, wenn ein *anderer*
Mensch ohne Rückfrage sagen kann, ob er eingetreten ist; ein Datum darf erwähnt
werden, aber nie Trigger sein. Und der **Start**-Trigger ist **kein Ergebnis
dieser Welle**: Steht er in der Slice-Liste unten, ist er falsch platziert.

- [welle-odata-v2](done/welle-odata-v2.md) liegt in `done/`: der Rundlauf V2, der Referenzdienst V2 und das Kapitel zu V2 im Handbuch sind der Bestand, den diese Welle erweitert.

**Eingetreten** ([Closure-Notiz](done/welle-odata-v2-results.md) von `welle-odata-v2`). **Eröffnet** (Planner, 2026-12-02, `main` `8a4b9941`): die Roadmap führt die Welle unter *Offene Wellen* und nicht mehr unter *Nächste Wellen*; Register gesichtet (§5).

**Trigger je Slice (Code-Abhängigkeit, Zusatz zum Trigger):** Der Trigger der Welle bleibt formal und gilt für den Abschluss. Eine Entscheidung, die ein Slice in §6 als *offen* führt, ist vor seinem ersten Code-Commit beantwortet. [welle-odata-v2-iam](welle-odata-v2-iam.md) muss nicht abgeschlossen sein.

- [`slice-v2-schreib-replay`](done/slice-v2-schreib-replay.md) darf **vor** dem Trigger der Welle starten: Aufzeichnen und Abspielen hängen nicht an der Version und nicht am V2-Adapter. Er braucht die Antwort zu S9 und den Vertrag auf `main`.
- [`slice-v2-schreib-eingabe`](done/slice-v2-schreib-eingabe.md) braucht den Trigger; er läuft nicht zugleich mit [`slice-v2-datetimeoffset`](done/slice-v2-datetimeoffset.md) (beide ändern `jsoncodecv2`). Die Werte des Lesers folgen allein `SPEC-172` Nr. 4, `Edm.DateTimeOffset` kommt mit jenem Slice über dieselbe Stelle (Architect, 2026-12-02, §6 des Slice).
- [`slice-v2-mutationen`](done/slice-v2-mutationen.md) braucht `slice-v2-schreib-eingabe` in `done/` (erfüllt, auf `main` ab dem Merge des Zweigs `slice-v2-schreib-eingabe`); [`slice-v2-upsert`](open/slice-v2-upsert.md) braucht `slice-v2-mutationen` in `done/`.
- [`slice-v2-links`](open/slice-v2-links.md) braucht `slice-v2-mutationen`, `slice-v2-upsert`, [`slice-v2-datenbasis-ohne-bedingung`](done/slice-v2-datenbasis-ohne-bedingung.md) (Paare ohne Referenzbedingung, S6), [`slice-v2-linklebenslauf`](in-progress/slice-v2-linklebenslauf.md), [`slice-v2-linkresolver`](open/slice-v2-linkresolver.md) und [`slice-v2-expand-bausteine`](open/slice-v2-expand-bausteine.md) (Referenzbedingungen aus V2-Metadaten) in `done/`.

## 3. Closure-Trigger (Welle schließt)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht — der Trigger muss das *Mehr* gegenüber den
einzelnen Slice-DoDs benennen; kann er das nicht, liegt keine Welle vor.

- Alle Slices der Welle liegen in `done/`. Ein Slice, dessen Operation der User nicht braucht (S1), geht mit der Zeile `Gegenstand:` nach `done/` (Entfall), seine Zeilen unten entfallen mit ihm.
- `make gates` ist grün; `make gegenproben` ist grün.
- Ein Test am Handle aus `bootstrap.Build` über HTTP zeichnet gegen einen Upstream Insert, ein getunneltes `MERGE`, `PUT`, `DELETE` und Upsert auf und spielt sie ohne Upstream ab: jede Anfrage erhält die zu ihr aufgezeichnete Antwort, auch zwei Anfragen mit gleicher Adresse und gleichem Body, die sich allein im Header der Methode unterscheiden (Träger: [slice-v2-schreib-replay](done/slice-v2-schreib-replay.md); Handle statt Binary entschieden vom Architect dort in §6, das Binary fügt allein `cli.Run` hinzu; am Binary gezeigt durch die Probe der Verifikation `2026-12-01-slice-v2-schreib-replay-verifikation`).
- Ein Test am Binary importiert eine aufgezeichnete Baseline, legt einen Workspace an und führt im Modus `mock` jede gelieferte Operation aus: die Wirkung ist im nächsten Lesezugriff sichtbar, eine gescheiterte Operation ändert nichts, Reset stellt die Baseline her (Träger: [slice-v2-mutationen](done/slice-v2-mutationen.md), erweitert von [slice-v2-upsert](open/slice-v2-upsert.md) und [slice-v2-links](open/slice-v2-links.md)).
- Ein Dienst der Version `4.0` verhält sich wie vorher: die Tests von `welle-mock` und `welle-etag` laufen unverändert grün.
- Das Handbuch deckt ab, was das Binary dieser Welle kann und was der Mock beim Schreiben nicht prüft; `make handbuch-check` und `make katalog-check` sind grün.
- Die Closure-Notiz liegt als `welle-odata-v2-schreiben-results.md` im Ruheort `done/`.

## 4. Slices in dieser Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Lifecycle als State Machine — der Zustand eines Slice ist sein
Lifecycle-Verzeichnis und wird hier **nicht** gespiegelt.

| Slice | Titel | Bezug |
|---|---|---|
| [slice-v2-schreib-replay](done/slice-v2-schreib-replay.md) | (1) Schreibende Anfragen aufzeichnen und abspielen: Header der Methode im Match-Key, Redaction der Schreib-Bodies | `LH-FA-02`, `LH-FA-04`, `LH-FA-05`, `LH-FA-14`, `LH-FA-17`; `SPEC-116`, `SPEC-121` |
| [slice-v2-schreib-eingabe](done/slice-v2-schreib-eingabe.md) | (2) Leser der Client-Bodies der Version `2.0`, noch nicht verdrahtet | `LH-FA-17`, `LH-FA-07`, `LH-QA-05`; `SPEC-180`, `SPEC-172` |
| [slice-v2-mutationen](done/slice-v2-mutationen.md) | (3) Insert, `MERGE`, `PUT` und `DELETE` im Mock-Workspace | `LH-FA-17`, `LH-FA-07`, `LH-FA-09`; `SPEC-175`, `SPEC-192` bis `SPEC-195` |
| [slice-v2-upsert](open/slice-v2-upsert.md) | (4) Upsert (`POST /upsert`) mit Ergebnis je Satz | `LH-FA-17`, `LH-FA-07`, `LH-QA-05`; `SPEC-173`, `SPEC-172` |
| [slice-v2-sichtbarkeitsfenster](open/slice-v2-sichtbarkeitsfenster.md) | (B4) Verzögerte Sichtbarkeit von Schreibvorgängen je Dienst, abschaltbar | `LH-FA-17` Zusage h; `SPEC-192` bis `SPEC-195` |
| [slice-v2-links](open/slice-v2-links.md) | Verknüpfungen setzen: Navigation im Body und `$links` | `LH-FA-16`, `LH-FA-17`, `LH-FA-07`; `SPEC-264`, `SPEC-173` |

Der Zustand eines Slice ist das Verzeichnis, in dem seine Datei liegt; die Links der Tabelle nennen es. Marken und Betriebsregeln setzt der Planner beim Start (`SPEC-128`). Die Zahl in Klammern ist die vorgeschlagene Reihenfolge.

**Fehlerobjekt in der V2-Form, nicht in dieser Welle:** der User hat Nr. 43 der offenen Entscheidungen am 2026-12-01 mit *nachliefern* beantwortet. Der Träger ist [slice-v2-fehlerobjekt](done/slice-v2-fehlerobjekt.md) in [welle-odata-v2](done/welle-odata-v2.md), nicht in dieser Welle: dort ist die Form zugesagt, und er ist so vor jedem Slice dieser Welle, der den Trigger der Welle braucht. Mit dem Schreiben liest ein V2-Client den Grund eines abgewiesenen Schreibzugriffs in `error.message.value` (`LH-FA-07` Negative).

**Pflicht Handbuch:** Jeder Slice, dessen Ergebnis ein Anwender am Binary sieht, trägt in seiner DoD den Punkt zum Handbuch (Ist-Zustand, wo die Beispiel-Datei das Verhalten ausdrückt als gebundenes Beispiel, sonst Prosa und Tabelle unter der Ausnahme von `SPEC-200` Nr. 1); der Leser ohne Verhalten am Binary nicht.

## 5. Abhängigkeiten

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte.

- **Reihenfolge nach Bedarf** (Architect, 2026-12-03; Beleg `/Development/open-iam/spec/specification.md` SPEC-507 Nr. 7): B4 ist `slice-v2-mutationen` (für den Bedarf: `MERGE` mit `X-HTTP-METHOD`), dann `slice-v2-upsert` (Antwort immer HTTP 200, Ergebnis je Satz), dann `slice-v2-sichtbarkeitsfenster`. Die Vertragsarbeit für `slice-v2-links` kann parallel beginnen. Für die Implementierung gelten die Startbedingungen des Slice und der Vorrang des Bedarfspfads aus der [Roadmap](in-progress/roadmap.md). Entschieden mit dem Bedarf: S1 (JSON; `MERGE` getunnelt; Upsert mit einem Satz), S2 (`purgeType` ist ein Kompatibilitätsfehler), S5 (nicht durchgesetzt, [`slice-v2-sap-annotationen`](done/slice-v2-sap-annotationen.md)), S7 (`$batch` nein), S8 (kein Token zum Schreiben), S11 (abweisen), S12 (abweisen); S9 ist im Vertrag von [`slice-v2-schreib-replay`](done/slice-v2-schreib-replay.md) entschieden, S10 in [`slice-v2-mutationen`](done/slice-v2-mutationen.md) §6. S4 ist in `SPEC-194` Nr. 6 entschieden. S3 steht zur Entscheidung.
- Blockiert: keine Welle.
- Wird blockiert von: [welle-odata-v2](done/welle-odata-v2.md) (Trigger) und, je Slice, [welle-odata-v2-iam](welle-odata-v2-iam.md) (`slice-v2-datenbasis-ohne-bedingung`, `slice-v2-linklebenslauf`, `slice-v2-linkresolver` und `slice-v2-expand-bausteine` und damit `slice-expand-bausteine` aus [welle-expand-batch](welle-expand-batch.md) für die Verknüpfungen).
- Reihenfolge der Slices (Pfeil heißt: braucht): `slice-v2-links` → `slice-v2-upsert` → `slice-v2-mutationen` → `slice-v2-schreib-eingabe`; `slice-v2-schreib-replay` steht in keiner Reihenfolge zu ihnen.
- Vorgänger [slice-v2-fehlerobjekt](done/slice-v2-fehlerobjekt.md): kein eigener Eintrag im Trigger je Slice. Er liegt in [welle-odata-v2](done/welle-odata-v2.md), deren `done/` der Trigger dieser Welle verlangt; die einzige Ausnahme davon, `slice-v2-schreib-replay`, ändert keine Fehlerantwort des Mock.
- **Upsert ist ein Funktionsimport.** [slice-v2-funktionsimport](done/slice-v2-funktionsimport.md) in [welle-odata-v2](done/welle-odata-v2.md) weist Funktionsimporte eines V2-Service mit einem Kompatibilitätsfehler ab (`GET`, `HEAD`); er liegt durch den Trigger dieser Welle vorher in `done/`. Seine Sendungen: [slice-v2-mutationen](done/slice-v2-mutationen.md) hält die Abweisung für `POST`, `MERGE`, `PUT` und `DELETE`, wenn der Satz `2.0` nicht mehr nur liest; [slice-v2-upsert](open/slice-v2-upsert.md) nimmt `POST` auf `upsert` davon aus.
- Gemeinsame Dateien: `urlparserv2`, `jsoncodecv2`, Mock-Dienst, Referenzdienst V2 und Kapitel zu V2 ändern auch Slices von [welle-odata-v2-iam](welle-odata-v2-iam.md); zwei davon laufen nicht zugleich in getrennten Zweigen, ohne dass der Planner die Kollision beim Start prüft.
- **Spec-Kennungen:** der Architect ändert die vorhandenen Verträge (`SPEC-116`, `SPEC-170` bis `SPEC-175`, `SPEC-180`, `SPEC-192` bis `SPEC-195`, `SPEC-280`). Braucht er eine neue Kennung, vergibt der Planner vorher den Bereich ([Übergangsregeln](README.md#parallelbetrieb-in-worktrees-übergangsregeln) Nr. 6).
- **Lastenheft:** geändert am 2026-12-03 (Version 1.1.0, `LH-FA-17` Muss mit den Zusagen a bis h); die Welle zieht nach (Kopf, §1, §6). Der Wortlaut davor, der Out-of-Scope-Zeilen von `LH-FA-16`, `LH-FA-06` und `LH-FA-07` blieb, am Wortlaut geprüft:
  - `LH-FA-17` Out-of-Scope: „Zusicherung vollständiger Kompatibilität zu allen SAP-spezifischen Erweiterungen.“ Ausgeschlossen ist die Zusage der Vollständigkeit; eine einzelne Funktion von SAP, etwa Upsert, ist damit nicht ausgeschlossen und wächst als dokumentierter V2-Umfang in der Spezifikation.
  - `LH-FA-16` Out-of-Scope: „Alle herstellerspezifischen Batch- und Navigations-Erweiterungen.“ Das berührt das Schreiben: die Sonderregeln von SAP zu `$links` (etwa Ersetzen oder Fehler bei `POST` auf eine 1:1-Verknüpfung je Art der Entity, Regeln für Zeitscheiben) und die Parameter von SAP in einem Changeset (`enableUpsertResponseExtensionInChangeset`, Fehlerliste unter `innererror`) verlangt keine Anforderung; die Welle plant sie nicht. `$links`, die Navigation im Body und das Changeset selbst sind Teil von OData und keine solche Erweiterung.
  - `LH-FA-06` Out-of-Scope: „Vollständige Interpretation herstellerspezifischer Metadaten-Erweiterungen.“ Berührt die Annotationen `sap:` (S5); eine Auswertung einzelner Annotationen schließt der Wortlaut nicht aus.
  - `LH-FA-07` Out-of-Scope: „Frei programmierbare serverseitige Geschäftsregeln.“ Berührt die Regeln des fremden Dienstes zu Zeitscheiben und Pflichtfeldern (S2).
- **Folge aus dem Bestand, vor dem Start zu wissen:** eine aus einem Abruf mit `$select` importierte Entity ist unvollständig (`partial`), und eine Teiländerung an ihr ergibt `ODR-E6003` (`SPEC-193` Nr. 2, `LH-FA-11`). Das gilt dann auch für `MERGE` eines V2-Service.
- **Offene Fragen** (Ausgang und Adresse in §6 des genannten Slice; Schweigen gilt nicht als Zustimmung). S1 bis S8 gehen gebündelt an den User:

  | Nr. | Frage | Empfehlung | Adresse | Ort |
  |---|---|---|---|---|
  | S1 | Welche Schreiboperationen nutzen die Connectoren (Insert, `MERGE`, `PUT`, `DELETE`, Upsert, Verknüpfung im Body, `$links`, auch lesend)? `MERGE` getunnelt oder als Verb? JSON oder Atom/XML? Welche Entitäten? | Einen Lauf eines Connectors gegen eine Testinstanz mit Testdaten aufzeichnen und die Liste daran bilden. Ohne Aufzeichnung: JSON; Insert, `MERGE`, Upsert und Verknüpfung im Body, `PUT` und `DELETE` mit; Atom/XML nicht | User; bis zur Antwort gilt die Empfehlung als Annahme A1 (Architect, 2026-12-02, Empfehlungen vom User genehmigt) | diese Welle; der Slice [`slice-v2-schreib-eingabe`](done/slice-v2-schreib-eingabe.md) trägt A1 und die Formen der Client-Bodies (`SPEC-172` Nr. 8 k) in `done/` weiter offen (§6 dort); verlangt die Aufzeichnung Atom/XML, schneidet der Planner einen neuen Slice |
  | S2 | Werden effektiv-datierte Entitäten geschrieben (Schlüssel mit `effectiveStartDate`), und braucht es `purgeType=full`? | Jede Zeitscheibe ist eine Entity mit eigenem Schlüssel; der Mock berechnet keine Enddaten und ändert keine Nachbarscheiben; `purgeType` außer der Vorgabe `incremental` ist ein Kompatibilitätsfehler | User | [`slice-v2-upsert`](open/slice-v2-upsert.md) §6 |
  | S3 | Teilfehler eines Upsert: Was gilt in der Instanz des Users? Das Handbuch von SAP sagt in der Parametertabelle, ein Tipp und die Regel zum Changeset passen dazu: ohne Parameter lässt ein fehlerhafter Satz alle scheitern, `strictTransactionIsolate=true` isoliert die Sätze. Die Einleitung zum Upsert sagt das Gegenteil | Annahme bis zur Beobachtung: ohne Parameter und mit `false` alles oder nichts, mit `strictTransactionIsolate=true` je Satz; das Handbuch des Recorders nennt es als Annahme. Der User beobachtet einen Teilfehler an seinem Testsystem (nicht Produktion); aufzeichnen kann er ihn mit dem Modus `record` | User | [`slice-v2-upsert`](open/slice-v2-upsert.md) §6 |
  | S4 | V2-Erfolgsstatus je Operation und MDF-Randform | `SPEC-194` Nr. 6 | entschieden · Owner, 2026-12-16 | [`slice-v2-mutationen`](done/slice-v2-mutationen.md) §6 |
  | S5 | Soll der Mock `sap:creatable`, `sap:updatable`, `sap:upsertable`, `sap:deletable` und `sap:required` durchsetzen? | Zunächst nein; das Handbuch nennt, dass der Mock Schreibzugriffe annimmt, die der Dienst abweist. Bei Bedarf eigener Slice | User; geht in [H3](observations/BEO-REPO/h3-v2-sap-annotationen-durchsetzung-ohne-entscheidung/observation.md) auf (Lastenheft 1.1.0, Zusage c) | [`slice-v2-mutationen`](done/slice-v2-mutationen.md) §6 |
  | S6 | Verknüpfungen: Reicht es, Verknüpfungen zu setzen, die das `$metadata` mit Referenzbedingungen beschreibt? Viele-zu-viele (etwa mehrere Matrix-Manager) trägt das nicht | Ja; sonst Kompatibilitätsfehler. Der User stellt das `$metadata` seiner Entitäten bereit (ohne Daten), damit am Dokument geprüft wird, ob `manager` und `hr` beschrieben sind | entschieden (User, 2026-12-01, Toleranz nach [welle-odata-v2-iam](welle-odata-v2-iam.md) §5): mit und ohne Referenzbedingung, ohne Prüfung an einem Mandanten; geschnitten (Planner): die Ablage ohne Bedingung ist [`slice-v2-datenbasis-ohne-bedingung`](done/slice-v2-datenbasis-ohne-bedingung.md) in [welle-odata-v2-iam](welle-odata-v2-iam.md), Vertrag Architect | [`slice-v2-links`](open/slice-v2-links.md) §6 |
  | S7 | Nutzen die Connectoren `$batch`, schreibend oder auch lesend? | Nicht in dieser Welle (§6); bei *ja* schneidet der Planner einen Slice nach `slice-batch-changesets`, und das Aufzeichnen von `multipart/mixed` ist eine eigene Frage | User | diese Welle |
  | S8 | Holen die Connectoren vor dem Schreiben ein Token (`X-CSRF-Token: Fetch`)? Der Mock liefert keines | Nur auf Bedarf: dann liefert der Mock ein festes Token und prüft es nicht | User | [`slice-v2-mutationen`](done/slice-v2-mutationen.md) §6 |
  | S9 | Gehört `x-http-method` in die Vorgabe von `MATCH_VARY_HEADERS`, und was gilt für vorhandene Aufzeichnungen und eigene Listen? | In die Vorgabe aufnehmen; nur Anfragen, die den Header tragen, ändern ihren Key | Architect, der User wird informiert | [`slice-v2-schreib-replay`](done/slice-v2-schreib-replay.md) §6 |
  | S10 | Methode, Tunnel, Vorbedingungen und Antwortangaben je Satz | `SPEC-175` Nr. 3, `SPEC-192` Nr. 10 und `SPEC-194` Nr. 6 | entschieden · Architect | [`slice-v2-mutationen`](done/slice-v2-mutationen.md) §6 |
  | S11 | Was gilt für Parameter ohne `$` an `POST`, `MERGE` und `PUT` (`processInactiveEmployees`, `replaceMatrixManager`, `workflowConfirmed`, `suppressUpdateOfIdenticalData`)? Heute wären sie ohne Wirkung | Abweisen statt still ignorieren, wie beim Upsert | entschieden · Architect (`SPEC-192` Nr. 10 c) | [`slice-v2-mutationen`](done/slice-v2-mutationen.md) §6 |
  | S12 | Nutzen die Connectoren den Wert `&&NO_OVERWRITE&&`, der beim Dienst ein Feld unverändert lässt? | Bis zur Antwort abweisen; als gewöhnliche Zeichenkette gespeichert, verfälschte er die Daten | User | [`slice-v2-upsert`](open/slice-v2-upsert.md) §6 |

- **Anwendungsbeobachtung** (`2026-12-01-sap-handbuch-odata-v2-abgleich`). Das SAP-Handbuch beschreibt eine MDF-Randform für `PUT`. Für die Aufnahme einer MDF-spezifischen Regel ist eine passende Aufzeichnung Voraussetzung (S4). Der offene Upsert-Teilfehler steht in S3.

- **Register-Sichtung (Eröffnung Schritt 2, 2026-12-02, `main` `8a4b9941`):** `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (9×) und `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×) sind verkörpert (`seit welle-odata-v2`: Schritt 6 von `plan-welle`, Absatz *Eine Frage an den Owner nennt jeden Fall*); sie wirken über die DoD der Slices und die Fragen S1 bis S12, nicht als Risiko. Offen an der Schwelle: `BEO-REPO/schwerer-lauf-ohne-die-sperre` (3×) und `BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests` (3×), im Lese-Schritt von [welle-odata-v2](done/welle-odata-v2-results.md) ohne Ausgang gelassen; sie hängen an keiner Sub-Area dieser Welle, ihr Ausgang fällt im Lese-Schritt der nächsten Welle-Closure, kein eigener Slice durch diese Welle. Darunter, beim Start in §8 der Slices mit dem dann aktuellen Zähler: `BEO-REPO/zustand-unveraendert-nach-fehler-ohne-ruecklesen` (1×) für die Atomarität je Satz und je Operation (`slice-v2-mutationen`, `slice-v2-upsert`, `slice-v2-links`); `BEO-REPO/dienst-erfuellt-den-port-ohne-bindung` (2×), `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (2×), `BEO-REPO/fehlertext-nennt-ort-und-wert-ohne-faenger` (2×), `BEO-REPO/tabelle-nennt-test-der-nicht-existiert` (2×), `BEO-REPO/fanger-endet-an-der-speichergrenze-des-containers` (1×) und `BEO-REPO/sendeseite-der-marker-ohne-faenger` (1×) für die Leser der Bodies. Die Eröffnung legt keine Evidenz ab; kein Eintrag erreicht durch sie 3×.

## 6. Out-of-Scope für diese Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Eröffnung Schritt 1 — Out-of-Scope gehört zur
Zielsetzung: Was nicht ausdrücklich ausgeschlossen ist, dehnt die Welle, bis
der Closure-Trigger unerreichbar wird.

- **`$batch` für Version `2.0`, mit und ohne Changesets:** nicht in dieser Welle. Gründe: die Ausführung eines Batch gibt es noch für keine Version ([`slice-batch-changesets`](open/slice-batch-changesets.md) in [welle-expand-batch](welle-expand-batch.md)), ob die Connectoren ihn nutzen, ist nicht bekannt (S7), und mit ihm hinge der Closure-Trigger an beidem. Das ist eine Reihenfolge, kein Ausschluss durch das Lastenheft (`LH-FA-16` verlangt `$batch` mit atomaren Changesets als Soll).
- **Aufzeichnen und Abspielen von `multipart/mixed`:** ein solcher Body wird nicht gespeichert (`LH-FA-14`); eine Änderung ist eine eigene Frage (S7).
- **Zeitscheiben-Logik des fremden Dienstes:** `purgeType=full`, `fullPurge` und `record`, berechnete Enddaten, bei isolierten Sätzen (`strictTransactionIsolate=true`) das gemeinsame Scheitern aller Zeitscheiben eines Schlüssels, Regeln zu `$links` zwischen Zeitscheiben (S2; `LH-FA-07` Out-of-Scope).
- **Sonderregeln von SAP zu Batch und Navigation** (§5, `LH-FA-16` Out-of-Scope) und die Durchsetzung der Annotationen `sap:` (S5; seit Lastenheft 1.1.0 Teil von Zusage c und als Entscheidung [H3](observations/BEO-REPO/h3-v2-sap-annotationen-durchsetzung-ohne-entscheidung/observation.md) beim Register, Träger `slice-v2-sap-annotationen` in `welle-odata-v2-hybrid-funktionen`).
- **Deep Insert** und Ändern einer verknüpften Entity im selben Body (eingebettete Entity mit eigenen Properties, `inlineResults`): nicht im unterstützten Umfang (`SPEC-049`).
- Atom/XML als Format eines Schreib-Bodys oder einer Antwort (S1); weitere Funktionsimporte außer Upsert; Soft-Delete; serverseitig vergebene Schlüssel; Anmeldung (`/oauth/token`) und Sitzungen.
- ETags und bedingte Änderungen für Version `2.0` über das Abweisen hinaus (S10): nicht Zusage von `LH-FA-17`, sie folgen `LH-FA-15` (Soll).
- Der Modus `hybrid` für Version `2.0`: seit Lastenheft 1.1.0 Zusage a von `LH-FA-17` und kein Ausschluss mehr; er liegt nicht in dieser Welle, sondern in `welle-odata-v2-hybrid-funktionen` (Roadmap, `slice-v2-hybrid` nach `slice-v2-mutationen` und [`slice-v2-upsert`](open/slice-v2-upsert.md)).
- Änderungen am Verhalten eines Dienstes der Version `4.0` im Modus `mock`.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-traceability.md`
§Herkunfts-Anker für Steering-Loop-Regeln — dort die **Ruheort-Regel**: Die
beiden Zeiger unten sind so zu schreiben, wie sie vom Ruheort `done/` auflösen,
nicht vom Schreibort.

Ergebnis: `welle-odata-v2-schreiben-results.md` (Geschwister im Ruheort `done/`).
Zähler: das Beobachtungs-Register eine Ebene über dem Ruheort (das Verzeichnis observations/).
