# Verifikation slice-expand-bausteine — 2026-12-23

**Review-Art:** Verifikation nach Modul 11, DoD/Spec/ADR gegen Lieferstand.

**Rolle:** Verifier (unabhängiger Prüfungskontext) · **Empfänger:** Planner.

**Gegenstand:** `slice-expand-bausteine`, exakter HEAD `b8a57c5d6c2e500d59c3ed01a91d1ce1e871d8e2`, Tree `7a38f306f8e876fff7fecfd44742ad2c229a5ac1`, Basis `aa6800c773eec69f4539db852b75065984433795`. Sauberer Arbeitsbaum vor und nach den eigenen Gegenproben und kanonischer Hash `24a42e3282f1b1908dafee67af063436df4ffd845e9f8c82a978e8898143433b`.

**Prüfregel:** `v6.18.1` · `regelwerk/modul-11-verification.md` §Bewusstes Brechen für DoD-Testbehauptungen sowie `regelwerk/modul-08-agentenrollen.md` §Die neun Übergaben und ihre Artefakte. **Modell:** GPT-6 (Codex) · **Datum:** 2026-12-23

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

**Eingangs-Kontext**

- `slice-expand-bausteine` §1–§6 und §8; die annehmenden Slice-Pläne; der eingefrorene unabhängige Code-Review `2026-12-23-slice-expand-bausteine-review.md` und der Fixnachweis in §3.
- `LH-FA-16`, `LH-RB-01`, `LH-QA-06`; SPEC-264 Nr. 1–4, SPEC-263, SPEC-262, SPEC-125 Nr. 5, 7, 9 g, 11, 14, SPEC-171 Nr. 6, SPEC-002, ARC-001 und ARC-004.
- [ADR-0001](../plan/adr/0001-implementierungssprache-go.md), [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md), [ADR-0005](../plan/adr/0005-gegenproben-ausserhalb-der-gate-kette.md) (Accepted); SPEC-122 Nr. 5, 8, 9, 11, SPEC-128 Nr. 1, 4, 12 und SPEC-102.
- `AGENTS.md` insbesondere §3.10, §3.12, §3.15–18 und §6, `harness/README.md`. Baseline `v6.18.1` · `regelwerk/modul-11-verification.md` und `regelwerk/modul-08-agentenrollen.md`, Vorlage `templates/docs/reviews/review-report.template.md`.

---

## Findings

DoD-Verletzungen durch fehlende Vertragsfänger nach Modul 11, mit der Kategorien- und Befundform des Reviewer-Report-Skeletts entsprechend `v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| V-1 | MEDIUM | Die gemischten Mehrfachknoten führen nur Einzelpaare, die Mehrfachknoten mit mehreren Paaren durchweg gleiche Paaranzahl. Mutation V8 kappt spätere längere Paarlisten auf die Länge des ersten Ergebnisses; sämtliche TestBeziehungen bleiben grün, der unabhängig gültige Mischknoten verliert ein Paar der Collection. | SPEC-264 Nr. 3 b/c, Nr. 4; DoD/A11, AGENTS.md §3.15, §3.17 | `src/hexagon/model/beziehung_test.go` · `bezGemischterKnoten`, `Paare: []model.BeziehungsPaar{paar}`; `bezGleicheNavigationen` | ja — vollständige TestBeziehungen + V8-Zeuge | Fänger führt nur eine Form der Eingabe |
| V-2 | MEDIUM | A9 führt die zulässige Wiederholung der Nichtschlüssel-Property je Richtung nur bei zwei Bedingungen an Stellen 0/1; weitere Paarpositionen fehlen (1 von 5456). Mutation V9 verbietet allein nicht-adjazente Wiederholungen und lässt alle TestBeziehungen grün; eine gültige dreiteilige Beziehung im unabhängigen Zeugen wird als E6001 abgewiesen. | SPEC-264 Nr. 3 b/c/d; DoD/A9, AGENTS.md §3.15, §3.17 | `src/hexagon/model/beziehung_test.go` · `TestBeziehungenUntauglich`, `// Wiederholte Nichtschlüssel-Property ist zulässig`, `[]int{0, 1}` | ja — vollständige TestBeziehungen + V9-Zeuge | Menge ohne ihre Positionen |

