# Slice slice-v2-linknachweis-baseline: Beobachtete Verknüpfungen in der Baseline sichern

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md)

**Bezug:** `LH-FA-17.g`, `LH-FA-18`, `LH-FA-11`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-127` Nr. 14, 15 und 19 (insbesondere d/g/j) · `SPEC-264` Nr. 5 · `SPEC-175` Nr. 4. **Wiederverwendete Spec-Stellen:** `SPEC-105`, `SPEC-106` und `SPEC-107` Nr. 5 · `SPEC-129` Nr. 6 · `SPEC-175` Nr. 3 und der Linkseitenvertrag aus `SPEC-127` Nr. 19 j/k · `SPEC-126` Nr. 1/2 · `SPEC-162` Nr. 2 · `SPEC-173` Nr. 8 · `SPEC-172` Nr. 5/9 c/e · `SPEC-262` Nr. 3/4 · `SPEC-264` Nr. 3 a.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** pt9912 (Zweig slice-v2-linknachweis-baseline)

**Autor:** Codex (Architect). **Datum:** 2026-12-16.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein neuer V2-Import legt gerichtete Linknachweise aus separat aufgezeichneten `$expand`-Collections im unveränderlichen Baseline-Manifest ab. Ein ausdrücklich vollständig leerer Befund, ein teilweise beobachteter Befund und fehlende Beobachtung bleiben unterscheidbar. Widersprüche beenden den Import vor der Veröffentlichung, gewöhnliche Entities und Set-Coverage beruhen weiter allein auf ihren normalen Aufnahmen (`SPEC-127` Nr. 19). Der eigene Datenpfad im V2-Importsatz folgt `SPEC-175` Nr. 4.

**Übernimmt** von [`slice-v2-datenbasis-ohne-bedingung`](../open/slice-v2-datenbasis-ohne-bedingung.md) die V2-Linkspur, den Lesebefund und die Ablage in der Baseline. **Übergibt** an diesen offenen Nehmer das optionale kanonische Baseline-Manifestglied `link_evidence` und dessen an die Baseline gebundene Gültigkeitsgrenze (`SPEC-127` Nr. 19 h/i). [`slice-v2-datenbasis-ohne-bedingung`](../open/slice-v2-datenbasis-ohne-bedingung.md) nimmt die Sendung in §1 und DoD an, insbesondere Baseline-Altbestand ohne Glied. Dessen tatsächliche Workspace-/Snapshot-/Mutationslieferung hat eigene Startbedingungen.

**Übernimmt** von [`slice-v2-linknachweis-modell`](../done/slice-v2-linknachweis-modell.md) die Nutzung von `model.Linknachweise` und seinen geordneten, eigenständigen Ergebnissen. Der Import bildet und übergibt die normalisierten Beobachtungen in Prüffolge und schreibt das Modellergebnis samt Belegen ins Manifest (`SPEC-127` Nr. 19 l).

**Übernimmt** von [`slice-v2-linkseiten-codec`](../done/slice-v2-linkseiten-codec.md) den Aufruf des gelieferten Codecs im Importsatz und die Verarbeitung der gelesenen Seiten und Metadatenmarker. Der Empfänger verwendet `CodecSatz.Linkseiten`, `LinkseitenCodec.ParseLinkseite`, die Marker-Eigenschaft `ReferenzbedingungDeklariert` und `Linkseite.Quellen`. Er verarbeitet `Linkquelle.Teilbefunde` und `Linkziel.Typ` (nur explizit genannt), den unabhängigen Anzahlbefund `AnzahlUnbrauchbar` und `Linkfortsetzung.Art` (`LinkEnde`, `LinkURL`, `LinkUnbrauchbar`) nach `SPEC-127` Nr. 19 c/k. Eine unlesbare Quellidentität (leerer Schlüssel) bildet weder Folgepaare noch eine leere Teilbeobachtung. Andere Quellen dieser gelesenen Seite bleiben verwertbar, die Kette endet ohne Abschluss. Ein unbrauchbarer Anzahlbefund macht den Lauf vorläufig, ein ansonsten folgbarer Link bleibt verwendbar. Ein ausdrücklicher `Linkziel.Typ` muss zum tatsächlichen qualifizierten gewöhnlich importierten Typ desselben Set/Keys bytegleich sein, ein fehlender Typ fordert keinen zusätzlichen Typvergleich. Abweichung lässt allein das betreffende Ziel entfallen und macht seinen Befund vorläufig (`SPEC-127` Nr. 19 d). Der Import liest jede qualifizierte Exchange-/Bindungsseite nach der Query-Reihenfolge dieses Exchange einmal innerhalb des Importlaufs (Nr. 19 j). Mehrere Ketten mit gemeinsamer Folgeseite verwenden den Lesebefund wieder, prüfen Abschluss, Kenntnisstand und Provenienz jedoch separat in der jeweiligen Kettenreihenfolge (Nr. 19 g/j).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Das Zusammenführen normalisierter Beobachtungen, die fachlichen Konflikte und die kanonische logische Ergebnisreihenfolge liefert [`slice-v2-linknachweis-modell`](../done/slice-v2-linknachweis-modell.md).

- Effektiver Workspace-Zustand, seine Schreib-, Snapshot-, Reset- und Restore-Pfade und ihre Ports gehören [`slice-v2-datenbasis-ohne-bedingung`](../open/slice-v2-datenbasis-ohne-bedingung.md). Dieser Slice veröffentlicht die unveränderliche Baseline.
- Der V2-Codec und der Marker für deklarierte Bedingungen liegen bei [`slice-v2-linkseiten-codec`](../done/slice-v2-linkseiten-codec.md). Die Expand-Slices nutzen später die veröffentlichte Datenbasis.
- Eingebettete Folgeseiten, separate Einzelabrufe als Link-Evidenz, Payload-Übernahme aus eingebetteten Entities und abgeleitete Gegenrichtung bleiben außerhalb der belegten Collection-Regeln aus `SPEC-127` Nr. 19.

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

- [ ] Der Import verwendet den gelieferten Codec für die eigene Linkspur für gebundene Navigationen ohne deklarierte Bedingung. Die Aufnahme belegt Abschluss und vorläufige Beobachtungen getrennt von Set-Coverage, mit je Exchange/Bindung einmaligem Lesebefund in dessen eigener Query-Reihenfolge, eigenständiger Kettenauswertung und tatsächlichem Endpunkt-/Typabgleich.
- [ ] Baseline-Manifest und vorhandene Veröffentlichung tragen den Linknachweis mit Provenienz und stabiler Reihenfolge. Alte Manifeste und der V4-Import bleiben am vorhandenen Weg nutzbar.
- [ ] Widersprüche und I/O-Abbruch sind vor der Veröffentlichung belegt. Ein Fehler nach bestätigtem Publish sowie Wiederholung behandeln den bereits veröffentlichten Hash nach `SPEC-127` Nr. 5 und 15.

- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/bootstrap/version.go`, `src/bootstrap/version_linknachweis_test.go` | update / neu | Im V2-Satz dieselbe konkrete Leserinstanz von `jsoncodecv2.New()` für `Daten` und `Linkseiten` binden; der V4-Satz hat die optionale Fähigkeit nicht. Satzwahl, getrennte V2/V4-Dienste und nil-Bestand (M3), die vorhandene URL-/Schreibverdrahtung bleibt. |
| `src/hexagon/services/baselineimport/importer.go`, `manifest.go` | update | Linkspur nach gewöhnlicher Auswertung und Coverage, vor `Blobs.Begin` einhängen; optionales kanonisches Manifestglied, Hash und gewöhnliche Report-/Entity-/Coverage-Bytes (I1/P1–P7). |
| `src/hexagon/services/baselineimport/linkspur_query.go`, `linkspur_bindung.go` | neu | eigenständige Kandidaten-/strikte Query-Auswahl und effektive Modell-/Navigationsbindung, Wiederverwendung des bestehenden lokalen URI-/Match-Key-Resolvers (I2–I5/I9). |
| `src/hexagon/services/baselineimport/linkspur_kette.go`, `linkspur.go` | neu | erster späterer Treffer, importlokaler Lesebefund einschließlich formatbedingt unbrauchbarer Seite, eigenständige Kette mit Abschluss, Zählung und Provenienz; Open/Codec, exakter Bestands-/Typabgleich, vorhandener Reducer (I6–I10/P1/P4). |
| `src/hexagon/services/baselineimport/helfer_test.go`, `export_test.go` | update | bestehender `fakeDatenCodec` ergänzt `ParseLinkseite` samt geordneter Descriptor-Liste und Protokoll; direkte Cache-/Kontextprobe am tatsächlichen Seitenleser über bestehenden schmalen Testexport, kein Produkt-Port oder Testhaken. |
| `src/hexagon/services/baselineimport/linkspur_fakes_test.go`, `linkspur_test.go`, `linkspur_veroeffentlichen_test.go` | neu | Linkspur-Fixtures und Belegorakel auf den bestehenden Fakes, tatsächliche Ketten-, Port- und Publikationsfänger; paralleler Publish-Wirkungsfänger mit dem vorhandenen Haltepunkt (P8). |
| `tests/integration/v2_linknachweis_test.go` | neu | tatsächlicher V2-Referenzlauf mit `neuerV2DienstMit` und eigenen synthetischen Antwortfixtures, Import, veröffentlichter Blob und gewöhnlicher Workspace-Leser (P9). |

