# Slice slice-v2-linknachweis-modell: Beobachtete V2-Verknüpfungen zu einem Nachweis zusammenführen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Teil des Baseline-Linknachweises.

**Bezug:** `LH-FA-17`, `LH-FA-18`, `LH-FA-11`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md).

**Berührte Spec-Stellen:** `SPEC-127` Nr. 19 e bis h und l (Kenntnisstand, Reducer und Konflikt); Nr. 10 h und 17 (Fehler); `SPEC-105` Nr. 8. Der Verweis zeigt **aufwärts**.

**Verantwortlich:** pt9912 (Zweig slice-v2-linknachweis-modell)

**Autor:** pt9912. **Datum:** 2026-12-16.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** `model.Linknachweise` übernimmt je Aufruf eine normalisierte Beobachtung und liefert geordnete, eigenständige Linknachweise. Ein gültiger Konflikt nennt den ersten widersprechenden Beleg in Aufruffolge und den Beleg des aktuellen Mitglieds. Eine abgelehnte Beobachtung lässt die Nachweise und die Bindungen der Belegseiten bestehen. Ausbleibende Beobachtung, `LinkPartial` bei offener Zielmenge und `LinkComplete` bei vollständiger Zielmenge bleiben auch ohne Ziele unterscheidbar.

**Übernimmt** von [`slice-v2-linknachweis-baseline`](../open/slice-v2-linknachweis-baseline.md) das Zusammenführen, den Konflikt einschließlich seiner Belegkennung und die kanonische logische Ergebnisreihenfolge (`SPEC-127` Nr. 19 f, g, h und l).

**Ausdrücklich NICHT in diesem Slice** — die Auswahl der aufgezeichneten Antworten, Schlüsselabgleich, die Folgekette, das Schreiben des Manifestglieds und die Veröffentlichung bleiben bei [`slice-v2-linknachweis-baseline`](../open/slice-v2-linknachweis-baseline.md), das das Modellergebnis konsumiert.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst — die
Gate-Läufe und die fünf Closure-Pflichten darunter zählen nicht mit.

