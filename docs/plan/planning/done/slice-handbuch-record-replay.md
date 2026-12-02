# Slice slice-handbuch-record-replay: Kapitel Aufzeichnen und Wiedergeben, Start-Befehl und Fehlerbilder

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-benutzerhandbuch](../welle-benutzerhandbuch.md).

**Bezug:** `LH-FA-02` (Aufzeichnung), `LH-FA-04` (Replay), `LH-FA-05` (Matching), `LH-FA-13` (Verwaltung, Endpunkte des Rundlaufs), `LH-FA-14` (Schutz sensibler Daten), `LH-FA-18` (Import), `LH-RB-01` (unterstützter Teilumfang), `LH-RB-04` (dokumentierte Schutzmaßnahmen), `LH-QA-05` (Fehlerdiagnose), [ADR-0004](../../adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md) (Handbuch-Anforderung des Produkts in der Spezifikation, Werkzeug-Vertrag unter `harness/vertraege/`).

**Berührte Spec-Stellen:** `SPEC-052` (Replay-HTTP-Identität; trägt seit dem Architect-Lauf die Anforderung *Handbuch* dieses Kapitels) · `SPEC-053` (Kapitel `Schutz der Daten`, unverändert) · `SPEC-045`, `SPEC-046` (Capture- und Replay-Fähigkeit) · `SPEC-110` (Startkonfiguration) · `SPEC-115` (Redaction) · `SPEC-127` (Import) · `SPEC-135` (Replay-Dienst) · `SPEC-136` (HTTP-Eingang) · `SPEC-138` (Kommandozeile, Signale, Exit-Codes) · `SPEC-139` (Verdrahtung, `REPLAY_ASSIGNMENT`) · `SPEC-200` Nr. 1, 5, 6 (Beispiele, Ausnahme für Prosa) · `spezifikation.md §4` (Fehler-Codes).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** pt9912 (Zweig slice-handbuch-record-replay)

**Autor:** pt9912. **Datum:** 2026-10-30. **Architect:** 2026-11-29. **Planner, Start:** 2026-11-29.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Das Handbuch beschreibt, wie ein Anwender mit dem gebauten Binary gegen einen Upstream aufzeichnet und ohne Upstream wiedergibt, was er dabei vom Schutz der Daten wissen muss (Redaction, was nicht geschwärzt wird, was nicht in der Aufzeichnung steht), was beim Aufzeichnen und Wiedergeben nicht unterstützt ist und welche Fehlercodes ihm dabei begegnen. Was ein Aufruf ohne Umgebung zeigt, liegt als gebundenes Beispiel vor; das übrige Kapitel ist Prosa und Tabelle, sein Verhalten tragen vorhandene Tests (§3).

**Entscheidungen des Architect (2026-11-29, vor dem ersten Code-Commit).** Entscheidungs-Bezug bestätigt: keine neue ADR, keine Folge-ADR. [ADR-0004](../../adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md) trennt Produkt und Werkzeug; die Anforderung an das Kapitel steht deshalb in der Spezifikation (`SPEC-052`, Absatz *Handbuch*), wie schon bei `SPEC-053` und `SPEC-300` Nr. 15. Der Slice ändert weder Produktcode noch Tests noch `tools/`, `Makefile`, `harness/mk/`, `harness/README.md` oder `Dockerfile`: er ist kein Kettenslice (Nr. 7 der Übergangsregeln).

- **Nr. 1 Aufgaben.** Der Rundlauf ist für einen Anwender des Binary vollständig ausführbar, die Admin-Schnittstelle trägt ihn: (a) Start im Modus `record`, je Service entsteht eine offene Session; (b) Anfragen über den Recorder, darunter `$metadata` unter dem Service-Root (ohne diesen Austausch scheitert der Import); (c) Session beenden (`close`); (d) im selben Prozess importieren (nur im Modus `record`); (e) Workspace aus der Baseline anlegen; (f) Neustart im Modus `replay` auf demselben `DATA_DIR` mit denselben Service-Einstellungen; (g) Anfragen mit den drei Headern. Für den Container stehen (a) und (f) als vollständiger Host-Befehl samt Admin-Port (Fix nach `2026-11-29-slice-handbuch-record-replay-review`). Beleg je Schritt: §3. Kein Befund an den Planner zum Umfang; der Slice schrumpft nicht.
- **Nr. 2 Schnittstellen.** Die Schlüssel stehen in der Tabelle *Einstellungen* und die Endpunkte im Kapitel *Admin-Schnittstelle*; das neue Kapitel verweist darauf und wiederholt sie nicht, es nennt je Schritt nur, was zu setzen und zu senden ist. Netz und Volume im Container: Verweis auf *Container-Image*. Logzeilen beschreibt das Kapitel nicht (`slice-handbuch-telemetrie`), es nennt nur, dass Meldungen auf der Fehlerausgabe stehen. HTTP-Anfragen und Bodies stehen als Inline-Code oder Tabelle, nie als umzäunter Block (jeder Zaun ist ein gebundenes Beispiel, `SPEC-200` Nr. 5 b).
- **Nr. 3 Schutz der Daten.** Das Kapitel `Schutz der Daten` bleibt unverändert: es ist der kurze Absatz mit drei Aussagen (`SPEC-053`, Entscheidung des fachlichen Owners), und seine Aussage zu `mock` und `hybrid` entspricht dem Ist-Zustand. Die Redaction steht im neuen Kapitel: Standardmengen der Header, Query-Parameter und JSON-Namen samt den Schlüsseln `REDACT_*`; der Client erhält beim Aufzeichnen die Antwort unverändert; **nicht** geschwärzt werden der Pfad, Werte in `$filter`, nicht gelistete Parameter, Header und Namen, der Property-Zugriff ohne `$value` mit `{"value":"…"}` (kein brauchbares Mittel), die Header-Namen im `$batch` als JSON (Mittel `REDACT_JSON_PATHS` mit Nebenwirkungen), Benutzerangabe und Fragment in `Location` und `Content-Location` (Fix nach `2026-11-29-slice-handbuch-record-replay-verifikation`), Query-Werte in Links innerhalb von Bodies (für die Link-Angaben mit `@odata.` gibt es keine Einstellung; ein Link in einem Mitglied, dessen Name `REDACT_JSON_PATHS` annimmt, wird allein als Ganzes ersetzt) sowie das `$metadata`-Dokument; die Redaction gilt für aufgezeichnete Austausche, nicht für Werte, die ein Client im Modus `mock` oder `hybrid` schreibt (Verweis auf `Schutz der Daten`). [slice-test-security](../done/welle-admin-api/slice-test-security.md) liegt in `done/`, der Vorbehalt der Sendung entfällt. `TestSicherheitCanary` deckt allein den Modus `record`.
- **Nr. 4 Teilumfang.** Tabelle *unterstützt · nicht unterstützt* für Aufzeichnen und Wiedergeben. Unterstützt: jede Methode und Query wird weitergeleitet und über den Match-Key wiedergefunden, ohne die OData-Abfrage zu deuten; abgelegt werden JSON-Bodies, das XML der Antwort auf `$metadata` und der Text der Antworten auf `$count` hinter einer Sammlung und auf das `$value` einer Eigenschaft. Nicht unterstützt: andere Body-Typen, darunter `$batch` mit `multipart/mixed` und der Text eines `$value` hinter einem Schlüssel in Klammern oder hinter einem Segment, das mit einer Ziffer beginnt, und Bodies über `MAX_CAPTURE_BODY` (weitergeleitet, nicht abgelegt: beim Abspielen `ODR-E5001`, wenn der Body der Anfrage betroffen ist, `ODR-E5008`, wenn allein der der Antwort); komprimierte Bodies der Anfrage beim Abspielen (`ODR-E5001`); Umschreiben absoluter Links (ein Client, der ihnen folgt, erreicht den Upstream); Anfragen in absoluter Form; die Zuordnung `ordered` (wirkt wie `explicit`); zwei Prozesse auf einem `DATA_DIR`. Der OData-Teilumfang der Abfragen und Änderungen (`SPEC-049`, 501) ist Verhalten des Mock und geht mit dieser Tabellenform an [slice-handbuch-mock](../done/slice-handbuch-mock.md) (Sendung in dessen §1).
- **Nr. 5 Fehlerbilder.** Unter *Fehlerbehebung* eine Tabelle *Meldung · Ursache · Lösung*. Menge: `ODR-E2001`, `ODR-E3001`, `ODR-E4001` (502, bei Zeitüberschreitung 504), `ODR-E5001`, `ODR-E5002`, `ODR-E5003`, `ODR-E5004`, `ODR-E5005`, `ODR-E5006`, `ODR-E5007`, `ODR-E5008`, `ODR-E5009`, `ODR-E5010`, `ODR-E6004`, `ODR-E6101`, `ODR-E6102`, `ODR-E7001`, `ODR-E7003`, `ODR-E7009`, `ODR-E7011`, `ODR-E9001`; dazu `ODR-E2401` als Zeile des Logs (der Client sieht die Antwort des Upstreams unverändert). Zum HTTP-Eingang: Anfrage in absoluter Form ist 404 `ODR-E5005`; ein Kopf von 100 KiB ist 431 ohne Fehlercode (die Grenze steht bei rund 64 KiB, §6); eine Antwort mit Fehlercode trägt `X-Correlation-Id` (die 431 trägt sie nicht). Zu `ODR-E6101`: gegen einen ruhenden Upstream aufzeichnen (eine Entity, die in der Session mit zwei Werten gelesen wurde, ist nicht importierbar). Abgelehnte, nicht gelieferte Schlüssel nennt das Handbuch nicht; `ODR-E2001` steht allgemein mit dem Schlüssel aus der Meldung. Eine `HEAD`-Anfrage mit Fehler erhält keinen Body. Zu `ODR-E6004` nennt das Handbuch die Bedingungen des Kandidaten (`SPEC-127` Nr. 7 und 8); zu `strict` nennt es, dass die Replay-Session an einem nicht abspielbaren Austausch hängt (`ODR-E5008` oder `ODR-E5001`, danach `ODR-E5007`), und dass eine Replay-Session die Strategie behält, mit der sie begann (`SPEC-135` Nr. 9 und 10).
- **Nr. 6 Beleg der Beispiele.** Gebunden ist nur, was `SPEC-200` Nr. 6 ausdrückt (Argumente, keine Umgebung, kein laufender Dienst): neu ein Beispiel `start x` (Ausgabe `Unbekanntes Kommando: start`, Ausgangswert 2), Datei unter docs/user/beispiele, gefahren von `make handbuch-check`. Der Konfigurationsfehler mit Ausgangswert 1 braucht eine Umgebung und liegt als Beispiel bei `slice-handbuch-mock` (dritte Sendung dort). Der Rundlauf hat **kein** gebundenes Beispiel: dafür müsste `SPEC-200` Umgebung, zwei laufende Prozesse auf einem `DATA_DIR`, Anfragen an zwei Listener und Werte aus Antworten (Session, Baseline, Workspace, Token) ausdrücken. Das ist eine neue Gate-Klasse in der Kette und wird hier nicht gebaut (akzeptiertes Negativ, §3 Zeile 14).
- **Mit zu berichtigen (Ist-Zustand des Handbuchs).** (a) *Fehlerbehebung, Unbekanntes Kommando*: die Lösung nennt nur „ohne Argument oder `version`“, es fehlt `start`. (b) Zeile `REPLAY_ASSIGNMENT` der Tabelle *Einstellungen*: sie liest sich, als wirkte `ordered`; beide Werte verlangen die drei Header.

