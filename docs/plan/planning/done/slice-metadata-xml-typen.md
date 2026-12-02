# Slice slice-metadata-xml-typen: `$metadata` in jedem XML-Typ, erkannt am Inhalt

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** ohne Welle — die Closure-Bedingung ist die DoD; der Slice ändert beide Versionen und gehört deshalb zu keiner V2-Welle. Er liegt vor dem ersten Slice von [welle-odata-v2-iam](../welle-odata-v2-iam.md) mit Wirkung am Binary (Trigger dort, §2; Antwort des Users zu Nr. 44 und 16 der [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen)).

**Bezug:** `LH-FA-17`, `LH-FA-06`, `LH-FA-18`, `LH-FA-14`, `LH-QA-04`

**Berührte Spec-Stellen:** `SPEC-046` Nr. 3 · `SPEC-118` Nr. 3 a bis d, 6, 9 und *Ungeprüft* (ungeschwärzter Durchgang des EDMX) · `SPEC-127` Nr. 7 a, 8 g · `SPEC-175` Nr. 4 b · `SPEC-170` Nr. 6 (Atom auf anderen Pfaden bleibt unbekannt, Satz zu `/$metadata`) · `SPEC-198` Nr. 4 (Typ des Mock, Entscheidung ohne Code) · `SPEC-041` (Matrix von `make test-security`, Zahlen unverändert) · `SPEC-200` (Handbuch). Der Vertrag liegt vor dem Code (Architect, 2026-12-01); die *Stand*-Sätze entfernt der Implementer.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig `slice-metadata-xml-typen`).

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Eine Antwort auf `/$metadata` in jedem XML-Typ des Vertrags (darunter `application/xml`, `text/xml`, `application/atom+xml`) wird aufgezeichnet und importiert, wenn ihre Wurzel ein `Edmx` ist, für Dienste der Version `2.0` und `4.0`; der ungeschwärzte Durchgang des EDMX wird dabei strenger (Wurzel `Edmx` statt erstes Zeichen `<`), nie weiter.

