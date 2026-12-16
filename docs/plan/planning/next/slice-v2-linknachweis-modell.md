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

**Berührte Spec-Stellen:** `SPEC-127` Nr. 19 e, f, g, h und l; Nr. 10 h und 17; `SPEC-105` Nr. 8. Der Verweis zeigt **aufwärts**.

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

**Ziel:** Das Modell führt normalisierte Beobachtungen einer gerichteten Navigation in Prüffolge zusammen und liefert den geordneten Linknachweis oder den Konflikt am ersten widersprechenden Befund. Unbekannte, teilweise und vollständig beobachtete Navigationen bleiben unterscheidbar.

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
| `src/hexagon/model/linknachweis_test.go` | neu / update | Fänger für `LH-FA-17` g und `LH-FA-18` c, einschließlich Randformen und Konfliktform |

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| B1 | Gerichtete Identität ist das Byte-Tripel Quell-Set, Quellschlüssel, Navigation. Ziel-Set und Kardinalität sind Bindungswerte. | Grundtupel, je Achse ein abweichender Wert, exakt gleiches Tripel und einzeln beobachtete Gegenrichtung. Gegenrichtung zunächst weglassen und fehlenden Eintrag prüfen. Byteverschiedene Varianten mit gleicher Schreibwirkung führen. | Je Identitätsachse auslassen oder Rückbeziehung ergänzen. | andere |
| B2 | Ausbleibender Befund, Teilbeleg ohne Ziele und vollständige Leere bleiben unterscheidbar. Leerer Reducer und leere Zielmengen liefern eigenständige, nicht-nil leere Listen. | Nullwert, leer initialisierter Reducer, Herkunft ohne Beobachtung und zwei Zustände mit je nil und leeren Zielen. Null Ziele erzeugen beim Vorliegen einer Beobachtung einen Eintrag. | Leeren Eintrag verwerfen, ausbleibende Beobachtung materialisieren oder nil ausgeben. | andere |
| B3 | Teilbelege vereinigen positive Ziele setweise. | Teilbelege in beiden Eingabefolgen mit disjunkten, gleichen und überlappenden Zielen. Wiederholte Schlüssel im selben Datensatz. | Letzte Liste übernehmen oder Duplikate zählen. | andere |
| B4 | Gleiche vollständige Mengen und kompatible Teilbelege bestätigen den vollständigen Status. | Permutierte vollständige Mengen, Teilmenge, Gleichheit und leere Teilmenge vor und nach vollständigem Befund. Kompatible Bestätigungen erhalten ihre Belege aus B7. | Reihenfolge bei Mengengleichheit verlangen, den Status überschreiben oder gleiche bestätigende Beobachtung verwerfen. | andere |
| B5 | Widersprüchliche vollständige Mengen und ein positives Ziel außerhalb einer abgeschlossenen Menge sind Konflikte. | Je Paar `complete × complete` und `complete × partial` beide Folgen mit disjunkter, überlappender, strikter Teil- und leerer Menge sowie Gleichheitsnachbar. Repräsentation jeweils gültig. | Letzte Menge gewinnen lassen, widersprüchliche Mengen vereinigen oder vollständige Leere als ausbleibend behandeln. | andere |
| B6 | Einzelrelation hat über Teilbelege hinweg höchstens einen unterschiedlichen Zielschlüssel. | Beide Folgen für gleiche und verschiedene Ziele bei `Einzel` bzw. `Sammlung`, einschließlich Teilbeleg ohne Ziel und Wiederholung desselben Ziels. | Kardinalitätsprüfung beim Zusammenführen auslassen oder allein Anzahl der Beobachtungen zählen. | andere |
| B7 | Einträge und Zielschlüssel stehen in Bytefolge, Belegseiten nur einmal in numerischer Sequenzfolge. | Je Achse aus B1 unabhängige Reihenfolge, Permutation der Ziele, Seiten 2/10, doppelte Belegseiten, gleiche Beobachtung mit neuer Provenienz, vollständige Kette mit mehreren Seiten und ergänzender Teilbeleg. Zweite gemischte Beobachtungsfolge gibt dasselbe Ergebnis. | Je Ordnung entfernen, nach Kennung oder lexikalischer Sequenz sortieren, doppelte Seiten behalten oder vollständige Kette auf die aktuelle Seite kürzen. | andere |
| B8 | Konfliktform und früheste Kollisionsstelle folgen der Prüffolge. Fehler halten den vorigen Zustand und geben keine Datenwerte preis. | Die Konfliktklassen B5/B6 haben je mehrere frühere Beobachtungen, darunter gültige harmlose und mindestens zwei kollidierende mit nichtmonotoner Hauptseiten-Sequenz. Gleiche Vollbelege wiederholen. Prüfe den Typ, Ursache, Code, beide Sentinel, Felder, exakte Beleg-Exchanges und Abwesenheit markierter Datenwerte, vorigen Zustand sowie frische gültige Folgeoperation. | Neueste oder kleinste Seitenfolge als früheste Kollision wählen, Linkursache ersetzen, Wert ins Fehlerobjekt schreiben oder bei einem Konflikt Teile anwenden. | andere |
| B9 | Ungültige Repräsentation eines einzelnen Datensatzes endet als Programmfehler vor jedem fachlichen Vergleich. | Gültige Grundbeobachtung und einzeln jede leere/ungültig UTF-8-kodierte Zeichenkettenposition, fehlender und fremder Status, nil/leere Provenienz, sequenz 0 und -1 neben 1, fehlende Hauptseite, weiterer Beleg bei `partial` und Einzelziel doppelt gleich bzw. verschieden. Je Manipulation eine gleichzeitig fachlich kollidierende Eingabe, unveränderter vorheriger Zustand, `ErrUngueltig` und kein `ErrKonflikt`. Für Bytefälle gemäß AGENTS §3.18. | Je Prüfung auslassen, Rang tauschen, irrtümlich Dublettenzahl prüfen oder vor Fehler den Datensatz anwenden. | andere |
| B10 | Gruppeninvarianten und Belegidentität gelten vor dem fachlichen Vergleich. | Fremde Session innerhalb eines Datensatzes und nach einem angenommenen Datensatz, gleiche Sequenz mit anderer Kennung und gleiche Kennung mit anderer Sequenz je innerhalb und über zwei Datensätze, gültige identische Wiederholung. Ziel-Set und Kardinalität je einzeln und gemeinsam am gleichen Quelltripel ändern und gegen Änderungen an einem anderen Tripel führen. Formfehler zusammen mit fachlichem Konflikt und ohne Zustandsänderung prüfen. | Vergleich nur innerhalb der aktuellen Liste, Zielbindung überschreiben oder vor Repräsentation fachlich vergleichen. | andere |
| B11 | Beobachten und Ausgabe besitzen keine Alias-Wirkung. | Listen aller Eingaben vor/nach Erfolg und Fehler bytegleich vergleichen. Nach erfolgreicher Übergabe Eingabeziele und -belege ändern. Kennungen der Ausgabe und alle enthaltenen Listen verändern, zweite Ausgabe unverändert prüfen. Die Ausgangswerte für Sortierung und Änderung sind verschieden. | Eingabe direkt sortieren, Slice eines Arguments im Reducer behalten oder Ausgabeslice des Reducers zurückgeben. | andere |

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
| Modell füttern | Ausbleibendes Mitglied wird nicht übergeben, (e) und (l). Beide Formen der leeren Zielliste sind gültig. Leere Identität oder Provenienz nach (l) ungültig. | Kein Status für unbekannt, ein fremder Status oder führende fremde Session nach (l) ungültig. Fachliche Fremdheit am Aufrufer, (d). | Fehlender Hauptbeleg, Sequenzgrenzen, ungültige Bytes, Belegidentität, Bindungs- oder Kardinalitätswechsel nach (l). Inhaltlicher Widerspruch nach (f) und (g). | Modellargumentfehler oder Widerspruch lässt Zustand bestehen, (l). I/O und Kontext gelten nicht, Vorgang ist synchron und portfrei. Abbruch des Imports nach (g) beim Aufrufer. | Identische Beobachtungen und kompatible Teilbelege nach (f), stabile Ansicht nach (l). | B1–B6, B8–B11 |
| Einträge abfragen | Leerer Wert liefert eine nicht-nil leere Ausgabe, vorhandener Eintrag behält leere Zielliste, (l). | Gilt nicht, keine weiteren Argumente. | Gilt nicht, Ausgabe besteht aus angenommenen Beobachtungen. | Gilt nicht, die Abfrage hat weder I/O noch Fehlerpfad. | Byteordnung und unabhängige Ausgabe nach (h) und (l). | B1, B2, B7, B11 |

| Konkurrierende Verstöße oder Modi | Rang | Fänger |
|---|---|---|
| Repräsentationsfehler plus widersprechender Datenbefund derselben Beobachtung | Modellargumentfehler vor Datenkonflikt nach (l). Bei mehreren Repräsentationsfehlern gilt derselbe Sentinel ohne Datenwerte. | B9, B10 |
| Mehrere frühere fachliche Gegenbeobachtungen derselben Identität | Erste kollidierende frühere Beobachtung nach Prüffolge, (g) und (l). | B8 |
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