- [ ] Normalisierte Beobachtungen liefern den vereinbarten Zustand und die konfliktfreie Zusammenführung. Konflikte liefern den ersten widersprechenden Beleg und den aktuellen Beleg.
- [ ] Der Modellvertrag behandelt Programmfehler, Wiederholung, Reihenfolge und die Eigenständigkeit der Ergebnisdaten gemäß `SPEC-127` Nr. 19 l.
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
| `src/hexagon/model/linknachweis.go`, `src/hexagon/model/konflikt.go` | neu / update | Operation, Ausgabe und Konfliktursache aus `SPEC-127` Nr. 19 l |
| `src/hexagon/model/linknachweis_test.go` | neu / update | Fänger für `LH-FA-17` g und `LH-FA-18` (Herkunft und Konflikt), einschließlich Randformen und Konfliktform |

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| B1 | Gerichtete Identität ist das Byte-Tripel Quell-Set, Quellschlüssel, Navigation. Ziel-Set und Kardinalität sind Bindungswerte. | `TestLinkIdentitaet` führt 108 geordnete Kombinationen aus sechs Byteformen und drei Achsen, darunter exakte Gleichheit. `TestLinkRichtung` beobachtet beide Richtungen getrennt. | Je Identitätsachse auslassen oder Rückbeziehung ergänzen. | andere |
| B2 | Ausbleibender Befund, Teilbeleg ohne Ziele und vollständige Leere bleiben unterscheidbar. Leerer Reducer und leere Zielmengen liefern eigenständige, nicht-nil leere Listen. | `TestLinkLeere` führt die leere Ansicht und beide Zustände mit je nil und leeren Zielen. | Leeren Eintrag verwerfen, ausbleibende Beobachtung materialisieren oder nil ausgeben. | andere |
| B3 | Teilbelege vereinigen positive Ziele setweise. | `TestLinkMengen` erzeugt Teilbelege aus drei möglichen Zielen. Alle positiven Schlüssel werden innerhalb einer Beobachtung doppelt geführt. | Letzte Liste übernehmen oder Duplikate zählen. | andere |
| B4 | Gleiche vollständige Mengen und kompatible Teilbelege bestätigen den vollständigen Status. | `TestLinkMengen` enthält permutierte gleiche vollständige Mengen, Teilmengen und leere Teilmengen in beiden Aufruffolgen. Die Belege beider Beobachtungen gehören zum erwarteten Ergebnis. | Reihenfolge bei Mengengleichheit verlangen, den Status überschreiben oder gleiche bestätigende Beobachtung verwerfen. | andere |
| B5 | Widersprüchliche vollständige Mengen und ein positives Ziel außerhalb einer abgeschlossenen Menge sind Konflikte. | `TestLinkMengen` führt beide Aufruffolgen über alle 320 geordneten Kombinationen aus Kenntnisstand, endlicher Teilmenge und Einzel-/Sammlungsbindung. Das Bitorakel ermittelt Gleichheit, Teilmenge, Vereinigung und Widerspruch. | Letzte Menge gewinnen lassen, widersprüchliche Mengen vereinigen oder vollständige Leere als ausbleibend behandeln. | andere |
| B6 | Einzelrelation hat über Teilbelege hinweg höchstens einen unterschiedlichen Zielschlüssel. | `TestLinkMengen` prüft die Einzelbindung mit verschiedenen, gleichen und leeren Teilmengen. Für jede zulässige Teilmenge der Einzelbindung führt die Sammlungsbindung dieselbe Eingabefolge. | Kardinalitätsprüfung beim Zusammenführen auslassen oder allein Anzahl der Beobachtungen zählen. | andere |
| B7 | Einträge und Zielschlüssel stehen in Bytefolge, Belegseiten nur einmal in numerischer Sequenzfolge. | `TestLinkBelegfolge` mischt vier Identitäten, mehrere Ziele und Belegseiten in zwei Aufruffolgen. Enthalten sind Dubletten, wiederholte Vollbelege, ergänzende Teilbelege und die Sequenzen 2, 7, 10, 12 und 113. B1 führt die drei Identitätsachsen getrennt. | Je Ordnung entfernen, nach Kennung oder lexikalischer Sequenz sortieren, doppelte Seiten behalten oder vollständige Kette auf die aktuelle Seite kürzen. | andere |
| B8 | Konfliktform und früheste Kollisionsstelle folgen der Prüffolge. Fehler halten den vorigen Zustand und geben keine Datenwerte preis. | `TestLinkErsterKonflikt` prüft unterschiedliche Zielmengen, den ersten Vollbeleg, vollständige Leere und Einzelbindung bei nichtmonotoner Sequenz und führt die Mitgliedsseite getrennt von anderen Kettenseiten. Konfliktwerte, Sentinel und unveränderter Zustand sind Teil des Orakels. Ein gültiger Folgeaufruf belegt die unveränderten Provenienzindizes. | Neueste oder kleinste Seitenfolge als früheste Kollision wählen, Linkursache ersetzen, Wert ins Fehlerobjekt schreiben oder bei einem Konflikt Teile anwenden. | andere |
| B9 | Ungültige Repräsentation eines einzelnen Datensatzes endet als Programmfehler vor jedem fachlichen Vergleich. | `TestLinkUngueltigeZeichenketten` führt 105 Repräsentationen mit leerem Text und sechs ungültigen UTF-8-Formen an den Feld- und Listenpositionen. `TestLinkUngueltigeRepraesentation` prüft Status, Provenienz, Sequenzgrenzen, Mitgliedsseite und Einzelziel. Jede Form hat einen Argumentfehler-Fall. Bei erhaltener Quellidentität führt ein zusätzlicher Widerspruch zu einem bestehenden gültigen Befund denselben Vorgang durch den Rangtest. | Je Prüfung auslassen, Rang tauschen, irrtümlich Dublettenzahl prüfen oder vor Fehler den Datensatz anwenden. | andere |
| B10 | Gruppeninvarianten und Belegidentität gelten vor dem fachlichen Vergleich. | `TestLinkGlobaleBelegidentitaet` prüft Session und beide Zuordnungsrichtungen innerhalb einer Beobachtung in beiden Folgen sowie über verschiedene Beobachtungen mit gleichen und verschiedenen Quelltripeln. `TestLinkBindung` variiert Ziel-Set und Kardinalität einzeln und gemeinsam. Die Fehlerfälle erhalten den vorigen Zustand. | Vergleich nur innerhalb der aktuellen Liste, Zielbindung überschreiben oder vor Repräsentation fachlich vergleichen. | andere |
| B11 | Beobachten und Ausgabe besitzen keine Alias-Wirkung. | `TestLinkEigenstaendigeDaten` ändert beide Eingabelisten nach Erfolg und alle Ergebnisfelder und -listen nach Ausgabe. Zweite Ausgabe, erneute Abfrage und spätere gültige Beobachtung sind getrennte Beobachtungspunkte. Die Listen sind bei Annahme und bei Konflikt unverändert. | Eingabe direkt sortieren, Slice eines Arguments im Reducer behalten oder Ausgabeslice des Reducers zurückgeben. | andere |