**Übernimmt:** Nr. 44 und Nr. 16 der [offenen Entscheidungen](../README.md#frühere-liste-offener-entscheidungen) (Antwort des Users vom 2026-12-01; Träger bis dahin keiner), samt der Berichtigung des Satzes in *Was unterstützt ist* im [Benutzerhandbuch](../../../user/benutzerhandbuch.md), die Nr. 16 dem ändernden Slice zuweist.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Eine Antwort im Format Atom auf jedem anderen Pfad als `/$metadata` — sie bleibt unbekannt und wird verworfen (`SPEC-170` Nr. 6); die Antwort des Users gilt allein dem `$metadata`.
- Der Typ, mit dem der Mock `$metadata` ausliefert — Bestand (`application/xml`), entschieden in `SPEC-198` Nr. 4 (Architect, §6): er folgt dem Typ der Aufzeichnung nicht; kein Code, der Fänger X13 hält ihn fest.
- Neue Elemente des V2-Umfangs und jede Änderung an den Lesern des EDMX (`csdl`, `csdlv2`) — der Slice ändert, welche Antwort als `$metadata` gilt, nicht, wie sie gelesen wird.
- Andere Bodies, die heute verworfen werden (`multipart/mixed`, `$batch` als JSON) — kein Gegenstand der Antwort des Users.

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

- [x] Aufzeichnung (Modus `record`; `hybrid` zeichnet keine Antwort auf, `SPEC-118` Nr. 10): eine Antwort auf `/$metadata` in jedem XML-Typ des Vertrags wird gespeichert, wenn die Wurzel ein `Edmx` ist, sonst wird nichts gespeichert (`unsafe`); der begrenzte Vorlauf vor dem ersten geschriebenen Byte und `DOCTYPE`, Kommentare und Deklaration vor der Wurzel nach dem Vertrag (`LH-FA-14`, `LH-QA-04`).
- [x] Import: eine so aufgezeichnete Session ist für beide Versionen importierbar (`LH-FA-06`, `LH-FA-17`, `LH-FA-18`); die Menge der Typen steht an einer Stelle, die Aufzeichnung und Import lesen, mit einem Fänger über jedes Element der Menge in beiden Wegen.
- [x] Am Binary belegt (ein Dienst der Version `4.0` mit `text/xml`, einer der Version `2.0` mit `application/atom+xml`: aufzeichnen, importieren, `mock`), und das Handbuch nennt das Verhalten samt Folge im Betrieb für Version `4.0` (ein Dienst mit `text/xml` wird importierbar; ein `$metadata` ohne Wurzel `Edmx` wird nicht mehr gespeichert).
- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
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
| `src/hexagon/model/redaktor.go` | update | Durchgang des EDMX: Wurzel `Edmx` statt erstes Zeichen `<`, Vorlauf bis 16 384 Bytes ohne Ausgabe vor dem Urteil (`SPEC-118` Nr. 3 a bis d, `LH-QA-04`) |
| neu `src/hexagon/model/xmltyp.go` | neu | die Menge der Typen an einer Stelle: Funktion `XMLTyp` (`SPEC-118` Nr. 3; Architect: im Paket `model`, weil Redaktor und Import es schon importieren; `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor`) |
| `src/hexagon/services/baselineimport/auswahl.go` | update | Kandidaten des `$metadata` über `model.XMLTyp`, keine eigene Liste (`SPEC-127` Nr. 7 a, 8 g, `SPEC-175` Nr. 4 b); `inhaltstypOK` nimmt statt der Liste der Medientypen die Spur (Metadaten oder nicht) |
| `src/hexagon/services/baselineimport/export_test.go` | update | `Inhaltstyp` folgt der Signatur von `inhaltstypOK`: `application/json` prüft wie bei Collection und Entity, jeder andere Wert wie bei Metadaten (Implementer, beim Code gefunden; im Block nachgetragen) |
| `src/hexagon/services/record` | kein Produktcode | die Erkennung liegt im Redaktor; `Metadata` setzt `ende.go` schon allein aus dem Pfad |
| Tests: neu `xmltyp_test.go`, neu `redaktor_edmx_test.go`, update `redaktor_test.go`, `redaktor_url_body_test.go` unter `src/hexagon/model` (`redaktor_pfad_test.go` bleibt unverändert: sein EDMX-Fall trägt schon `<edmx:Edmx>`); `inhaltstyp_test.go` unter `src/hexagon/services/baselineimport`; `capture/faelle_test.go`, `capture/writer_test.go`, `aufnahme_test.go` und neu `metadata_xml_test.go` unter `src/hexagon/services/record` | update / neu | Zeilen X1 bis X12; die bestehenden Fälle mit `<a/>` oder `<edmx/>` als EDMX und mit Leerraum oder BOM in `dst` bei `mismatch` ändern ihr Ergebnis (Nr. 3 b, d) |
| neu `tests/integration/metadata_xml_test.go` | neu | Zeile X13, Rundlauf je Version mit fremdem XML-Typ, eigener Upstream-Fake (`LH-FA-18`) |
| `docs/user/benutzerhandbuch.md` | update | Schritt 3 des Rundlaufs (Typ), Tabelle *Was unterstützt ist* (Zeile `Bodies`), Absatz zu Atom im Kapitel zu V2, Zeile `ODR-E6004` der Fehlertabelle; Folge im Betrieb: `text/xml` bei `4.0` importierbar, ein `$metadata` ohne Wurzel `Edmx` (auch eine Fehlerantwort, ein `DOCTYPE`) nicht gespeichert, der Mock liefert `application/xml` |
| `spec/spezifikation.md` | update | der Vertrag steht (Architect); die *Stand*-Sätze in `SPEC-046` Nr. 3, `SPEC-118` Nr. 3, `SPEC-127` Nr. 8 g, `SPEC-170` Nr. 6 und `SPEC-175` Nr. 4 b entfernt der Implementer |

**Leser des geänderten Verhaltens** (gesucht am Stand der Anlage nach `application/xml` und `text/xml`, `main` `2dec3b07`; der Planner sucht beim Start neu): im Produktcode `src/hexagon/model/redaktor.go` (Zweig `application/xml` mit `Metadata`, Prüfung des ersten Zeichens `<`), `src/hexagon/services/baselineimport/auswahl.go` (Menge `application/xml`, `text/xml`), `src/hexagon/services/mock/metadaten.go` (Typ der Auslieferung, unverändert); in Tests `src/hexagon/model/redaktor_test.go`, `redaktor_pfad_test.go`, `redaktor_url_body_test.go`, `src/hexagon/services/record/aufnahme_test.go`, `capture/konfig_test.go`, `protokollversion_test.go`, `kopfname_test.go`, `src/hexagon/services/baselineimport/inhaltstyp_test.go`, `metadaten_test.go`, `helfer_test.go`, `src/bootstrap/v2_ursache_test.go`, `admin_imports_test.go`, `src/bootstrap/abnahme/abnahme_matrix_test.go`, `tests/e2e/sicherheit_matrix_test.go` (Matrix von `make test-security`; ändern sich deren Zahlen, zieht derselbe Commit die Zeile in `harness/README.md` §Sensors nach, `AGENTS.md` §3.9), `tests/integration/v2_rundlauf_test.go`, `v2_referenzdienst_test.go`, `referenzdienst_test.go`, `m2_test.go`; im Handbuch der Satz `$metadata` als `text/xml` unter *Was unterstützt ist* und der Absatz zu `application/atom+xml`.

**Neu gesucht beim Start** (Planner, 2026-12-01, `main` `a22d2d49`, nach `application/xml`, `text/xml`, `atom+xml` unter `src/`, `tests/` und `harness/vertraege/`, nach `Metadata: true` und nach XML-Literalen ohne `Edmx` in Tests; gelesen, nicht ausgeführt). **Ändern ihr Ergebnis** (ein `$metadata` ohne Wurzel `Edmx` durch Redaktor oder Aufzeichnung, Nr. 3 b), zusätzlich zu den Dateien im Block: `src/hexagon/services/record/aufnahme_test.go` (`TestResponseAufnahme`: `<edmx/>` als `application/xml` auf `/a/$metadata` und `/a/$metadata?x=1` erwartet `complete`; nach Nr. 3 b ist der Name `edmx` `mismatch`) und `src/hexagon/services/record/capture/writer_test.go` (Untertest *XML mit Metadata*: `<edmx/>` erwartet den Blob byte-gleich); beide stehen jetzt in §3 und im Block. In `redaktor_test.go` treffen es die Fälle `edmx-bom-leerraum`, `edmx-element-passwort`, `edmx-mit-json-im-element`, die Grenzfälle `EDMX 16 Bytes`, `EDMX 17 Bytes`, `EDMX nur Leerraum über der Grenze`, die Fälle mit BOM oder Leerraum in `dst` bei `mismatch` (`edmx-bom-allein`, `edmx-leerraum-allein`, `edmx-bom-rest`, `edmx-bom-falsch`, `edmx-bom-nach-leerraum`, `edmx-bom-doppelt`, `edmx-bom-zweites-byte`, `edmx-nur-leerraum`) und der Abbruch mit `<a/>` in `TestBodyEingabeFehler`, in `redaktor_url_body_test.go` der Fall `EDMX` (Wurzel `a`). **Bleiben gleich** (gelesen): jede Upstream-Attrappe unter `tests/` und `src/bootstrap/` liefert auf `/$metadata` ein Dokument mit Wurzel `edmx:Edmx` nach der Deklaration (`fixture.CSDL`, `bootstraptest.CSDL`, `linkCSDL`, `folgeCSDL`, `schreibCSDL`, `csdlText`, `v2Metadaten`, `v2uMetadaten`, `msProductsXML`, der Referenzdienst des Lasttests, die Matrix von `make test-security`); `record/protokollversion_test.go` und `kopfname_test.go` führen ein `edmx:Edmx`; `capture/abschluss_test.go` und `faelle_test.go` (Fall `mismatch`) schicken JSON unter `xmlMetadata()` und bleiben `mismatch`; `capture/konfig_test.go` schickt einen leeren Body (Nr. 2); `replay/body_test.go` (`<edmx/>` als Request-Body, `Metadata` falsch, `typ`) und `redaktor_text_test.go` (`text/xml` als Text mit Ziel, Nr. 1 schließt `Metadata` daneben aus) bleiben; `baselineimport/metadaten_test.go` (Menge 33 der Kandidaten) und `auswahl_test.go` (`application/atom+xml` auf einem Datenpfad ist `kein_json`) bleiben unter der neuen Menge gleich; `TestV2AtomProtokoll` in `src/bootstrap/v2_ursache_test.go` fährt Atom auf `/odata/Products` (`SPEC-170` Nr. 6, unverändert); `tests/integration/vertrag_fehlerklassen_test.go` legt `<kaputt` am Redaktor vorbei als Blob ab. Der Mock (`src/hexagon/services/mock/metadaten.go`, `metadaten_test.go`) bleibt bei `application/xml`.

**Zusage · Fänger** (`AGENTS.md` §3.15; Architect, 2026-12-01). Die Mengen und ihre Achsen: **Typen** positiv `application/xml`, `text/xml`, `application/atom+xml`, `text/a+xml`, `application/x+xml`, negativ `application/xml-dtd`, `application/+xml`, `text/+xml`, `image/svg+xml`, `+xml`, `xml`, `application/xmlx`, `application/a+xmlx`, `text/plain`, `application/json`, leer; Achsen Schreibweise, Leerzeichen und Tabulator am Rand, Parameter. **Vorlauf** aus fünf Bausteinen (BOM, Leerraum, Deklaration, weitere Verarbeitungsanweisung, Kommentar); Achsen Stelle, Folge, Schnitt zwischen zwei Reads. **Name** der Wurzel; Achsen Präfix, Entscheidungsbyte (Leerzeichen, Tabulator, LF, CR, `/`, `>`). Die Listen stehen in jedem Test als eigene Literale (Orakel ohne Code des Lesers, `AGENTS.md` §3.17), in X1, X2 und X10 dieselben Elemente.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| X1 | `XMLTyp` ist wahr genau für die positiven Typen und falsch für die negativen (`SPEC-118` Nr. 3) | `xmltyp_test.go`, Schleife über beide Listen | `+xml` auch unter jedem anderen Obertyp; `text/xml` fehlt; Prüfung auf nichtleeres `<x>` entfernt | andere |
| X2 | Jeder positive Typ mit `Metadata=true`, in jeder Schreibweise, mit Rand und mit Parametern (`charset=iso-8859-1`, `odata.metadata=full`), und ein EDMX-Body: byte-gleich, `none`; derselbe Typ mit `Metadata=false` und zwei Werte im Kopf: `typ` ohne Ausgabe (Nr. 3) | `redaktor_edmx_test.go`, Schleife Typen × Schreibweise × `Metadata` | `Metadata` nicht ausgewertet; nur `application/xml`; `charset` ausgewertet | andere |
| X3 | `Edmx` und `<p>:Edmx` gehen durch, für jedes Entscheidungsbyte und die Präfixe `edmx`, `a`, `_x`, `x-1.y` und eines aus Bytes ab `0x80`; jeder andere Name ist `mismatch`: leer, `edmx`, `EDMX`, `Edmx2`, `Edm`, `xEdmx`, `:Edmx`, `a:b:Edmx`, `1a:Edmx`, `-a:Edmx`, `.a:Edmx`, `feed`, `html` (Nr. 3 b) | ebenda, Schleife Namen × Entscheidungsbytes | Vergleich ohne Schreibweise; Präfix mit `:` erlaubt; Klasse des Präfixes nicht geprüft; `/` als Entscheidungsbyte fehlt | andere |
| X4 | Der Vorlauf aus den fünf Bausteinen geht durch, jeder allein und jede Folge aus bis zu drei (Kommentar vor der Deklaration eingeschlossen; BOM nur vorn); `<!---->` ist geschlossen, `<!-->` und `<!--->` nicht, `<?>` nicht; `--`, `>` und `<` im Kommentar und `>` in der Anweisung sind ohne Wirkung (Nr. 3 a) | ebenda, Generator über die Folgen | Kommentar endet an `->`; `<?>` geschlossen; BOM nach Leerraum erlaubt | andere |
| X5 | Im Vorlauf ist `mismatch`, ohne Ausgabe: `<!DOCTYPE`, `<!doctype`, `<![CDATA[`, `<!x`, `<!-x`, Text, `&#32;`, `&amp;`, ein zweites BOM, ein BOM nach Leerraum, ein UTF-16-BOM, `NUL`, `{`; jedes am Anfang und hinter jedem der fünf Bausteine (Nr. 3 a) | ebenda, Schleife Verstoß × Stelle | `DOCTYPE` übersprungen; jedes `<!` als Kommentar gelesen | andere |
| X6 | Das Entscheidungsbyte als Byte 16 384 geht durch, als Byte 16 385 ist `mismatch`; das BOM zählt mit; die Grenze liegt in einem Kommentar, in einer Anweisung, im Leerraum und im Namen; bei `MaxBytes` 16 384 und darunter `zu_gross`, bei 16 385 `mismatch` (Nr. 3 c, Nr. 6) | ebenda, Schleife Ort × Länge × `MaxBytes` | Grenze um eins verschoben; BOM nicht gezählt; Grenze nur im Kommentar geprüft | andere |
| X7 | Vor dem Entscheidungsbyte kein `Write` an `dst`; bei `mismatch`, `zu_gross` und `eingabe` davor ist `dst` leer; danach stehen Vorlauf und Rest byte-gleich; ein Fehler von `dst` beim ersten `Write` ist `ausgabe` (Nr. 3 d, Nr. 7, Nr. 9) | ebenda, `dst` zählt jeden `Write`, `src` bricht an jeder Stelle des Vorlaufs ab | Leerraum und BOM vor dem Urteil geschrieben (der heutige Stand) | andere |
| X8 | Jedes Ergebnis von X2 bis X7 ist gleich bei jeder Zweiteilung des Stroms und bei Einzelbytes; die Funktion auf ihrer Ausgabe liefert dieselben Bytes und `none` (Nr. 8) | ebenda, Schleife über jede Schnittstelle des Vorlaufs und des Namens | Zustand von `-->`, `?>` oder des Namens geht zwischen zwei Reads verloren | andere |
| X9 | Ein leerer Body ist bei jedem positiven Typ mit `Metadata=true` `none` ohne Ausgabe (Nr. 2) | ebenda | leerer Strom `mismatch` | andere |
| X10 | Ein gespeichertes `$metadata` unter jedem positiven Typ ist Kandidat, unter jedem negativen `kein_xml`; `charset` außer `utf-8` bleibt `kein_xml` (`SPEC-127` Nr. 7 a, 8 g) | `inhaltstyp_test.go`, Schleife über beide Listen | der Import behält `application/xml` und `text/xml` als eigene Liste; `charset` nicht geprüft | andere |
| X11 | `record`: ein `$metadata` als `application/atom+xml` und als `text/xml` mit Wurzel `Edmx` ist `complete`, der Blob byte-gleich; ein Atom-Feed mit Canary auf `/$metadata` und eine XML-Fehlerantwort (Status 500, `application/xml`) auf `/$metadata` sind `failed`, die Canary steht weder in einem Blob noch in der Datenbank; ein EDMX als `application/atom+xml` auf `/Products` bleibt `failed` (`SPEC-046` Nr. 3, `SPEC-170` Nr. 6) | `record/metadata_xml_test.go`, Rohbytes der Ablage | `Metadata` nicht vom Pfad; die Wurzel nicht geprüft | andere |
| X12 | Ein gzip-gepacktes EDMX unter `application/atom+xml` wird entpackt geprüft und gespeichert, ein gepackter Feed ist `mismatch` (`SPEC-118` Nr. 10, `SPEC-119` Nr. 6) | `capture/faelle_test.go` | der Redaktor erhält die Rohbytes | andere |
| X13 | Im Prozess über die Komposition des Binary (`bootstrap.Build`, nicht das gebaute Binary): ein Dienst der Version `4.0` mit `text/xml` und einer der Version `2.0` mit `application/atom+xml` werden aufgezeichnet (Session `complete`), importiert (201) und im `mock` mit `$metadata` byte-gleich als `application/xml` ausgeliefert (`LH-FA-06`, `LH-FA-17`, `LH-FA-18`, `SPEC-198` Nr. 4) | `tests/integration/metadata_xml_test.go` | der Import überspringt `text/xml`; der Mock liefert einen anderen Typ | andere |
| N1 | Akzeptiertes Negativ: der Namensraum der Wurzel und alles hinter ihrem Namen sind ungeprüft (`SPEC-118` *Ungeprüft*). Grund: die Prüfung verlangte Attribute und Bindung der Präfixe im Strom; der Name trennt das Metadatendokument von Feed und Fehlerseite. Folge: ein Body mit Wurzel `Edmx` wird ungeschwärzt gespeichert, gleich mit welchem Inhalt; eine Wurzel in fremdem Namensraum weist der Import als `wurzel` ab. Maß: von den zwei Merkmalen der Wurzel (Name, Namensraum) ist eines geprüft | keiner | keine | andere |

Die Matrix von `make test-security` ändert sich nicht (591 Zellen, 513 geschwärzt, 41 verworfen, 37 Klartext): ihr `$metadata` ist ein EDMX mit Wurzel `edmx:Edmx` unter `application/xml`; die verworfenen Fälle auf `/$metadata` belegt X11, nicht die Matrix. Ändert die Umsetzung eine Zahl, zieht derselbe Commit die Zeile in `harness/README.md` §Sensors und `SPEC-041` nach (`AGENTS.md` §3.9), und eine sinkende Zahl geschwärzter Zellen ist die Rückführung nach §4.

**Umsetzung: Zusage · Mutation · roter Test** (Implementer, 2026-12-02, `AGENTS.md` §3.10). Gefahren mit `tools/harness/mutationslauf.sh` (Image `odata-recorder:test`, ein Container ohne Netz, `--cpus=4`, `--memory=2g`, Klasse `andere`, ein Prozess je Mutation, Last des Hosts 4,3 bis 4,8 bei 4 CPUs des Containers; Messender: Implementer), auf dem Arbeitsbaum vor dem Code-Commit; jede Nullprobe (Paket ohne Mutation) war grün. 28 Mutationen, 28 `rot` (eine erste Fassung von `x1-x-leer` übersetzte sich nicht und zählt nicht; die zweite ist rot).

| Nr. | Mutation | roter Test |
|---|---|---|
| X1 | `+xml` unter jedem Obertyp außer leerem `<x>`; `text/xml` fehlt; Prüfung auf nichtleeres `<x>` entfernt | `TestXMLTyp` (je rot) |
| X2 | `Metadata` nicht ausgewertet; nur `application/xml`; `charset` ausgewertet | `TestEdmxTypen` (je rot) |
| X3 | Name ohne Schreibweise verglichen; `:` im Präfix erlaubt; erstes Byte des Präfixes ungeprüft; `/` kein Entscheidungsbyte | `TestEdmxWurzel` (je rot) |
| X4 | Kommentar endet an `->`; Anweisung endet an jedem `>` (auch `<?>`) | `TestEdmxVorlauf` (je rot) |
| X5 | BOM nach Leerraum erlaubt; `<!` ohne `--` als Kommentar gelesen | `TestEdmxVerstoss` (je rot) |
| X6 | Grenze um eins verschoben; BOM nicht gezählt; Grenze nur im Kommentar | `TestEdmxGrenze` (je rot) |
| X7 | jedes gehaltene Byte vor dem Urteil an die Ausgabe | `TestEdmxAusgabe` |
| X8 | Zustand `--` und `?` geht zwischen zwei Reads verloren | `TestEdmxZerlegung` |
| X9 | leerer Strom bei EDMX nicht `none` | `TestEdmxLeer` |
| X10 | Import mit eigener Liste `application/xml`, `text/xml`; `charset` bei Metadaten ungeprüft | `TestXMLTypImport` (je rot) |
| X11 | `Metadata` nicht vom Pfad (umgekehrt); Wurzel ungeprüft (Mutation im Redaktor, Test im Paket `record`) | `TestMetadataXMLTypen` (je rot) |
| X12 | der Redaktor erhält die Rohbytes statt des entpackten Stroms | `TestEdmxGepackt` |
| X13 | Import überspringt `text/*`; Mock liefert `text/xml` | `TestMetadataXMLTypRundlauf` (je rot) |

**Generatoren und Mengen** (`implement-slice` Schritt 14; Orakel je Test als Literal oder aus der Grammatik von Nr. 3, nie aus dem Code des Lesers): X1 `xmlTypFormen` (3 Schreibweisen × 5 Ränder × 3 Parameterfolgen = 45 je Typ) über 5 positive und 11 negative Typen und 10 Ränder aus CR und LF: 730, gezählt. X2 dieselben 45 Formen × 5 Typen × `Metadata` ja/nein, dazu 5 Fälle mit zwei Werten und 11 negative: 466. X3 7 gültige und 13 ungültige Namen × 6 Entscheidungsbytes × ohne/mit Deklaration: 240. X4 `edmxFolgen` (alle Folgen der Länge 0 bis 3 über 5 Bausteine = 156) × ohne/mit BOM, dazu 3 offene Formen: 315. X5 13 Verstöße × 6 Stellen ohne das BOM am Anfang: 77. X6 4 Orte × BOM ja/nein × 3 Lagen × 4 Werte von `MaxBytes`: 96. X7 7 Vorläufe × jede Abbruchstelle × 2 Read-Größen × Fehler allein/mit Daten, dazu 14 Fehler von `dst`: gezählt gegen die Formel. X8 16 Ströme × jede Zweiteilung, Einzelbytes, leere Reads, EOF mit Daten: gezählt gegen die Formel. X9 5 Typen × 2 Formen der leeren Eingabe: 10. X10 5 Typen × 3 Formen und `charset=iso-8859-1`, 11 negative: 31.

**Bestehende Fixtures** (§6): `redaktor_test.go` führt die EDMX-Fälle mit Wurzel `Edmx` (das Durchreichen von `password` und JSON im Element bleibt als Zusage), die Fälle mit BOM oder Leerraum bei `mismatch` erwarten eine leere Ausgabe, `text/xml` mit `Metadata` ist EDMX (gut mit `Edmx`, `mismatch` mit `<a/>`), dazu `edmx-wurzel-fremd`; die Grenzfälle bei `MaxBytes` 16 tragen `<Edmx>`, Leerraum über der Grenze lässt `dst` leer; der Abbruch eines EDMX prüft vor (leer) und nach dem Entscheidungsbyte (das Gelieferte). `redaktor_url_body_test.go` (`<Edmx x=…/>`), `aufnahme_test.go` und `writer_test.go` (`<edmx:Edmx/>`) behalten ihre Zusage.

**Laufzeit des Pakets `src/hexagon/model`** (§6; je ein Lauf `go test -count=1 -json` im Container mit `--cpus=4`, `--memory=4g`, ohne Netz, Bild aus der Stufe `source` und `RACE_IMAGE`, Messender: Implementer; Last des Hosts davor/danach): vor dem Slice (`3f863dea`) ohne Detektor 32,7 s (14,4/9,7), mit Detektor 176,0 s (9,7/6,1); nach dem Slice ohne 33,2 s (5,0/4,3), mit 172,8 s (4,3/3,9). Die neuen Tests zusammen: ohne Detektor 0,06 s, mit 0,20 s (`TestEdmxGrenze` 0,10 s). Ein Lauf je Seite: der Unterschied des Pakets liegt in der Streuung, kein Gewinn und kein Verlust behauptet; weit unter 450 s, kein Befund an den Planner. Die Zeile der Stufe `race` aus dem frischen Lauf von `make gates` nach dem Slice: `src/hexagon/model` 238,3 s (alle Pakete zugleich, ohne Grenze der CPUs). Die Stufe `race` ist vor dem Slice nicht gefahren; vor dem Slice steht allein der Einzellauf oben (Abweichung vom Auftrag in §6, Ausgang beim Planner).

**Fix-Runde nach dem Review `2026-12-02-slice-metadata-xml-typen-review`** (Implementer, 2026-12-02, `AGENTS.md` §3.17; Mengen aus dem Wortlaut von Nr. 3 a bis c, Fänger als Schleifen, Orakel aus der Grammatik):

| Befund | Menge · Achsen · Elemente | Fänger | Mutationen rot (Review / nicht genannt) |
|---|---|---|---|
| F-1 | jedes Ende des Stroms vor dem Entscheidungsbyte; Achse Zustand des Automaten nach dem ersten Byte (12: erstes und zweites BOM-Byte, zwischen den Bausteinen, nach `<`, `<!`, `<!-`, im Kommentar, nach `-`, nach `--`, in der Anweisung, nach `?`, im Namen) mit 44 Enden, auch hinter BOM und Deklaration; Achse Stelle: jedes nichtleere Präfix vor dem Entscheidungsbyte von 124 Dokumenten (BOM × Folgen bis zwei Bausteine × zwei Namen), gezählt gegen die Formel | `TestEdmxEnde` | m1, m8, m9, m10 / Ende im Kommentar nach `--`, Ende in der Anweisung nach `?` |
| F-2 | Zeichenmenge des Präfixes; Achse Byte (256) × Stelle (erste, innere, letzte) = 768, erlaubt gezählt 181/193/193 | `TestEdmxPraefixAlphabet` | m2, m3, m4 / Bytes 0x80 bis 0xBF verboten, `_` verboten |
| F-3 | Vorlauf „jedes andere Byte“: Byte (256) × Stelle (Anfang, BOM, Leerraum, Deklaration, Anweisung, Kommentar) = 1536, durch genau 24; Ende am ersten `-->` und `?>`: 0 bis 6 `-` bzw. `?` vor `>` × 4 Inhalte, dazu Text hinter dem ersten Ende (58) | `TestEdmxVorlaufAlphabet`, `TestEdmxBausteinEnde` | m5, m7 / 0xA0 als Leerraum, `??>` schließt nicht |

Gefahren wie oben (`mutationslauf.sh`, Image `odata-recorder:test`, Klasse `andere`, ein Prozess je Mutation, Last des Hosts 9,6 bis 12,7 bei 4 CPUs des Containers, Messender: Implementer): 15 Mutationen, 15 `rot`; der Ausgangsstand des Pakets war grün (Nullprobe). F-4 und F-5 berichtigen §3 und den Block, F-6 bleibt beim Architect (§6), F-7 steht in §6.

**Auflage der Verifikation `2026-12-02-slice-metadata-xml-typen-verifikation`, V-1** (Implementer, 2026-12-02, `AGENTS.md` §3.17): die Menge „jedes andere Byte ist das Verstoßbyte“ (Nr. 3 a) gilt in jedem Zustand des Vorlaufs; am Anfang und zwischen den Bausteinen führt sie `TestEdmxVorlaufAlphabet`, in den vier Zuständen mit genau einem erlaubten Byte (nach `0xEF`, nach `0xEF 0xBB`, nach `<!`, nach `<!-`) `TestEdmxZustandAlphabet`: Achse Byte (256) × Stelle (8: die zwei BOM-Zustände am Anfang, die zwei `<!`-Zustände am Anfang, hinter BOM und hinter der Deklaration) = 2048, durch genau 8; das Orakel ist das eine erlaubte Byte je Zustand aus der Grammatik. Mutationen (wie oben gefahren, Last 5,4 bis 5,8): 6 von 6 `rot` — die vier der Verifikation (drittes BOM-Byte `0xBE`, zweites `0xBA`, `<!e` wie `<!-`, `<!-e` öffnet den Kommentar) und zwei nicht genannte (drittes BOM-Byte `0x00`, `<!->` öffnet den Kommentar). Die Zeile der Stufe `race` danach: `src/hexagon/model` 155,6 s.

Der erste Lauf von `make gates` fand `inhaltstypOK` über der Komplexität von `cyclop` und `gocyclo` (16, Grenze 15); die Prüfung des Medientyps steht seither in `medientypPasst`. `x10-eigene-liste`, `x10-charset-ungeprueft` und `x13-import-ohne-textxml` sind auf dieser Fassung erneut gefahren.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): der Vertrag (`SPEC-046` Nr. 3, `SPEC-118` Nr. 3, `SPEC-127` Nr. 7 a und 8 g, `SPEC-175` Nr. 4 b) samt Raster der Randformen (§6) liegt auf `main` (Architect). Kein Slice muss vorher in `done/` liegen; die laufenden Slices teilen mit ihm allein das Handbuch an anderen Stellen (Prüfung der Kollision beim Start). **Eingetreten** (Planner, 2026-12-01): Vertrag, Raster und Tabelle liegen auf `main` seit `9fafdb80`. Worktree `/Development/odata-recorder-wt-xml`, Zweig `slice-metadata-xml-typen` von `main`.

