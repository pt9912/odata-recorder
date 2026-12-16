# Review-Report: slice-v2-filter-in — 2026-12-16

**Review-Art:** Code gegen Slice-Plan, Vertrag und Hard Rules.

**Gegenstand:** `slice-v2-filter-in`, `770489a5..86f18977`

**Skill:** `.harness/skills/reviewer.md` @ `c3741274` · <!-- d-check:ignore (Adopter-spezifischer Skill-Pfad, existiert im Ziel-Repo ggf. nicht) -->
**Modell:** GPT-6 · **Datum:** 2026-12-16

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

- `slice-v2-filter-in` (§1, §3, §4, §6), `AGENTS.md` (Hard Rules).
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) und die Vorgänger-Reviews zu Filterfunktionen, Filtermodell, Plus-Zeichen, V2-Fängern und V2-Filter.
- `LH-FA-17` Zusage i, `LH-FA-08`, `LH-QA-05` und `LH-RB-01`. Gelesen wurden insbesondere `SPEC-164` Nr. 2, 4, 6 und 7, `SPEC-165` Nr. 5 und 6, `SPEC-167` Nr. 3 f und 7, `SPEC-173` Nr. 3, 5 und 8 bis 10, `SPEC-174`, `SPEC-191` Nr. 2 und `SPEC-196` Nr. 1 und 4.
- Implementer-Belege aus `/tmp/odata-filter-mutation-*.log` und `/tmp/odata-filter-gates-systemd.log`. Der Handoff meldet `make gates` an `86f18977` mit Exit 0. Das Protokoll des älteren parallelen Laufs enthält den Fehler in `TestAbnahmeIsolation`; der serielle Lauf reproduziert ihn nicht.

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

<!-- Kein Fließtext, kein Lösungsvorschlag im Befund — je ein Finding pro
     Zeile, 1-2 Sätze. Absichtlich (noch) nicht gate-geprüft: d-check
     `structure` (`table.column[].cell-max-chars`) könnte die Spalten
     `Befund`/`Klasse` zellenlängen-prüfen, sobald genug reale Reports
     zeigen, welche Grenze die gelebte Praxis trägt — verfrüht gesetzt,
     bricht sie am ersten gründlichen Befund. -->

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die neue Klausel unterscheidet ein freies `not` bzw. den Aufrufanfang von einem unmittelbar vor dem Hochkomma stehenden Wortpräfix. `TestFlInWerte` führt `not` und Aufrufe mit Klammer, aber kein `not'x'` oder `ToLoWeR'x'` als Listenwert. Die Mutation liefert für beide Präfixe `filter` statt `literal_typ`, während das bestehende Leserpaket grün bleibt. | `SPEC-173` Nr. 10 c; `AGENTS.md` §3.10, §3.15 | `src/adapters/driven/odata/urlparserv2/fl_in_test.go` · `func TestFlInWerte` | ja, gezielter Leser-Test | Fänger führt nur eine Form der Eingabe |
| F-2 | MEDIUM | §6 führt keine Zusatztabelle für Fehlerpaare desselben `$filter`. `TestFlInReihenfolge` paart vier Fehlerklassen, lässt aber die in I11 ebenfalls zugesagte Literal-Länge aus: bei `null` vor einer Zeichenkette mit 513 Bytes muss `filter` gewinnen, in umgekehrter Reihenfolge `zu_lang`. Mit späterem Längenfehler als Gewinner bleibt das bestehende Leserpaket grün. | `SPEC-173` Nr. 10 c, f; `AGENTS.md` §3.15, §3.16 | `src/adapters/driven/odata/urlparserv2/fl_in_test.go` · `Menge 16 Paare × 2 Formen` | ja, gezielter Leser-Test | Paar von Ursachen ohne Fänger |
| F-3 | LOW | Das Handbuch erlaubt Leerraum hinter der Listenschließklammer ohne Einschränkung. Ein dekodierter Filter `Name in ('a')` mit einem abschließenden Leerzeichen liefert `wert` und damit HTTP 400, denn das Leerzeichen steht am Textende. | `SPEC-164` Nr. 2; `AGENTS.md` §3.11 | `docs/user/benutzerhandbuch.md` · „darf ein Leerzeichen stehen“ | ja, gezielter Leser-Test | Handbuch-Satz breiter als die Bedingung im Code |
| F-4 | LOW | Das Kapitel verspricht am Ende für einen V4-Dienst pauschal `ODR-E6001`. Im Mock gilt das für eine als nicht unterstützt erkannte Query. Record reicht die Anfrage an den Upstream weiter und Replay sucht die aufgezeichnete Antwort. | `SPEC-173` Nr. 10 g; `AGENTS.md` §3.11 | `docs/user/benutzerhandbuch.md` · „Ein Service der Version `4.0` liest `in` weiter nicht und antwortet `ODR-E6001`.“ | nein, Vergleich von Handbuch und Modi | Handbuch-Satz breiter als die Bedingung im Code |
| F-5 | LOW | §6 führt das vollständige Gate weiterhin als offen. Der Handoff für `86f18977` meldet den dort vorausgesetzten seriellen Lauf mit Ressourcenlimits grün. | `AGENTS.md` §3.7, §3.9 | `slice-v2-filter-in` §6 · „weiter offen bis zum seriellen Lauf mit Ressourcenlimits“ | nein, Handoff und Plan abgleichen | Planstand weicht vom Nachweis ab |