Der Statusblock unterscheidet offene und vollständig belegte Zielmengen. Der Reducer hält je Richtung die erste Beobachtung jedes positiven Ziels und den ersten vollständigen Befund mit ihrem Aufrufrang. Bei einem Konflikt zählt der kleinste Aufrufrang der kollidierenden Belege. Die Sequenznummer bestimmt ausschließlich die Reihenfolge der Ausgabeprovenienz. Ein ungültiger oder widersprechender Aufruf wird vor dem Schreiben in die Ergebnis- und Belegindizes abgewiesen.

**Mutationsnachweis, Implementer, 2026-12-16.** Die unveränderten Modell-Fänger waren grün. 56 von 56 Mutationen wurden mit der vorgesehenen Ursache rot, je ein Prozess ohne Detektor. Ein-Minuten-Hostlast vor den einzelnen Prozessen 6,68 bis 8,80, danach 6,68 bis 8,80, gemessen durch den Implementer bei vier Container-CPUs. Der Lauf verwendet den Produktcode aus `6297d6df` und die nachgezogenen Fänger mit SHA-256 `ec4738161a9b90695841cd42214c61666b483d8cf401dd882cd92bedf28e41c5`. Das Gesamtprotokoll und die einzelnen Testausgaben liegen unter `/tmp/linknachweis-implementer/`. Die drei Modellquellen und dieser Plan wurden auf Rohbytes gegengelesen.