**Übernimmt (Start-Befehl):** Aufruf `start` (Kommando, Argumente, Ausgabe je Strom, Ausgangswert), Exit-Codes 0, 1, 2, 130, 143 und das Signalverhalten (SIGTERM, SIGINT; das erste Signal fährt geordnet herunter, das zweite erzwingt das Ende) nach `SPEC-138` Nr. 2 bis 7 (Sendung von `slice-cli-adapter`, `AGENTS.md` §3.13). Das gebundene Beispiel ist der abgelehnte Aufruf nach Nr. 6.

**Übernimmt (Hinweis; Sendung von [slice-bootstrap-m2](../done/welle-record-replay/slice-bootstrap-m2.md), `AGENTS.md` §3.13):** Das Handbuch nennt den Satz „ein Prozess je Datenverzeichnis“ (`SPEC-106`): er steht in der Tabelle des Teilumfangs (Nr. 4).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Das Kapitel zum Modus `mock` samt OData-Teilumfang der Abfragen und Änderungen — `slice-handbuch-mock`; das Kapitel zu den Logzeilen (Telemetrie) — `slice-handbuch-telemetrie`.
- Ein Kapitel zu Snapshots — Bestand: das Kapitel *Admin-Schnittstelle* führt ihre Endpunkte, und der Rundlauf braucht keinen.
- Die Kapitel *Admin-Schnittstelle*, *Modus hybrid*, *TLS* und *Container-Image* — sie stehen; dieser Slice verweist auf sie und ändert sie nicht.
- Das Kapitel `Schutz der Daten` — sein Wortlaut ist der Absatz nach `SPEC-053` (Nr. 3).
- Eine Erweiterung von `SPEC-200` oder von `pruefung handbuch`, ein neues Gate, ein neuer Test — Nr. 6; die Belege bestehen.
- Zahlen zur Performance (`LH-QA-01`) — das Handbuch sagt nichts zu; Gegenstand der Messung ist `make lasttest`, keine Zusage an den Anwender.
- Der Probelauf durch eine Rolle ohne Vorwissen — `slice-handbuch-abnahme`.
- Änderungen am Binary — andere Schicht; ein Unterschied zwischen Spezifikation und Binary ist ein Befund an den Planner (`AGENTS.md` §3.13).

**Keine Mindestzahl.** Ein Slice mit *einem* echten Ausschluss ist besser als
einer mit vier erfundenen; die vier Klassen sind ein Suchraster, keine
Ausfüll-Liste. Suchreihenfolge: Was übernimmt ein **Folge-Slice** (mit
Kennung — und die Kennung muss den Punkt auch annehmen)? Was bleibt als
**Bestand** bewusst stehen (mit Begründung)? Was wäre ein **anderer Vorgang**?
Welche **Schicht** rührt der Slice nicht an?

Was hier steht, ist die Grenze, an der ein wachsender Slice sich messen lässt:
Wer später etwas mitnimmt, das hier ausgeschlossen war, hat den Plan
**geändert**, nicht nur ergänzt.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [x] Kapitel Aufzeichnen und Wiedergeben nach §1 Nr. 1 bis 4: Rundlauf mit Voraussetzung, Vorgehen und Ergebnis, Redaction, Tabelle *unterstützt · nicht unterstützt*; jede Aussage über Verhalten steht in einer Zeile der Tabelle in §3 (`LH-FA-02`, `LH-FA-04`, `LH-FA-14`, `LH-RB-01`, `LH-RB-04`). Die Verifikation fand den Punkt auf `94eb77b6` nur teilweise erfüllt (V-1 bis V-3, V-5, V-6); die Auflagen sind in `5fe47514` umgesetzt und nicht erneut verifiziert (§7).
- [x] Start-Befehl und Fehlerbilder: Aufruf `start`, Exit-Codes 0, 1, 2, 130, 143 und Signalverhalten nach `SPEC-138` Nr. 2 bis 7; Tabelle der Fehlerbilder nach §1 Nr. 5; die zwei Berichtigungen aus §1 (`LH-QA-05`).
- [x] Das gebundene Beispiel `start x` liegt als Datei vor, `make handbuch-check` fährt es, und ein geänderter Wert im Handbuch macht das Gate rot (§1 Nr. 6).
- [x] `make handbuch-check`, `make katalog-check` und `make zeichen-check` grün; `make gates` grün. Beleg: `make gates` auf `94eb77b6` (Verifier). `5fe47514` und die Commits der Closure ändern danach Handbuch und Doku; der Gate-Lauf auf diesem Stand ist Sache des Integrationsschritts (§7, *Offener Rest*).
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: Handbuch ist das Update; Kopf (Stand, Software-Version) nachgezogen; es entsteht kein Änderungsverlauf (Welle §1).
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| docs/user/benutzerhandbuch.md | update | neues Kapitel *Aufzeichnen und Wiedergeben* vor *Modus hybrid*; Fehlerbilder unter *Fehlerbehebung*; Zeilen `REPLAY_ASSIGNMENT` und `REPLAY_STRATEGY`; Lösung zu *Unbekanntes Kommando*; `Stand` |
| [aufruf-start-mit-zusatz.txt](../../../user/beispiele/aufruf-start-mit-zusatz.txt) | neu | gebundenes Beispiel `start x` |
| spec/spezifikation.md | geliefert vom Architect | `SPEC-052` Absatz *Handbuch*, Historie |

**Schreibregeln für das Kapitel** (sonst ist `make handbuch-check` rot, `SPEC-200` Nr. 10 bis 12): keine Wörter des Ausblicks oder der Chronik (auch nicht „wie folgt“, „später“, „nicht mehr“, „bisher“, „Verlauf“), keine Kennung der Planung oder der Spezifikation, kein umzäunter Block außer dem Beispiel.

