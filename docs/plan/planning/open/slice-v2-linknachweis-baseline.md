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

**Berührte Spec-Stellen:** `SPEC-127` Nr. 14, 15 und 19 (insbesondere d/g/j) · `SPEC-264` Nr. 5 · `SPEC-175` Nr. 4. **Wiederverwendete Spec-Stellen:** `SPEC-105`, `SPEC-106` und `SPEC-107` Nr. 5 · `SPEC-129` Nr. 6 · `SPEC-175` Nr. 3 und der Linkseitenvertrag aus `SPEC-127` Nr. 19 j/k.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** —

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

**Übernimmt** von [`slice-v2-datenbasis-ohne-bedingung`](slice-v2-datenbasis-ohne-bedingung.md) die V2-Linkspur, den Lesebefund und die Ablage in der Baseline. Der Geber konsumiert anschließend den Nachweis beim Aufbau des Workspace.

**Übernimmt** von [`slice-v2-linknachweis-modell`](../done/slice-v2-linknachweis-modell.md) die Nutzung von `model.Linknachweise` und seinen geordneten, eigenständigen Ergebnissen. Der Import bildet und übergibt die normalisierten Beobachtungen in Prüffolge und schreibt das Modellergebnis samt Belegen ins Manifest (`SPEC-127` Nr. 19 l).

**Übernimmt** von [`slice-v2-linkseiten-codec`](../in-progress/slice-v2-linkseiten-codec.md) den Aufruf des gelieferten Codecs im Importsatz und die Verarbeitung der gelesenen Seiten und Metadatenmarker. Der Empfänger verwendet `CodecSatz.Linkseiten`, `LinkseitenCodec.ParseLinkseite`, die Marker-Eigenschaft `ReferenzbedingungDeklariert` und `Linkseite.Quellen`. Er verarbeitet `Linkquelle.Teilbefunde` und `Linkziel.Typ` (nur explizit genannt), den unabhängigen Anzahlbefund `AnzahlUnbrauchbar` und `Linkfortsetzung.Art` (`LinkEnde`, `LinkURL`, `LinkUnbrauchbar`) nach `SPEC-127` Nr. 19 c/k. Eine unlesbare Quellidentität (leerer Schlüssel) bildet weder Folgepaare noch eine leere Teilbeobachtung. Andere Quellen dieser gelesenen Seite bleiben verwertbar, die Kette endet ohne Abschluss. Ein unbrauchbarer Anzahlbefund macht den Lauf vorläufig, ein ansonsten folgbarer Link bleibt verwendbar. Ein ausdrücklicher `Linkziel.Typ` muss zum tatsächlichen qualifizierten gewöhnlich importierten Typ desselben Set/Keys bytegleich sein, ein fehlender Typ fordert keinen zusätzlichen Typvergleich. Abweichung lässt allein das betreffende Ziel entfallen und macht seinen Befund vorläufig (`SPEC-127` Nr. 19 d). Der Import liest jede qualifizierte Exchange-/Bindungsseite nach der Query-Reihenfolge dieses Exchange einmal innerhalb des Importlaufs (Nr. 19 j). Mehrere Ketten mit gemeinsamer Folgeseite verwenden den Lesebefund wieder, prüfen Abschluss, Kenntnisstand und Provenienz jedoch separat in der jeweiligen Kettenreihenfolge (Nr. 19 g/j).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Das Zusammenführen normalisierter Beobachtungen, die fachlichen Konflikte und die kanonische logische Ergebnisreihenfolge liefert [`slice-v2-linknachweis-modell`](../done/slice-v2-linknachweis-modell.md).

- Effektiver Workspace-Zustand, seine Schreib-, Snapshot-, Reset- und Restore-Pfade und ihre Ports gehören [`slice-v2-datenbasis-ohne-bedingung`](slice-v2-datenbasis-ohne-bedingung.md). Dieser Slice veröffentlicht die unveränderliche Baseline.
- Der V2-Codec und der Marker für deklarierte Bedingungen liegen bei [`slice-v2-linkseiten-codec`](../in-progress/slice-v2-linkseiten-codec.md). Die Expand-Slices nutzen später die veröffentlichte Datenbasis.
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