**Normative Klassen und Prüfgrenzen zu V-1/V-2:**

- V-1: SPEC-264 Nr. 3 b fordert die Schlüsselanzahl des jeweiligen Navigationstyps bei Singular, Nr. 3 c die des Quelltyps bei Collection. Nr. 4 verlangt jede vollständige Paarliste des jeweiligen Elements in Bedingungsreihenfolge. Für die Prüfgrenze 1–32 Paarpositionen gibt es bei genau zwei Elementen je zulässigem geordneten Kardinalitätspaar Singular/Singular, Singular/Collection und Collection/Singular 32 × 31 = 992 geordnete ungleiche Paaranzahlen, von denen 0 geführt sind. Bei Collection/Collection sind unterschiedliche Anzahlen ausgeschlossen, weil beide dieselben Schlüssel von T benötigen. Für größere Knoten sind unterschiedliche Längen je beteiligter Position ebenfalls eine vom Ergebnisfeld unabhängige Achse. Die bestehende Akzeptiert-Negativ-Angabe F-4 in §6 zählt ausschließlich Folgen der sechs Zielset-/Sammlungsformen und umfasst diese Achse nicht. Der betriebliche Fehler wäre eine zu schwache Mehrkomponenten-Beziehungsbedingung und damit irrtümliche Treffer in der späteren Ausführung.
- V-2: SPEC-264 Nr. 3 b beschränkt die Einmaligkeit auf `Ziel`, Nr. 3 c auf `Quelle`, Nr. 3 d verlangt Typgleichheit. Auf der jeweils anderen Seite ist Wiederholung zulässig, sofern die paarweisen Typbedingungen und die Schlüssel-Einmaligkeit erfüllt sind. Für 1–32 Bedingungen gibt es je Richtung 5456 ungeordnete Positionspaare über alle Listenlängen (die später liegende Position verwendet den Wert der früheren), 5455 davon ungeführt, darunter 4960 nichtbenachbarte. G1 in §6 benennt nur Ordnungs- und Modellformgrenzen, die zulässige Nichtschlüsselwiederholung auf weiteren Positionen steht dort ohne Akzeptiert-Negativ-Angabe. Der betriebliche Fehler wäre die falsche Abweisung einer Beziehung mit zusammengesetztem Schlüssel. Die genannten Zahlen beziehen sich auf die dokumentierte Fängergrenze, nicht auf den unbeschränkten direkten Modellwert.

## DoD- und ADR-Konformität

| Liefer- oder Closure-Punkt | Verifikation |
|---|---|
| SPEC-264 Nr. 1–4, V4-Modellangaben, Kopien und reiner Resolver | Produktpfade gegen die vollständigen vier Nummern gelesen. Alle unveränderten Nullproben waren grün. Die Fangweite des ersten Lieferpunkts ist unter Findings eingeschränkt. |
| V2-Deklarationsmarker, SPEC-171 Nr. 6 | `csdlv2` Produktquellen bytegleich zur Basis. Der vorhandene Marker wird kopiert; der V2-Vertrag verlangt weiter leere neue Angaben. `TestLinkbedingung` und V2-N2 separat grün. `reflect.DeepEqual` erhält den Vergleich aller Navigationsfelder beim nicht mehr vergleichbaren Modellwert. |
| `make gates` | Gate-Exit 0 für den exakten Gegenstand, Tree und kanonischen Hash. Die Belege und der Paketlaufzeitbefund stehen unten. |
| Review und unabhängige Verifikation | Eingefrorener Review mit sieben MEDIUM liegt vor. Je Fixklasse ist eine eigene zusätzliche Mutation ausgeführt. Die Freigabe des DoD-Punkts hängt am Verdikt dieses Berichts. |
| Doku-Update am öffentlichen Vertrag | SPEC-264 Nr. 1–4 und die Naht zu Nr. 5 stehen vor dem ersten Code-Commit auf der Basis. Die bestehende HTTP-Abweisung von `$expand` bleibt Gegenstand der späteren öffentlichen Verdrahtung. Kataloge-Gate grün; kein öffentliches neues Kommando, keine Konfiguration, kein neuer Fehlercode und keine neue Handbuchfunktion. §7 wird zur Closure geführt. |
| Closure-Notiz, Register, Risiko-Ausgänge, Paarungen | Planner-Closure steht aus. Die Empfänger der Sendungen sind geprüft. Die Befunde und Prüfgrenzen gehen an den Planner. |