**Zusage · Fänger.** Die Test-Fänger der Zeilen 2 bis 13 bestehen; sie prüfen das Verhalten, nicht den Satz des Handbuchs (Zeile 14). Den Satz gegen den Fänger liest der Reviewer; findet ein Satz keinen Fänger, der ihn trägt, entfällt er.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| 1 | Beispiel `start x`: Fehlerausgabe `Unbekanntes Kommando: start`, Ausgangswert 2 | `make handbuch-check` | Ausgangswert in Block oder Datei geändert | andere |
| 2 | Start-Befehl: 0 (auch nach dem ersten Signal), 1, 2; erstes Signal fährt herunter, zweites erzwingt 130 oder 143; ungültige Konfiguration ist 1 mit `ODR-E2001` | `TestExitAbbildung`, `TestZweitesSignal` (Paket `cli`), `TestE2EProzess` | erzwungenes SIGINT liefert 1 | andere |
| 3 | `record`: je Service eine offene Session beim Start; der Pfad hinter dem Service-Root geht an `UPSTREAM_URL` | `TestStartReihenfolge`, `TestDurchstichM2`, `TestDienstFuer`, `TestE2EWeiterleitung` | Start legt keine Session an; Service-Root bleibt im Pfad | andere |
| 4 | `close` und geordnetes Ende beenden die Session: `complete`, oder `incomplete`, wenn ein Austausch nicht vollständig ist; ohne offene Session ist eine Anfrage `ODR-E5009`, ein zweites `close` `ODR-E7011` | `TestBeenden`, `TestStatusregel`, `TestSessionMitHeader`, `TestSessionOhneHeader`, `TestE2EAdmin` | `close` lässt die Session `open`; Status immer `complete` | andere |
| 5 | Rundlauf: Import (allein im Modus `record`), Baseline, Workspace, Neustart in `replay` ohne `UPSTREAM_URL`, Anfragen mit drei Headern liefern Status und Body der Aufzeichnung, ohne geschwärzte und flüchtige Header und ohne `Content-Encoding` | `TestM6Cursor`, `TestE2EReplay`, `TestE2EAdmin`, `TestStatusUndBodyByteGleich`, `TestHeaderPolicy` | Replay liefert eine andere Antwort | andere |
| 6 | Import verlangt das aufgezeichnete `$metadata` (`ODR-E6004`), widerspruchsfreie Werte (`ODR-E6101`), eine beendete Session (`ODR-E7009`), eine `import_id` der Form; gleiche `import_id` mit anderem Inhalt ist `ODR-E6102` | Tests des Dienstes `baselineimport` (`TestZeileD2OhneKandidat`, `TestZeileG5KonfliktWert`, `TestZeileA2AnfrageUngueltig`, `TestZeileB3AndererHash`) | Import ohne `$metadata` gelingt | andere |
| 7 | Abspielen ohne Upstream; Zuordnen nach Methode, Pfad, Query, `MATCH_VARY_HEADERS` und Body; `sequential`, `strict` (auch das Hängen am nicht abspielbaren Austausch), `first`, `last`; neue Replay-Session beginnt vorn; `reset` setzt die Cursor zurück; `ODR-E5001`, `ODR-E5002`, `ODR-E5003`, `ODR-E5004`, `ODR-E5007`, `ODR-E7001`, `ODR-E7003` | `TestE2EReplay`, `TestM6Cursor`, `TestAuswahlSequential`, `TestAuswahlStrict`, `TestAuswahlFirstLast`, `TestKeyQueryReihenfolge`, `TestKeyBodyBytes`, Tests des Dienstes `replay` | strict ohne Ende; first wie last; `reset` setzt den Cursor nicht; Body geht nicht in den Key | andere |
| 8 | `REPLAY_ASSIGNMENT`: beide Werte verlangen die drei Header. Für `ordered` **akzeptiertes Negativ**: kein Test fährt Anfragen mit diesem Wert. Grund: der Replay-Dienst kennt keine Zuordnung außer der ausdrücklichen (`SPEC-135`, `SPEC-139` *Ungeprüft*). Folge: bekommt der Wert eine Wirkung, bleibt der Satz stehen. Maß: 1 von 2 Werten | `TestE2EReplay` (`explicit`), Review (`ordered`) | ohne Header gelingt das Abspielen | andere |
| 9 | Standard- und konfigurierte Namen von Header, Query, JSON stehen in keiner Datei und keinem Strom; der Client erhält die Antwort unverändert (Modus `record`) | `TestSicherheitCanary`, `TestE2ESchutz`, `TestKonfigDefaults` (die Mengen) | ein Name der Standardmenge fehlt (Query, JSON) | andere |
| 10 | Antwort mit geschwärztem Body: `ODR-E5008`, außer mit `REPLAY_REDACTED_BODIES=true`; geschwärzte Header fehlen; `X-Recorder-Match-Redacted`; `$value` eines geschützten Namens; allein Texte werden ersetzt | `TestTextRoundTrip`, `TestMatchRedactedHeader`, `TestTextWertRedaktion`, `TestBodyWertarten`, Tests des Dienstes `replay` | Option wird nicht beachtet; Header fehlt; `$value` wird nicht geschwärzt | andere |
| 11 | Nicht abgelegte Bodies (Typ, darunter `$metadata` als `text/xml`; Größe; Frist 30 s und Verhältnis 20:1): Weiterleitung unverändert, beim Abspielen `ODR-E5001` oder `ODR-E5008`; nicht redigierbar ist `ODR-E2401` im Log; `gzip` und `deflate` werden entpackt gespeichert | `TestRecordErweiterungen`, `TestE2ESchutz`, `TestBodyTyp`, `TestStandard`, `TestFrist`, `TestBombe`, `TestKetten`, Tests der Pakete `capture` und `replay` | unbekannter Typ wird abgelegt; `text/xml` wird für `$metadata` abgelegt; Frist 31 s | andere |
| 12 | Komprimierter Body der Anfrage beim Abspielen `ODR-E5001`; absolute Links unverändert | Tests des Dienstes `replay` (`TestContentEncodingRequest`, `TestHeaderPolicy`), `TestProtokolltreue` | Link wird umgeschrieben | andere |
| 13 | HTTP-Eingang und Störungen: absolute Form 404 `ODR-E5005`; ein Kopf mit 100 KiB ist 431, einer mit 60 KiB geht durch; eine Antwort mit Fehlercode trägt `X-Correlation-Id`; beim Herunterfahren 503 `ODR-E5010`, `ODR-E4001` bei nicht erreichbarem Upstream; `ODR-E5006` mit `MATCH_INVALID_ENCODING=reject`; `ODR-E3001` bei beschädigtem Bestand | `TestAnfrageFremdesTarget`, `TestKopfGrenze`, `TestFehlerobjektJeCode`, `TestAngehaltenDreiNullDrei`, `TestE2EWeiterleitung`, `TestE2EMatching`, `TestE2EPersistenz` | Kopfgrenze angehoben; Fehlerantwort ohne `X-Correlation-Id` | andere |
| 14 | **Akzeptiertes Negativ:** die Sätze, Tabellen und Anfragen des Kapitels sind an kein Gate gebunden. Grund: das Beispiel-Format kennt weder Umgebung noch Dienst noch Anfrage, und die Erweiterung wäre eine neue Gate-Klasse. Folge: ein falscher Satz oder ein falscher Pfad bleibt grün, bis Review oder Probelauf ihn finden. Maß: 1 gebundenes Beispiel neu, 0 zum Rundlauf | Review, `slice-handbuch-abnahme` | — | andere |
| 15 | **Akzeptiertes Negativ:** die Warnungen „Pfad und nicht gelistete Werte werden nicht geschwärzt“ und „ein Prozess je Datenverzeichnis“ haben keinen Test. Grund: sie warnen vor etwas, das das Produkt nicht leistet (`SPEC-115`, `SPEC-139` *Ungeprüft*). Folge: leistet das Produkt es eines Tages, bleibt die Warnung zu streng. Maß: 2 Sätze | Review | — | andere |
| 16 | Neustart mit anderem `service_root` oder anderer `odata_version` auf demselben Datenverzeichnis scheitert (`ODR-E2001`) | `TestAnlageAbweichungJeDienst`, `TestAnlageAbweichungModi` | Abweichung des `service_root` bleibt unbemerkt | andere |
| 17 | Beim Abspielen dieselben Einstellungen zum Suchen und Schwärzen: der Match-Key hängt an ihnen. **Akzeptiertes Negativ:** kein Test fährt Aufnahme und Abspielen mit verschiedenen Regeln. Grund: die Regeln gehen je Prozess in den Key (`TestKeyVary`, `TestKeyRedigiertVorKodierung`). Folge: ein falscher Name in der Liste des Satzes bleibt grün. Maß: 8 genannte Schlüssel, 0 mit Test über zwei Prozesse | `TestKeyVary`, `TestKeyRedigiertVorKodierung`, Review | — | andere |
| 18 | Query-Werte in Links innerhalb von Bodies bleiben stehen, auch bei gelisteten Namen und `REDACT_QUERY_PARAMS`, und kommen beim Abspielen zurück. **Akzeptiertes Negativ:** kein Test führt einen Link mit gelistetem Query-Wert in einem Body. Grund: der Satz warnt vor etwas, das das Produkt nicht leistet (`SPEC-115` Nr. 3 und *Ungeprüft*). Folge: leistet das Produkt es eines Tages, bleibt die Warnung zu streng; ändert es sich in anderer Richtung, fällt nichts auf. Maß: 10 genannte Link-Angaben und die an einer Eigenschaft, 0 mit Test | Handlauf am gebauten Binary (unten), Review | — | andere |
| 19 | `REDACT_JSON_PATHS` nimmt keinen Namen mit `@` oder `.` an (`ODR-E2001`) | `TestParseJSONPfad` (Punkt), `TestKonfigNameGegenseiteJedesZeichen` (`@`) | Parser nimmt `.` und `@` an; Parser nimmt `@` an | andere |
| 20 | `$..__next`, `$..uri`: der ganze Wert wird ersetzt, in jeder Tiefe, ohne Beachtung der Schreibweise (`$..id` träfe `ID`) | `TestParseJSONPfad`, `TestJSONPfadPasst`, `TestBodyNamen`; Abspielen nur mit `REPLAY_REDACTED_BODIES` Zeile 10 | `_` im Namen abgelehnt; Schreibweise zählt | andere |
| 21 | `strict` hängt an einem nicht abspielbaren Austausch: `ODR-E5008` (Antwort-Body) oder `ODR-E5001` (Anfrage-Body nicht aufgezeichnet), danach `ODR-E5007`, auch nach `reset` und mit neuer Kennung | `TestAuswahlStrict`, `TestLeererKey` | `strict` überspringt die Lücke | andere |
| 22 | Eine Replay-Session behält die Strategie aus `sequential` oder `strict`, auch nach `reset`; unter `first` und `last` gilt der Wert des laufenden Dienstes | `TestStrategieDesCursors`, `TestCursorVertrag` | Konfiguration geht vor dem Cursor; `reset` löscht den Cursor oder setzt die Strategie | andere |
| 23 | Ursachen von `ODR-E6004`: Methode, Query außer `$format`, Status, Content-Type samt `charset`, Vollständigkeit, ungültiges Dokument, mehrere verschiedene | `TestZeileD1Kandidat`, `TestZeileD1QueryFormat`, `TestZeileD2OhneKandidat`, `TestZeileD4Verschiedene` | fremde Query ohne `$` zählt als Kandidat; Status egal; `HEAD` zählt. **Akzeptiertes Negativ** für `charset=us-ascii` beim `$metadata`: die Mutation „`us-ascii` bei XML erlaubt“ bleibt grün (Grund: `TestZeileE3InhaltstypKlassen` führt die `charset`-Werte nur für JSON; Folge: der Satz bliebe stehen, wenn der Import es annähme; Maß: 1 Bedingung des Satzes) | andere |
| 24 | Der Text eines `$value` hinter einem Schlüssel in Klammern oder hinter einem Segment, das mit einer Ziffer beginnt, wird nicht abgelegt; der einer Eigenschaft und der hinter jedem anderen Segment (Schlüssel ohne Klammern) schon, geschwärzt nur bei einem Namen für JSON | `TestTextZiel`, `TestTextWertRedaktion` (Schwärzen) | Klammer im Segment erlaubt; Ziffern-Segment gilt als Property; Buchstaben-Segment gilt als Schlüssel | andere |
| 25 | Container-Befehle der Schritte 1 und 8 samt Token und Admin-Port. **Akzeptiertes Negativ:** kein Gate fährt sie, und das Veröffentlichen der Ports ist nicht gelaufen (Läufe ohne Netz). Grund: wie Zeile 14. Folge: ein falscher Befehl bleibt grün. Maß: 2 Befehle, 0 mit Gate; `-p` 0 von 2 Ports beobachtet | Handlauf am Image (unten); `TestAdmin…` für `ADMIN_ALLOW_PLAINTEXT` | `ADMIN_ALLOW_PLAINTEXT` ohne Wirkung | andere |
| 26 | Eine `HEAD`-Anfrage mit Fehler erhält keinen Body, aber `X-Correlation-Id` | `TestFehlerHead`, `TestFehlerHeadAlleCodes` | Fehler auf `HEAD` ohne `X-Correlation-Id` | andere |
| 27 | Nach dem ersten Signal erhalten laufende Austausche höchstens `SHUTDOWN_TIMEOUT`. **Akzeptiertes Negativ** für die Verdrahtung, dass die Frist des Beendens der Wert von `SHUTDOWN_TIMEOUT` ist (`SPEC-124` *Ungeprüft*): Grund: sie gehört dem Composition Root. Folge: eine andere Frist im Modus `record` bliebe unbemerkt. Maß: 1 von 2 Modi am Server geprüft, 0 Läufe am Prozess | `TestFristRest`, `TestFristBeenden`, `TestDrainAbbruch` | Server schließt mit mehr als dem Rest; `Drain` mit doppelter Frist | andere |
| 28 | Auf die Standardausgabe schreibt der Dienst nichts. **Akzeptiertes Negativ** für den laufenden Dienst: rot gesehen ist allein der Start mit ungültiger Einstellung; `TestSicherheitCanary` verlangt im Modus `record` einen leeren Strom, eine Mutation dazu ist nicht gefahren. Folge: eine Zeile im Modus `replay` bliebe unbemerkt. Maß: 1 von 2 Modi des Kapitels mit Test | `TestStartLiestUmgebung`, `TestSicherheitCanary` | `Start` schreibt eine Zeile auf die Standardausgabe | andere |
| 29 | Sessions, die offen bleiben, setzt der nächste Start auf `incomplete` | `TestOffeneSessions` | offene Session wird `complete` | andere |
| 30 | In `Location` und `Content-Location` wird allein die Query ersetzt; Benutzerangabe und Fragment bleiben und kommen zurück; `REDACT_HEADERS` mit beiden Namen schwärzt sie ganz, beim Abspielen fehlen sie. **Akzeptiertes Negativ** für die Benutzerangabe: kein Test führt eine in `Location`. Grund: der Satz warnt vor etwas, das das Produkt nicht leistet (`SPEC-115` Nr. 3). Folge: leistet es das Produkt eines Tages, bleibt die Warnung zu streng. Maß: 1 von 2 Angaben ohne Test | `TestRedigiereLocation`, `TestOhneRedigierte`, Handlauf (unten) | Fragment entfällt; ganz redigiertes `Location` wird nur in der Query redigiert | andere |
| 31 | Bei `%24metadata` wird das XML nicht abgelegt, der Import meldet `ODR-E6004` | `TestResponseAufnahme`, Handlauf (unten) | `%24metadata` gilt als `$metadata` | andere |
| 32 | Ein Property-Zugriff ohne `$value` mit `{"value":"…"}` (Antwort und `PUT`) steht unter den Vorgaben im Klartext; `$..value` verwirft Antworten mit einer Liste in `value` und schwärzt jeden Text in `value`; `$value` einer geschützten Property wird geschwärzt (Zeile 10). **Akzeptiertes Negativ:** kein Test führt diesen Zugriff. Grund: der Satz warnt vor etwas, das das Produkt nicht leistet (`SPEC-115` Nr. 6: nur der Name des Mitglieds). Folge: ändert sich das Verhalten, bleibt die Warnung stehen. Maß: 7 Vorgabe-Namen je Antwort und `PUT`, 0 mit Test | Handlauf (unten), `TestBodyWertarten` (Liste unter geschütztem Namen) | — | andere |
| 33 | `$batch` als JSON: die Header-Namen im Body stehen unter den Vorgaben im Klartext; `REDACT_JSON_PATHS` mit den sieben Namen verhindert es; ein geschwärzter Body der Antwort braucht `REPLAY_REDACTED_BODIES`; `url` bleibt, `$..url` schwärzt sie und nimmt sie aus dem Suchen. **Akzeptiertes Negativ:** kein Test führt einen `$batch`-Body mit diesen Namen. Grund: der Redaktor kennt allein Mitgliedsnamen (`SPEC-118` Nr. 5). Folge: wie Zeile 32. Maß: 7 Header-Namen und `url`, 0 mit Test am `$batch` | Handlauf (unten), `TestBodyNamen` (Name in jeder Tiefe), Zeile 10 | — | andere |
| 34 | Ein vorhandener Container `recorder` ist vor Schritt 1 zu entfernen. **Akzeptiertes Negativ:** Verhalten von Docker, kein Gate fährt es (wie Zeile 25). Folge: ein falscher Befehl bleibt grün. Maß: 1 Satz, nicht gefahren | Review | — | andere |