| Zusage | Mutation | Roter Fänger | Rot / Prozesse |
|---|---|---|---|
| B1 | Quell-Set, Quellschlüssel oder Navigation aus der Identität nehmen · Rückbeziehung materialisieren | `TestLinkIdentitaet` und `TestLinkRichtung` | 4/4 |
| B2 | Leere Ansicht oder leere Zielliste als nil liefern · leere Beobachtung verwerfen | `TestLinkLeere` | 3/3 |
| B3 | Vorige Zielmenge ersetzen · Ziele doppelt ausgeben | `TestLinkMengen` | 2/2 |
| B4 | Vollständigen Kenntnisstand durch Teilbeleg zurücksetzen · gleich große Vollwiederholung verwerfen | `TestLinkMengen` | 2/2 |
| B5 | Positives Ziel außerhalb einer geschlossenen Menge annehmen · positiven Teilbeleg bei Abschluss übergehen · geschlossene Leere öffnen | `TestLinkMengen` | 3/3 |
| B6 | Verschiedene Einzelziele annehmen · identisches Einzelziel abweisen | `TestLinkMengen` | 2/2 |
| B7 | Je Identitätsachse die Ordnung umkehren · Zielordnung umkehren · nach der Kennung statt nach Sequenz sortieren · Belege duplizieren · Kette auf das Mitglied kürzen | `TestLinkBelegfolge` | 7/7 |
| B8 | Ersten Ziel- oder Vollbeleg überschreiben · Prüfrang umkehren · Kettenseite statt Mitglied wählen · Ursache, Code oder Sentinel ändern · Schlüssel ausgeben · Konflikt anwenden | `TestLinkErsterKonflikt` | 9/9 |
| B9 | Leere Felder oder ungültiges UTF-8 durchlassen · fremden Status oder negative Sequenz annehmen · Mitgliedsseite oder Teilbeleggrenze auslassen · Einzelkardinalität entfernen oder Dubletten zählen · Konflikt vor Repräsentation liefern | `TestLinkUngueltigeZeichenketten` und `TestLinkUngueltigeRepraesentation` | 13/13 |
| B10 | Fremde Session in einer oder zwischen zwei Beobachtungen annehmen · nur einen Belegindex prüfen · je eine Zuordnungsrichtung freigeben · Ziel-Set oder Kardinalität neu binden | `TestLinkGlobaleBelegidentitaet` und `TestLinkBindung` | 8/8 |
| B11 | Ziel- oder Provenienz-Eingabe direkt sortieren · Ausgabeliste wiederverwenden | `TestLinkEigenstaendigeDaten` | 3/3 |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Der Trigger der [Welle](../welle-odata-v2-iam.md#2-trigger-welle-startet) ist eingetreten. Vertrag und Raster liegen auf `main`. Die Marke aus der Pfadliste wird vor dem ersten Code-Commit abgeschlossen.

**Größenmarke** (Planner, 2026-12-16, `SPEC-128` Nr. 1). Schätzung 1130, Marke 1600. Die Metrik ist die Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über seine Pfade, Tests eingeschlossen.

~~~groessenmarke
basis: 334b5f086f7413d05c9636f238b247e7d1416d9e
pfad: src/hexagon/model/linknachweis.go
pfad: src/hexagon/model/linknachweis_test.go
pfad: src/hexagon/model/konflikt.go
produktcode: 250
fakes: 0
schaetzung: 1130
marke: 1600
~~~

**Kollisionen:** Der Zeitwerte-Slice misst das gesamte Modellpaket. Die beiden Slices ändern getrennte Dateien. Vor dem Handoff prüft der Planner die Integrationsreihenfolge und die Zuordnung der gemessenen Zeilen. Der Baseline-Linknachweis-Importer konsumiert diesen Vertrag nach seiner Closure.

**Rückführungen**

- `in-progress` → `next` bei zu großem Umfang.
- `in-progress` → `open` bei einer Randform ohne Vertragsort.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die Fänger sind belegt, `make gates` ist grün, Review und Verifikation haben kein offenes HIGH oder MEDIUM, und §7 trägt den Lerneintrag.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

| Operation | Fehlend oder leer | Fremd oder unbekannt | Ungültig oder widersprüchlich | Abbruch | Wiederholung | Fänger |
|---|---|---|---|---|---|---|
| Modell füttern | Ausbleibendes Mitglied wird nicht übergeben, (e) und (l). Beide Formen der leeren Zielliste sind gültig. Leere Identität oder Provenienz nach (l) ungültig. | Die Statuswerte sind `LinkPartial` und `LinkComplete`. Unbekannt hat keinen Eingabestatus. Ein fremder Status oder von der zuerst angenommenen Session abweichende Session nach (l) ungültig. Fachliche Fremdheit am Aufrufer, (d). | Fehlender Hauptbeleg, Sequenzgrenzen, ungültige Bytes, Belegidentität, Bindungs- oder Kardinalitätswechsel nach (l). Inhaltlicher Widerspruch nach (f) und (g). | Modellargumentfehler oder Widerspruch lässt Nachweise und Belegindizes bestehen, (l). I/O und Kontext gelten nicht, Vorgang ist synchron und portfrei. Abbruch des Imports nach (g) beim Aufrufer. | Identische Beobachtungen und kompatible Teilbelege nach (f), stabile Ansicht nach (l). | B1–B6, B8–B11 |
| Einträge abfragen | Leerer Wert liefert eine nicht-nil leere Ausgabe, vorhandener Eintrag behält leere Zielliste, (l). | Gilt nicht, keine weiteren Argumente. | Gilt nicht, Ausgabe besteht aus angenommenen Beobachtungen. | Gilt nicht, die Abfrage hat weder I/O noch Fehlerpfad. | Byteordnung und unabhängige Ausgabe nach (h) und (l). | B1, B2, B7, B11 |

| Konkurrierende Verstöße oder Modi | Rang | Fänger |
|---|---|---|
| Repräsentationsfehler plus widersprechender Datenbefund derselben Beobachtung | Modellargumentfehler vor Datenkonflikt nach (l). Bei mehreren Repräsentationsfehlern gilt derselbe Sentinel ohne Datenwerte. Ein zusätzlich widersprechender Datenbefund derselben Identität ist im Fänger nur bei unverändertem gültigem Quelltripel möglich. | B9, B10 |
| Mehrere frühere fachliche Gegenbeobachtungen derselben Identität | Erste kollidierende frühere Beobachtung nach Prüffolge, (g) und (l). Der Fehler nennt die Seite des konkreten Mitglieds der Beobachtung. | B8 |
| Verschiedene Ziele bei Einzel und Sammlung | Einzel und Sammlung je für alle Fälle aus (f) und (l). | B5, B6, B9, B10 |

- **Zeitwertschlüssel** — **Ausgang:** entschieden (`SPEC-127` Nr. 19 l). Die vorgelagerte Schlüsselbildung liefert die kanonischen Zeichenketten. Im Modell gilt bytegleiche Identität.
- **Messung des Modellpakets** — **Ausgang:** offen, Planner. Die Modellpfade des Zeitwerte-Slice erfassen das ganze Paket. Die gemessenen Zweigstände und die bei der Integration hinzukommenden Zeilen werden getrennt belegt.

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

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist der Default `*` der Modus-Deklaration in `harness/conventions.md`.

**Vorgelagert — offene Beobachtungen sichten:** Das Register führt `BEO-REPO/randform-erst-im-review-entschieden` (54×) und `BEO-REPO/suite-ohne-generator-fuer-klassen-der-spezifikation` (7×). Beide Einträge haben einen Beleg des Baseline-Imports. §3 und §6 führen Argumentformen und Fänger vor dem Code.

Alle berührten Sub-Areas GF.