## Vertragsabgleich und Fixklassen

Die normative Quelle der Feld- und Resolverregeln ist `SPEC-264` Nr. 1–4. Der Portvertrag `SPEC-125` Nr. 5, 7, 11, 14 gilt dabei weiter, die Ausnahmen zu zusätzlichen Angaben stehen in SPEC-264 Nr. 2. `SPEC-263` Nr. 3/4 trägt Fehlerform und Programmfehler; der Resolver bestimmt je Element erst nach einem erfolgreichen vollständigen PruefeExpand. Die Vorbedingung von Nr. 3 wird für alle Namen und Programmfehler des Knotens vor der fachlichen Bestimmung geprüft. Der Code enthält keinen Zugriff auf Workspace-State; die Datenentscheidung von Nr. 1 und die zweite Datenbasis nach Nr. 5 liegen beim Ausführungs- beziehungsweise V2-Folgeslice.

| Zusage | Vertragsprüfung des Verifiers |
|---|---|
| A1/A2, F-1, Modellfelder | `elemente.go` liest Partner über `attr`, direkte EDM-Constraint-Kinder nur am Navigationsrahmen. `referenzbedingung` hält jeweils beide Attributwerte einschließlich Leerwert. Das Raster in `metadata_codec_expand.go` führt beide Navigationsarten, 9 × 9 Formen an allen 528 Einzelpositionen (2 × 42.768 Dokumente), strukturelle Orte und Namensräume sowie opake Inhalte. Die Modellprüfung liest N und M für drei Typen einschließlich zweier Erben über beide Zugriffsarten. Rohwerte werden unabhängig erwartet. |
| A3/A4, F-1, Grenze und Bericht | `anzahlBedingungen` zählt pro Member; über 32 wird allein die Liste gelöscht, die alte Fundbildung läuft weiter. 66 Längen je Art, alle Zwischenpositionen für fremde Namensräume und alle vorhandenen Positionen für verschachtelte Kinder ergeben 17.688 Dokumente. A4 führt die Fundfolge in gültigen Dokumenten und einen vorangestellten Fehler in 1458 Dokumenten. Die in §6 angegebenen unbeschränkten Werte- und Längengrenzen gelten. |
| A5, Kopien und V2 | `kopieTyp` kopiert jede Bedingungsliste nach der Navigation-Liste; drei Kopierwege benutzen dieselbe Funktion. `TestModellBedingungenKopie` 0–32, jede Position, beide Typen und Navigationen, Marker/Partner und zwei Leerlistenformen. V2-Leser unverändert; der vorhandene Marker ist unabhängig. |
| A6/A7/G1, F-2, ungelesene Angaben | `beziehung` nimmt Bedingungen und Keys des Navigationstyps bei Singular, des Partners und Quelltyps bei Collection. Form der acht EDM-Typen unabhängig in der Fixture. Beide Ordnungsachsen je 1–32, 4 Singular- und 8 Collection-Typformen, darunter Selbstbezug, abgeleitetes Zielset und Partner-Basistyp. Singular: zehn Partnerwerte, sieben tatsächlich ungeeignete Gegen-Navigationen. Collection: nil, nicht-nil leer und 0–33 eigene Listengrößen; bei passender Länge alle Attribut- und Duplikatpositionen, valide und invalide wirksame Partner. Weitere Kreuzungen sind in §6 mit Maß/Grund/Folge begrenzt. |
| A8/A10/G2, Binding, Typweg und Partner | `beziehungsZiel` zählt alle bytegleich passenden Bindings; genau eines wird hinter dem letzten Slash als Entity-Set gesucht. Die Typkettenprüfung beendet jeden Knoten einmal. `beziehungsPartner` verlangt den wirksamen singulären Partner von N.Target, T oder Basistyp und sämtliche passende Rück-Bindings mit richtigem Set. Kein Rück-Partner-Abgleich nach SPEC-264 Ungeprüft. Raster zu Listen/Einzelpositionen, Namen, mehreren und fehlenden Bindings in den Tests; Mengen-/Permutationsgrenzen stehen in §6. |
| A9, F-3, Schlüssel- und Property-Typen | `beziehungsPaare` verlangt nichtleere Bedingungen, Längengleichheit, genau jeden maßgeblichen Schlüssel einmal und unterstützte wirksame Properties mit gleichem Typ. Die F-3-Klasse führt abstrakte schlüssellose Rollen, beide leeren Konstruktor- und Bedingungsformen, 1–32 nichtleere Bedingungen gegen keine Schlüssel sowie gültige Gegenrolle ohne Schlüssel. `TestBeziehungenUntauglich` führt die Schlüssel-Duplikatpositionen, 8 × 8 Typen, 30 nicht unterstützte Formen, Names- und Property-Fehler, den Navigationstyp statt des Zielset-Kindtyps. Die gültige Wiederholung auf der anderen Paarseite ist unter den Findings zu betrachten. |
| A11, F-4/F-5, Rang und Ergebnis | `Beziehungen` prüft Set, Typ und den ganzen Knoten vor der Schleife. Keine teilweise Ausgabe beim fachlichen Fehler; exaktes dynamisches `*model.ExpandFehler` mit einer Ursache, Code, Text und Sentinel; Programmfehler ErrUngueltig. F-4 führt sechs Zielset-/Sammlungsformen auf jeder Ergebnisposition und jeder Länge bis 33 (20.196 Aufrufe). Gleichartige fachliche Rangfolge ist wegen identischem Rückgabewert in §6 entschieden. Die unterschiedliche Paarlistengröße innerhalb eines gültigen Knotens ist unter den Findings zu betrachten. |
| A12, F-6, Ausgabe-Eigentum | `beziehungsPaare` erzeugt je erfolgreicher Navigation eine neue Paarliste, `Beziehungen` erzeugt eine eigene Ergebnisliste. Tests führen je Richtung alle 1056 Paar-/Beziehungslängen im Neutraltyp, weitere Typformen an den Grenzen, gemischte Zielset-/Kardinalitätsformen mit gleichen Paarwerten. Fünf Aufrufe mit geteilten und getrennten Argumenten, vollständige unterschiedliche Schreibmarken je Beziehung, Paar und Aufruf. Die verbleibenden Kreuzungen bei gleichen Paarwerten sind in §6 beziffert. |
| A12, F-7, gemeinsame Argumente | Der Leser hält Laufrahmen und Member pro Aufruf, der Resolver nur lokale Werte. Die Reader-Wirkungsprobe hält den übergebenen Strom am bestehenden Haltepunkt an; Parallelprobe benutzt denselben konkreten Leser. Gemeinsames Modell, gemeinsamer Knoten und beide gemeinsam bei elf Rückgabeformen und beiden Richtungen. Acht gleichzeitige Aufrufer, je 16 Aufrufe, getrennte Erwartungswerte und Rückgabeprüfung, abschließender vollständiger Argumentvergleich. In `TestBeziehungenGemeinsameVerschiedeneWerte` unterscheiden sich die jeweils anderen Argumente; die verbleibenden Kombinationen und Race-Negative sind in §6 angegeben. |

