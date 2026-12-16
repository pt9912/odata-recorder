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

**Berührte Spec-Stellen:** `SPEC-127` Nr. 14, 15 und 19 · `SPEC-171` Nr. 6 · `SPEC-172` Nr. 1, 2 und 5 · `SPEC-264` Nr. 5 · `SPEC-175` Nr. 4. **Wiederverwendete Spec-Stellen:** `SPEC-105`, `SPEC-106` und `SPEC-107` Nr. 5 · `SPEC-129` Nr. 6 · `SPEC-175` Nr. 3.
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

**Übernimmt** von [`slice-v2-linknachweis-modell`](../in-progress/slice-v2-linknachweis-modell.md) die Nutzung der Modelloperationen. Der Import bildet und übergibt die normalisierten Beobachtungen in Prüffolge und schreibt das Modellergebnis samt Belegen ins Manifest (`SPEC-127` Nr. 19 l).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Das Zusammenführen normalisierter Beobachtungen, die fachlichen Konflikte und die kanonische logische Ergebnisreihenfolge liefert [`slice-v2-linknachweis-modell`](../in-progress/slice-v2-linknachweis-modell.md).

- Effektiver Workspace-Zustand, seine Schreib-, Snapshot-, Reset- und Restore-Pfade und ihre Ports gehören [`slice-v2-datenbasis-ohne-bedingung`](slice-v2-datenbasis-ohne-bedingung.md). Dieser Slice veröffentlicht die unveränderliche Baseline.
- Ausführung von `$expand` und Herleitung von Links aus Referenzbedingungen bleiben beim vorhandenen Auftrag der Expand-Slices. Dieser Slice erkennt lediglich, dass die Assoziation eine Bedingung deklariert.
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

- [ ] Der Import liest die eigene Linkspur für gebundene Navigationen ohne deklarierte Bedingung. Die Aufnahme belegt Abschluss und vorläufige Beobachtungen getrennt von Set-Coverage.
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
| `src/hexagon/model`, `src/hexagon/ports/outbound` | update | vorhandene Set-/Entity-/Navigationsidentitäten, optionaler Linkseitenleser und Nutzung der Operationen des Modell-Slice |
| `src/adapters/driven/odata/csdlv2` und `jsoncodecv2` | update | deklarierte Bedingung, V2-Linkseiten und kanonische Schlüssel |
| `src/bootstrap` | update | optionalen Linkseitenleser im V2-Importsatz binden (`SPEC-175` Nr. 4) |
| `src/hexagon/services/baselineimport` | update | Kandidatenauswahl, Teilbefund, Konflikt und kanonisches Manifestglied im vorhandenen `StateBlob` |
| Testdateien der betroffenen Pakete und Import-Rundlauf | update | Aufnahme, Metadaten- und Dekodierfälle, Fehler, Rohbytes, vorhandenen Workspace aus neuer Baseline anlegen |