**Rot gesehen (Implementer, 2026-11-29).** Das gebundene Beispiel: Ausgangswert in Block und Datei auf 3 gesetzt, `make handbuch-check` rot mit `aufruf-start-mit-zusatz.txt: Ausgangswert weicht ab (erwartet 3, erhalten 2)`; zurückgesetzt, grün. Die Fänger der Zeilen 2 bis 16 sind je mit einer Mutation an einer Kopie des Quelltexts im Container ohne Netz gefahren, je ein Lauf mit grüner Kontrolle davor; alle Fänger sind ohne Nebenläufigkeit und deterministisch, deshalb ohne Rate:

| Nr. | Mutation | roter Test |
|---|---|---|
| 2 | erzwungenes SIGINT liefert 1 | `TestZweitesSignal` |
| 3 | `OpenInitialSession` wird nicht gerufen | `TestStartReihenfolge`, `TestDurchstichM2` |
| 3 | Service-Root bleibt im Pfad | `TestDienstFuer` |
| 4 | `SetStatus` wird nicht gerufen | `TestBeenden` |
| 4 | Status immer `complete` | `TestStatusregel` |
| 5 | Replay liefert einen anderen Status | `TestStatusUndBodyByteGleich` |
| 6 | Import ohne `$metadata` ohne `ODR-E6004` | `TestZeileD2OhneKandidat` |
| 7 | `strict` ohne Ende | `TestAuswahlStrict` |
| 7 | `first` wählt wie `last` | `TestAuswahlFirstLast` |
| 7 | `reset` setzt die Position nicht | `TestM6Cursor` |
| 7 | Body geht nicht in den Key | `TestKeyBodyBytes` |
| 7 | Query-Paare unsortiert | `TestKeyQueryReihenfolge` |
| 8 | ein Header genügt | `TestSteuerheader` |
| 9 | `token` fehlt in der Standardmenge | `TestKonfigDefaults` |
| 9 | `$..password` fehlt in der Standardmenge | `TestKonfigDefaults` |
| 10 | `REPLAY_REDACTED_BODIES` ohne Wirkung | `TestTextRoundTrip` |
| 10 | `$value` wird nicht geschwärzt | `TestTextWertRedaktion` |
| 10 | `X-Recorder-Match-Redacted` entfällt | `TestMatchRedactedHeader` |
| 11 | unbekannter Typ wird abgelegt | `TestBodyTyp` |
| 11 | `text/xml` gilt als `$metadata` | `TestBodyTyp` |
| 11 | Frist 31 s | `TestStandard` |
| 12 | `Location` entfällt beim Abspielen | `TestHeaderPolicy` |
| 13 | Kopfgrenze 1 MiB | `TestKopfGrenze` |
| 13 | Fehlerantwort ohne `X-Correlation-Id` | `TestFehlerobjektJeCode` |
| 16 | anderer `service_root` bleibt unbemerkt | `TestAnlageAbweichungJeDienst` |