## Plan-vs-Code-Diff und Entscheidungen

- Basis `aa6800c773eec69f4539db852b75065984433795`, Startplan `53b71e06` vor dem ersten Produktcode-Commit `30135630`. Die SPEC-264-Liefernaht und die Größenmarke stehen vor dem Code. Der Diff enthält zwölf im Block genannte Quellpfade. Messung aus `git diff --numstat aa6800c7..b8a57c5d -- src` 2126 Einfügungen und 9 Löschungen, 2135 insgesamt. Davon 204 Zeilen Produktcode in fünf Pfaden und 1931 Testzeilen in sieben Pfaden. §4 erklärt die Überschreitung der 1900er-Marke bis 2200 aufgrund der gemeinsamen Testmechanismen der sieben Fixklassen. Die Basis, Anzahl und Pfade des Blocks blieben gleich. Aus 14 Anfangszeilen (eine nebenläufig), 235 Produktcode und 0 Fakes ergibt SPEC-128 Nr. 1 die Schätzung 1360 und die Marke 1900.
- Die Fixrunde `927bfe16` ändert zwei Testpfade und den Slice-Plan nach Aufnahme des eingefrorenen Review-Berichts in `1e4e8f72`. `05cd0225` ergänzt dessen Belege im Plan, `b8a57c5d` nimmt den Laufzeitbefund beim Planner an. Die Produkt- und Testpfade von `05cd0225` und dem Gegenstand sind bytegleich. Die Ausführungs-, Parser-, Bootstrap-, State-, Schema-, Snapshot-, Schreiber- und V2-Produktpfade sind gemäß §1 außerhalb der A-Lieferung.
- Die Sendungen an `slice-expand-ausfuehrung` (Dreier-Signatur, C3, Programmfehler und Rang vor Daten, Binding-Fehlform), `slice-expand-schreiber` (B-Umfang), `slice-v2-datenbasis-ohne-bedingung` und `slice-v2-expand-bausteine` (A/Paar-/Rang-/Bindingvertrag und V2-Marker) stehen je in §1 der Empfänger. `slice-race-laufzeit-beziehungen` übernimmt den Messbefund in §1 und in den Lieferpunkten der DoD.
- [ADR-0001](../plan/adr/0001-implementierungssprache-go.md) und ARC-001/004: Modell und Resolver sind Go-Domain mit Standardbibliothek, kein I/O, Port oder Adapterimport; das Leser-Interface bleibt stabil. `go.mod`, `go.sum`, Dockerfile und Architektur-/Lint-Konfiguration bleiben unverändert. [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) wird eingehalten, die neuen Werte liegen im gemeinsamen Modell ohne Versionsverzweigung, die V2-Produktlieferung bleibt unabhängig. [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md) bleibt mit den Grenzen von SPEC-122 erhalten. [ADR-0005](../plan/adr/0005-gegenproben-ausserhalb-der-gate-kette.md) trägt den übernommenen gemeinsamen Gegenprobenstand über den Stempel aus `1266209a` und den 240-Fälle-Beleg auf `173a6557` in SPEC-102; die protokollierte Zeitmessung dieses Gegenprobenlaufs war aufgrund Last ungültig.