- [ ] Der Import verwendet den gelieferten Codec für die eigene Linkspur für gebundene Navigationen ohne deklarierte Bedingung. Die Aufnahme belegt Abschluss und vorläufige Beobachtungen getrennt von Set-Coverage.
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
| `src/bootstrap/version.go` | update | den gelieferten Codec ausschließlich im V2-Importsatz binden (`SPEC-175` Nr. 4) |
| `src/hexagon/services/baselineimport` | update | Auswahl, typgenauer Zielabgleich, einmaliger importlokaler Exchange-Lesebefund, eigenständige Kettenläufe und kanonisches Manifestglied im vorhandenen `StateBlob` |
| `src/bootstrap/version_linknachweis_test.go` und `tests/integration/v2_linknachweis_test.go` | neu | Satzwahl, V2-Aufnahme, Baseline-Veröffentlichung und bestehende Workspace-Materialisierung |

**Prüfung nach [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (a–d).** Beobachtungs- und Linkzustände haben versionsneutrale Identitäten sowie unbekannte, teilweise und vollständige Befunde. Der Root erhält eine optionale Fähigkeit im jeweiligen Satz. Allein der V2-Adapter erzeugt den Befund. V4-Codec, normale Imports und gewöhnliche Workspace-Manifestleser bleiben auf ihren bestehenden Wegen. Das Repository erhält seinen bisherigen `Publication`-Wert. Linkleser, Nachweisbildung, Sortierung, Kanonisierung und Veröffentlichung sind im Raster je Aufrufstelle geführt.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| M3 | Root bindet `Linkseiten` allein im V2-Satz. Nullwert belässt Auswahl, `SPEC-127` Nr. 19 j und `SPEC-175` Nr. 4. | V4, V2, gemischte Dienste und direkt gebauter Satz ohne Fähigkeit. Erwarteten V2-/V4-Codec an den Satzgrenzen beobachten. | V4-Fähigkeit setzen, V2 auslassen oder bei nil in Linkspur wechseln. | andere |
| I1 | Gewöhnliche Beobachtung, Bericht und Coverage sind vom Linkpfad getrennt, `SPEC-127` Nr. 19 a/i. | Dieselbe Import-Session mit und ohne Linkspur, auch leerer Expand-Quelle und eingebettetem anderem Payload, plus V4/nil-Regression. Entities/Coverage/Report bytegleich. | Eingebetteten Payload einmischen, Covered-Set aus Linkspur ableiten oder `query` aus Report entfernen. | andere |
| I2 | Kandidaten erfüllen vorhandene Collection-Kriterien und zulässige Aufnahme, `SPEC-127` Nr. 19 b und 8 a–h/j. | Jede bestehende Kriterienklasse einzeln und kombiniert aus dem Vertrag generieren. In jedem Fall Body-Opens und Anzahl nach Notwendigkeit belegen. | Je Auswahlprüfung auslassen oder ihren Ablehnungsrang ändern. | andere |
| I3 | Startquery enthält ein eindeutig dekodiertes `$expand` mit einfachen Namen. Nebenoptionen ausschließlich `$format` und `$orderby`, `SPEC-127` Nr. 19 b. | Leere, fehlende, doppelte und mehrstufige Navigation, mehrere gültige einfache Namen, Prozentfehler, erlaubte Nebenoptionen und Menge ausgeschlossener Einschränkungen einschließlich Starttoken/Inlinecount. | Doppelte Navigation, Einschränkung oder Fremdkodierung akzeptieren. | andere |
| I4 | Folgeseite hält Quell-Collection sowie dieselbe Expand-Menge und darf `$skiptoken` führen, `SPEC-127` Nr. 19 b/c. | Permutation mit gleichen Namen und je entfernen/hinzufügen/ersetzen/anderes Set. Folgequery von Startquery und verbotenen Optionen abgrenzen. | Namensreihenfolge statt Menge verlangen, Set- oder Namenprüfung entfernen. | andere |
| I5 | Auflösung ist lokal zum selben Dienst und OData-Root. Der Import ruft keine URL ab, `SPEC-127` Nr. 19 b und Nr. 12 b–e. | Relative und absolute gleiche Wurzel, abweichender Dienst/Root/Origin, redigierte oder unauflösbare Form und verbotene Pfadwechsel. Beobachtete Portaufrufe und vorhandenen Upstream-Zähler führen. | Wurzel-/Origin-Prüfung entfernen oder URL statt aufgezeichnetem Exchange abrufen. | andere |
| I6 | Erster späterer Match-Key-Treffer bestimmt den Schritt je Kette, `SPEC-127` Nr. 19 b/c/g/j. | Treffer vorher, gleich, später, erster späterer unbrauchbar und nächster brauchbar. Selbstschleife und mehrgliedrige Schleife mit verwendbaren positiven Startbefunden. Zwei unterschiedliche Starts führen zum selben späteren Exchange, auch mit späterem weiteren gemeinsamen Treffer, ein Folgetreffer ist selbst Start. Vorgängerfolge und erster späterer Match je Lauf unabhängig, nur einmalige Lesung je gemeinsamem Exchange; gleiches Blob mit zwei Exchange-IDs wird getrennt gelesen. Ein bereits besuchter Exchange anderer Kette beendet den aktuellen Lauf nicht. | Letzten oder ersten brauchbaren Treffer wählen, Schleife weiterführen, globalen Besuchsstatus statt Kettenstatus führen oder Cache nach Blob statt Exchange wählen. | andere |
| I7 | Kettenabschluss erfordert tatsächliches Ende und konsistente Zählbelege je Lauf. Der unbrauchbare Anzahlbefund ist unabhängig vom Fortsetzungsbefund, `SPEC-127` Nr. 19 c/g/j/k. | Fortsetzung an letzter gelesener Seite, Anzahl kleiner/gleich/größer zur verschiedenen Quellmenge, Duplikat und gewöhnliche vollständige Quellmenge gleich/verschieden. Fehlende unabhängige Menge eigener Fall. AnzahlUnbrauchbar je erster und späterer Seite × Ende/URL/unbrauchbar: weiter folgbare URL führt zum ersten späteren Treffer, kein complete trotz gültigem Abschluss. Zwei Startketten mit gemeinsamem Folge-Exchange, aber unterschiedlichen Start-Quellmengen und ersten Anzahlwerten: eine complete, andere partial; beide complete mit je eigenen Belegseiten, beide partial. Gegensätzlicher Befund vor oder nach gemeinsamer Seite: Konflikt-Exchange-Kennungen in Prüfungsfolge; gleiches Mitglied mit wiederholtem Paar und unterschiedlicher tragender Kette. | Doppelte Quellschlüssel mitzählen, stillen Abbruch als Ende, unbrauchbare Zahl als fehlend oder als URL-Fehler oder fremde Mengen als gleich behandeln, Kenntnisstatus/Provenienz von einer Kette auf die nächste übertragen oder gemeinsam gelesene Seite in einer Kette überspringen. | andere |
| I8 | Vorläufige Kette behält positive abgeglichene Beobachtungen. Isolierte Folgeseiten starten keine Kette, `SPEC-127` Nr. 19 b/c/e/j/k. | Alle Abbruchklassen aus (c) mit/ohne auf früherer gültiger Seite gefundenem Ziel und expliziter unterbrochener Leere. Leerer Quell-Key an jeder Position mit konkreten Teilbefunden, verwendbare Quelle davor und danach in derselben Seite, verwendbare oberste URL und danach aufgezeichneter Treffer. Keine Beobachtung/Paar aus leerem Key, keine Fortsetzung bei unlesbarer Quelle; gültige Nachbarn bleiben. Isolierter Folge-Exchange ohne Start. | Abbruch als vollständige Leere speichern, positives Paar fallen lassen, ganze Seite wegen einer unlesbaren Quelle verwerfen, aus leerem Key nachweisen, trotz der unlesbaren Quelle folgen oder isolierte Folge als Start lesen. | andere |
| I9 | Bindung ist eindeutig nach Quell-Set, Navigation und passendem Zielmodell und schließt deklarierte Bedingungen aus, `SPEC-127` Nr. 19 d/j. | Jede Bindungsachse je einzeln variieren. Fehlende, mehrdeutige, vererbte, in anderer Richtung gültige und deklarierte Bindungen bei expliziter leerer Antwort. Kein geöffneter Body, wenn alle Namen entfallen. Startquery A,B,C und andere Reihenfolge in gemeinsamem Folge-Exchange, mit C ohne gültige Bindung bzw. mit deklarierter Bedingung: Codec-Register und Reihenfolge der konkreten Befunde folgen der eigenen dekodierten Query des jeweiligen Exchange nach Auslassen; dieselbe Bindung beim Cachetreffer. Die Menge bleibt Kettenkriterium nach (b). | Fremdes Set, doppelte Bindung, falsche Richtung oder bedingte Navigation akzeptieren, Bindung oder Befundfolge von Startquery statt Seite übernehmen. | andere |
| I10 | Nur im gewöhnlichen Bestand abgleichbare Endpunkte werden normalisiert, `SPEC-127` Nr. 19 d/e/j/k. | Quelle und Ziel je in passendem/anderem Set, mit fehlendem/redigiertem/unlesbarem Key und Typ passend/fremd/fehlend. Beim tatsächlichen Typabgleich Kreuzprodukt aus Ziel-Set-Typ, gewöhnlich importiertem Basis-/abgeleitetem Typ, ausdrücklich genanntem gleichem/anderem gültigen Basis-/abgeleiteten Geschwistertyp, fremdem Typ und fehlender Angabe. Gültige konkrete Teilbeobachtung mit abweichendem Typ bleibt partial ohne dieses Ziel (auch mit übrigen verwendbaren Zielen an jeder Position); kein falscher Gegenbeleg gegen spätere complete Menge. Gleiche Typen samt abgeleiteten Typen bleiben gültig; ohne ausdrückliche Angabe kann der gewöhnliche Typ abgeleitet sein. Wie ein passender Key aussehende Adresse enthält keinen Beleg. Leerer Quell-Key mit lesbaren Zielen oder leerem konkretem Teilbefund ergibt keinen Reducer-Aufruf. Bei gültigem Quell-Key konkreten vorläufigen Teilbefund mit lesbaren/ohne lesbare Ziele normalisieren. Zielmenge und Status prüfen. | Abgleich je Endpunkt entfernen, URI als Ersatz verwenden, leeren Quell-Key an Reducer übergeben oder nicht abgeglichenes Ziel als vollständig zählen, Typ nur auf Vererbung prüfen, explizite Typangabe ignorieren oder fehlende Typangabe als Set-Typ vergleichen. | andere |
| P1 | Gewöhnlicher Konflikt hat Vorrang vor Linkkonflikt. Ein Linkkonflikt stoppt vor Blobs/Publikation und enthält nur Vertragsfelder, `SPEC-127` Nr. 19 f/g. | Gewöhnlicher und Linkkonflikt jeweils allein und gleichzeitig, jede Modellklasse durch Importweg. Aufrufprotokoll für alle mutierenden Ports. | Konflikt später auslösen, Reihenfolge umkehren oder einen mutierenden Port vorher rufen. | andere |
| P2 | Optionales `link_evidence` wahrt die Kanonform, `SPEC-127` Nr. 14 und 19 h. | Ohne Beobachtung, vollständiges Leermember, vorläufiges Leermember, positive Werte und mehrere Tripel. Altes und neues Manifest als Rohbytes mit Arraytypen, exakten Schlüsseln und Reihenfolge. | Glied trotz Unbekannt einfügen, Null/zusätzliches Feld, geänderte Reihenfolge oder doppelter Eintrag. | andere |
| P3 | Manifest bindet Belege und Gültigkeit an Hash und Baseline, `SPEC-127` Nr. 19 h/i. | Aufgeschlüsselte Kette und Einzelbelege aus derselben Session, sortierte IDs, Hash mit geänderter Evidenz und separater Metadaten-Hash. Bekannter Report, StateBlob und StateHash im Publish-Fake. | Belegseiten kürzen/mischen, Byteglied aus dem Hash lassen oder Nachweis Baseline-übergreifend verwenden. | andere |
| P4 | Link-Pfad wahrt Kontext, I/O-Fehlergrenze und Stromabschluss, `SPEC-127` Nr. 19 g/j. | Je Aufrufstelle `Blobs.Open`/Strom/Codec/Close und Parameter/Rückgaben im Register prüfen. Kontext vor Port, nach Port sowie neben Daten- und Ablagefehler. Pro geöffnetem Strom genau einen Close. Unter mehreren Ketten mit gemeinsamem Folge-Exchange zählen Fakes Open/Codec/Close je Exchange bzw. gleichzeitig für zwei Exchanges mit gleichem Blob-Hash getrennt: genau einmal je gelesener Exchange-Bindung, auch formatbedingt ausgeschlossene Seite. Kontext beim ersten Zugriff, nach Close, vor Wiederverwendung und neben Daten-/I/O-Fehler: nach Kontext keine weitere Auswertung/Veröffentlichung außer Bereinigung. Paketprobe am tatsächlich genutzten Seitenleser: mit erfolgreicher bzw. formatbedingt unlesbarer erster Lesung gefüllten importlokalen Lesebefund mit bereits abgebrochenem übergebenen `ctx` erneut abrufen; erwartet Kontextfehler, Nullwert und null zusätzliche Open/Codec/Close. Der Ketten-Rundlauf hält am Fake der jeweiligen Startseite, um bei Abbruch vor dem gemeinsamen Folgeschritt fehlende Veröffentlichung zu prüfen. Ablage-/Stromfehler beim ersten Zugriff beenden statt erneuter Versuch im nächsten Lauf. Zweite neue Import-ID derselben Session liest erneut, bestätigte gleiche ID folgt Nr. 5. | Kontext je Aufruf ersetzen, Daten-/I/O-Klasse vertauschen, Close auslassen/doppeln, gemeinsames Mitglied erneut lesen, Fehlerseite erneut öffnen, Cache zwischen Importläufen verwenden, Kontext am Cachetreffer übergehen oder unerlaubt weiterlaufen. | andere |
| P5 | Veröffentlichung nutzt vorhandene Reihenfolge und Abbruchsemantik bis zur Bestätigung, `SPEC-127` Nr. 15 und 19 g. | Begin/Schreiben/Commit/Publish je einmal erfolgreich und an jedem Haltepunkt Fehler oder Abbruch. Nebenwirkung und erlaubte bestehende verwaiste Blobs prüfen. | Aufruf auslassen, Umordnung, Publish trotz vorigem Fehler oder Fehlerpfad vor Bestätigung falsch melden. | andere |
| P6 | Bestätigtes Publish bleibt bei nachfolgendem `SetMetadata`-Fehler gültig, `SPEC-127` Nr. 5, 15 und 19 g. | Fehler und Kontext nach Bestätigung, Hash im Repository lesen, Wiederholung heilt SetMetadata auf demselben Ergebnis. Keine Datenwerte im Fehler. | Akzeptierten Hash verlieren, erneut veröffentlichen oder Fehler von SetMetadata unterdrücken. | andere |
| P7 | Wiederholung mit gleicher Kennung wahrt Altbestand und neue Kennung kann neuen Linknachweis liefern, `SPEC-127` Nr. 5 und 19 i. | Alte Baseline ohne Glied, neue mit Glied, gleiche Kennung bei gleicher/geänderter Anfrage und neue Kennung aus alter Session. Lese-/Schreibumfang und Hash prüfen. | Altbestand umschreiben, gleichen Import erneut analysieren oder Nachweis von anderer Baseline übernehmen. | andere |
| P8 | Gleichzeitige gleiche Import-ID veröffentlicht genau eine konsistente Baseline, `SPEC-127` Nr. 5, 15 und 19 i. | Kontrollierter Haltepunkt an realer Publish-Schnittstelle für zwei Goroutinen. Beide Hash-Antworten und genau einen übereinstimmenden Manifestzustand beobachten. | Idempotente Publikationsklammer umgehen oder bei Konflikt den unterlegenen Manifesthash ausgeben. | nebenläufig |
| P9 | V2-Referenz-Rundlauf bindet Linkpfad an die vorhandene Workspace-Materialisierung, `SPEC-127` Nr. 19 i/j und `SPEC-129` Nr. 6. | Aufzeichnung über vorhandenen V2-Testdienst, Import, Wiederlesen des publizierten Blobs und gewöhnliche Workspace-Erzeugung. Abrufzahlen und beobachtete/leere/fremde Fälle getrennt prüfen. | V2-Verdrahtung entfernen oder Links als normale Entities materialisieren. | andere |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): die beiden Voraussetzungen der [Welle](../welle-odata-v2-iam.md#2-trigger-welle-startet) sowie [`slice-v2-linknachweis-modell`](../done/slice-v2-linknachweis-modell.md) und [`slice-v2-linkseiten-codec`](../in-progress/slice-v2-linkseiten-codec.md) liegen in `done/`. Der Vertrag `SPEC-127` Nr. 19 und `SPEC-171` Nr. 6 samt Raster liegt auf `main`. Der Planner setzt die Größenmarke nach `SPEC-128` Nr. 1 vor dem Code. Der Baseline-Import verwendet die vorhandenen `NavigationBinding`, Schlüssel und Publikations-Ports. Die gemeinsame Beziehungsauflösung im Mock wird erst vom Nachfolger gebraucht.

**Größenmarke und Schnitt** (Planner, 2026-12-16, `SPEC-128` Nr. 1). Die ursprüngliche Größenbasis für W9 umfasst 42 Zeilen, davon eine nebenläufig, 960 Zeilen Produktcode und einen neuen Fake. Schätzung 4525, Marke 6200. Vor dem Code sind Modell und Linkseiten-Codec eigenständig abgetrennt. Für die verbleibende Baseline-Integration ergeben 20 Zeilen, davon eine nebenläufig, 360 Produktcodezeilen und ein neuer Fake die Schätzung 2165, vorläufige Marke 3000. Die Markierung misst die Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über seine Pfade, Tests eingeschlossen.

~~~groessenmarke
pfad: src/hexagon/services/baselineimport/importer.go
pfad: src/hexagon/services/baselineimport/manifest.go
pfad: src/hexagon/services/baselineimport/linkspur.go
pfad: src/hexagon/services/baselineimport/linkspur_query.go
pfad: src/hexagon/services/baselineimport/linkspur_kette.go
pfad: src/hexagon/services/baselineimport/linkspur_fakes_test.go
pfad: src/hexagon/services/baselineimport/linkspur_test.go
pfad: src/hexagon/services/baselineimport/linkspur_veroeffentlichen_test.go
pfad: src/bootstrap/version.go
pfad: src/bootstrap/version_linknachweis_test.go
pfad: tests/integration/v2_linknachweis_test.go
produktcode: 360
fakes: 1
~~~

**Kollisionen:** `src/hexagon/services/baselineimport/importer.go` und `src/bootstrap/version.go` werden auch von DateTimeOffset bearbeitet. Der Codec-Start folgt dessen Integration. Offset-Paging und die B4-Slices teilen den Bootstrap-Versionssatz; der Planner prüft die Startbasis nach der Codec-Lieferung und gibt dem Bedarfspfad bei Konkurrenz den Vorrang.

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
- **Workspace-Ports und Mutation** — **Ausgang:** eingetreten. [`slice-v2-datenbasis-ohne-bedingung`](slice-v2-datenbasis-ohne-bedingung.md) übernimmt die Weitergabe und Gültigkeit nach Änderungen.
- **Reader und zeitliche Schlüssel** — **Ausgang:** entschieden (`SPEC-172` Nr. 5 und `SPEC-127` Nr. 19 k). Der Reader verwendet die bestehende Schlüsselregel je Set. Der Planner prüft die Dateipfade des laufenden Zeitwerte-Slice bei der Startplanung.

- **Empfang der präzisierten Linkseitenbefunde (Geber `slice-v2-linkseiten-codec`, 2026-12-22)** — **Ausgang:** entschieden (`SPEC-127` Nr. 19 c/j/k). Leere Quellidentität wird niemals normalisiert, auch wenn der Decoder vorläufige Teilbefunde liefert. Brauchbare Nachbarquellen derselben Seite bleiben, die Kette endet ohne Abschluss. Ein unbrauchbarer Anzahlbefund verhindert complete, ohne einen sonst verwendbaren obersten Folge-Link zu entwerten. I7/I8/I10 tragen die Aufruferfälle.
- **Gemeinsame Folgeseite und Typabgleich** — **Ausgang:** entschieden (Architect, 2026-12-22; `SPEC-127` Nr. 19 d/g/j, I6/I7/I9/I10/P4). Der tatsächliche gewöhnliche Typ trägt den Vergleich der expliziten Zieltypangabe; fehlende Angabe bleibt typoffen beim Bestandsabgleich. Der Lesebefund ist importlokal einmal je Exchange/Bindung und in dessen eigener Query-Reihenfolge bestimmt. Kette, Abschluss, Provenienz und Konfliktrang bleiben eigenständig. Der Funktions-/Port-Fänger am übergebenen Kontext prüft die Auswertung eines wiederverwendeten Befunds und die I/O-Fehlergrenze.
- **Startpfade** — **Ausgang:** offen, Planner. Der Linkseiten-Codec muss auf `main` geliefert sein; die Freigabe richtet sich nach dem Pfadabgleich und dem Bedarfsvorrang in §4.

| Operation | Fehlend oder leer | Fremd oder unbekannt | Ungültig oder widersprüchlich | Abbruch | Wiederholung | Fänger |
|---|---|---|---|---|---|---|
| Optionalen Reader binden | Nullwert belässt Auswahl, `SPEC-127` Nr. 19 j. | V4 behält Bestand, Nr. 19 j. | Gilt nicht, Auswahl erfolgt über den aufgelösten Satz, `SPEC-175` Nr. 4. | Gilt nicht, die Bindung führt kein I/O aus. | Gleiche Satzwahl je Dienst, `SPEC-175` Nr. 4. | M3 |
| Kette auswählen und folgen | Fehlender Start/späterer Treffer, tatsächliches Ende, Anzahl nicht vorhanden nach Nr. 19 b/c/k. | Fremde Wurzel, Set und Query nach b, redigierter oder unauflösbarer Link nach c/k. | Schleifen, unpassende Anzahl, veränderte Quelle/Namen und nicht lesbare Seite nach b/c. Unbrauchbare Anzahl separat vorläufig bei weiterhin folgbarer URL nach c/k. Leerer Quell-Key stoppt Kette nach Verarbeitung der übrigen Quellen der Seite, c/j/k. | Verwertbare Befunde bleiben bei Datenfehler, I/O und Kontext beenden nach c/g. | Erster späterer Match-Key-Treffer und Schleifenprüfung je Lauf, einmaliger Exchange-Lesebefund inkl. Formatfehler, dieselbe Bindung in eigener Query-Reihenfolge; verschiedene Quellkeys, Abschluss und Belegseiten je Lauf, b/c/g/j. | I2–I8, P4 |
| Quelle und Ziele abgleichen | Leerer Quell-Key (auch mit konkretem Teilbefund) ergibt keinen normalisierten Linkbefund, Nr. 19 c/j/k; ohne gültige Bindung kein Eintrag, ohne abgleichbares Ziel kein Paar, d/e. | Fremde Richtung, fremdes Ziel-Set oder abweichender ausdrücklich genannter tatsächlicher Zieltyp nach d/j/k. | Mehrdeutiges Binding, fehlender Key oder abweichender ausdrücklich genannter Typ (auch gültiger anderer Basis-/abgeleiteter Typ) nach d; fehlende Angabe ohne zusätzlichen Typvergleich. | Gilt nicht, reiner Vergleich der aufgelösten Modelle und gewöhnlichen Importmenge. | Doppelte Paare und gleiches Set zählen nach f einmal. | I1, I7–I10 |
| Kanonisch ablegen und vorhandene Veröffentlichung aufrufen | Ohne Befund Altform, sonst beide Leerarray-Zustände, Nr. 19 h/i. | Aus fremder Baseline und Metadaten kein Befund, Nr. 19 h/i. | Datenkonflikte vor dem ersten schreibenden Port, Nr. 19 g. | Port- und Kontextabrechnung, bestätigtes Publish nach Nr. 19 g und Nr. 15. | Gleiche/andere Kennung, bereits bestätigt und parallele Wiederholung nach Nr. 5 und Nr. 19 i. | P1–P9 |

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

**Vorgelagert — offene Beobachtungen sichten:** Der Baseline-Import belegt `BEO-REPO/randform-erst-im-review-entschieden` und `BEO-REPO/suite-ohne-generator-fuer-klassen-der-spezifikation`. Der Planner prüft beim Start außerdem die Beobachtungen zu Manifesten und Referenzbedingungen.

Alle berührten Sub-Areas sind Greenfield.