**Fix nach `2026-11-29-slice-handbuch-record-replay-review` (Implementer, 2026-11-29), Zeilen 18 bis 26.** Mutationen an einer Wegwerfkopie des Quelltexts in der Stufe `source`, Container ohne Netz, je mit grüner Kontrolle davor, je ein Lauf, ohne Nebenläufigkeit und deshalb ohne Rate:

| Nr. | Mutation | Ergebnis, roter Test |
|---|---|---|
| 19 | Pfadmuster nimmt `.` und `@` an | rot: `TestParseJSONPfad` |
| 19 | Pfadmuster nimmt `@` an | im Paket `model` grün, rot in `bootstrap`: `TestKonfigNameGegenseiteJedesZeichen` |
| 20 | Pfadmuster lehnt `_` ab | rot: `TestParseJSONPfad` |
| 20 | Name vergleicht mit Schreibweise | rot: `TestJSONPfadPasst`, `TestBodyNamen`, `TestBodyNamenLaenge` |
| 21 | `strict` nimmt den nächsten Kandidaten hinter der Position | rot: `TestAuswahlStrict`, `TestLeererKey` |
| 22 | Strategie der Konfiguration trotz Cursor | rot: `TestStrategieDesCursors` |
| 22 | `reset` löscht die Cursor | rot: `TestCursorVertrag`, `TestCursorVertragInTransaktion`, `TestTransaktionVertrag` |
| 22 | `reset` setzt die Strategie auf `sequential` | rot: `TestCursorVertrag`, `TestCursorVertragInTransaktion` |
| 23 | Query ohne `$` zählt beim `$metadata` nicht | rot: `TestZeileD1Kandidat`, `TestZeileD1QueryFormat`, `TestZeileD2OhneKandidat` |
| 23 | Status beim `$metadata` egal | rot: `TestZeileD1Kandidat`, `TestZeileD2OhneKandidat` |
| 23 | `HEAD` zählt als Kandidat | rot: `TestZeileD1Kandidat`, `TestZeileD2OhneKandidat` |
| 23 | `charset=us-ascii` bei XML erlaubt | **grün** (Negativ in Zeile 23) |
| 24 | `(` und `)` im Segment vor `$value` erlaubt | rot: `TestTextZiel`, `TestTextZielGenerator`, `TestTextZielRein` |
| 25 | `ADMIN_ALLOW_PLAINTEXT` ohne Wirkung | rot: `TestAdminFlag`, `TestAdminEingabe` und sechs weitere `TestAdmin…` |
| 26 | Fehler auf `HEAD` ohne `X-Correlation-Id` | rot: `TestFehlerHeadAlleCodes` |

Handläufe am gebauten Binary und am Image (Container ohne Netz, eigener Upstream auf der Schleife, 2026-11-29): `access_token`, `api_key`, `sig` und `token` in `@odata.nextLink`, `@nextLink`, `@odata.id`, `href` stehen im Klartext in einem Blob und kommen beim Abspielen zurück; mit `REDACT_QUERY_PARAMS` bleiben `@odata.nextLink`, `@odata.id`, `@odata.readLink`, `@odata.editLink`, `Nav@odata.navigationLink`, `Nav@odata.nextLink` und `@odata.mediaReadLink` stehen; `$..nextLink` trifft `@odata.nextLink` nicht, `$..id` ersetzt die Eigenschaft `ID`; neun Schreibweisen mit `@odata.` sind abgewiesen; `$..__next,$..uri` ersetzt beide Links (`ODR-E5008`, mit `REPLAY_REDACTED_BODIES=true` `[REDACTED]`); `$metadata` mit `sap-client=100`, `charset=us-ascii`, ungültigem Dokument, Status 203 oder allein per `HEAD` ergibt `ODR-E6004`, mit `charset=UTF-8` oder `$format` gelingt der Import; `$value` direkt hinter einem Schlüssel wird mit `ODR-E2401` verworfen; `strict` und die Strategie wie in den Zeilen 21 und 22 (Anfrage-Body `multipart/mixed` und allein Antwort-Body `text/html`); `$..__next,$..uri` ersetzt die Links auch bei `SERVICE_ODATA_VERSION=2.0`; eine `HEAD`-Anfrage mit Fehler erhält Status und `X-Correlation-Id` ohne Body; am Image lauschen mit den Befehlen beide Ports an allen Adressen, das Token kommt mit `docker cp`, der Neustart in `replay` liest die Session, ohne `ADMIN_ALLOW_PLAINTEXT` endet der Start mit `ODR-E2001`.

**Fix nach `2026-11-29-slice-handbuch-record-replay-verifikation` (Implementer, 2026-11-29), Zeilen 24 und 27 bis 34.** Mutationen an einer Kopie des Quelltexts in der Stufe `source`, ein Container ohne Netz mit Speicherlimit, je mit grüner Kontrolle davor, je ein Lauf, ohne Nebenläufigkeit und deshalb ohne Rate:

| Nr. | Mutation | roter Test |
|---|---|---|
| 24 | Buchstaben-Segment gilt als Schlüssel | `TestTextZiel` |
| 24 | Ziffern-Segment gilt als Property | `TestTextZiel` |
| 27 | Server schließt mit dem Rest plus 1 s | `TestFristRest` |
| 27 | `Drain` mit doppelter Frist | `TestFristBeenden` |
| 28 | `Start` schreibt auf die Standardausgabe | `TestStartLiestUmgebung` |
| 29 | offene Session wird `complete` | `TestOffeneSessions` |
| 30 | Fragment entfällt in `Location` | `TestRedigiereLocation` |
| 30 | ganz redigiertes `Location` wird nur in der Query redigiert | `TestRedigiereLocation` |
| 31 | `%24metadata` gilt als `$metadata` | `TestResponseAufnahme` |

Handlauf am gebauten Binary der Stufe `build` (Container ohne Netz, eigener Upstream auf der Schleife, Kennwerte in allen Dateien unter `DATA_DIR` gesucht, 2026-11-29). Unter den Vorgaben im Klartext: der Property-Zugriff mit `{"value":"…"}` für die 7 JSON-Namen als `GET` und `PUT`, auch unter einem tieferen Pfad; die 7 Header-Namen und `url` im `$batch`-Body (6 in der Anfrage, `set-cookie` in der Antwort); Benutzerangabe und Fragment in `Location` und `Content-Location`; `/Products/abc/$value`; `@odata.context`, `@odata.deltaLink`, `@odata.associationLink`, `Photo@odata.mediaEditLink`. Nicht abgelegt: `/Products/1/$value`, `/Products('abc')/$value`, `.../password/$value` geschwärzt. Mit `$..value`: kein Kennwert des Property-Zugriffs, eine Sammlung und ein schlichter Text in `value` ergeben beim Abspielen `ODR-E5008`. Mit den 7 Header-Namen in `REDACT_JSON_PATHS`: kein Header-Wert aus dem `$batch`, `url` bleibt, der Austausch mit `set-cookie` in der Antwort ergibt `ODR-E5008`. Mit `$..url`: eine Anfrage mit anderer `url` erhält 200 mit `X-Recorder-Match-Redacted` (ohne die Einstellung `ODR-E5001`). Mit `REDACT_HEADERS=Location,Content-Location`: kein Kennwert dieser Header, beim Abspielen fehlen sie. `/%24metadata`: Session `incomplete`, Import `ODR-E6004`.