**Prüfung nach [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (a–d).** Beobachtungs- und Linkzustände haben versionsneutrale Identitäten sowie unbekannte, teilweise und vollständige Befunde. Der Root erhält eine optionale Fähigkeit im jeweiligen Satz. Allein der V2-Adapter erzeugt den Befund. V4-Codec, normale Imports und gewöhnliche Workspace-Manifestleser bleiben auf ihren bestehenden Wegen. Das Repository erhält seinen bisherigen `Publication`-Wert. Linkleser, Nachweisbildung, Sortierung, Kanonisierung und Veröffentlichung sind im Raster je Aufrufstelle geführt.

**Wiederverwendung und Fehlergrenzen.** `grundDerAntwort`, `grundDesInhalts` und `pfadSpur` liefern die vorhandenen Capture-/Status-/Body-/MIME-/Collection-Kriterien; die Linkquery prüft separat die strikte Dekodierung anstelle einer Änderung der gewöhnlichen Query-Auswahl. `schluesselDesLinks` in `link.go` verarbeitet die Bezugseite und deren Linktext über `zerlege`, `loeseAuf`, `hostPort` und den vorhandenen Match-Key mit Service und Anfrage-Headern; der Linkpfad nutzt diese bereits vorhandene Operation. `z.entities`, `coverageEintraege` und `gleicheMenge` tragen den tatsächlichen gewöhnlichen Bestand/Key-Mengenvergleich. Nur die tatsächlich gefundene Bindung aus dem vorhandenen `ServiceModel` samt Marker wird als Descriptor übergeben, der vorhandene `model.Linknachweise` führt die normalisierten Befunde zusammen. `oeffne` und `sonst` bleiben der bestehende Strom-/technische Fehlerpfad: allein ein Datenformatfehler aus dem Codec-Callback kann den Linklauf vorläufig machen; Open-/Strom-/technische Portfehler und Kontext bleiben fatal (`SPEC-127` Nr. 2/17/19 g/j, `SPEC-126` Nr. 2 trennt Stromfehler vom DatenFehler). Kein nachträgliches globales Unterdrücken einer Fehlerklasse.

**Fakes und Aufrufstellen.** Der vorhandene `fakeDatenCodec` in `helfer_test.go` hält `nachRef`, `datenVorgabe`, `hole`, das Protokoll und die Prüfung des unverbrauchten tatsächlichen `*strom`. Ergänzt werden die Linkseiten-Vorgabe und `ParseLinkseite` an derselben konkreten Leserinstanz, inklusive Original-ctx, tatsächlichem Strom, Modell, Quell-Set, geordneter vollständiger Descriptor-Liste und Grenze im Protokoll, Fehler, Rückgabewert sowie je Operation/aufrufender Stelle Anzahl. Getrennte Daten-/Link-Slots und nil werden mit getrennten Instanzen derselben vorhandenen Fakeklasse geprüft. Der bestehende Service-, Blob-, Publish-, Metadata-, Strom-Fake sowie `neuerV2DienstMit` (vorhandene Referenzserver-Callback-Konstruktion) werden wiederverwendet. `protokoll.betrete`/`nach`/`setzeHaken` bilden die bestehenden Haltepunkte am übergebenen Kontext und den tatsächlichen Read-/Close-/Portstellen. Im öffentlichen Importpfad hält der Fake der jeweiligen Startseite den Kettenlauf und erlaubt den Abbruch vor dem nächsten gemeinsamen Exchange. Die direkte isolierende Cachetreffer-Probe (P4) mit bereits gefülltem Cache und abgebrochenem ctx braucht zusätzlich den schmalen vorhandenen Testexport `export_test.go`: ein öffentlicher Import kann bei fehlender Cachetreffer-Kontextprüfung durch einen früheren oder späteren Kontextwächter abbrechen, ohne die konkrete Zusage am wiederverwendeten Befund zu beobachten. Der Testexport ruft allein die tatsächlich im Kettenlauf genutzte Paketfunktion auf; die externen Tests verwenden denselben Fake/ctx/Stream und prüfen Nullwert, Kontextfehler und null zusätzliche Read-/Open-/Codec-/Close-Aufrufe. Keine zusätzlichen produktiven Ports/Haken, keine neue Fakeklasse.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| M3 | Root bindet `Linkseiten` allein im V2-Satz. Nullwert belässt Auswahl, `SPEC-127` Nr. 19 j und `SPEC-175` Nr. 4. | V4, V2 und gemischte Dienste an den Root-Satzgrenzen; erwartete konkrete Leserwahl inklusive unveränderter URL-/Schreiboptionen. Direkte Sätze mit vorhandener Linkfähigkeit bzw. nil-Dienstsatz oder nil-Linkslot, getrennte Fakeinstanzen bei unterschiedlichen Slots. Die Fähigkeit entscheidet den Importweg (`SPEC-127` Nr. 19 j); Versionsfeld allein aktiviert ihn nicht. | V4-Fähigkeit setzen, V2 auslassen oder bei nil in Linkspur wechseln. | andere |
| I1 | Gewöhnliche Beobachtung, Bericht und Coverage sind vom Linkpfad getrennt, `SPEC-127` Nr. 19 a/i. | Dieselbe Import-Session mit und ohne Linkspur, auch leerer Expand-Quelle und eingebettetem anderem Payload, plus V4/nil-Regression. Entities/Coverage/Report bytegleich. | Eingebetteten Payload einmischen, Covered-Set aus Linkspur ableiten oder `query` aus Report entfernen. | andere |
| I2 | Kandidaten erfüllen vorhandene Collection-Kriterien und zulässige Aufnahme, `SPEC-127` Nr. 19 b und 8 a–h/j. | Jede bestehende Kriterienklasse aus Nr. 8 a–h/j einzeln und in den Rangpaaren generieren: Dienst, Methode, KeyRedacted, Capture, Status, Body, MIME/JSON-Kontext, Pfad/Collection/Set und zulässige Query separat. In jedem Fall Link-Body-Opens und Nicht-Aufruf des Link-Codecs bei ausgeschlossenem Kandidaten belegen. | Je Auswahlprüfung auslassen oder ihren Ablehnungsrang ändern. | andere |
| I3 | Startquery enthält ein eindeutig dekodiertes `$expand` mit einfachen Namen. Nebenoptionen ausschließlich `$format` und `$orderby`, `SPEC-127` Nr. 19 b. | Leere, fehlende, doppelte und mehrstufige Navigation, mehrere gültige einfache Namen, Prozentfehler je rohem Namen und Wert (`SPEC-162` Nr. 2, `SPEC-173` Nr. 8), beide Plus-Lesarten für einfache Namen (Space oder Plus ist dort keine gültige Namensform), erlaubte Nebenoptionen und Menge ausgeschlossener Einschränkungen einschließlich Starttoken/Inlinecount. Die anhand des Namens zugelassenen Nebenoptionen ändern den Linkspur-Abgleich nicht; kein zusätzliches Import-Konfigurationsfeld. | Doppelte Navigation, Einschränkung oder Fremdkodierung akzeptieren. | andere |
| I4 | Folgeseite hält Quell-Collection sowie dieselbe Expand-Menge und darf `$skiptoken` führen, `SPEC-127` Nr. 19 b/c. | Permutation mit gleichen Namen und je entfernen/hinzufügen/ersetzen/anderes Set. Folgequery von Startquery und verbotenen Optionen abgrenzen. | Namensreihenfolge statt Menge verlangen, Set- oder Namenprüfung entfernen. | andere |
| I5 | Auflösung ist lokal zum selben Dienst und OData-Root. Der Import ruft keine URL ab, `SPEC-127` Nr. 19 b und Nr. 12 b–e. | Relative und absolute gleiche Wurzel, abweichender Dienst/Root/Host/Port, beide erlaubten URI-Schemata bei gleichem effektiven Host und Port gemäß Nr. 12 e, redigierte oder unauflösbare Form und verbotene Pfadwechsel. Beobachtete Portaufrufe und vorhandenen Upstream-Zähler führen. | Wurzel-/Host-/Port-Prüfung entfernen oder URL statt aufgezeichnetem Exchange abrufen. | andere |
| I6 | Erster späterer Match-Key-Treffer bestimmt den Schritt je Kette, `SPEC-127` Nr. 19 b/c/g/j. | Treffer vorher, gleich, später, erster späterer unbrauchbar und nächster brauchbar. Selbstschleife und mehrgliedrige Schleife mit verwendbaren positiven Startbefunden. Zwei unterschiedliche Starts führen zum selben späteren Exchange, auch mit späterem weiteren gemeinsamen Treffer, ein Folgetreffer ist selbst Start. Vorgängerfolge und erster späterer Match je Lauf unabhängig, nur einmalige Lesung je gemeinsamem Exchange; gleiches Blob mit zwei Exchange-IDs wird getrennt gelesen. Ein bereits besuchter Exchange anderer Kette beendet den aktuellen Lauf nicht. | Letzten oder ersten brauchbaren Treffer wählen, Schleife weiterführen, globalen Besuchsstatus statt Kettenstatus führen oder Cache nach Blob statt Exchange wählen. | andere |
| I7 | Kettenabschluss erfordert tatsächliches Ende und konsistente Zählbelege je Lauf. Der unbrauchbare Anzahlbefund ist unabhängig vom Fortsetzungsbefund, `SPEC-127` Nr. 19 c/g/j/k. | Fortsetzung an letzter gelesener Seite, gültige Anzahl der ersten Seite kleiner/gleich/größer zur verschiedenen Quellmenge, fehlende erste Anzahl und spätere gültige Anzahl als eigene Achsen (spätere gültige Anzahl ist kein erster Zählbeleg), Duplikat und gewöhnliche vollständige Quellmenge gleich/verschieden einschließlich gleicher Größe mit anderem Key. Fehlende unabhängige Menge eigener Fall. AnzahlUnbrauchbar je erster und späterer Seite × Ende/URL/unbrauchbar: weiter folgbare URL führt zum ersten späteren Treffer, kein complete trotz gültigem Abschluss. Zwei Startketten mit gemeinsamem Folge-Exchange, aber unterschiedlichen Start-Quellmengen und ersten Anzahlwerten: eine complete, andere partial; beide complete mit je eigenen Belegseiten, beide partial. Gegensätzlicher Befund vor oder nach gemeinsamer Seite: Konflikt-Exchange-Kennungen in Prüfungsfolge; gleiches Mitglied mit wiederholtem Paar und unterschiedlicher tragender Kette. | Doppelte Quellschlüssel mitzählen, stillen Abbruch als Ende, unbrauchbare Zahl als fehlend oder als URL-Fehler oder fremde Mengen als gleich behandeln, Kenntnisstatus/Provenienz von einer Kette auf die nächste übertragen oder gemeinsam gelesene Seite in einer Kette überspringen. | andere |
| I8 | Vorläufige Kette behält positive abgeglichene Beobachtungen. Isolierte Folgeseiten starten keine Kette, `SPEC-127` Nr. 19 b/c/e/j/k. | Alle Abbruchklassen aus (c) mit/ohne auf früherer gültiger Seite gefundenem Ziel und expliziter unterbrochener Leere. Leerer Quell-Key an jeder Position mit konkreten Teilbefunden, verwendbare Quelle davor und danach in derselben Seite, verwendbare oberste URL und danach aufgezeichneter Treffer. Keine Beobachtung/Paar aus leerem Key, keine Fortsetzung bei unlesbarer Quelle; gültige Nachbarn bleiben. Isolierter Folge-Exchange ohne Start. | Abbruch als vollständige Leere speichern, positives Paar fallen lassen, ganze Seite wegen einer unlesbaren Quelle verwerfen, aus leerem Key nachweisen, trotz der unlesbaren Quelle folgen oder isolierte Folge als Start lesen. | andere |
| I9 | Bindung ist eindeutig nach Quell-Set, Navigation und passendem Zielmodell und schließt deklarierte Bedingungen aus, `SPEC-127` Nr. 19 d/j. | Jede Bindungsachse je einzeln variieren: Navigation am effektiven Quell-Set-Typ, exakt ein `NavigationBinding` nach Quell-Set/Pfad und Zieltyp nach `SPEC-264` Nr. 3 a, Ziel-Set und `Sammlung` je Kardinalität, vererbte oder fremde Typen, `ReferenzbedingungDeklariert`. Fehlende, mehrdeutige, vererbte, in anderer Richtung gültige und deklarierte Bindungen bei expliziter leerer Antwort. Kein geöffneter Body, wenn alle Namen entfallen. Startquery A,B,C und andere Reihenfolge in gemeinsamem Folge-Exchange, mit C ohne gültige Bindung bzw. mit deklarierter Bedingung: Codec-Register und Reihenfolge der konkreten Befunde folgen der eigenen dekodierten Query des jeweiligen Exchange nach Auslassen; dieselbe Bindung beim Cachetreffer. Die Menge bleibt Kettenkriterium nach (b). | Fremdes Set, doppelte Bindung, falsche Richtung oder bedingte Navigation akzeptieren, Bindung oder Befundfolge von Startquery statt Seite übernehmen. | andere |
| I10 | Nur im gewöhnlichen Bestand abgleichbare Endpunkte werden normalisiert, `SPEC-127` Nr. 19 d/e/j/k. | Quelle und Ziel je in passendem/anderem Set, mit fehlendem/redigiertem/unlesbarem Key und Typ passend/fremd/fehlend; kanonische Schlüssel beider Zeitwertfamilien und UTC-Gleichstand aus dem gelieferten Codec werden exakt per Set+Key im gewöhnlichen Bestand verglichen. Kein erneutes Interpretieren des Payloads aus der Linkspur. Beim tatsächlichen Typabgleich Kreuzprodukt aus Ziel-Set-Typ, gewöhnlich importiertem Basis-/abgeleitetem Typ, ausdrücklich genanntem gleichem/anderem gültigen Basis-/abgeleiteten Geschwistertyp, fremdem Typ und fehlender Angabe. Gültige konkrete Teilbeobachtung mit abweichendem Typ bleibt partial ohne dieses Ziel (auch mit übrigen verwendbaren Zielen an jeder Position); kein falscher Gegenbeleg gegen spätere complete Menge. Gleiche Typen samt abgeleiteten Typen bleiben gültig; ohne ausdrückliche Angabe kann der gewöhnliche Typ abgeleitet sein. Wie ein passender Key aussehende Adresse enthält keinen Beleg. Leerer Quell-Key mit lesbaren Zielen oder leerem konkretem Teilbefund ergibt keinen Reducer-Aufruf. Bei gültigem Quell-Key konkreten vorläufigen Teilbefund mit lesbaren/ohne lesbare Ziele normalisieren. Zielmenge und Status prüfen. | Abgleich je Endpunkt entfernen, URI als Ersatz verwenden, leeren Quell-Key an Reducer übergeben oder nicht abgeglichenes Ziel als vollständig zählen, Typ nur auf Vererbung prüfen, explizite Typangabe ignorieren oder fehlende Typangabe als Set-Typ vergleichen. | andere |
| P1 | Gewöhnlicher Konflikt hat Vorrang vor Linkkonflikt. Ein Linkkonflikt stoppt vor Blobs/Publikation und enthält nur Vertragsfelder, `SPEC-127` Nr. 19 f/g. | Gewöhnlicher und Linkkonflikt jeweils allein und gleichzeitig, jede Modellklasse durch Importweg; Linkfehler `ODR-E6101`, Ursache `navigation`, Quell-Set, Navigationsname und kollidierende Exchange-IDs in Prüfungsfolge ohne Datenwerte. Reihenfolge Start, Seiten, Quellen, angeforderte Nav-Reihenfolge; Teilprovenienz aus ihrer Mitgliedseite, vollständige aus allen Ketten-Belegseiten. Aufrufprotokoll für alle mutierenden Ports. | Konflikt später auslösen, Reihenfolge umkehren oder einen mutierenden Port vorher rufen. | andere |
| P2 | Optionales `link_evidence` wahrt die Kanonform, `SPEC-127` Nr. 14 und 19 h. | Ohne Beobachtung, vollständiges Leermember, vorläufiges Leermember, positive Werte und mehrere Tripel. Altes und neues Manifest als Rohbytes mit Arraytypen, exakten Schlüsseln und Reihenfolge. | Glied trotz Unbekannt einfügen, Null/zusätzliches Feld, geänderte Reihenfolge oder doppelter Eintrag. | andere |
| P3 | Manifest bindet Belege und Gültigkeit an Hash und Baseline, `SPEC-127` Nr. 19 h/i. | Aufgeschlüsselte Kette und Einzelbelege aus derselben Session, sortierte IDs, Hash mit geänderter Evidenz und separater Metadaten-Hash. Bekannter Report, StateBlob und StateHash im Publish-Fake. | Belegseiten kürzen/mischen, Byteglied aus dem Hash lassen oder Nachweis Baseline-übergreifend verwenden. | andere |
| P4 | Link-Pfad wahrt Kontext, I/O-Fehlergrenze und Stromabschluss, `SPEC-127` Nr. 19 g/j. | Je Aufrufstelle `Blobs.Open`/Strom/Codec/Close und Parameter/Rückgaben im Register prüfen, unveränderter ctx und unverbrauchter Reader, fachlicher Codec-`DatenFehler` getrennt von Ablage-/Strom-/technischem Portfehler (auch `model.ErrUngueltig` ohne `DatenFehler`) nach `SPEC-127` Nr. 17/19 g und `SPEC-126` Nr. 2. Kontext vor Port, nach Port sowie neben Daten- und Ablagefehler. Pro geöffnetem Strom genau einen Close. Unter mehreren Ketten mit gemeinsamem Folge-Exchange zählen Fakes Open/Codec/Close je Exchange bzw. gleichzeitig für zwei Exchanges mit gleichem Blob-Hash getrennt: genau einmal je gelesener Exchange-Bindung, auch formatbedingt ausgeschlossene Seite. Kontext beim ersten Zugriff, nach Close, vor Wiederverwendung und neben Daten-/I/O-Fehler: nach Kontext keine weitere Auswertung/Veröffentlichung außer Bereinigung. Paketprobe am tatsächlich genutzten Seitenleser: mit erfolgreicher bzw. formatbedingt unlesbarer erster Lesung gefüllten importlokalen Lesebefund mit bereits abgebrochenem übergebenen `ctx` erneut abrufen; erwartet Kontextfehler, Nullwert und null zusätzliche Open/Codec/Close. Der Ketten-Rundlauf hält am Fake der jeweiligen Startseite, um bei Abbruch vor dem gemeinsamen Folgeschritt fehlende Veröffentlichung zu prüfen. Ablage-/Stromfehler beim ersten Zugriff beenden statt erneuter Versuch im nächsten Lauf. Zweite neue Import-ID derselben Session liest erneut, bestätigte gleiche ID folgt Nr. 5. | Kontext je Aufruf ersetzen, Daten-/I/O-Klasse vertauschen, Close auslassen/doppeln, gemeinsames Mitglied erneut lesen, Fehlerseite erneut öffnen, Cache zwischen Importläufen verwenden, Kontext am Cachetreffer übergehen oder unerlaubt weiterlaufen. | andere |
| P5 | Veröffentlichung nutzt vorhandene Reihenfolge und Abbruchsemantik bis zur Bestätigung, `SPEC-127` Nr. 15 und 19 g. | Begin/Schreiben/Commit/Publish je einmal erfolgreich und an jedem Haltepunkt Fehler oder Abbruch. Nebenwirkung und erlaubte bestehende verwaiste Blobs prüfen. | Aufruf auslassen, Umordnung, Publish trotz vorigem Fehler oder Fehlerpfad vor Bestätigung falsch melden. | andere |
| P6 | Bestätigtes Publish bleibt bei nachfolgendem `SetMetadata`-Fehler gültig, `SPEC-127` Nr. 5, 15 und 19 g. | Fehler und Kontext nach Bestätigung, Hash im Repository lesen, Wiederholung heilt SetMetadata auf demselben Ergebnis. Keine Datenwerte im Fehler. | Akzeptierten Hash verlieren, erneut veröffentlichen oder Fehler von SetMetadata unterdrücken. | andere |
| P7 | Wiederholung mit gleicher Kennung wahrt Altbestand und neue Kennung kann neuen Linknachweis liefern, `SPEC-127` Nr. 5 und 19 i. | Alte Baseline ohne Glied, neue mit Glied, gleiche Kennung bei gleicher/geänderter Anfrage und neue Kennung aus alter Session. Lese-/Schreibumfang und Hash prüfen. | Altbestand umschreiben, gleichen Import erneut analysieren oder Nachweis von anderer Baseline übernehmen. | andere |
| P8 | Gleichzeitige gleiche Import-ID veröffentlicht genau eine konsistente Baseline, `SPEC-127` Nr. 5, 15 und 19 i. | Kontrollierter bestehender Haltepunkt `Imports.Get` (beide sehen neu) und `Imports.Publish` am gegebenen Fake für zwei Goroutinen; genau einmal `Neu` und ein konsistenter publizierter Manifestzustand, auch bei mehreren erlaubten Publish-Portaufrufen. Beide Antworten tragen den tatsächlichen Gewinner-Hash. Zusätzliche parallele unterschiedliche Import-IDs/Dienste bei gemeinsamen Blob-/Exchange-Identitäten mit getrennten übergebenen ctx und eigenen Linkbefunden prüfen: Lesecache und Kettenstatus leben je Import, keine übergreifende Wiederverwendung. Den bestehenden `protokoll`-Haltepunkt nutzen. Die Wirkungsprobe vergleicht Zustand und Portzählung in jedem Prozess (`-count=20`), ein Race-Fänger verwendet einzelne `-race -count=1`-Prozesse; tatsächliche Wiederholungen und Last berichten. | Idempotente Publikationsklammer umgehen, bei Konflikt den unterlegenen Manifesthash ausgeben oder Linkcache/Kettenstatus über Import-Aufrufe teilen. | nebenläufig |
| P9 | V2-Referenz-Rundlauf bindet Linkpfad an die vorhandene Workspace-Materialisierung, `SPEC-127` Nr. 19 i/j und `SPEC-129` Nr. 6. | Aufzeichnung über vorhandenen V2-Testdienst `neuerV2DienstMit` mit eigener Antwortfixture für normales Set und Linkspur; Import, Wiederlesen des publizierten Blobs und gewöhnliche Workspace-Erzeugung. Der bestehende Workspace-Manifestleser ignoriert das optionale Glied; keine neue Workspace-Auswertung vor dem angenommenen Folge-Slice. Abrufzahlen und beobachtete/leere/fremde Fälle getrennt prüfen. | V2-Verdrahtung entfernen oder Links als normale Entities materialisieren. | andere |
| N1 | Nicht angekündigte ausgelassene Linkseite bleibt ohne unabhängigen Widerspruch unbeobachtbar (`SPEC-127` Nr. 19 c). | Akzeptiertes Negativ: 0 von unbeschränkt vielen unbeobachtbaren Auslassungen werden erkannt. I7 fängt dagegen jede beobachtbare Abweichung der gemeldeten ersten Anzahl bzw. gewöhnlichen vollständigen Quellmenge oder des Fortsetzungsbefunds. | Grund: die Aufnahme trägt in dieser Klasse keinen Hinweis auf eine weitere Seite. Folge im Betrieb: complete kann nur den tatsächlich beobachteten konsistenten Abschluss belegen; eine nicht angekündigte und nicht unabhängig widerlegte ausgelassene Seite bleibt unbekannt. | andere |
| N2 | Gesamt-Speicherbedarf der Linkspur gehört zur bestehenden Speichergrenze des Imports (`SPEC-127` *Ungeprüft*, Speicher des Imports). | Akzeptiertes Negativ: 0 von unbeschränkt vielen Session-/Beleggrößen als RSS-/Gesamtspeichergrenze geprüft. Die bestehende Body-Einzelgrenze bleibt, die Fänger zählen Portaufrufe und tatsächliche Belege. | Grund: die Ports halten keine Staging-Tabellen, der importlokale Lesebefund, Ketten und Beleglisten folgen der Größe der Session. Folge im Betrieb: der Speicherbedarf wächst mit dem Aufnahmeumfang; bei erschöpftem Speicher während der Auswertung kann der Prozess enden. Der Betreiber begrenzt Sessionumfang durch Beenden und neue Session, eine neue Gesamtgrenze wird nicht zugesagt. | andere |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): die beiden Voraussetzungen der [Welle](../welle-odata-v2-iam.md#2-trigger-welle-startet) sowie [`slice-v2-linknachweis-modell`](../done/slice-v2-linknachweis-modell.md) und [`slice-v2-linkseiten-codec`](../done/slice-v2-linkseiten-codec.md) liegen in `done/`. Der Vertrag `SPEC-127` Nr. 19 (einschließlich d/g/j-Präzisierung `258511ad`) und `SPEC-171` Nr. 6 samt Raster und die angenommene Datenbasis-Sendung liegen auf `main` (`5da22216caec693d525057a2654e37f652f4117f`); DateTimeOffset liegt ebenfalls in `done/`. Die Wellen-Voraussetzungen `welle-odata-v2` und `slice-metadata-xml-typen` sind auf dieser Basis erfüllt. Der Planner bestätigt am 2026-12-22 die Startbedingungen und setzt die vollständige Größenmarke nach `SPEC-128` Nr. 1 vor Code. Der Baseline-Import verwendet die vorhandenen `NavigationBinding`, Schlüssel und Publikations-Ports. Die gemeinsame Beziehungsauflösung im Mock wird erst vom Nachfolger gebraucht.

**Größenmarke und Schnitt** (Planner, 2026-12-16, `SPEC-128` Nr. 1). Die ursprüngliche Größenbasis für W9 umfasst 42 Zeilen, davon eine nebenläufig, 960 Zeilen Produktcode und einen neuen Fake. Schätzung 4525, Marke 6200. Vor dem Code sind Modell und Linkseiten-Codec eigenständig abgetrennt. Für die verbleibende Baseline-Integration lag die vorläufige Schätzung bei 2165/3000 (20 Zeilen, eine nebenläufig, 360 Produktcode-Zeilen, ein neuer Fake). Am tatsächlichen Start bestätigt der Planner die zusätzliche präzise Typ-/Cache-Auswertung und zwei ausdrücklich benannte akzeptierte Negative N1/N2, eine nebenläufige und 21 andere Klassen. Der vorhandene `fakeDatenCodec` samt Protokoll, Haltepunkten und Testexport wird wie in §3 beschrieben erweitert; vorhandener Referenz-Testserver wird weiterverwendet, keine neue Fakeklasse. Erwarteter Produktcode 405 Zeilen: `importer.go` 25, `manifest.go` 35, `linkspur_query.go` 85, `linkspur_bindung.go` 45, `linkspur_kette.go` 105, `linkspur.go` 105 und `src/bootstrap/version.go` 5. Schätzung 2170, Marke 3000; die für die eine vollständige Baseline-Lieferung geltende Schnittfrage tritt im geplanten Ansatz nicht ein. Die Metrik ist die Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über die im Block benannten Pfade, Tests eingeschlossen. Falls der tatsächliche Ansatz vor Code doch eine neue Fakeklasse bei gleichem Produkt-/Klassenumfang benötigt, ergibt sich die Schnittfrage (Schätzung 2370, Marke 3200). Der Planner klärt dann vor Code den fachlich eigenständig verwendbaren Linkspur-Auswerter mit gegebenem gewöhnlichem Bestand/Modell und tatsächlich gelesenen Seiten, vor der vollständigen Import-/Manifest-/Publikationsbindung; ein solcher Zwischenvertrag müsste vom Architect vor Code und durch eine tatsächliche Empfängerannahme verkörpert werden. Der bestehende vollständige Baseline-Lieferwert bleibt für diesen tatsächlichen Start gegeben.

~~~groessenmarke
basis: 5da22216caec693d525057a2654e37f652f4117f
pfad: src/hexagon/services/baselineimport/importer.go
pfad: src/hexagon/services/baselineimport/manifest.go
pfad: src/hexagon/services/baselineimport/linkspur.go
pfad: src/hexagon/services/baselineimport/linkspur_query.go
pfad: src/hexagon/services/baselineimport/linkspur_bindung.go
pfad: src/hexagon/services/baselineimport/linkspur_kette.go
pfad: src/hexagon/services/baselineimport/helfer_test.go
pfad: src/hexagon/services/baselineimport/export_test.go
pfad: src/hexagon/services/baselineimport/linkspur_fakes_test.go
pfad: src/hexagon/services/baselineimport/linkspur_test.go
pfad: src/hexagon/services/baselineimport/linkspur_veroeffentlichen_test.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/version_linknachweis_test.go
pfad: tests/integration/v2_linknachweis_test.go
produktcode: 405
fakes: 0
schaetzung: 2170
marke: 3000
~~~

**Kollisionen:** Die Geber DateTimeOffset, Offset-Paging und Linkseiten-Codec sind auf der tatsächlichen Basis geliefert; ihre früher gemeinsam berührten Bootstrap-/Importer-/Codec-Pfade liegen bereits auf dieser Basis. Der aktive [Cursor-Slice](../in-progress/slice-v2-paging-cursor.md) und seine am 2026-12-22 geprüften tatsächlichen Produkt-/Testpfade haben mit den 14 Blockpfaden dieses Slice keine Schnittmenge. `src/bootstrap/version.go` enthält bereits die vom Cursor verwendete URL-Bindung `WithBlaettern()`; Cursor ändert diese Root-Bindung nicht. W9 setzt das davon getrennte `Linkseiten`-Feld in `satzVersion2` auf die V2-Reader-Instanz; die jeweiligen Regressionstests liegen in getrennten Dateien, kein geteilter Mechanismus. Bei späterer Integration hat Cursor Bedarfsvorrang, unabhängige Feld-/Pfadänderungen können gemeinsam übernommen werden. Bei tatsächlichen zusätzlichen gemeinsamen Pfaden misst der Planner fremde Zeilen nach `SPEC-128` Nr. 4 g und hält die zugesagten Felder und Fänger erhalten. Snapshot, B3/B4 und spätere Datenbasis benötigen eigene tatsächliche Pfadprüfung an ihrem Start; die angenommene Datenbasis-Lieferung ist keine neue Startvoraussetzung.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` bei einer Schnittfrage nach `SPEC-128`. Der Planner prüft die verbleibende Baseline-Integration am Startstand.
- `in-progress` → `open` bei einer Randform ohne Vertragsort.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig. `make gates` grün. Unabhängiger Review und Verifikation ohne offene HIGH- oder MEDIUM-Befunde und Closure-Notiz in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Altbestand und Schema** — **Ausgang:** entschieden (`SPEC-127` Nr. 19 h und i). Die Erweiterung steckt in den Bytes der Baseline. `Publication` bindet den Hash weiterhin atomar. Ein altes Manifest bleibt ohne Linknachweis lesbar. Das Workspace-Manifest und das SQLite-Schema sind Bestand.
- **Workspace-Ports und Mutation** — **Ausgang:** eingetreten. [`slice-v2-datenbasis-ohne-bedingung`](../open/slice-v2-datenbasis-ohne-bedingung.md) übernimmt die Weitergabe und Gültigkeit nach Änderungen.
- **Reader und zeitliche Schlüssel** — **Ausgang:** entschieden (`SPEC-172` Nr. 5 und `SPEC-127` Nr. 19 k). Der Reader verwendet die bestehende Schlüsselregel je Set. Der integrierte DateTimeOffset-Slice und Linkseiten-Codec tragen die Zeit-Schlüsselregel aus `SPEC-172` Nr. 9 c/e. I10 vergleicht die gelieferten kanonischen Schlüssel beider Zeitwertfamilien mit dem gewöhnlichen Bestand. Der Pfadabgleich auf der Startbasis ist in §4 erfolgt.

- **Empfang der präzisierten Linkseitenbefunde (Geber `slice-v2-linkseiten-codec`, 2026-12-22)** — **Ausgang:** entschieden (`SPEC-127` Nr. 19 c/j/k). Leere Quellidentität wird niemals normalisiert, auch wenn der Decoder vorläufige Teilbefunde liefert. Brauchbare Nachbarquellen derselben Seite bleiben, die Kette endet ohne Abschluss. Ein unbrauchbarer Anzahlbefund verhindert complete, ohne einen sonst verwendbaren obersten Folge-Link zu entwerten. I7/I8/I10 tragen die Aufruferfälle.
- **Gemeinsame Folgeseite und Typabgleich** — **Ausgang:** entschieden (Architect, 2026-12-22; `SPEC-127` Nr. 19 d/g/j, I6/I7/I9/I10/P4). Der tatsächliche gewöhnliche Typ trägt den Vergleich der expliziten Zieltypangabe; fehlende Angabe bleibt typoffen beim Bestandsabgleich. Der Lesebefund ist importlokal einmal je Exchange/Bindung und in dessen eigener Query-Reihenfolge bestimmt. Kette, Abschluss, Provenienz und Konfliktrang bleiben eigenständig. Der Funktions-/Port-Fänger am übergebenen Kontext prüft die Auswertung eines wiederverwendeten Befunds und die I/O-Fehlergrenze.
- **Startpfade** — **Ausgang:** entfallen (Planner, 2026-12-22). Geber und Vertrag sind auf `5da22216` in `done/` bzw. integriert, die Startbedingungen und der tatsächlich disjunkte Cursor-Pfadabgleich stehen in §4. Bedarfsvorrang Cursor bei der späteren Integration.
- **Nicht angekündigte Seiten und importlokaler Speicher** — **Ausgang:** entschieden (`SPEC-127` Nr. 19 c und *Ungeprüft* Speicher des Imports). N1/N2 führen beide akzeptierten Negative mit Grund, Betriebsfolge und unbeschränkter nicht geführter Klasse. I7 fängt alle beobachtbaren Abschlusswidersprüche, der Seiten-Lesebefund und die Provenienz leben im einzelnen Import. Keine neue Gesamt-Speichergrenze; Betreiber begrenzt die Session. Der mögliche unbeobachtbare zusätzliche Upstream-Teil wird nicht aus fehlendem Nachweis zum Leerbeleg.
- **Fakes und Cache-Kontext** — **Ausgang:** entschieden (Planner, 2026-12-22; `SPEC-127` Nr. 19 g/j und Nr. 17). P4 prüft den öffentlichen Importlauf mit dem tatsächlichen Stream-/ctx-Haltepunkt und zusätzlich am tatsächlich genutzten Seitenleser die gefüllte Cachetreffer-/abgebrochener-ctx-Form isoliert, weil ein früherer und späterer Kontextwächter im öffentlichen Ablauf den gezielten Cachefehler verdecken können. Der bestehende Testexport nutzt die vorhandenen Fakes; keine neue Fakeklasse, kein produktiver Testhaken. Die Fehlerserie je Open/Codec/Close und Context neben Daten-/I/O-Fehler bleibt Teil des Rasters.

| Operation | Fehlend oder leer | Fremd oder unbekannt | Ungültig oder widersprüchlich | Abbruch | Wiederholung | Fänger |
|---|---|---|---|---|---|---|
| Optionalen Reader binden | Nullwert belässt Auswahl, `SPEC-127` Nr. 19 j. | V4 behält Bestand, Nr. 19 j. | Gilt nicht, Auswahl erfolgt über den aufgelösten Satz, `SPEC-175` Nr. 4. | Gilt nicht, die Bindung führt kein I/O aus. | Gleiche Satzwahl je Dienst, `SPEC-175` Nr. 4. | M3 |
| Kette auswählen und folgen | Fehlender Start/späterer Treffer, tatsächliches Ende, Anzahl nicht vorhanden nach Nr. 19 b/c/k. | Fremde Wurzel, Set und Query nach b, redigierter oder unauflösbarer Link nach c/k. | Schleifen, unpassende Anzahl, veränderte Quelle/Namen und nicht lesbare Seite nach b/c. Unbrauchbare Anzahl separat vorläufig bei weiterhin folgbarer URL nach c/k. Leerer Quell-Key stoppt Kette nach Verarbeitung der übrigen Quellen der Seite, c/j/k. | Verwertbare Befunde bleiben bei formatbedingtem Codec-`DatenFehler`, Ablage-/Strom-/technische Portfehler und Kontext beenden nach c/g, Nr. 17 und `SPEC-126` Nr. 2; Kontext auch vor Cachetreffer. | Erster späterer Match-Key-Treffer und Schleifenprüfung je Lauf, einmaliger Exchange-Lesebefund inkl. Formatfehler, dieselbe Bindung in eigener Query-Reihenfolge; verschiedene Quellkeys, Abschluss und Belegseiten je Lauf, b/c/g/j. | I2–I8, P4 |
| Quelle und Ziele abgleichen | Leerer Quell-Key (auch mit konkretem Teilbefund) ergibt keinen normalisierten Linkbefund, Nr. 19 c/j/k; ohne gültige Bindung kein Eintrag, ohne abgleichbares Ziel kein Paar, d/e. | Fremde Richtung, fremdes Ziel-Set oder abweichender ausdrücklich genannter tatsächlicher Zieltyp nach d/j/k. | Mehrdeutiges Binding, fehlender Key oder abweichender ausdrücklich genannter Typ (auch gültiger anderer Basis-/abgeleiteter Typ) nach d; fehlende Angabe ohne zusätzlichen Typvergleich. | Gilt nicht, reiner Vergleich der aufgelösten Modelle und gewöhnlichen Importmenge. | Doppelte Paare und gleiches Set zählen nach f einmal. | I1, I7–I10 |
| Kanonisch ablegen und vorhandene Veröffentlichung aufrufen | Ohne Befund Altform, sonst beide Leerarray-Zustände, Nr. 19 h/i. | Aus fremder Baseline und Metadaten kein Befund, Nr. 19 h/i. | Datenkonflikte vor dem ersten schreibenden Port, Nr. 19 g. | Port- und Kontextabrechnung, bestätigtes Publish nach Nr. 19 g und Nr. 15. | Gleiche/andere Kennung, bereits bestätigt und parallele Wiederholung nach Nr. 5 und Nr. 19 i. | P1–P9 |
| Seiten-Lesebefund und Cache | fehlender/ausgeschlossener Exchange bzw. keine qualifizierte Navigation ohne Body-Lesen, Nr. 19 b/j | gleicher Blob-Hash bei verschiedenen Exchange-IDs getrennt, fremde Bindung und eigene Query-Reihenfolge Nr. 19 b/j | formatbedingt unlesbarer gelesener Befund darf als solcher wiederverwendet werden, kein Cache bei technischem Fehler nach Nr. 19 g/j und Nr. 17 | Kontext vor/nach tatsächlichem Open/Codec/Close und vor Rückgabe des Cachetreffers, Kontextvorrang Nr. 19 g/j/Nr. 2, `SPEC-126` Nr. 2 | gleiche qualifizierte Exchange-/Bindungsseite einmal je Import, Auswertung und Belege je Kette; neue Import-ID erneutes Lesen, bestätigte gleiche ID Nr. 5/19 g/j | I6/I7/I9/P4/P7/P8 |
| Nicht angekündigte Seite und Importumfang | fehlender Hinweis auf weitere Seite: beobachteter Abschluss nach Nr. 19 c | fremder/widersprechender beobachteter Abschluss ist I7, Nr. 19 c | unbeschränkte ungeführte Klassen der nicht angekündigten Auslassungen und Gesamt-Speichergrenze, Nr. 19 c und *Ungeprüft* | I/O und Kontext beenden, Nr. 19 g; Gesamt-Speichererschöpfung *Ungeprüft* | Betreiber begrenzt Sessionumfang, Cache und Beleglisten importlokal gemäß Nr. 19 g/j | N1/N2, I7/P4 |

| Konkurrierende Verstöße oder Modi | Rang/Entscheidung | Fänger |
|---|---|---|
| Unpassender späterer Treffer vor weiterem passenden, oder gleicher/früherer Treffer plus späterer | Erster späterer gewinnt, `SPEC-127` Nr. 19 b/c. | I6 |
| Zwei Starts, derselbe Folge-Exchange (auch eigener Start) × gleich/abweichend sortierte Expand-Namensliste, alle/manche/keine gebunden × lesbar/formatbedingt unlesbar/I/O-Fehler/Kontext × jeweils Abschluss oder Abbruch | `SPEC-127` Nr. 19 b/c/g/j: gleiche Menge zur jeweiligen Kette, eigene Query-Bindung; einmalige Lesung bei wenigstens einem gebundenen Namen, kein Body bei keiner Bindung, eigener Kettenabschluss und Provenienz, fataler I/O-/Kontextvorrang. | I6/I7/I9/P4 |
| Expliziter Zieltyp fehlt/gleich/abweichend (beide Ableitungsrichtungen und Geschwister) × tatsächlicher gewöhnlicher Set/Key-Bestand und Ziele davor/danach, complete/partial und weitere belegt leere/positive Beobachtung | `SPEC-127` Nr. 19 d/e/f/j/k: nur bytegleicher expliziter Typ, fehlendes Typfeld ohne Zusatzvergleich. Zielabweichung partial, übrige abgeglichene Ziele erhalten, kein Widerspruch aus verworfenem Ziel. | I10 |
| Kette scheinbar beendet, aber abweichende Anzahl, unabhängige Quellmenge, unbrauchbare Teile oder fehlender erwarteter Abschluss | Jede betroffene Abschlusseigenschaft, `SPEC-127` Nr. 19 c/k. Die Kombination mit brauchbarem Paar ist je Klasse geführt. | I7, I8 |
| Ausdrücklich leeres Mitglied plus fehlende/mehrdeutige Bindung oder unpassende Quellidentität | Kein Manifest-Eintrag, `SPEC-127` Nr. 19 d/j. | I9, I10 |
| Unbrauchbare Anzahl × oberste Fortsetzung in allen Formen; leere Quellidentität × vorherige/nachfolgende gültige Quelle derselben Seite plus folgbarer Link | `SPEC-127` Nr. 19 c/k: Anzahl macht vorläufig, beendet sonst folgbaren Lauf nicht; unlesbare Quelle stoppt weitere Seiten nach Verwertung dieser Seite. | I7, I8, I10 |
| Gewöhnlicher Payload-Konflikt plus Linkkonflikt | Gewöhnlicher Konflikt zuerst, `SPEC-127` Nr. 19 g. | P1 |
| Kontext plus technischer oder Datenfehler beim Linklesen und nach bestätigter Veröffentlichung | Kontextvorrang und Gültigkeit des bestätigten Hashs, `SPEC-127` Nr. 19 g. | P4–P6 |
| V2-Linksatz aktiv, V2-Satz ohne Fähigkeit, V4 sowie gemischte Dienste | `SPEC-127` Nr. 19 a/i/j und `SPEC-175` Nr. 4. Getrennte Datenprovenienz. | M3, I1, P9 |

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

*Wird bei der Closure gefüllt.*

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

**Vorgelagert — Sub-Area-Wahl prüfen:** Der Default `*` aus `harness/conventions.md` trägt die betroffenen Pfade.

**Vorgelagert — offene Beobachtungen sichten:** Planner am Start (2026-12-22), Basis `5da22216`: `BEO-REPO/randform-erst-im-review-entschieden` (55), `BEO-REPO/suite-ohne-generator-fuer-klassen-der-spezifikation` (10), `BEO-REPO/menge-ohne-ihre-positionen` (38), `BEO-REPO/allaussage-an-jeder-stelle-mit-faenger-an-erster-und-zweiter-stelle` (12), `BEO-REPO/teil-zusage-ohne-isolierende-mutation` (7), `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (93), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (46), `BEO-REPO/akzeptiertes-negativ-ohne-folge` (25), `BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft` (5), `BEO-REPO/zustand-des-arguments-als-dimension` (14), `BEO-REPO/bedingter-blockpfad-zaehlt-fremde-zeilen` (9), `BEO-REPO/fehlertext-nennt-ort-und-wert-ohne-faenger` (2). Die gelieferten Linknachweis-Modell- und Linkseiten-Codec-Belege halten Byte-/Schlüsselidentität, Descriptor-Positionen, getrennte Ziel-Decoder, Teilmengen/Komponenten und isolierte Hüllenformen fest; die bestehende Workspace-/Snapshot-Beobachtung betrifft insbesondere Manifestform/Fehlertext und dessen konkrete Aufrufstellen. I2–I10/P1–P9 prüfen die getrennten Auswahl-/Ketten-/Endpunkt-/Port- und Publikationszustände, N1/N2 benennen die ungeführten Klassen und Betriebsfolge. Der tatsächliche Pfadabgleich zur parallelen Bedarfslieferung steht in §4. Kein Registereintrag verlangt vor diesem Slice einen eigenen Slice.

Alle berührten Sub-Areas sind Greenfield.