**Kollision beim Start geprüft** (2026-12-01, gelesen, nicht ausgeführt): [slice-v2-fehlerobjekt](../done/slice-v2-fehlerobjekt.md) (`git diff main...slice-v2-fehlerobjekt`, Stand `4fe7e785`) hat keinen Pfad des Blocks und keine Datei aus §3 außer Handbuch und Spezifikation gemeinsam. Im Handbuch ändert er im Kapitel zu V2 den Absatz zu den Fehlerantworten unter *Antworten im Modus mock* und unter *Fehlerbehebung* den Satz zur Antwort mit Fehlercode, dieser Slice die Zeile `Bodies` unter *Was unterstützt ist*, den Absatz zu Atom unter *Aufzeichnen und importieren* (ein Abschnitt vor dem des anderen Zweigs, rund 20 Zeilen Abstand), Schritt 3 des Rundlaufs und die Zeile `ODR-E6004` unter *Fehlerbilder beim Aufzeichnen und Wiedergeben*; in der Spezifikation dort `SPEC-006`, `SPEC-136`, zwei Zeilen von `SPEC-170` (rund 30 Zeilen vor Nr. 6) und eine Zeile der Änderungs-Tabelle, hier die *Stand*-Sätze von `SPEC-046`, `SPEC-118`, `SPEC-127`, `SPEC-170` Nr. 6 und `SPEC-175`. Legen beide eine Zeile am Ende der Änderungs-Tabelle an, bleiben beim Merge beide. Neue Hilfen in `tests/integration/metadata_xml_test.go` tragen ein eigenes Präfix. [slice-race-laufzeit-modell](../done/slice-race-laufzeit-modell.md) (Stand `bc144373`) teilt keine Datei: er ändert unter `src/hexagon/model` `rueckgabe_test.go`, `vorbedingung_test.go` und legt Unterpakete an; die Kopplung ist die Laufzeit des Pakets `model` unter dem Detektor (§6). Sein Plan trägt keinen Block, eine Überdeckung von Verzeichnissen nach `SPEC-128` Nr. 11 gibt es nicht.