### Gegenproben

Im für den grünen Filter-Gate-Lauf gebauten Testimage `a6b9877eee72` liefen die drei gezielten Proben zuerst grün. Die Änderungen und Proben lagen ausschließlich im netzlosen Container. Das gesamte bestehende V2-Leserpaket blieb bei beiden Mutationen in je einem Prozess ohne Detektor grün:

- **F-1:** Die Mutation behandelte die Präfixe `not` und `tolower` vor dem Hochkomma als Kompatibilitätsursache `filter`. `TestReviewPraefix` wurde für beide Präfixe in beiden Listenformen mit `filter` statt `literal_typ` rot.
- **F-2:** Die Mutation ließ an einem folgenden Listenwert die Überlänge vor einem bereits gefundenen Fehler gewinnen. `TestReviewRang` wurde für beide Listenformen mit `zu_lang` statt `filter` rot, wenn `null` vor der überlangen Zeichenkette steht.
- **F-3:** `TestReviewRechterRand` bestätigte am Original `wert` für ein Leerzeichen am Textende hinter `)`.

## Negativbefunde

<!--
Eine Zeile pro betrachtetem Bereich. Ohne diesen Block ist "keine
Findings" nicht von "nicht geprüft" unterscheidbar (Modul 10
§Reviewer berichtet auch, was er nicht gefunden hat).
-->

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model` | geprüft, ohne Befund. Versionsneutraler Knoten, Property-Maske vor Listenwerten, Bereich und Literalklasse, Null-Semantik und alle drei Baumgänge. |
| `src/hexagon/services/mock` | geprüft, ohne Befund. Der Modell- und Masken-Fänger zu I9 prüfen unterschiedliche Zustände. Die Mutation an `FilterNamen` bleibt beim nur unbeobachteten Wert erwartungsgemäß grün und wird bei `redigiert` am Mock-Port rot. |
| `src/bootstrap` | geprüft, ohne Befund. Die V4-Isolation prüft beide Listenformen und beide Dienstwahlen. Die Nullprobe und die rote I12-Mutation stehen im gezielten Nachlauf. |
| `tests/integration` | geprüft, ohne Befund. I17 beobachtet dieselbe rohe Query am Upstream und in der Ablage sowie unterschiedliche Antworten beim Abspielen in umgekehrter Reihenfolge. |
| `tests/e2e` | geprüft, ohne Befund. Die neue Admin-Unterstufe führt die Varianten über das gebaute Binary aus. |
| `src/adapters/driven/odata/urlparserv2`, außerhalb F-1 und F-2 | geprüft, ohne weiteren Befund. Klammer- und Aufrufzustand, Listen- und Querygrenze, V2-Adapter und Gültigkeit vor der Dekodierung. |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 3 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Fänger führt nur eine Form der Eingabe · Paar von Ursachen ohne Fänger · Handbuch-Satz breiter als die Bedingung im Code · Planstand weicht vom Nachweis ab

<!--
Die Klassen-Zeile ist der Übergabepunkt in den Steering-Loop-ZÄHLER. Sie
wird bei der Slice-Closure (§7) ins Beobachtungs-Register eingetragen und
dort gezählt; bei 3x wird der Reviewer-Skill geschärft (Modul 10 §Pflege).

DIE KLASSEN-BEZEICHNUNG MUSS ÜBER LÄUFE HINWEG STABIL SEIN. Dieser Report
kennt das Register NICHT (er ist Lauf-Beleg) — die Zuordnung zur Beobachtung
passiert erst bei der Slice-Closure und braucht den wiedererkennbaren Namen.
Ab dann zitiert die Closure die Kennung; dort ist die Bezeichnung nur noch
Label. Niemand muss alte Reports lesen: die Häufung steht im Register, nicht
in einem Archiv-Scan.
-->

## Verdikt

**Merge-blockierend:** ja, F-1 und F-2.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