**Fehlerbilder (§1 Nr. 5, eigener Commit).** Die Tabelle führt 21 Codes als Antwort oder Startmeldung und `ODR-E2401` als Meldung auf der Fehlerausgabe. Je Zeile ein Fänger:

| Code | Fänger | Mutation, rot gesehen |
|---|---|---|
| `ODR-E2001` | `TestKonfigDefaults`, `TestKonfigServicesFile`, `TestAnlageAbweichungJeDienst` | `UPSTREAM_URL` in `record` ohne Pflicht |
| `ODR-E3001` | `TestAbbildungJederStelle`, `TestFehlerLassenCursorStehen`, `TestE2EPersistenz` | fehlender Blob bildet nicht auf den Code ab |
| `ODR-E4001` | `TestOhneAntwort` | Zeitüberschreitung ist 502 |
| `ODR-E5001`, `ODR-E5002`, `ODR-E5007` | Zeile 7 | Zeile 7 |
| `ODR-E5003` | `TestSteuerheader` (Zeile 8), `TestSessionOhneHeader` | zwei offene Sessions werden angenommen |
| `ODR-E5004` | `TestSessionZustaende` | fremder Service wird angenommen |
| `ODR-E5005` | `TestDienstFuer`, `TestAnfrageFremdesTarget` | Pfad ohne führenden Schrägstrich passt zum Root `/` |
| `ODR-E5006` | `TestKeyUngueltigeKodierung`, `TestE2EMatching` | `reject` ohne Wirkung auf die Query |
| `ODR-E5008` | `TestTextRoundTrip` (Zeile 10), Zeile 11 | Zeile 10 |
| `ODR-E5009` | `TestSessionMitHeader` | beendete Session im Header wird angenommen |
| `ODR-E5010` | `TestAngehaltenDreiNullDrei` | angehaltener Server meldet 500 |
| `ODR-E6004` | `TestZeileD2OhneKandidat` (Zeile 6) | Zeile 6 |
| `ODR-E6101` | `TestZeileG5KonfliktWert` | Widerspruch wird übergangen |
| `ODR-E6102` | `TestZeileB3AndererHash` | anderer Inhalt gilt als Wiederholung |
| `ODR-E7001`, `ODR-E7003` | Tests des Dienstes `replay` (Zeile 7) | Zeile 7 |
| `ODR-E7009` | `TestSessionZustaende` | offene Session wird abgespielt |
| `ODR-E7011` | `TestBeendenPruefung` | zweites `close` gelingt |
| `ODR-E9001` | `TestFehlerOhneCode` | Fehler ohne Code wird zu `ODR-E3001` |
| `ODR-E2401` | `TestRecordErweiterungen`, `TestE2ESchutz` | die Aufnahme verändert den Body zum Client |

Rohbytes: [aufruf-start-mit-zusatz.txt](../../../user/beispiele/aufruf-start-mit-zusatz.txt) trägt nur ASCII, ohne `\r`, gegengelesen mit `LC_ALL=C grep -P`.