**Marke und Schnitt:** Die Größenmarke setzt der Planner beim Start (`SPEC-128` Nr. 1). Aufzeichnung und Import teilen die Menge der Typen und sind kein Schnitt ohne geteilten Mechanismus; stellt die Formel die Schnittfrage, schneidet der Planner vor dem Code zwischen Aufzeichnung (mit der Menge) und Import samt Handbuch.

**Größenmarke** (Teil des Architect, 2026-12-01): `produktcode` 210 (Funktion `XMLTyp` rund 15 Zeilen, Automat des Vorlaufs rund 130 neu gegen rund 60 entfernte des heutigen `edmxPruefer`, Import rund 5); `fakes` 1 (der Upstream-Fake von X13). Die Tabelle zählt 14 Zeilen `andere`, keine `nebenläufig`. Die Basis und die Marke setzt der Planner beim Start (`SPEC-128` Nr. 1); weitere Testdateien, die bestehende Fälle mit `<a/>` als EDMX nachziehen, nennt er beim Start als `pfad`.

```groessenmarke
pfad: src/hexagon/model/redaktor.go
pfad: src/hexagon/model/xmltyp.go
pfad: src/hexagon/model/xmltyp_test.go
pfad: src/hexagon/model/redaktor_edmx_test.go
pfad: src/hexagon/model/redaktor_test.go
pfad: src/hexagon/model/redaktor_url_body_test.go
pfad: src/hexagon/services/baselineimport/auswahl.go
pfad: src/hexagon/services/baselineimport/inhaltstyp_test.go
pfad: src/hexagon/services/baselineimport/export_test.go
pfad: src/hexagon/services/record/capture/faelle_test.go
pfad: src/hexagon/services/record/capture/writer_test.go
pfad: src/hexagon/services/record/aufnahme_test.go
pfad: src/hexagon/services/record/metadata_xml_test.go
pfad: tests/integration/metadata_xml_test.go
produktcode: 210
fakes: 1
basis: 5681916a
schaetzung: 1530
marke: 2100
```