## Exakter Gate- und übernommener Mutationsbeleg

- `/tmp/expand-bausteine-gates-b8a57c5d.log`, SHA256 `aff6d8b1e47b8306ba7bbbd254640282da22e45b64ac2ba1d7534543487bd3c0`. Eigenständig HEAD/Tree, beide Gate-Stempel und kanonischer Hash aus `tools/harness/working-tree-hash.sh` gegengelesen, `24a42e3282f1b1908dafee67af063436df4ffd845e9f8c82a978e8898143433b`. Exit 0 und Größenmarkenmeldung 2135/1900. Unit- und Race-Stufen dort CACHED.
- `/tmp/expand-bausteine-gates-05cd0225.log`, SHA256 `c448e336de9a537ff1a4d658b45fe2d51b2985da8620342fbe892fdb452743bc`. Auf bytegleichen Produkt- und Testpfaden frische Unit-Stufe 555,4 s, Race-Stufe 1062,6 s grün. Gesamt-Exit 2 aus `test-image` bei Docker-Create, anschließender gezielter Test-Image-Retry (Log SHA256 `1e999312009699ecf1a20029c1fe08df6b826b7399d1ad34133cda99fddf82a9`) und oben genannter exakter Gate-Lauf Exit 0. Modellpaket 520,778 s in der frischen Stufe (Logzeile 284), 450-s-Planermarke überschritten, harte 600-s-Paketgrenze eingehalten. SPEC-122 Nr. 5 adressiert den Befund an den Planner. Empfängerannahme in §1 und DoD des neuen Race-Laufzeit-Slice trägt die Abhilfe nach Nr. 11; keine Grenzänderung. Das Gate-Log belegt einen Paketwert, keine belastbare Zeitdifferenz.
- Review-Bericht aus `/tmp/review-expand-a-c2dc/2026-12-23-slice-expand-bausteine-review.md` und im Gegenstand bytegleich gelesen, SHA256 `422627057c6aa4626d30c33f21f58319531656017ec9f0b94801abcd442918d4`. Fix-Unit-Log SHA256 `21051bcd000bba8fa57f942529ca1c4b99272bc68f6c8e2fc368e99f1998eac4`; Race-Log SHA256 `02cfc24eab8b6cdd8068bc6519dc646dfd45ecd2de0797804c2e18e5d293872c`. Die beiden Einzeldiagnose-TSVs SHA256 `48a888552faf3c1fdfa02e38bfb2d640468b23c4d6084651b264a7beaf6c9c8c` und `512b70ce933d610a26fcde321f3fe23c2a5fe80c85a3fd9302e780e970b4a035`. 95/95 adressierte kausale Unit-/Wirkungsvarianten sowie 320/320 einzelne tatsächliche DATA-RACE-Prozesse laut Einzeldiagnosen. R39 6/20 reguläre Test-FAIL und 14/20 konkrete Speicher-Folgewirkungen nach der Konfliktmeldung, gesamter Race-Runner unter seiner strengeren Abschlussbedingung Exit 1. Dieser Unterschied bleibt im Plan sichtbar. Die ursprünglichen 131/131 kausalen Fänger sind dort belegt. Eigene unabhängige Gegenproben stehen im nächsten Abschnitt.
## Eigene kausale Gegenproben