**Betriebsregeln für die Rollen dieses Slice:** Dateien des Repos nur mit `Edit` und `Write`, kein `sed -i`, kein Heredoc auf Repo-Dateien (`BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt`). Beispiele mit Backslash-u-Folge, BOM, NBSP oder Zeichen jenseits von ASCII entstehen aus Bytewerten, die geschriebene Datei wird auf Rohbytes gegengelesen (`AGENTS.md` §3.18). Der Handoff ist ein Commit. Docker-Läufe mit `--memory` und wenige parallel. Änderungen an `AGENTS.md`, Commands, Rollen-Typen und Skills gehen als Diff-Vorschlag an den User.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`), vom Planner am 2026-11-29 gegen `main` bei `dee135ee` geprüft, alle erfüllt: [slice-bootstrap-m2](../done/welle-record-replay/slice-bootstrap-m2.md), [slice-m2-referenzdienst](../done/welle-record-replay/slice-m2-referenzdienst.md) und [slice-handbuch-meldungskatalog](../done/slice-handbuch-meldungskatalog.md) liegen in `done/`; die Admin-Schnittstelle für den Rundlauf besteht; der Architect hat §1, §3 und §6 gefüllt; kein anderer Slice liegt in `in-progress/`; der User hat den Weiterbau der Handbuch-Welle freigegeben (2026-11-29, Drift-Log der Roadmap). Keine Position in der Gate-Kette nötig.

**Größenmarke** (`AGENTS.md` §3.14, Planner, 2026-11-29): **keine Marke, kein Block.** Grund: ein Block verlangt mindestens einen Pfad (`SPEC-128` Nr. 3 k), und alle Pfade des Slice liegen unter `docs/` und `spec/`, die ein Block nicht nennen darf (Nr. 3 m); die Fänger sind ein Gate, bestehende Tests und das Review, der Slice schreibt keinen Test (Geltungsgrenze, Nr. 2). Er liefert keinen Messpunkt; `make groessenmarke` meldet den Plan als Hinweis. Erwartung ohne Messung und ohne Marke: Handbuch rund 100 bis 160 Zeilen, ein Beispiel mit 7 Zeilen.

**Nach dem Code** (Planner, Closure; kein Messpunkt nach `SPEC-128` Nr. 9, `make groessenmarke` meldet den Plan allein als Hinweis *Prosa-Form*): `git diff --numstat cec49799..5fe47514` ergibt am Handbuch 178 Zeilen (174 Einfügungen, 4 Löschungen) und am Beispiel 6 Zeilen. Auf `22a7334f`, vor Review und Verifikation, waren es 151 am Handbuch; der Zuwachs darüber hinaus sind die Auflagen beider.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): nicht erwartet. Vorab benannter Teil, in eigenem Commit zuletzt: die Fehlerbilder (§1 Nr. 5).
- `in-progress` → `open` (blockiert): ein Schritt des Rundlaufs ist am gebauten Binary nicht ausführbar, wie §1 Nr. 1 ihn nennt; das ist ein Befund an den Planner.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make gates` ist grün, das neue Beispiel läuft in `make handbuch-check`, und ein geänderter Wert darin ist rot gesehen (`AGENTS.md` §3.10); die Closure-Notiz mit Lerneintrag liegt vor.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Der Rundlauf ist für einen Anwender nicht ausführbar, solange die Admin-API fehlt — **Ausgang:** entfallen; die Admin-Schnittstelle besteht (§1 Nr. 1).
- Der Anwender erwartet geprüfte Beispiele auch zum Rundlauf; gebunden ist allein ein abgelehnter Aufruf (§3 Zeile 14). Frage an den User (2026-11-29, nicht blockierend): Reicht Prosa und Tabelle mit den vorhandenen Tests samt einem gebundenen Beispiel, oder soll ein eigener Kettenslice das Beispiel-Format mit Erweiterung von `SPEC-200` reicher machen? Empfehlung des Architect: es reicht so. Der Slice ist mit der Empfehlung gestartet; Schweigen ist keine Zustimmung — **Ausgang:** weiter offen; bei der Closure liegt keine Antwort vor, die Frage steht allein in [Offene Entscheidungen](../observations/BEO-REPO/kapitel-aufzeichnen-und-wiedergeben-ohne-gebundenes-beispiel/observation.md) Nr. 18 (Adresse: der User).
- Der Architect hat Ziel und DoD an den Bestand angepasst (kein Referenzdienst im Handbuch-Gate, Beispiel `start x` statt Konfigurationsfehler, `make handbuch-check` statt Stufe `test`) und den OData-Teilumfang der Abfragen an `slice-handbuch-mock` gegeben — **Ausgang:** entfallen; der Planner bestätigt alle vier beim Start (2026-11-29): das Beispiel-Format kennt weder Umgebung noch Listener (`SPEC-200` Nr. 6 d, 7 b); ohne Umgebung startet `start` im Modus `mock` (`SPEC-110` Nr. 8), ein Konfigurationsfehler ist so nicht herstellbar, und das Beispiel mit Ausgangswert 1 liegt in der dritten Sendung von [slice-handbuch-mock](../done/slice-handbuch-mock.md), deren Bedingung erfüllt ist; Beispiele fährt die Stufe `handbuch`; der Teilumfang steht dort in §1 und DoD.
- Der Vertrag nennt eine Folge im Betrieb, und das Kapitel lässt sie aus (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** eingetreten; das Review fand, dass das Kapitel die behaltene Strategie einer Replay-Session ausließ (F-4, `SPEC-135`), die Verifikation drei Stellen im Klartext (V-1 bis V-3); im Slice behoben (`94eb77b6`, `5fe47514`), Beleg im Register.
- Das Handbuch sagt mehr zu als ein Test prüft (`BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft`, `verkörpert` in `AGENTS.md` §3.15) — **Ausgang:** eingetreten; ein Satz galt nur für eine Form der Eingabe (F-2), einer nannte eine abgelegte Form als nicht unterstützt (V-4), drei Sätze hatten keine Zeile in §3 (V-6); im Slice behoben. Sätze ohne Fänger stehen als akzeptierte Negative in §3.
- Eine Berichtigung am Verhalten des Binary erreicht das Handbuch nicht (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`, `verkörpert` in `AGENTS.md` §3.9) — **Ausgang:** weiter offen; der konkrete Fall ist eine spätere Härtung der Redaction: sie ändert Sätze des Kapitels, die Warnung bliebe ohne Gate zu streng oder falsch (§3 Zeile 14). Die Slices dafür sind nicht angelegt; die betroffenen Absätze und die Pflicht, sie im selben Slice zu berichtigen, stehen an ihrer Adresse [Offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 13. Für die Folgewellen gilt: ihre Slices ziehen das Handbuch im selben Commit nach.
- Beispiel mit Header oder Body, die Rohbytes tragen (`BEO-REPO/werkzeug-eingabe-setzt-escape-in-zeichen-um`) — **Ausgang:** entfallen; das neue Beispiel trägt nur ASCII ohne Escape.
- Randformen (`AGENTS.md` §3.12, §3.16): Der Slice liefert keinen neuen Vertrag des Produkts oder eines Werkzeugs; das Raster nennt, wo das beschriebene Verhalten entschieden ist — **Ausgang:** entfallen; alle Zellen tragen einen Ort oder „gilt nicht“ mit Grund.

- Befund des Implementers (2026-11-29): Widerspruch in der Spezifikation: `$metadata` mit dem Content-Type `text/xml` wird nicht abgelegt (`SPEC-046` Nr. 3, `SPEC-118` Nr. 3: allein `application/xml`), der Import dieser Session scheitert mit `ODR-E6004`; `SPEC-127` Nr. 7 a und 8 g nennen `text/xml` als Kandidaten, der über eine Aufzeichnung nicht erreichbar ist (vom Review bestätigt, `2026-11-29-slice-handbuch-record-replay-review` F-9). Das Handbuch sagt das Verhalten des Binary — **Ausgang:** weiter offen; die Frage steht allein in [Offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 16.

- Befund des Implementers (2026-11-29): `SPEC-136` Nr. 11 und `SPEC-238` Nr. 10 sagen „ein Kopf über 64 KiB ergibt 431“; `net/http` lässt über `MaxHeaderBytes` hinaus einen Zuschlag zu, das gebaute Binary nahm einen Kopf von 67 KiB an und wies 68 KiB ab (am Datenlistener, vom Review bestätigt, F-7; am Admin-Listener nicht gemessen). Das Handbuch sagt „rund 64 KiB“ und nennt 100 KiB als abgewiesen (Fänger `TestKopfGrenze`: 60 KiB und 100 KiB) — **Ausgang:** weiter offen; die Frage steht allein in [Offene Entscheidungen](../observations/BEO-REPO/kopfgrenze-der-spezifikation-und-das-binary-weichen-ab/observation.md) Nr. 17.

- Befund des Reviews (F-10, `2026-11-29-slice-handbuch-record-replay-review`): Query-Werte in Links innerhalb von Bodies (`@odata.nextLink`, `@odata.id`, `@odata.readLink`, `@odata.editLink`, `@odata.navigationLink`, `@odata.mediaReadLink`, auch an einer Eigenschaft) schwärzt der Dienst weder über `REDACT_QUERY_PARAMS` noch über `REDACT_JSON_PATHS`: `LH-FA-14.a` nennt `REDACT_JSON_PATHS` als Mittel, dessen Form `$..name` (`SPEC-115` Nr. 6) aber nimmt weder `@` noch `.` an, `REDACT_JSON_PATHS=$..@odata.nextLink` beendet den Start mit `ODR-E2001`. Das Handbuch sagt es (Kapitel `Aufzeichnen und Wiedergeben`, `Geschwärzte Werte`) und empfiehlt keinen Notbehelf, der den Body verwirft — **Ausgang:** weiter offen; die Frage steht allein in [Offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 13.

- Produktfrage aus der Verifikation (V-1, `2026-11-29-slice-handbuch-record-replay-verifikation`): Der Einzelzugriff auf eine Property ohne `$value` (`{"value":"…"}`, Antwort wie `PUT`) legt ein Passwort oder Token unter den Vorgaben im Klartext ab; geschwärzt wird in JSON nach dem Namen des Mitglieds (`SPEC-115` Nr. 6), und `$..value` ist kein brauchbares Mittel (verwirft Sammlungen). Frage: soll der Dienst hier nach dem Namen der Property im Pfad schwärzen, wie bei `$value`? Das Handbuch sagt das Verhalten — **Ausgang:** weiter offen; die Frage steht allein in [Offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 13.

- Produktfrage aus der Verifikation (V-2, `2026-11-29-slice-handbuch-record-replay-verifikation`): Bei `$batch` als `application/json` stehen `Authorization`, `Cookie`, `Set-Cookie` und die anderen Header-Namen als Mitglieder im Body unter den Vorgaben im Klartext; `REDACT_HEADERS` wirkt dort nicht, `url` mit ihrer Query bleibt stehen. Ein Mittel besteht (`REDACT_JSON_PATHS` mit den Namen). Frage: sollen die Header-Regeln für den JSON-`$batch` ohne Einstellung gelten? Dieselbe Art Frage stellt V-3 (Benutzerangabe und Fragment in `Location`, `SPEC-115` Nr. 3) — **Ausgang:** weiter offen; beide Fragen stehen allein in [Offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 13.

- Befund des Reviews (F-11, einmal beobachtet, vom Implementer nicht nachgestellt): bei `close` mit einer auf den Upstream wartenden Anfrage (`SHUTDOWN_TIMEOUT=1s`) sah der Client einen Verbindungsabbruch statt 504 `ODR-E4001`; `SPEC-121` Nr. 11 sagt 504, `SPEC-136` Nr. 7 a stellt den Kontextfehler in der Kette davor. Das Handbuch sagt zu diesem Fall nichts — **Ausgang:** weiter offen; die Frage steht allein in [Offene Entscheidungen](../observations/BEO-REPO/close-mit-wartender-upstream-anfrage-504-oder-abbruch/observation.md) Nr. 15.

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Aufzeichnen starten | `UPSTREAM_URL` fehlt: `SPEC-110` Nr. 9, Meldung Nr. 12 | `SPEC-110` Nr. 1 | fremder Modus: `SPEC-110` Nr. 8; fremder Wert eines Schlüssels: Nr. 3 bis 7 | Signal beim Start oder im Lauf: `SPEC-138` Nr. 7, 8; `LH-FA-02.c` | Neustart: `SPEC-139` Nr. 10 |
| Session beenden, Import, Workspace | `SPEC-297` Nr. 5 d; `SPEC-127` Nr. 3 | `SPEC-127` Nr. 3 | `SPEC-127` Nr. 4 bis 7; `SPEC-292`, `SPEC-298` | `LH-FA-13.a`, `SPEC-127` Nr. 2 | `SPEC-047` (Import), `LH-FA-13.a` (`close`) |
| Wiedergeben | `SPEC-135` Nr. 5 | `SPEC-135` Nr. 5 | `SPEC-135` Nr. 4, 6 | `SPEC-135` Nr. 14 | `SPEC-135` Nr. 9, 10, 17 |
| Beispiel `start x` | gilt nicht: ohne Argument ist es `version` (`SPEC-138` Nr. 2) | `SPEC-138` Nr. 4 | `SPEC-138` Nr. 4 | gilt nicht: der Aufruf startet nichts | gilt nicht: zustandslos |
| Fehlerbild nennen | gilt nicht: Prosa ohne Eingabe | gilt nicht: wie links | Code ohne Eintrag im Quelltext: `SPEC-201` Nr. 7 | gilt nicht: wie links | gilt nicht: wie links |

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register (vorhandene `BEO-<KUERZEL>/<slug>` **zitieren** statt neu
formulieren — sonst zählt das Register zwei Namen getrennt) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln (das
Feld `liegt in` steht **nur**, wenn mit diesem Slice wirklich etwas verkörpert
wurde; Feld und Zielort auf **einer** Zeile, Sektionsangabe innerhalb der
Backticks). Ging der Gegenstand an einen anderen Slice oder entfiel er, trägt
diese Sektion die Zeile `Gegenstand:` mit Kennung oder Grund und jedes Risiko
aus §6 seinen Ausgang; die Liefer-Punkte der DoD bleiben leer
(`modul-05-planning-harness.md` §Ein Slice, dessen Gegenstand ein anderer
übernimmt).

**Stand der Closure** (Planner, 2026-11-29, im Zweig nach dem Merge von `main` bei `7a501c3e`; das reine `git mv` nach `done/` folgt als eigener Commit). Belege: Review-Report `2026-11-29-slice-handbuch-record-replay-review` (1 HIGH, 3 MEDIUM, 2 LOW, 5 INFO; Fix `94eb77b6`), Verifikationsbericht `2026-11-29-slice-handbuch-record-replay-verifikation` auf `94eb77b6` (1 HIGH, 1 MEDIUM, 4 LOW, 2 INFO; Auflagen V-1 bis V-8 in `5fe47514`). Review und Verifikation liefen je einmal.

- **Geliefert:** Kapitel *Aufzeichnen und Wiedergeben* (Start und Signale, Rundlauf, Wahl der Antwort, geschwärzte und nicht geschwärzte Werte, Teilumfang), die Fehlerbilder mit 21 Codes als Antwort oder Startmeldung und `ODR-E2401` als Meldung, die zwei Berichtigungen aus §1 und das gebundene Beispiel `start x`. Kein Produktcode, kein Test, kein Gate geändert.
- **Was hat funktioniert:** Die Läufe am gebauten Binary und am Image mit Kennwerten in allen Dateien unter `DATA_DIR`. Sie widerlegten Sätze, die aus Spezifikation und Tests allein plausibel waren. Der Verifier fuhr den Rundlauf mit den `docker run`-Befehlen des Handbuchs und sah beide Ports auf `127.0.0.1`; damit ist die Grenze „`-p` nicht beobachtet“ aus §3 Zeile 25 durch eine Beobachtung ergänzt, ein Gate fährt die Befehle weiter nicht.
- **Was ging anders als geplant:** Das Kapitel führte zunächst nicht, wo ein Geheimnis im Klartext liegen bleibt. Das Review fand die Links im Body, die Verifikation weitere Stellen derselben Art (Einzel-Property, `$batch` als JSON, `Location`). Daraufhin maß der Architect die ganze Klasse (`2026-11-29-redaction-audit`): `LH-QA-04` und `LH-FA-14` sind verletzt ([Beleg-Stand](../beleg-erstabnahme.md), *Redaction*). Die Lücken liegen im Produkt; der Slice beschreibt sie und behebt sie nicht.
- **Nicht erneut geprüft:** Nach `5fe47514` lief weder Review noch Verifikation. Der Planner hat die Sätze zu V-1 bis V-8 im Handbuch gelesen, ohne Lauf und ohne Mutation.
- **Was nicht gedeckt ist:** Die Sätze des Kapitels bindet kein Gate (§3 Zeile 14), und die akzeptierten Negative der Tabelle in §3 bleiben. Aus dem Audit nennt das Kapitel die komplexe Property und die weiteren Header mit URL (`Referer`, `Link`, `Refresh`, `OData-EntityId`) nicht einzeln; allein die allgemeinen Sätze (Schwärzen nach dem Namen des Mitglieds, andere Header) tragen sie (Planner, am Text gelesen). Nicht geprüft sind die Ausgangswerte 130 und 143 am Prozess durch den Verifier, die Modi `mock` und `hybrid` und TLS.
- **Mutationen:** in §3, je Zusage; die Fänger sind ohne Nebenläufigkeit, deshalb ohne Rate.
- **Größen:** §4, *Nach dem Code*; kein Messpunkt.

**Steering-Loop-Einträge** (alle gezählt, nichts verkörpert, deshalb kein Feld `liegt in`):

- Lerneintrag, gezählt: Eine Muss-Anforderung zum Schutz der Daten war verletzt, während ihre Slices geschlossen und `make test-security` grün war. Aufgefallen ist es, als ein Slice für den Anwender aufschreiben musste, was **nicht** geschützt ist. Die Fänger führen gelistete Namen an drei Stellen, nicht die Orte und Formen, an denen ein Geheimnis stehen kann. Neue Beobachtung `BEO-REPO/luecke-gegen-die-anforderung-erst-beim-beschreiben-gefunden` (1×). Ein Sensor ist vorgeschlagen (Canary als Matrix, `2026-11-29-redaction-audit` §6), nicht entschieden; er hängt an [Offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 13.
- Lerneintrag, gezählt: Der Fix zu F-1 deckte die Links, nicht die Klasse „Stelle, an der ein Geheimnis unter den Vorgaben im Klartext steht“; erst die Verifikation fand V-1 bis V-3. `AGENTS.md` §3.17 stand und hielt nicht. Beleg zu `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse`.
- Lerneintrag, gezählt: eine Folge im Betrieb, die der Vertrag nennt, fehlte im Handbuch. Beleg zu `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (2×).
- Lerneintrag, benannte Spec-Lücken: `$metadata` als `text/xml` (`SPEC-046` Nr. 3 und `SPEC-118` Nr. 3 gegen `SPEC-127` Nr. 7 a und 8 g; Beleg zu `BEO-REPO/spezifikation-verbietet-den-antworttyp-die-sie-selbst-nennt`), die Kopfgrenze (`SPEC-136` Nr. 11, `SPEC-238` Nr. 10) und die zwei Verträge an der Fehlerkette bei `close` (`SPEC-121` Nr. 11, `SPEC-136` Nr. 7): [Offene Entscheidungen](../observations/BEO-REPO/close-mit-wartender-upstream-anfrage-504-oder-abbruch/observation.md) Nr. 15 bis 17 (Nr. 17: [Register](../observations/BEO-REPO/kopfgrenze-der-spezifikation-und-das-binary-weichen-ab/observation.md)).
- Lerneintrag, gezählt: ein schwerer Lauf des Implementers ohne die Sperre. Beleg zu `BEO-REPO/schwerer-lauf-ohne-die-sperre` (2×).

**Beobachtungs-Register:** neu `BEO-REPO/luecke-gegen-die-anforderung-erst-beim-beschreiben-gefunden`; je eine Evidence-Datei `slice-handbuch-record-replay` dort und in `fix-deckt-die-genannte-mutation-nicht-die-klasse`, `vertrag-sagt-mehr-zu-als-ein-gate-prueft`, `folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`, `spezifikation-verbietet-den-antworttyp-die-sie-selbst-nennt` und `schwerer-lauf-ohne-die-sperre`. Kein Eintrag erreicht mit diesem Slice neu die Schwelle von drei.

**Finding-Klassen des Reviews:** Ausnahme der Redaction fehlt im Handbuch · Zusage gilt nur für eine Form der Eingabe · Fehlerbild nennt nicht alle Ursachen · Folge im Betrieb fehlt im Handbuch · Unterstützte Menge zu weit benannt · Anleitung ohne vollständigen Befehl.

**Folge-Slices:** keiner neu angelegt. Die Härtung der Redaction hat noch keinen Plan; ihre Adresse ist [Offene Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) Nr. 13. In der Reihenfolge der Welle folgt [slice-handbuch-etag-zeile](../done/slice-handbuch-etag-zeile.md).

**Risiken aus §6:** jede Zeile trägt *eingetreten*, *entfallen* oder *weiter offen*; jede *weiter offen* zeigt auf eine Nummer der offenen Entscheidungen (13, 15 bis 18).

**Drei Paarungen:** Anker (kein Feld `liegt in`, nichts zu prüfen) · Folge-Slice (kein neuer behauptet; `slice-handbuch-etag-zeile` liegt in `open/`) · Register (jede genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`). Die Welle-Closure prüft erneut; `welle-benutzerhandbuch` bleibt offen.

**Offener Rest:** der Merge nach `main` und `make gates` auf dem Stand der Closure (Übergangsregeln Nr. 5); kein Push.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Der Abschnitt selbst entfällt nie.** Die zwei vorgelagerten Prüfungen laufen
in **jedem** Slice-Plan — sie hängen weder am Modus noch am Slice-Typ. Bedingt
ist allein der Modus-Begründungsblock am Ende; deshalb nennt der Titel beide
Hälften.

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*` aus der Modus-Deklaration in `harness/conventions.md`; es gibt keine feinere Sub-Area, die zu prüfen wäre.

**Vorgelagert — offene Beobachtungen sichten:** Register beim Start neu gelesen (Planner, 2026-11-29, Sub-Area `*`, 115 Einträge; Zahl der Belege in Klammern). Kein Eintrag mit drei oder mehr Belegen steht auf `offen`; ein eigener Slice ist nicht fällig. Für diesen Slice zählen:

- `verkörpert`: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (95, `AGENTS.md` §3.15: findet ein Satz keinen Fänger, entfällt er), `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (63, §3.9: eine Berichtigung am Handbuch zieht alle Stellen), `BEO-REPO/universalaussage-im-vertrag-ungeprueft` (19, §3.16: Sätze mit „jede“ in §1 Nr. 4 und 5 brauchen einen Fänger über alle Fälle oder entfallen), `BEO-REPO/werkzeug-eingabe-setzt-escape-in-zeichen-um` (5, §3.18), `BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt` (25, Übergangsregeln Nr. 8 und Command-Guard).
- `offen`: `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (1, Risiko in §6), `BEO-REPO/tabelle-nennt-test-der-nicht-existiert` (2; die benannten Tests der Tabelle in §3 liegen beim Start im Baum), `BEO-REPO/verweis-aus-dem-slice-zweig-ueberlebt-den-slice-mv-von-main` (1; nach `git merge main` im Zweig läuft das Doku-Gate), `BEO-REPO/schwerer-lauf-ohne-die-sperre` (1, Übergangsregeln Nr. 1).

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