Marke beim Start gesetzt (Planner, 2026-12-01, `AGENTS.md` §3.14, `SPEC-128` Nr. 1): 14 Zeilen `andere` (X1 bis X13, N1), keine `nebenläufig`, `produktcode` 210, `fakes` 1 ergeben *S* = 1530 und *M* = 2100; keine Schnittfrage. Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat 5681916a..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen. Basis ist der letzte Commit von `slice-mv` auf `main` vor dem Start, ohne Code des Slice. Zwei Pfade kamen beim Start hinzu (`capture/writer_test.go`, `aufnahme_test.go`; Leser in §3); die Marke hängt nicht an den Pfaden. Bekommt die Tabelle eine Zeile mehr, setzt der Planner die Marke vor dem ersten Code-Commit neu (`ersetzt` mit Grund). Kein Teil ist für einen Schnitt beim Handoff benannt.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke ist überschritten, bevor der Import geschrieben ist.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, oder eine Zahl der Matrix von `make test-security` sinkt an einer geschwärzten Stelle (der Durchgang würde weiter statt strenger).

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Vertrag vor dem Code:** die Menge der Typen (mit Parametern wie `charset`, Schreibweise, Typen auf `+xml`), die Form der Wurzel (Präfix, Namensraum je Version, `Edmx` ohne Namensraum), die Grenze des Vorlaufs und was davor stehen darf (Deklaration, BOM, Leerraum, `DOCTYPE`, Kommentare, Verarbeitungsanweisungen) — **Ausgang:** entschieden (Architect, 2026-12-01): `SPEC-118` Nr. 3 a bis d. Typen: `application/xml`, `text/xml`, `application/<x>+xml`, `text/<x>+xml`, Parameter ohne Wirkung, Schreibweise und Rand nach dem Kopf von Nr. 3; Wurzel: Name `Edmx` oder `<p>:Edmx`, Namensraum ungeprüft (N1); Vorlauf: BOM vorn, Leerraum, Verarbeitungsanweisungen, Kommentare; `DOCTYPE`, `CDATA`, Text und Referenzen sind `mismatch`; Grenze 16 384 Bytes bis zum Entscheidungsbyte, nichts in `dst` vor dem Urteil.
- **Strenger, nie weiter** (`LH-QA-04`): der ungeschwärzte Durchgang darf keinen Body mehr ungeschwärzt speichern als heute; ein Atom-Feed mit Daten auf `/$metadata` (Wurzel `feed`) und ein Body, der nach dem Vorlauf keine Wurzel `Edmx` zeigt, werden nicht gespeichert. Fänger und Zahlen der Matrix nennt der Architect im Raster — **Ausgang:** entschieden (Architect, 2026-12-01): gemessen am Lastenheft enger. Ungeschwärzt gespeichert wird auf `/$metadata` nur noch ein Body mit Wurzel `Edmx`, also das Metadatendokument, das `LH-FA-14` (Out-of-Scope) und damit `LH-QA-04` ausnehmen; heute geht jeder Body unter `application/xml` durch, der mit `<` beginnt (Feed, Fehlerseite, beliebiges XML). Neu gespeichert werden nur Dokumente mit dieser Wurzel unter weiteren XML-Typen, sie liegen in derselben Ausnahme. Das Lastenheft ändert sich nicht. Fänger X3, X5, X7, X11; die Matrix bleibt bei ihren Zahlen (§3).
- **Änderung des Verhaltens für Version `4.0`:** ein Dienst mit `text/xml` wird importierbar, ein `$metadata` mit `application/xml` ohne Wurzel `Edmx` wird nicht mehr gespeichert; beides ist eine Folge im Betrieb und gehört ins Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`, 9× beim Start) — **Ausgang:** eingetreten, getragen: das Handbuch nennt beide Folgen in Schritt 3 des Rundlaufs und in der Zeile `Bodies`, am Binary bestätigt (Verifikation, *Handbuch gegen Verhalten*).
- **Erstabnahme:** der Slice ändert den Redaktor vor einer Entscheidung des Users über `Accepted`. Der Lasttest `abnahme` misst `replay` und `mock`; die Aufzeichnung und der Import, die dieser Slice ändert, liegen nicht in seinem Pfad, und die Auslieferung von `$metadata` im Mock bleibt. **Vorschlag** des Planners: kein neuer Lasttest, der [Beleg-Stand](../beleg-erstabnahme.md) zu `LH-QA-04` nennt die strengere Regel — **Ausgang:** entschieden (Architect, 2026-12-01): angenommen, kein neuer Lasttest vor `Accepted`. Grund: der geänderte Weg läuft allein beim Aufzeichnen einer Antwort auf `/$metadata` und in der Auswahl des Imports; `abnahme` misst `replay` und `mock`, im Replay sieht der Redaktor nur Request-Bodies (`Metadata` falsch, eine Abfrage des Typs mehr), und der Referenzdienst des Lasttests liefert ein `$metadata` mit Wurzel `edmx:Edmx` (`tests/lasttest/referenz.go`), sein Aufbau bleibt also gleich. Den Satz im Beleg-Stand zu `LH-QA-04` schreibt die Closure (Adresse: Planner).
- Typ der Auslieferung im Mock (§1): heute `application/xml` unabhängig von der Aufzeichnung — **Ausgang:** entschieden (Architect, 2026-12-01): bleibt, `SPEC-198` Nr. 4 (Entscheidung dort: die Baseline führt keine Kopfzeilen des Dokuments); kein Code, Fänger X13, das Handbuch nennt es.
- Die Menge steht heute in zwei Kopien (Redaktor, Auswahl des Imports); bleibt eine zweite, braucht sie einen Fänger, der beide gegen dieselbe Menge hält (`BEO-REPO/regel-in-zwei-adaptern-ohne-sensor`, 1×) — **Ausgang:** entschieden (Architect, 2026-12-01): eine Stelle, `model.XMLTyp` (`SPEC-118` Nr. 3), keine zweite Liste; X1, X2 und X10 laufen über dieselben Elemente, X10 wird rot, wenn der Import eine eigene Liste behält.
- **Bestehende Fixtures:** Tests, die `<a/>` oder ein anderes XML ohne Wurzel `Edmx` als `$metadata` durch Redaktor oder Aufzeichnung schicken oder Leerraum und BOM in `dst` bei `mismatch` erwarten, werden rot (beim Start je Datei gelesen, §3, nicht ausgeführt). Sie gehen auf ein EDMX mit Wurzel `Edmx` oder auf das neue Ergebnis; der Fall bleibt, sein Erwartungswert folgt Nr. 3 — **Ausgang:** offen; Adresse: Implementer. Pfade beim Start (Planner, 2026-12-01): die Fälle in `redaktor_test.go` und `redaktor_url_body_test.go`, `TestResponseAufnahme` in `record/aufnahme_test.go` und der Untertest *XML mit Metadata* in `capture/writer_test.go` (§3, *Neu gesucht beim Start*); die beiden letzten stehen jetzt im Block. Ein Fall, der dabei nur seinen Erwartungswert tauscht, behält seine Zusage (etwa das Durchreichen in `writer_test.go` mit einem Dokument mit Wurzel `Edmx`), statt allein `mismatch` zu prüfen. **Ausgang bei der Closure:** eingetreten, getragen (§3, *Bestehende Fixtures*).
- **Laufzeit des Pakets `src/hexagon/model` unter dem Detektor** (Planner beim Start, 2026-12-01): X4 (Generator über Folgen), X6 (Ort × Länge × `MaxBytes` mit Strömen um 16 384 Bytes) und X8 (jede Zweiteilung und Einzelbytes) laufen im Paket `model`, das in der CI über der Zeitgrenze lag ([CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md); unter dem Detektor lokal 173,5 s nach der Tabelle im Plan des Zweigs `slice-race-laufzeit-modell`, Stand `bc144373`) und dessen Abstand [slice-race-laufzeit-modell](../done/slice-race-laufzeit-modell.md) gerade herstellt (`BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`, 7×). Der Implementer nennt die Zeit der neuen Tests in `model` aus einem Lauf mit `-json` ohne und unter dem Detektor und die Zeile des Pakets aus einem frischen Lauf der Stufe `race` vor und nach dem Slice; mehr als 450 s ist ein Befund an den Planner (`SPEC-122` Nr. 5, *Abstand zur Grenze*), kein Fall und keine Wiederholung entfällt (*Nicht mit einer höheren Grenze*); ein Unterpaket nach `SPEC-122` Nr. 11 wäre eine Änderung von §3 und des Blocks — **Ausgang:** entfallen: das Paket liegt im Einzellauf bei 172,8 s (vorher 176,0 s), in der Zeile der Stufe `race` bei 238,3 s und nach der Auflage V-1 bei 155,6 s, jede Zahl unter 450 s; kein Befund.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster schreibt der Architect vor dem ersten Code-Commit; Operationen: aufzeichnen (Modus `record`; `hybrid` zeichnet nicht auf), importieren (Version `2.0`, `4.0`); Argumentarten: Typ fehlend, leer, unbekannt, mit Parametern, in anderer Schreibweise; Body leer, über `MAX_CAPTURE_BODY`, Wurzel fremd, Wurzel hinter der Grenze des Vorlaufs, gepackt (`Content-Encoding`); Abbruch des Stroms vor der Wurzel; Wiederholung (zwei Antworten auf `/$metadata` in einer Session) — **Ausgang:** entschieden (Raster unten, Architect, 2026-12-01).

- **Zeile der Stufe `race` vor dem Slice** (Implementer, 2026-12-02): der Auftrag in der Zeile *Laufzeit* oben verlangt die Zeile des Pakets aus einem frischen Lauf der Stufe `race` vor und nach dem Slice; gefahren ist sie nur danach (238,3 s), davor allein der Einzellauf des Pakets (176,0 s mit Detektor, `--cpus=4`; §3). Grund: ein Lauf der ganzen Stufe auf `3f863dea` hätte die geteilte Testsperre über die zugesagten zehn Minuten gehalten. Beide Zahlen liegen weit unter 450 s — **Ausgang:** eingetreten, vom Planner angenommen (Closure): der Einzellauf genügt als Vorher-Wert, weil er dieselbe Form wie der Nachher-Einzellauf hat (172,8 s gegen 176,0 s); die Zeile der Stufe läuft mit allen Paketen zugleich und ist mit keinem Vorher-Wert vergleichbar. Keine Stufe auf `3f863dea` nachgefahren.
- **Zeile `Metadata=false` und fremde Wurzel der Zusatztabelle** (Implementer, 2026-12-02): die Zelle nennt „`src` ungelesen (Nr. 3)“; Nr. 3 sagt allein „ohne Ausgabe“, und Nr. 2 (leere Eingabe vor dem Typ) verlangt einen Read, bevor der Typ geprüft wird. Der Code liest genau einen Read und schreibt nichts; X2 prüft „ohne Ausgabe, höchstens ein Read“, nicht „ungelesen“. Kein Code entscheidet hier etwas Neues (die Reihenfolge Nr. 2 vor Nr. 3 ist Bestand) — **Ausgang:** weiter offen (Closure); Adresse: Architect (Wortlaut der Zelle berichtigen oder Nr. 3 schärfen). Das Review `2026-12-02-slice-metadata-xml-typen-review` (F-6) liest es ebenso; die Fix-Runde ändert daran nichts.
- **Schreibweg außerhalb der Werkzeuge** (Implementer, Fix-Runde 2026-12-02; Review F-7): `TestEdmxGepackt` in `capture/faelle_test.go` wurde mit einem Heredoc an die Datei angehängt statt mit Edit oder Write; das verstößt gegen die Betriebsregel des Auftrags (Repo-Dateien allein über die Werkzeuge). Die Rohbytes der Datei sind gegengelesen (nur ASCII und Umlaute, `make zeichen-check` grün); die Fix-Runde schreibt jede Repo-Datei über Edit oder Write — **Ausgang:** eingetreten; im Register als Wiederauftreten von `BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt` (§7).

**Raster** (`AGENTS.md` §3.16; Architect, 2026-12-01). Zeilen je Argumentart, Spalten je Operation; „Nr.“ ohne Kennung meint `SPEC-118`, im Import `SPEC-127`. Der Mock liest den Typ der Aufzeichnung nie (`SPEC-198` Nr. 4); für ihn gilt jede Zeile nicht, außer der Auslieferung in der Zusatztabelle.

| Argumentart | Aufzeichnen (`record`: Redaktor in der Pipeline) | Importieren (Auswahl und Lesen) |
|---|---|---|
| Typ fehlend | `typ`, nichts gespeichert, `failed` (Nr. 3, kein Wert) | `capture` (Nr. 8 c vor 8 g) |
| Typ leer | `typ` (Nr. 3) | `capture` (Nr. 8 c) |
| mehrere Werte, auch zwei XML-Typen | `typ` (Nr. 3, genau ein Wert) | `capture` (Nr. 8 c) |
| Typ unbekannt (`text/plain`, `application/xml-dtd`, `image/svg+xml`) | `typ` (Nr. 3 *Unbekannt*) | `capture` (Nr. 8 c) |
| JSON-Typ auf `/$metadata` | JSON-Prüfung, unverändert (Nr. 3 *JSON*, Nr. 4) | `kein_xml` (Nr. 8 g), bei geschwärztem Body `body` (Nr. 8 e) |
| Typ mit Parametern | ohne Wirkung, auch `charset` (Nr. 3 *EDMX*) | `charset` außer `utf-8` ist `kein_xml`, andere ohne Wirkung (Nr. 8 g) |
| andere Schreibweise, Leerzeichen oder Tabulator am Rand | ASCII-klein, Rand entfernt (Nr. 3, erster Satz) | ebenso (Nr. 8 g) |
| XML-Typ auf einem anderen Pfad als `/$metadata` | `typ` (Nr. 3 *Unbekannt*, `SPEC-170` Nr. 6) | `capture` (`SPEC-175` Nr. 4 b) |
| Body leer | `none`, `absent` (Nr. 2) | `body` (Nr. 8 e); ohne anderen Kandidaten `ErrKeineMetadaten` (Nr. 7 b) |
| Body über `MAX_CAPTURE_BODY` | `zu_gross` (Nr. 6), vor dem Entscheidungsbyte ohne Ausgabe (Nr. 3 d) | `capture` (Nr. 8 c) |
| Wurzel fremd (Name) | `mismatch` am Entscheidungsbyte (Nr. 3 b) | `capture` (Nr. 8 c) |
| Wurzel `Edmx` in fremdem Namensraum | gespeichert, `none` (Nr. 3 b, *Ungeprüft*, N1) | Kandidat, der Leser meldet `wurzel` (`ODR-E6004`, `SPEC-125` Nr. 6, `SPEC-171` Nr. 2) |
| Wurzel hinter der Grenze des Vorlaufs | `mismatch` am Byte 16 385, bei `MaxBytes` unter 16 385 `zu_gross` (Nr. 3 c) | `capture` (Nr. 8 c) |
| `DOCTYPE`, `CDATA`, Text, Referenz, BOM an anderer Stelle im Vorlauf | `mismatch` (Nr. 3 a) | `capture` (Nr. 8 c) |
| gepackt (`Content-Encoding`) | geprüft wird der entpackte Strom (Nr. 10, `SPEC-119` Nr. 6); unbekannte Kette `encoding` | wie ungepackt; `capture` bei `failed` |
| Abbruch des Stroms vor der Wurzel | `eingabe`, `dst` leer (Nr. 3 c, d; Nr. 7); der Austausch `incomplete` (`SPEC-119` Nr. 12) | `capture` (Nr. 8 c) |
| Abbruch nach dem Entscheidungsbyte | `eingabe`, Präfix in `dst`, verworfen (Nr. 9) | `capture` (Nr. 8 c) |
| Wiederholung: zwei Antworten auf `/$metadata` in einer Session | je Austausch für sich, kein Zustand zwischen Aufrufen (Kopf von `SPEC-118`) | gleiche Bytes: ein Dokument, `metadata_doppelt` (Nr. 7 d), gleich unter welchen Typen; verschiedene: `ErrMetadatenAbweichend` (Nr. 7 c) |

| Zusatz | Entscheidung | Fänger |
|---|---|---|
| Version `4.0`, `record` | wie das Raster; `Metadata` hängt am Pfad, nicht an der Version (`SPEC-170` Nr. 6) | X2 bis X11, X13 (`text/xml`) |
| Version `2.0`, `record` | dasselbe | X11, X13 (`application/atom+xml`) |
| `hybrid`, beide Versionen | gilt nicht: `hybrid` zeichnet keine Antwort auf; der Redaktor sieht dort nur Request-Bodies des Replay-Fallbacks (`Metadata` falsch, Nr. 10); Version `2.0` startet in `hybrid` nicht (`SPEC-175` Nr. 5) | keiner nötig, X2 (`Metadata=false` ist `typ`) |
| Import, Version `4.0` | jeder XML-Typ ist Kandidat, Leser `csdl` (`SPEC-127` Nr. 7 a, 8 g) | X10, X13 |
| Import, Version `2.0` | dasselbe, Leser `csdlv2` (`SPEC-175` Nr. 4 b) | X10, X13 |
| Mock, beide Versionen | `$metadata` als `application/xml`, gleich unter welchem Typ aufgezeichnet (`SPEC-198` Nr. 4) | X13 |
| leerer Body und jeder Typ | leer geht vor (Nr. 2) | X9 |
| `Metadata=false` und fremde Wurzel | `typ`, `src` ungelesen (Nr. 3) | X2 |
| Verstoß im Vorlauf vor der Grenze und Body über `MaxBytes` | der Verstoß, erster in der Folge der Bytes (Nr. 7) | X5, X6 |
| keine Entscheidung bis Byte 16 384 und `MaxBytes` bis 16 384 | `zu_gross` (Nr. 3 c, Nr. 6) | X6 |
| Fehler von `src` vor dem Entscheidungsbyte | `eingabe`, `dst` leer (Nr. 3 d) | X7 |
| Fehler von `dst` beim Schreiben des gehaltenen Vorlaufs | `ausgabe` (Nr. 3 d, Nr. 7) | X7 |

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

**Closure** (Planner, 2026-12-02, Zweig `slice-metadata-xml-typen`; geprüfter Code-Stand `f594f682`, danach allein §3 des Plans in `9f70aba3`; `main` `d6c454f7` ist enthalten, `main` stand bei der Closure nicht weiter). Geliefert (`LH-FA-17`, `LH-QA-04`, `LH-FA-06`, `LH-FA-18`, `LH-FA-14`):

- Aufzeichnung: `$metadata` in jedem XML-Typ (`model.XMLTyp`) wird ungeschwärzt gespeichert genau bei Wurzel `Edmx` oder `<p>:Edmx` nach dem Vorlauf, sonst nicht; nichts geht vor dem Entscheidungsbyte an die Ausgabe (`SPEC-118` Nr. 3 a bis d);
- Import: jeder XML-Typ ist Kandidat für Version `2.0` und `4.0`, über dieselbe Menge (`SPEC-127` Nr. 7 a, 8 g, `SPEC-175` Nr. 4 b); der Mock liefert weiter `application/xml` (`SPEC-198` Nr. 4);
- Handbuch: Schritt 3 des Rundlaufs, Zeile `Bodies`, Absatz zu Atom, Zeile `ODR-E6004`, mit der Folge für Version `4.0`.

**Prüfrunden** (je einmal): Review `2026-12-02-slice-metadata-xml-typen-review` (3 MEDIUM, 2 LOW, 2 INFO; F-1 bis F-5 in der Fix-Runde geschlossen, F-6 und F-7 mit Ausgang in §6). Verifikation `2026-12-02-slice-metadata-xml-typen-verifikation` auf `815cd1b6`: ein MEDIUM, die Auflage V-1; der Implementer hat sie in `f594f682` umgesetzt (§3, *Auflage der Verifikation*: 2048 Fälle, 6 von 6 Mutationen rot). **Die Verifikation hat die Umsetzung von V-1 nicht gesehen**; kein zweiter Lauf (eine Runde je Rolle). Verhalten am gebauten Binary: 13 Fälle konform (Verifikation).

**Gates:** `make gates` grün auf `9f70aba3` (Stempel `.harness/state/gates-passed.head`); `test` (287,9 s) und `race` (372,5 s, `src/hexagon/model` 155,6 s) liefen frisch auf `f594f682`, der Lauf auf `9f70aba3` (allein der Plan geändert) nahm sie aus dem Cache. Für die Closure gefahren: `make docs-check`, `make zeichen-check`. Nicht gefahren: `make gates` auf den Commits der Closure (allein `docs/plan/`), ein Lauf der CI.

**Größe** (`SPEC-128` Nr. 9, `make groessenmarke` auf `9f70aba3`): Ende `Messpunkt slice-metadata-xml-typen.md: zeilen=14 nebenlaeufig=0 fakes=1 produktcode=210 schaetzung=1530 marke=2100 messung=1092`; von Hand: Produktcode 224 (Summe aus `git diff --numstat 5681916a..9f70aba3` über `redaktor.go`, `xmltyp.go`, `auswahl.go`; erwartet 210). Handoff `messung=906`. Ende ÷ *S* 0,71; Auslastung 1092 ÷ 2100 = 0,52: zwischen 0,45 und 1,00, keine Meldung an den Architect.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Benannte Spec-Lücke (`LH-QA-04`): `SPEC-118` Nr. 3 sagt für das Ergebnis `typ` „ohne Ausgabe“, nicht, ob `src` gelesen wird; Nr. 2 verlangt einen Read vor dem Urteil über den Typ. Die Zelle der Zusatztabelle („`src` ungelesen“) trägt mehr als der Wortlaut (F-6). Adresse: Architect (§6, weiter offen).
- Gezählt, nicht verkörpert: Eine Allaussage über einen Automaten („jedes andere Byte“, „jedes Ende des Stroms“) braucht die **Zustände** als Achse, nicht die Stellen zwischen den Bausteinen; Review (F-1, F-3) und Verifikation (V-1) fanden je eine Achse mehr. Die Regeln dafür stehen in `AGENTS.md` §3.15 und §3.17; keine neue Regel.

**Register:** je eine Datei `evidence/slice-metadata-xml-typen.md` in `BEO-REPO/allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle` (F-1 bis F-3), `fix-deckt-die-genannte-mutation-nicht-die-klasse` (V-1 nach der Fix-Runde zu F-3) und `betriebsregel-fuer-repo-dateien-verletzt` (F-7, Heredoc); alle drei lagen über der Schwelle und sind verkörpert. F-4 und F-5 (Plan nennt mehr als Diff bzw. Test) und F-6 (Spec-Lücke oben) ohne Eintrag. Kein Eintrag neu an der Schwelle 3x.

**Risiko-Ausgänge** (§6): eingetreten: Änderung des Verhaltens für `4.0` (im Handbuch getragen), Erstabnahme (Satz im [Beleg-Stand](../beleg-erstabnahme.md) zu `LH-QA-04` geschrieben, kein neuer Lasttest), bestehende Fixtures, Zeile der Stufe `race` vor dem Slice (Einzellauf angenommen), Schreibweg F-7. Entfallen: Vertrag vor dem Code, strenger nie weiter (Matrix bei 591/513/41/37), Typ im Mock, zweite Kopie der Menge, Laufzeit des Pakets `model`, Randformen. Weiter offen: Zeile `Metadata=false` und fremde Wurzel (F-6), Adresse Architect.

**Paarungen:** Anker: kein Feld `liegt in`, nichts zu paaren. Folge-Slice: keiner genannt. Register: jede genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`.