Messender Verifier, 2026-12-23; Scope `expand-a-verifier-b8a.scope`, CPUQuota 400 %, MemoryMax 4 GiB, MemorySwapMax 0, Rechner-Sperre `/tmp/odata-recorder-heavy.lock`; Container CPU 4, RAM 4 GiB, kein Netz und keine Mounts. Quellarchiv über `git archive` auf exaktem HEAD und per `docker cp` in den Wegwerfcontainer. Unit-Image `sha256:031c456c7cbd2f5190765cfe0d6491be3c6ed8f80563b60bde7002612e001760`; Race-Image `sha256:f0a502949bf432e7e709e9110f12bfc331632cc164832b354e8fb5d9b6318cf1`. Geprüfter Quellarchiv-SHA256 `216f1dd9b365449566c5a617d0e7b059e66054a52267068085eef800a7f6dfb8`, Manifest der Evidenz `4f9b5ed7a8b7fb8f8ced5d6315b66f925be70dd1172f1ae90b5f8384aa619848`; private Rohdaten `/tmp/verifier-expand-a-b8a/`. Container-Runner SHA256 `7e64500481796d4222dc83696f181c28603c24de5e42b0a0894de838263803f6`, Host-Runner SHA256 `cd926cf1c75282b6864139622cface209f6de3d930e6f70b6d1dee12d89659ab`, Erzeuger SHA256 `afa86edcea0d3ec0c02d4e307127971e1634e72a0b7a6d3acad8436e843f4422`, unabhängiger Zeuge SHA256 `de0bcbe553a04bed964fa31b7bc96b1b8896e20cfa691c76b4712b0e3afa8a7a`. Der Quelllisten-Hash aller Dateien unter src und tests vor und nach beiden Modi ist `fe614ecfdc9d7a0f7731514eec81747a2b1583416f70b9c6935f508f57d39e6c`. Je Mutation Original, Mutant und bytegenauer Restore protokolliert und der ganze Quellbaum geprüft. Alle Unit-Nullproben (Modell, V4-Navigationen, V2-Marker und V2-N2, unabhängige Zeugen) vor und nach den Varianten Exit 0; Race-Nullprobe des gemeinsamen Argumentfalls vor und nach 20 einzelnen Prozessen Exit 0.