**Prüfung nach [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (a–d).** Beobachtungs- und Linkzustände haben versionsneutrale Identitäten sowie unbekannte, teilweise und vollständige Befunde. Der Root erhält eine optionale Fähigkeit im jeweiligen Satz. Allein der V2-Adapter erzeugt den Befund. V4-Codec, normale Imports und gewöhnliche Workspace-Manifestleser bleiben auf ihren bestehenden Wegen. Das Repository erhält seinen bisherigen `Publication`-Wert. Linkleser, Nachweisbildung, Sortierung, Kanonisierung und Veröffentlichung sind im Raster je Aufrufstelle geführt.

| Nr. | Zusage | Geplanter Fänger |
|---|---|---|
| L1 | Deklarierte Referenzbedingung schließt die Navigation aus | V2-EDMX mit direktem Kind, fremdem Namespace, falscher Stelle, mehreren/lückenhaften Elementen, Alias, geerbter Navigation und beiden Richtungen. V4-Regression und Binden des optionalen Lesers abdecken. |
| L2 | Linkseite liefert Rohbefund und bestehende Schlüssel | Codec-Fälle nach §6 mit Portgrenze, Kontext, Körperform, Einzel/Sammlung, abweichender Modellbindung und zusammengesetzten kanonischen Schlüsseln. |
| L3 | Gewöhnliche Beobachtung bleibt von der Linkspur getrennt | Gleiche Session mit und ohne Linkantworten vergleichen. Zusätzliche eingebettete Entity ändert weder Payload noch gewöhnlichen Beleg oder Coverage. |
| L4 | Start, Fortschritt, Abschluss und Abbruch der Kette | Rein aufgezeichnete Start- und Folgeseiten mit zwei späteren Treffern: der erste ungeeignete gewinnt den Rang. Fehlender, ungültiger, redigierter oder geschleifter Link lässt die bereits gelesenen positiven Befunde bestehen. |
| L5 | Endpunkte und Kenntnisstand | Quell-/Ziel-Key, Set, Richtung, Typ, fehlendes oder vollständiges Mitglied und vollständige bzw. vorläufige Kette kreuzen. Vollständig leer, teilweise leer und unbekannt jeweils mit null Schlüsseln im Manifest prüfen. |
| L6 | Konflikt vor Veröffentlichung | Je Klasse aus `SPEC-127` Nr. 19 f beide Reihenfolgen ausführen. Regulären Payload-Konflikt gegen Linkkonflikt führen. Fakes zählen `Begin`, `Publish` und `SetMetadata`. |
| L7 | Gültigkeit und Kanonform der Ablage | Bytegleiches Manifest bei gleicher Evidenz, Permutation von Zielen und gleichen Beobachtungen. Separater Beleg je Baseline und Metadaten-Hash, altes Manifest ohne Glied, neues Manifest mit bestehendem Workspace-Leser. |
| L8 | Kontext, I/O und Wiederholung | Haltepunkt vor jedem beobachtbaren Portschritt, mit Fehler `Blobs.Open`, Reader, `Commit`, `Publish` und `SetMetadata`. Zählt Abschluss des Stroms und liest bestätigte Baseline und Altbestand zurück. |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): die beiden Voraussetzungen der [Welle](../welle-odata-v2-iam.md#2-trigger-welle-startet) und [`slice-v2-linknachweis-modell`](../in-progress/slice-v2-linknachweis-modell.md) liegen in `done/`. Der Vertrag `SPEC-127` Nr. 19 und `SPEC-171` Nr. 6 samt Raster liegt auf `main`. Der Planner setzt die Größenmarke nach `SPEC-128` Nr. 1 vor dem Code. Der Baseline-Import verwendet die vorhandenen `NavigationBinding`, Schlüssel und Publikations-Ports. Die gemeinsame Beziehungsauflösung im Mock wird erst vom Nachfolger gebraucht.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` bei einer Schnittfrage nach `SPEC-128`. Die vorab zu prüfende Teilgrenze ist der optionale Linkseitenleser mit seiner Metadateninformation.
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

| Operation | Fehlend oder leer | Fremd oder unbekannt | Abbruch oder widersprüchlich | Wiederholung | Fänger |
|---|---|---|---|---|---|
| Navigation zum Modell binden | Ohne gültige Bindung kein Befund. Fehlende deklarierte Bedingung erlaubt die Prüfung (`SPEC-127` Nr. 19 d und `SPEC-171` Nr. 6) | Falscher Namensraum oder falsche Stelle der Bedingung nach `SPEC-171` Nr. 6. Fremdes Ziel-Set nach `SPEC-127` Nr. 19 d | Doppelte Deklaration bleibt deklariert. Mehrdeutiges Binding ungeeignet (`SPEC-171` Nr. 6, `SPEC-127` Nr. 19 d) | Weitergabe für geerbte und entgegengesetzte Richtung nach `SPEC-171` Nr. 6 | L1 |
| Antwort lesen | Fehlend, `__deferred`, redigiert, `null` oder `results:[]` nach `SPEC-127` Nr. 19 e und k | Fehlerhafte Form, nicht lesbare oder redigierte Schlüssel nach `SPEC-127` Nr. 19 d und k | Unbrauchbarer Body, fehlerhafter Fortsetzungsbefund, überschrittene Readergrenze, Kontext und I/O nach `SPEC-127` Nr. 19 c, g, j und k | Gleiche Eingabe und Modell nach `SPEC-126` Nr. 1 und `SPEC-127` Nr. 19 j | L2, L8 |
| Linklauf auswerten | Fehlender Start, fehlender späterer Treffer und Ende ohne Folgelink nach `SPEC-127` Nr. 19 b und c | Fremder Root, Quell-Set, ungeeignete Parameter, abweichende Expand-Namen, falsche Zielidentität nach `SPEC-127` Nr. 19 b bis d | Redigierter Link, Schleife, Zählwiderspruch, unlesbare Seite, fremdes Ziel und Verschiebung zwischen Teilnehmern gemäß `SPEC-127` Nr. 19 c bis f | Identische Mengen und Mehrfachbeobachtung nach `SPEC-127` Nr. 19 f | L3 bis L6 |
| Baseline veröffentlichen | Ohne Befund kein Glied. Leere belegte Menge und leere teilweise beobachtete Menge behalten Status (`SPEC-127` Nr. 19 h) | Bindung an Baseline, Service, Metadaten-Hash und Quell-Session, keine Ableitung aus Altbestand (`SPEC-127` Nr. 19 h und i) | Vor `Publish` und nach bestätigtem `Publish` je Abbruchfenster gemäß `SPEC-127` Nr. 2, 15 und 19 g | Wiederholte ID und neue Identität nach `SPEC-127` Nr. 5 und 19 i | L7, L8 |

| Zusammentreffen oder Modus | Fänger |
|---|---|
| Gewöhnlicher Payload-Konflikt neben zwei widersprechenden Linkspuren | L6 prüft zuerst den gewöhnlichen Fehlerort. |
| Konflikt der vollständigen Menge, neue positive Beobachtung dagegen oder zwei einzelne Ziele | L6 prüft je Paar beide Reihenfolgen. Positivfall: vorläufige Teilmenge passt zum vollständigen Nachweis. |
| Teilweise ohne Paar, belegt leer, keinerlei Beobachtung | L5 und L7 prüfen je direkte Einzel- und Sammlungsform. |
| V2-Linkspur, V2 ohne Linkspur, V4 | L1, L3 und L7 prüfen Auswahl der Ports und des Manifestglieds. |
| Kontextfehler neben Daten- oder Ablagefehler, vor und nach bestätigtem `Publish` | L8 führt jede Aufrufstelle und prüft das Ausbleiben späterer Aufrufe bzw. den Erhalt der bestätigten Baseline. |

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

**Vorgelagert — offene Beobachtungen sichten:** Der Planner prüft die vorhandenen Einträge zu Manifesten und Referenzbedingungen beim Start.

Alle berührten Sub-Areas sind Greenfield.