**Trigger von [welle-odata-v2-iam](../welle-odata-v2-iam.md):** mit dem Merge dieses Zweigs nach `main` liegen beide Bedingungen von §2 dort in `done/` ([welle-odata-v2](../done/welle-odata-v2.md) und dieser Slice); §2 der Welle und die Roadmap tragen es im selben Commit.

**Abweichung zu §5:** keine; Merge, `make gates` auf `main` und der Lauf der CI gehören dem Integrationsschritt.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (8×, Ausgang beim Lese-Schritt der nächsten Welle-Closure) für die Änderung an Version `4.0`; `BEO-REPO/handbuch-satz-breiter-als-das-verhalten` (2×) für den Satz zu Atom, der nach dem Slice nur noch für andere Pfade gilt; `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (1×) für die Menge der Typen. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice, keiner erreicht durch ihn 3×.

**Beim Start nachgezogen** (Planner, 2026-12-01, `main` `a22d2d49`; Zähler: die Dateien unter `evidence/`): `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` jetzt 9× (Schwelle erreicht, Ausgang beim Lese-Schritt der nächsten Welle-Closure), Risiko in §6 und Handbuch-Punkt der DoD; `BEO-REPO/handbuch-satz-breiter-als-das-verhalten` jetzt 3× (an der Schwelle seit [slice-v2-schreib-replay](../done/slice-v2-schreib-replay.md), Ausgang beim Lese-Schritt der nächsten Welle-Closure) für den Satz zu Atom und die Zeile `Bodies`, die nach dem Slice `$metadata` und andere Pfade trennen müssen; `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` 1× (entschieden: eine Stelle, X10); neu einschlägig `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (7×, geplant in [slice-race-laufzeit-modell](../done/slice-race-laufzeit-modell.md)) für die Generatoren in `src/hexagon/model` (§6) und `BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit` (5×, verkörpert) für die zwei Leser, die beim Start in den Block kamen. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
