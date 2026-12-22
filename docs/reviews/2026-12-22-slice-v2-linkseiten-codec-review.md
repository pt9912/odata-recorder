# Review-Report: slice-v2-linkseiten-codec — 2026-12-22

**Review-Art:** Code — Diff gegen Slice-Plan, kanonische Verträge und Konventionen.

**Gegenstand:** `slice-v2-linkseiten-codec`, `537f4f1d..2ebca3b1`, geprüfter HEAD `2ebca3b1f901b3693a023ad642a9b10c69ba1ac3`. Produkt und Plan `cc3a98d6`, Vertragsstand vor Code `91bd3756`, G5-Plan-Nachtrag `2a3709eb`.

**Skill:** `.harness/skills/reviewer.md` @ `c3741274` · <!-- d-check:ignore (Adopter-spezifischer Skill-Pfad, existiert im Ziel-Repo ggf. nicht) -->
**Modell:** GPT-6 · **Datum:** 2026-12-22

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext** (die Verträge, gegen die geprüft wurde — ohne
diese Liste ist der Lauf nicht reproduzierbar):

- `slice-v2-linkseiten-codec` §1, §3, §4, §6 und Empfänger `slice-v2-linknachweis-baseline` §1, §2, §6.
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (a–d), `SPEC-127` Nr. 19 c/d/j/k, `SPEC-171` Nr. 1/3/4/6/8, `SPEC-172` Nr. 1–5 und 9 c/e, `SPEC-126` Nr. 1–5 und 11–14, `SPEC-264` Nr. 3 a, `SPEC-175` Nr. 4.
- `LH-FA-17.g`, `LH-FA-18`, `LH-FA-11`, `LH-RB-01` und `LH-FA-17.f` zum UTC-Schlüsselvertrag.
- `AGENTS.md` §3 und §6, `harness/README.md`, `SPEC-128` Nr. 1 und 4, `v6.18.1` · `regelwerk/modul-08-agentenrollen.md` §Rollen-Regeln und `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.
- Vorherige Review-Befunde `2026-11-01-slice-v2-metadaten-review`, `2026-11-05-slice-v2-payload-lesen-review`, `2026-12-01-slice-v2-faenger-review` und `2026-12-22-slice-v2-datetimeoffset` (Fänger der Typvererbung, Grammatikklassen, Zeitgrenzen und Fehlerpaare).
- Vorliegende Implementer-Evidenz, 93 Mutationsdiagnosen aus §3 des Plans, Paket-Nullproben und Stempel von `make gates` am geprüften HEAD.

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | R1 sagt die Abweisung jedes bytegleich wiederholten Descriptor-Namens vor dem Lesen zu, der Fänger führt Doppelungen allein bei zwei Listeneinträgen. Der Vergleich nur mit dem Vorgänger bleibt in allen `TestLinkseite*` grün und liefert bei `Viele, Ein, Viele` eine erfolgreiche Seite nach zwei Reads statt `ErrUngueltig`, Nullwert und null Reads. | `AGENTS.md` §3.15, `SPEC-127` Nr. 19 j | `src/adapters/driven/odata/jsoncodecv2/linkseite_test.go` · `navs[i].Name = navs[1-i].Name`, Produkt `linkseite.go` · `gesehen[n.Name] = true` | ja — `make test` mit Fänger für die Positions- und Abstandsachsen, Probe `TestReviewR1NichtBenachbarteDescriptoren` rot | Fänger schmaler als Zusage, Menge unbeschränkt oder ohne Achsenliste |
| F-2 | MEDIUM | R1/R4 prüfen mehrere gültige Descriptoren ausschließlich mit demselben Ziel-Set und Zieltyp, sodass nach korrekter Bindungsprüfung die Verwendung des ersten Ziel-Deuters für sämtliche weiteren Navigationen grün bleibt. Mit einer Einzel- und einer Sammlungsnavigation auf zwei tatsächlich getrennte Sets (String- und Int32-Schlüssel) geht das jeweils zweite, gültige Ziel verloren und sein Befund wird `partial`. | `AGENTS.md` §3.15, `SPEC-127` Nr. 19 d/j/k, `SPEC-264` Nr. 3 a | `src/adapters/driven/odata/jsoncodecv2/linkseite_test.go` · `Target: "C/Ziele"` und `Target: "D/Ziele"` innerhalb `linkModell`, Produkt `linkseite.go` · `out = append(out, gebundeneLinknavigation{Linknavigation: n, ziel: ziel})` | ja — `make test` mit verschieden gebundenen Ziel-Decodern, Probe `TestReviewR4ZielmengeProDescriptor` rot | Fänger führt nur eine Form der Eingabe |
| F-3 | MEDIUM | R6 führt eingebettetes `results` fremden Typs zusammen mit einem zusätzlichen `Id`, das die Hülle unabhängig davon vorläufig macht. Entfernen der Array-Typprüfung bleibt in `TestLinkseite*` grün und liefert für `{"results":null}` und andere einzeln falsch geformte `results` fälschlich `complete` mit leerer Zielmenge, bei Objektform können sogar dessen Member-Werte zu Zielen werden. | `AGENTS.md` §3.15 und §3.16, `SPEC-127` Nr. 19 k Sammlungs-Navigation, `LH-FA-11` | `src/adapters/driven/odata/jsoncodecv2/linkseite_test.go` · `func TestLinkseiteKenntnisstand(t *testing.T) {`, Produkt `linkseite.go` · `results == nil` und `results.art != artArray` in `linkSammlung` | ja — `make test` mit isolierten Hüllenformen, Probe `TestReviewR6ReinesFalschesResults` rot | Paar von Ursachen ohne Fänger |
| F-4 | MEDIUM | R7 führt wiederholte Zielschlüssel beim Anzahlabgleich ausschließlich mit gleicher Typangabe (beide ohne `__metadata.type`), sodass die Mutation, den expliziten Typ in den Zählschlüssel aufzunehmen, grün bleibt. Bei zwei lesbaren Darstellungen des kanonisch gleichen Schlüssels mit unterschiedlicher expliziter Typangabe und `__count=1` ergibt sie entgegen Vertrag `partial`, obwohl beide Ziele erhalten bleiben. | `AGENTS.md` §3.15, `SPEC-127` Nr. 19 k Identität und Sammlungs-Navigation, `SPEC-172` Nr. 5 und 9 c | `src/adapters/driven/odata/jsoncodecv2/linkseite_test.go` · `func TestLinkseiteSammlungsbefunde(t *testing.T) {`, Produkt `linkseite.go` · `gesehen[z.Schluessel] = struct{}{}` | ja — `make test` mit kanonisch gleichen Schlüsseln in verschieden typisierten Zielobjekten, Probe `TestReviewR7TypNichtTeilDerZahlidentitaet` rot | Fänger führt nur eine Form der Eingabe |

## Prüfprotokoll und Prüfgrenzen

**Prüfgegenstand.** Die unabhängige Probe stammt aus `git archive` des geprüften HEAD (SHA-256 `f8b024c1838e169ff551f7b6428626e5c2e607f9032e50652ad27d02ad15c4c5`); Quellbaum und Tests wurden per Tar in einen Scratch-Container übertragen. Das lokal gebaute, unveränderlich adressierte Image war `sha256:8913e34025c595515cd85b338b5e06d8f003dc6772bf6e481f608887ae0767cf` aus der digest-gepinnten Stufe `race`; Docker netzlos, 4 CPU, 4 GiB RAM, kein Swap und kein Mount, Rechner-Sperre und begrenzter systemd-Scope nach `harness/README.md`. `go test` lief mit `-p 1`, `-trimpath`, `-buildvcs=false`, `-count=1` und `GOMAXPROCS=4`. Je Mutation Originaldatei sichern, genau eine Änderung einsetzen, bestehende Fänger in einem Prozess, benannte Eigenprobe in einem weiteren Prozess; danach Originaldatei zurück. Kein Produkt- oder Doku-Eingriff während des Reviews.

| Mutation | Bestehende Fänger | Eigenprobe und Ursache |
|---|---|---|
| F-1 `R1-adjacent-only`: Menge der gesehenen Namen durch vorherigen Namen ersetzt. | `TestLinkseite*` grün (Exit 0) | `TestReviewR1NichtBenachbarteDescriptoren` rot (Exit 1): sowohl `Viele, Ein, Viele` als auch die umgekehrte Namensfolge liefern Erfolg und zwei Reads. |
| F-2 `R4-first-target`: Bindungen wie im Original prüfen; nach dem ersten Eintrag für das Lesen `out[0].ziel` verwenden. | `TestLinkseite*` grün (Exit 0) | `TestReviewR4ZielmengeProDescriptor` rot (Exit 1): der zweite Befund hat bei beiden Descriptor-Reihenfolgen und beiden Zuordnungen von Kardinalität zu Zieltyp keine Ziele; erwartet `complete` mit Schlüssel `21` bzw. `'abc'`. |
| F-3 `R6-results-type`: Prüfung `results.art != artArray` aus der frühen Formprüfung entfernt. | `TestLinkseite*` grün (Exit 0) | `TestReviewR6ReinesFalschesResults` rot (Exit 1): `null`, beide Wahrheitswerte, Zahlen, Strings und leere Objektform ergeben `complete` statt `partial`; fremde Objektform mit Entity als Member-Wert ergibt ein irrtümliches Ziel. |
| F-4 `R7-type-in-count`: Schlüssel des Zählers ergänzt um Trennzeichen und `Linkziel.Typ`. | `TestLinkseite*` grün (Exit 0) | `TestReviewR7TypNichtTeilDerZahlidentitaet` rot (Exit 1): unveränderte Zielmenge und Lesefolge, aber `partial` statt `complete` (beispielsweise `12.5` und `"125e-1"`, zweite Entity mit `Ns.Kind`, Anzahl 1). |
| `M1-name-guard`: Constraint-Marker nur bei fehlendem/leeren `Name`-Attribut. | `TestLinkbedingung*` und `TestVertrag` gemeinsam rot (Exit 1), `TestVertrag/G5_nie_als_unterstützt`: Modell weicht bei `ReferentialConstraint` vom erwarteten Modell ab. | `TestReviewM1ConstraintMitName` rot (Exit 1): Basis, Kind und Enkel tragen Marker falsch. M1-Fänger einschließlich G5 wirksam. |
| `Kontrolle-count-zero`: eingebettete Anzahl nur mit 0 statt mit verschiedenen Schlüsseln vergleichen. | `TestLinkseiteSammlungsbefunde` rot (Exit 1): falsch vollständige Menge bei count 0, falsch vorläufig bei count 2. | `TestReviewR7TypNichtTeilDerZahlidentitaet` rot (Exit 1): gleichartige Teilbefundabweichung bei count 1. |
| `Kontrolle-marker-fremd`: EDM-Namensraumprüfung beim Constraint-Marker entfernt. | `TestLinkbedingungDeklaration` rot (Exit 1) bei Constraint im EDMX-Namensraum: Marker trotz fremdem Kind wahr. | `TestReviewM1ConstraintMitName` grün (Exit 0); diese Zusatzprobe führt absichtlich nur unterstützte Kind-Namensräume. |

**Nullprobe und Messung.** Beide Pakete mit `TestReview*` am unveränderten Stand grün (je 0,004 s). Die zusätzlichen Proben prüfen auch Pointer-Escapes und Rang mehrerer fremder Hüllenmitglieder (`TestReviewR3PointerUndRang`) sowie unterscheidbare verwendbare Quellnachbarn und gleichzeitig unbekannte und konkrete Navigation einer unlesbaren Quelle (`TestReviewR9NachbarnUnterscheidbar`). Die vier Befund-Mutationen sind je einmal in der Bestandssuite grün und je einmal mit der Eigenprobe wegen der jeweils beobachteten Vertragsverletzung rot. Messender: Reviewer. Kein Laufzeitvergleich; die Ein-Minuten-Hostlast lag bei den Befund-Mutationen vor und nach den Prozessen zwischen 30,51 und 33,72. Die Lastwerte gehören zu diesem Lauf. Der Reviewer-Lauflog hat SHA-256 `f4a75b42b1e0ee2dd722c412a5f419b6519ceba8a7917d347d5666085223d300`; die 14 Einzelprotokolle und die Nullprobe wurden aus dem Container kopiert. Die unabhängigen Proben `linkreview_test.go` und `markerreview_test.go` wurden auf Rohbytes gegengelesen (`LC_ALL=C grep -P`); keine rohen Nicht-ASCII-Bytes oder literalen Unicode-Escape-Folgen. Auch der Report wurde auf BOM, NBSP und literale Unicode-Escape-Folgen gegengelesen. Der Implementer-Mutationslog trägt SHA-256 `a9bb16107e5661babbd3f3568591910f508da95dabc9840f1c2f26f1eebf5346`. Seine Ringmutation endet mit Timeout und `typAbgeleitet` im Stack, der übrige Nachweis nennt den jeweils roten Test. Die neuen Befund-Mutationen sind davon verschieden.

**Klassen der Fänger-Lücken.** Die konkreten Mutationen belegen die Differenz zwischen Vertragsmenge und gefahrenen Fällen. Die Klasse für F-1 sind beliebige zwei Positionen `i < j` mit bytegleichem Namen in einer übergebenen Descriptor-Liste (Achsen: Listenlänge, Positionen, Abstand, Namensgleichheit und der statische Rang vor Kontext/Auflösung; der Port legt keine Längengrenze fest). Für den neuen Prüfweg ist Länge 3 mit Abstand 2 belegt; im bisherigen Plan fehlt ein akzeptiertes Negativ für die unbeschränkte Länge bzw. den Abstand. F-2 betrifft die Bindung und Verwendung des Ziel-Decoders **je** angefordertem Descriptor. Die Achsen sind Zuordnung von Quell-Set/Name/Binding-Pfad und Ziel-Set, Gleichheit/Verschiedenheit von Ziel-Sets und ihren effektiven Schlüsseltypen, direkter/abgeleiteter Zieltyp, Position im Satz sowie Einzel-/Sammlungskardinalität. Die unabhängige Probe führt zwei verschiedene reale Ziel-Sets, beide Zuordnungen von Int32 und String und beide Reihenfolgen; der Bestand deckt auch die getrennten Fehler bei Bindungsprüfung und Zieltyp ab. Die Menge aller möglichen Sätze und Schlüsseltyp-Kombinationen bleibt unbeschränkt.

F-3 betrifft das vollständige Raster der Form des eingebetteten `results` (fehlend, `null`, Boolean, Zahl, String, Objekt, gültiges Array), innerhalb einer konkreten Sammlung, unabhängig von zusätzlichen Hüllenverstößen. Die neue Probe führt die fremden Typformen ohne Zusatzglied, mit leeren bzw. befüllten Objektwerten; reine unbekannte Navigation, fehlendes `results` und leeres gültiges Array haben bereits verschiedene Bestandsfälle. F-4 betrifft die Äquivalenzklassen der kanonischen Zielschlüssel in einem Set (gleich/verschieden; Einzelschlüssel/Verbundschlüssel; unterschiedliche zulässige Schreibweisen; Typ nicht genannt, Set-Typ, abgeleiteter Typ; Position und Abstand gleichschlüssiger Elemente, Zahl der verschiedenen Schlüssel im Verhältnis zu `__count`). Der Zähler zählt den kanonischen Schlüssel gemäß `SPEC-172` Nr. 5/9 c und `SPEC-127` Nr. 19 k, unabhängig von explizitem Typ; der Typ dient dem späteren Bestandsabgleich. Die eigene Probe kreuzt unterschiedliche Angabepaare aus fehlend/`Ns.Kind`/`Ns.Enkel`, beide Ordnungen, Einzel- und Verbundschlüssel sowie Decimal- und DateTimeOffset-Schreibweisen zum jeweils gleichen Wert. Bestandsproben prüfen bereits verschiedene Schlüsselmengen, den Vergleich zu kleinerer/größerer Anzahl und die Lesefolge der Ziele. Die empirische Aussage der Eigenprobe reicht bei unbeschränkten Werte- und Positionsmengen allein bis zu den eben benannten Klassenvertretern. Die Mechanismen der gemeinsamen Schlüssel- und Stromgrammatik werden zusätzlich durch die bestehenden Paketproben geprüft, deren Prüfgrenzen in ihren Verträgen und Plänen stehen. Die eigene Probe ist Evidenz der Klassenlücke, kein Beleg dafür, dass die ganze Klasse bereits als Fänger im Slice vorliegt.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driven/odata/csdlv2/` | Geprüft, ohne Befund. Die drei unterstützten EDM-Namensräume, Direktheit, opake Unterbäume, mehrere Deklarationen, aufgelöste Assoziation statt Rollenpaar, beide Richtungen, Alias und Vererbung sind im Code und den Fängern nachvollziehbar. Der neue Marker liest die aufgelöste `rawAssoc` erst nach erfolgreicher Auflösung. M1-Gegenprobe einschließlich G5 war rot. |
| `src/adapters/driven/odata/jsoncodecv2/` | Geprüft. F-1 bis F-4 betreffen Fänger, kein Korrektheitsfehler am unveränderten HEAD in den eigenen Proben. Ohne weiteren Befund zu Kontext-/I/O-Rang, Grenzen, doppelten Namen einschließlich ignorierter Mitglieder, strikter Wurzel, `d`- und `results`-Rang, Quellposition, unbekannt gegenüber vorläufig/vollständig, unabhängiger oberster Anzahl/Fortsetzung, expliziter Typprüfung und Wiederverwendung des UTC-Schlüssels. |
| `src/hexagon/model/` | Geprüft, ohne Befund. Neue Modellwerte und Marker sind versionsneutral; Modellkopien führen `NavigationProperty` vollständig; Ergebnislisten werden pro Aufruf gebildet. Keine Änderung der Baseline-Publikation, Blob-Bytes und `MetadataHash`. |
| `src/hexagon/ports/outbound/` | Geprüft, ohne Befund. Optionaler Port und Satzfeld sind neutral; Nullwert bleibt möglich. Die Root-Bindung und Auswertung durch den Import weist der Plan dem empfangenden Slice zu. |
| `src/hexagon/ports/outbound/outboundtest/` | Geprüft, ohne Befund. G5 erwartet den Marker ausschließlich an `Ns.T/N`, vergleicht übrige Typen/Properties/Sets/Bindings/Namensräume mit dem bisherigen Basismodell und prüft den erhaltenen Fund. Alle übrigen Konstrukte behalten ihre Modellgleichheit. |
| `spec/spezifikation.md` und Planung | Geprüft, ohne weiteren Befund. Vertrag vor Code, Orte für Randformen; die unabhängigen Befunde betreffen die in §3/§6 benannten Fänger und verlangen deren Nachzug. Empfänger nimmt leeren Quellschlüssel, unabhängigen Anzahlbefund, Marker und optionalen Port in §1 und Lieferziel an. Architektur und Accepted-ADR unverändert; V4-Adapter bleiben unverändert. |
| Harness/Sensors | Geprüft, ohne Befund. Gate-Stempel HEAD `2ebca3b1f901b3693a023ad642a9b10c69ba1ac3`, Diff-SHA `87fd9a58d62e28373203f10337250e7d8b140b2fb6afe3b62daaa48a8ea05970`; vollständiger `make gates`-Lauf des Implementers Exit 0. Größenmarke laut eigenem `git diff --numstat` über 14 Messpfade 1526 Einfügungen plus 59 Löschungen = 1585 bei 1700 (456 Produktcode, 1129 Testzeilen). Keine Gate-Lockerung oder Suppression. Der Reviewer hat die vollständige Gate-Kette nicht erneut ausgeführt; das Doku-Gate für diesen Report folgt nach seiner Übernahme ins Repo. |

## Summary

| Kategorie | Anzahl |
|---|---:|
| HIGH | 0 |
| MEDIUM | 4 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Fänger schmaler als Zusage, Menge unbeschränkt oder ohne Achsenliste · Fänger führt nur eine Form der Eingabe (2) · Paar von Ursachen ohne Fänger

## Verdikt

**Merge-blockierend:** ja — vier MEDIUM-Fänger-Lücken in den Klassen der neuen Zusagen.

**Übergabe:** F-1 bis F-4 gehen an den Implementer (Rückkante Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell, dieses Verdikt). Die DoD-/Spec-Konformität prüft der unabhängige Verifier separat nach Modul 11.