| Klasse | Eigene Mutation | Ergebnis des vorhandenen Fängers und konkrete kausale Diagnose |
|---|---|---|
| F-1/V1 | Nur an Collection ab zweitem Constraint fehlendes Property-Attribut auf Missing setzen. | 1/1 rot, `TestVertrag/NavigationBedingungen`: zweites Paar `{Missing }` statt `{ }`, Singular-Nachbar unverändert. |
| F-2/V2 | Singular mit gültigen eigenen Paaren abweisen, wenn sein ungelesener Partner eine Collection ist. | 1/1 rot, `TestBeziehungenSingularPartnerIgnoriert`: E6001 statt N/Ziele mit QF0/ZK0. |
| F-3/V3 | Bei Collection mit null Schlüsseln allein die nicht-nil-leere Bedingungsliste annehmen. | 1/1 rot, `TestBeziehungenAbstrakteNullschluessel`: erfolgreiche Beziehung N/Ziele mit leerer Paarliste, erwartetes E6001 fehlt. |
| F-4/V4 | Bei gleichem Zielset die Kardinalität vom Vorgänger übernehmen. | 1/1 rot, `TestBeziehungenGemischteErgebnisfelder`: N1 am selben Quellset false erwartet, true geliefert. |
| F-5/V5 | Ausschließlich nach einem erfolgreichen Präfix fachlichen Fehler mit einbettender Fehlerform und Unwrap zurückgeben. | 1/1 rot, `TestBeziehungenFehler`: dynamischer `*model.beziehungsVerbundfehler`, derselbe Text/Code/Sentinel, statt `*model.ExpandFehler`. |
| F-6/V6 | Bei gleichen mehrteiligen Paaren desselben Zielsets und wechselnder Kardinalität dieselbe Paarliste des Vorgängers ausgeben. | 20/20 rote Wiederholungen in einem Unit-Prozess, `TestBeziehungenEigentumGemischterPaare`: bei zwei Paaren und zwei Beziehungen verändern Schreibmarken der zweiten beide Paarlisten des ersten Aufrufs. |
| F-7/V7 | Bytegleiche Zeichenkette des zweiten Property-Namens im gemeinsamen Modell wiederholt schreiben, unmittelbar vor dem Binding-Zugriff. | 20/20 selbständige Detektorprozesse (`-race -count=1`), `TestBeziehungenGemeinsameArgumente/true/Erfolg/Beide`, tatsächliche DATA-RACE-Spuren an `beziehung.go:34` und dem benannten Fänger; 20/20 reguläre Test-FAIL. |
| V-1/V8 | Längere spätere Paarliste auf erste Paaranzahl kürzen. | Alle `TestBeziehungen` 1/1 grün; `TestVerifierHeterogeneousPairs` auf Original grün, Mutant 1/1 rot. Gültige Beziehung Many verliert `S1 F1` in der Paarliste `[S2 F2, S1 F1]`. |
| V-2/V9 | Nichtbenachbart wiederholtes `Referenzbedingung.Property` ablehnen. | Alle `TestBeziehungen` 1/1 grün; `TestVerifierRepeatedNonkey` auf Original grün, Mutant 1/1 rot. E6001 statt `[Q1 Z1, Q2 Z2, Q1 Z3]`. |

Die beiden unabhängigen Zeugen konstruieren ausschließlich öffentliche Modellwerte, prüfen zuerst die Vorbedingung über PruefeExpand und vergleichen vollständige Ergebniswerte aus eigenen Literalen. V8 führt beide URL-Reihenfolgen und eine Collection mit zwei Bedingungen in bewusst umgekehrter Schlüssellisten-Reihenfolge; V9 beide Navigationsarten mit drei verschiedenen Schlüsseln und wiederholter Nichtschlüssel-Property an Stellen 0/2. Sie blieben in den Nullproben im Original grün. V8 und V9 sind Fängerlücken am eingefrorenen Gegenstand.

Gesamtlauf protokolliert Hostlast vor `9.26 11.95 13.15 10/3926 1373793`, nach `17.58 16.75 14.87 16/3871 1911064`; Extremwerte der 1/5/15-min-Werte an allen geloggten Prozessgrenzen `9.26–24.00/11.63–17.11/12.98–14.87`. Messende `2026-12-23T04:38:11+01:00`. Raten beziehen sich auf die tatsächlichen 20 Wiederholungen beziehungsweise die 20 separaten Prozesse, mit Lastwert je Grenze im vollständigen Log; keine Aussage über festen Laufzeitgewinn oder unbeobachtete Rennen. Probe-Runner Exit 0 (Ausführung und Restores); die Urteile zu grünen Mutanten stehen in der Tabelle. Log `/tmp/verifier-expand-a-b8a/run.log`, SHA256 `2c1963f7a2430c943e2a52fea2738ca81b0dd8361f9c37e25ccfbef883996ea8`.

Das Rohbyte-Gegenlesen nach AGENTS.md §3.18 erfasst diesen Bericht, `evidence/witness.go` und alle neun Mutanten im privaten Verzeichnis. Escape-Folgen, BOM/NBSP und weitere unsichtbare Zeichen wurden gesucht; keine ungewollte Wertumformung. `make docs-check` liest den vollständigen archivierten Gegenstand mit diesem Bericht unter `docs/reviews/`, Repository-Mount schreibgeschützt, ohne Netz und mit Ressourcenlimit. Das Prüfprotokoll und der SHA des Berichts liegen neben dem eingefrorenen Artefakt.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Produktcode CSDL und Modell | Direkte Vertragslesung und unabhängige Nullproben einschließlich beider Zeugen grün, keine beobachtete Produktabweichung. |
| Review-Fixes F-1 bis F-7 | Sieben weitere Mutationen kausal rot, Klassen-, Achsen- und Negativgrenzen geprüft. Die zusätzliche Paaranzahl-Achse und zulässige Wiederholungspositionen sind V-1/V-2. |
| V2-Marker und ursprüngliche Vergleiche | geprüft, ohne Befund. |
| Fehlerpriorität, Fehlerform, gleiche fachliche Fehlerwerte | geprüft gegen SPEC-263 und SPEC-264 Nr. 4 sowie den entschiedenen Negativfall in §6. |
| Architektur/ADR, Umfang, Messung und Sendungen | geprüft, ohne offenen Architektur-/Gate-Befund; Paketzeit hat angenommene Planner-Adresse. |
| Gate-Stempel, Reviewbericht und Implementer-Raten | Hashes gegengelesen, ursprüngliche Race-Diagnosen 320/320 relevante Konflikte und Restores, Unit-Diagnosen 95/95 adressierte rote Varianten; separater voller Gate-Lauf am exakten Gegenstand grün. |
| Akzeptierte Negative | Die expliziten übrigen unbeschränkten Wertefolgen, Längen, Permutationen, Kombinationen und Race-Grenzen aus §6 gelten; V-1/V-2 benennen zusätzliche ungeführte Achsen außerhalb der dokumentierten Maße. |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Fänger führt nur eine Form der Eingabe · Menge ohne ihre Positionen.

## Verdikt

**Merge-blockierend:** ja — die DoD-Auslieferung der Vertragsfänger ist wegen V-1/V-2 nicht vollständig bestätigt. Produktstand und Gates sind grün. Alle sieben Review-Fixes sind hinsichtlich der geführten Klassen und der zusätzlichen Mutationen kausal bestätigt.

**Übergabe:** Verifier → Planner/Implementer mit V-1/V-2, dem Prüfmaß und den reproduzierbaren Zeugen. Die vollständigen Klassen sind vor der Übergabe des Fixes gemäß AGENTS.md §3.17 zu führen und zu belegen. §6 des Plans nimmt die Befunde offen mit Adresse an; nach einem Fix folgt aus demselben Verifier-Kontext allein die gezielte Nachprüfung dieser Befunde. Die Finding-Klassen gehen bei der Closure in das Beobachtungs-Register. Die ursprüngliche Review-Datei bleibt eingefroren.
