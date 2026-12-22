# Review-Report: slice-v2-linknachweis-baseline — 2026-12-22

**Review-Art:** Code — Diff gegen Slice-Plan, kanonische Verträge und Konventionen.

**Gegenstand:** `slice-v2-linknachweis-baseline`, `5da22216..ca556405`, geprüfter HEAD `ca5564056bb733af4cd28b381596c3339fc3f31e`, Tree `be52a5800290dd93c1fd6f2d833c2afc64b41a39`. Vertragsklärung vor Code `a26b277b`, Produktcommit `65d223a2`, Klassenfänger `4f40b37f`, Lintkorrektur `45298956` und deren Beleg `ca556405`.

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

- `slice-v2-linknachweis-baseline` §1, §3, §4, §6, Geber `slice-v2-linknachweis-modell` und `slice-v2-linkseiten-codec`, Empfänger `slice-v2-datenbasis-ohne-bedingung` §1 und DoD.
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (a–d), `SPEC-127` Nr. 1/2/4/5/8/12/14/15/17/18/19, `SPEC-126` Nr. 1/2/5/11, `SPEC-171` Nr. 6, `SPEC-172` Nr. 5/9, `SPEC-162` Nr. 1/2, `SPEC-173` Nr. 8, `SPEC-175` Nr. 3/4, `SPEC-262` Nr. 3/4, `SPEC-264` Nr. 3 a/5, `SPEC-129` Nr. 6 und `SPEC-105`/`SPEC-106`/`SPEC-107` Nr. 5.
- `LH-FA-17.g`, `LH-FA-18`, `LH-FA-11`, `LH-RB-01`, `LH-FA-17.f` zur Zeitwertidentität sowie `LH-QA-06` zur Prüfausführung.
- `AGENTS.md` §3.1–3.18 und §6, `harness/README.md`, `SPEC-128` Nr. 1/4, [ADR-0009](../plan/adr/0009-groessenmarke-als-gate-mit-messung-durch-den-host.md), [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md), [ADR-0003](../plan/adr/0003-lint-profil-golangci.md), `v6.18.1` · `regelwerk/modul-08-agentenrollen.md` §Rollen-Sequenz für einen Slice und §Rollen-Regeln, `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill und §Reviewer berichtet auch, was er nicht gefunden hat, `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice und §Offene Risiken werden bei Closure aufgelöst.
- Vorherige Review-Befunde `2026-11-01-slice-v2-import-codecs-review` (Portaufrufstellen, Kontext, nebenläufige Fenster), `2026-12-01-slice-v2-rundlauf-review` (Formklassen, reale Pfade), `2026-12-16-slice-v2-linknachweis-modell-review` (Bytegleichheit, Belegpositionen, Zustände), `2026-12-22-slice-v2-datetimeoffset` (isolierende Typ-/Zeitgrenzen und Fehlerpaare) und `2026-12-22-slice-v2-linkseiten-codec-review` (Namenspositionsachsen, Descriptoren und Hüllenformen).
- Vorliegende Implementer-Evidenz zum Vollgate und den 128 unterschiedlichen kausal roten Mutanten, drei Serien und vollständige Korrektur der beiden zunächst nicht kausalen Proben. Handoff `/tmp/w9-baseline-implementer-handoff-ca556405.md`, SHA-256 `6b341672ac9e2db786e41b1a4b6ebec967f8f8f2333e57798a944896c6cd3f2b`.

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | I3 sagt die Abweisung jedes bytegleich wiederholten dekodierten Expand-Namens zu, der Fänger führt Wiederholungen allein mit einem ersten Namen an Position 1. Der Vergleich allein mit dem ersten Listeneintrag bleibt in allen `TestLinkspur*` grün und öffnet bei `Viele,Ein,Ein`, `Viele,Ein,Ohne,Ein` und `Viele,Ein,%45in` den Body und legt einen vollständigen Leernachweis an. | `AGENTS.md` §3.15/3.17, `SPEC-127` Nr. 19 b, `SPEC-262` Nr. 4 e | `src/hexagon/services/baselineimport/linkspur_test.go` · `func TestLinkspurStartquery`, Produkt `linkspur_query.go` · `slices.Contains(namen[:i], n)` | ja — `make test` mit Positions-/Abstandsfänger, `TestReviewerDuplicateNames` rot | Fänger schmaler als Zusage, Menge unbeschränkt oder ohne Achsenliste |
| F-2 | MEDIUM | I3 nennt die gesamte einfache Namensgrammatik, sein nach der Lintkorrektur ergänztes Zeichenraster enthält eine Auswahl aus den Unicode-Kategorien und Satzzeichen ohne benannte Prüfgrenze für die übrigen Grammatikzeichen. Das zusätzliche Erlauben des Bindestrichs bleibt in allen `TestLinkspur*` grün und führt bei `-Ein`, `E-in`, `Ein-` und `E%2Din` zu einem geöffneten Body und vollständigem Leernachweis der nebenstehenden gültigen Navigation. | `AGENTS.md` §3.15/3.17, `SPEC-127` Nr. 19 b, `SPEC-262` Nr. 4 a/d | `src/hexagon/services/baselineimport/linkspur_test.go` · `Der unabhängige Zeichenorakel führt Namensanfang, Mitte und Ende`, Produkt `linkspur_query.go` · `if r != '_' && !unicode.IsLetter(r)` | ja — `make test` mit Zeichenklassen und Positionen, `TestReviewerNameAlphabet` rot | Fänger schmaler als Zusage, Menge unbeschränkt oder ohne Achsenliste |
| F-3 | MEDIUM | P1 nennt die Prüfungsfolge der Mitgliedsbeobachtungen über die Seiten einer Kette, der Konfliktrang-Fänger mit gemeinsamer Seite vergleicht verschiedene Kettenstarts und die übrigen Rangproben vergleichen Quellen bzw. Navigationen derselben Seite. Rückwärtsauswertung der gelesenen Seiten einer Kette bleibt in allen `TestLinkspur*` grün und verletzt bei zwei vollständigen widersprüchlichen Zielmengen desselben Quellschlüssels auf Start und Folge die erwartete Folge der Exchange-Kennungen im Konflikt. | `AGENTS.md` §3.15, `SPEC-127` Nr. 19 f/g/l | `src/hexagon/services/baselineimport/linkspur_veroeffentlichen_test.go` · `func TestLinkspurKonfliktrangGemeinsameSeite`, Produkt `linkspur.go` · `for _, q := range s.seite.Quellen` in `beobachteKette` | ja — `make test` mit Konflikt über zwei Seiten derselben Kette, `TestReviewerPageConflictOrder` rot | Fänger führt nur eine Form der Eingabe |
| F-4 | MEDIUM | P4 sagt für technische Fehler der Linkseiten-Lesestelle die Abbildung aus Nr. 17 zu, die vorhandenen Fänger fordern bei diesen Fehlern allein Erreichbarkeit der Ursache und Nullergebnis. Pauschales erneutes Verpacken der technischen Fehler in `ODR-E9001` bleibt in allen `TestLinkspur*` grün und liefert bei `ErrBlobFehlt` oder `ErrBlobBeschaedigt` aus Open, Strom oder Codec den falschen Code `ODR-E9001` statt `ODR-E3001` (beide Status 500). | `AGENTS.md` §3.10/3.15, `SPEC-127` Nr. 17/19 g, `SPEC-109` Nr. 5 | `src/hexagon/services/baselineimport/linkspur_veroeffentlichen_test.go` · `func TestLinkspurLesefehler`, `func TestLinkspurFolgeLesefehler`, Produkt `linkspur.go` · `var s *model.Linkseite` nach der Abbildung des technischen Fehlers | ja — `make test` mit Code-/Status-/Ursachenorakel je Stelle und Fehlerklasse, `TestReviewerTechnicalCode` rot | Teil-Zusage ohne isolierende Mutation |
| F-5 | MEDIUM | P4 und Nr. 2 sagen die unveränderte Rückgabe jedes Kontextfehlers zu, die Probe der Folgeseite verlangt bei Open, Strom und Codec nur `errors.Is`. Verpacken allein eines Fehlers der Folgeseite in `errors.Join(err)` bleibt in allen `TestLinkspur*` grün und gibt bei einfachem und bereits per `errors.Join` zusammengesetztem Kontextfehler der Folgeseite einen anderen Fehlerwert zurück. | `AGENTS.md` §3.15/3.16, `SPEC-127` Nr. 2/19 g/j | `src/hexagon/services/baselineimport/linkspur_veroeffentlichen_test.go` · `func TestLinkspurFolgeLesefehler`, Produkt `linkspur_kette.go` · `return linkkette{}, err` | ja — `make test` mit Fehlerwert-Identität je Aufrufstelle, `TestReviewerFollowContext` rot | Allaussage an jeder Stelle mit Fänger an erster und zweiter Stelle |

## Prüfprotokoll und Prüfgrenzen

**Prüfstand und Betriebsgrenze.** Der Worktree `/Development/odata-recorder-wt-integration-w9` war vor und nach dem Lauf sauber auf dem oben genannten HEAD und Tree. Eigene Messung über die 14 Blockpfade des Plans von `5da22216` bis HEAD: 2293 Einfügungen + 9 Löschungen = 2302 von 3000. Die vor dem Produktcommit gesetzte Marke ergibt sich aus p=405, f=0, a=1 und b=21 nach `SPEC-128` Nr. 1 (Schätzung 2170). Der Empfänger führt den übernommenen Baseline-Nachweis in §1 und DoD, die Lieferung von Workspace-Linkzustand, Expand-Auswertung und Schreiben liegt weiterhin in ihrem jeweiligen Gegenstand. N1 mit 0 von unbeschränkt vielen unbeobachtbaren, nicht angekündigten Auslassungen und N2 mit 0 von unbeschränkt vielen Gesamt-Speicher-/Beleggrößen haben je Grund und Betriebsfolge. Sie betreffen weder die fünf nachgewiesenen Fängerlücken noch die Randformen der zusätzlichen Prüfraster.

**Vorliegende Gates.** Der Implementer-Vollgate-Lauf auf exakt diesem HEAD `make -k -j1 gates` endete Exit 0, Log `/tmp/w9-baseline-gates-ca556405.log`, SHA-256 `da0c4ea52701b5a9da372bc3c8dd6ca04ebe768b33404e9a82475a788c5f9081`. Gebundener Arbeitsbaum-Hash `0da9e402ea71ab4eb3bbb20d5ceaace0eef6beb597acfc1325bf01bc2e1a0eb3`. Darunter frisches `make test-race`, Paket `baselineimport` 41.639 s und Integration 113.733 s; keine Laufzeitdifferenz behauptet. Die drei Implementer-Logs wurden per SHA-256 gegengelesen: `/tmp/w9-baseline-mutationen-65d223a2.log` `7fa8940702f17e0053b409de31c0b637ffcc6ca0e5943da52b5489598640c2db`, `/tmp/w9-baseline-mutationen-4f40b37f.log` `1342e1bd706285ac4d6b2f492a54b7317259b80262c809e23a0dda4a71e47fe3`, `/tmp/w9-baseline-mutationen-45298956.log` `8f75aab43e0115965511ebe0c40b784c5013e7888598b23e9ff03bf83104061b`. Die beiden ersten Fehlproben wurden im Implementer-Raster korrekt von der Zählung ausgenommen. Der Prüfstand der Review-Proben ist unabhängig hiervon eingefroren.

**Eigener Probenlauf.** `git archive` des geprüften HEAD (SHA-256 `293c8efce0531a8095a6b28e6eaeafcce723b0c3a5d06c2d98c72768443aa023`), Mutationsdateienmanifest SHA-256 `524ac5fa91571998dad3d6469a20e798439aa0fe9c7be7547e9b50ae4a93a853`, sechs Scratch-Tests SHA-256 `3339801badf7b2cf8da0719c2c4d4a05bb186e35316bece889e9b154488f2a47`. Archivkopie per `docker cp` in den Container mit lokal gebautem, per ID gebundenem Image `sha256:6920a67f795433004dccbad917005717ac87a3575c2b006ee8f715c4735482c6` aus der digest-gepinnten Teststufe, ohne Netz und ohne Mount, 4 CPU, 4 GiB RAM und kein zusätzlicher Swap. Scope `run-rfa667edcddab4f72ae064282283e1cf8.scope` (CPUQuota=400%, MemoryMax=4G, MemorySwapMax=0), gemeinsame Rechner-Sperre `/tmp/odata-recorder-heavy.lock`; Hostlast vor 17.05/17.58/21.22, nach 14.68/16.76/20.64. Messender Reviewer. Die Testprozesse laufen mit `GOPROXY=off`, `GOMAXPROCS=4`, `-trimpath`, `-buildvcs=false` und je Mutation `-count=1`, P8 mit `-count=20`. Vor und nach der Serie jeweils fünf grüne Prozesse: `TestLinkspur*`, Root-Satz, V2-Rundlauf, P8 (20 Wiederholungen in einem Prozess) und die sechs neuen Scratch-Fälle. Für I1 und F-1 bis F-5 jeweils ein weiterer eigenständiger Testprozess an demselben Mutanten. 23 Mutanten, 18 in vorhandenen Fängern rot, 5 in vorhandenen Fängern grün; die fünf zusätzlichen Eigenproben unterscheiden diese Mutanten vom Originalstand kausal. Keine Aufbaufehler. Originaldatei je Probe per `cmp` und vollständigem SHA-256-Verzeichnismanifest wiederhergestellt. Quellbaum-Manifest vor/nach gleich, SHA-256 `4e1807bb1ec2985abb5e75e080020ef90931577d969f59766a6d7f6f88f1874a`.

**Lauf-Evidenz:** `/tmp/w9-review-ca556405/probes.log` SHA-256 `31407b48f0bbeaee6df286c4c7e2f311a0bfcb81f350cdbe67fe4eb70cccfd44`, je Prozess Last vor/nach, Null-/Mutationsdiagnosen und SHA-Restore. Mutanten, `liste.tsv` und `reviewer_test.go` unter `/tmp/w9-review-ca556405`; die sechs Zusatzproben sind Scratch-Artefakte ausschließlich für diesen Review-Lauf. Die Datei `reviewer_test.go` ist nach dem Schreiben auf Rohbytes gegengelesen, ausschließlich ASCII. P8 beobachtet veröffentlichte Kennung, Hash und tatsächliche Rückgaben am gehaltenen Publish-Fenster. Der frische Race-Gesamtlauf ist im Implementer-Gate belegt. Die eigenen Messungen zu P8 betreffen die beobachtbare Wirkung in 20 Wiederholungen eines Testprozesses ohne Detektor, 20 von 20 rot; die beiden Nullprozesse je 20 von 20 grün.

| Zusage und Mutationskennung | Bestehender Fänger | Diagnose / zusätzliche Eigenprobe |
|---|---|---|
| M3 `M3-nil-V2-slot` | `TestVersionLinknachweis` rot 1/1 | V2-Linkslot nil. |
| I1 `I1-ordinary-folgestart` | `TestLinkspur*` rot, vier Testfunktionen in einem Prozess | `TestReviewerOrdinaryFollow` rot 1/1, gewöhnlicher Report zählt nur ein `query` statt zwei und nimmt die Link-Folgeseite in die gewöhnliche Auswahl. |
| I2 `I2-body-absent` | `TestLinkspurKandidaten` rot 1/1 | Ausgeschlossener Blob geöffnet. |
| I3 `I3-duplicate-nonfirst` | `TestLinkspur*` grün 0/1 | F-1, `TestReviewerDuplicateNames` rot 1/1, drei doppelte Namenslisten öffnen Body und liefern jeweils `complete` statt fehlendem Befund. |
| I3 `I3-hyphen` | `TestLinkspur*` grün 0/1 | F-2, `TestReviewerNameAlphabet` rot 1/1, vier Formen des unzulässigen Zeichens öffnen Body und liefern `complete`. |
| I4 `I4-menge-nur-laenge` | `TestLinkspurFolgequery` rot 1/1 | Gleich große, abweichende Expand-Menge wird gefolgt. |
| I5 `I5-request-header-weg` | `TestLinkspurVaryHeader` rot 1/1 | Folgelink findet den über Header gebundenen späteren Exchange nicht. |
| I6 `I6-skip-first` | `TestLinkspurErsterTreffer` rot 1/1 | Erster nicht qualifizierter Treffer wird zugunsten des nächsten übersprungen. |
| I7 `I7-ignoriert-erste-zaehlung` | `TestLinkspurAbschluss` rot 1/1 | Abweichende erste Anzahl führt zu `complete` statt `partial`. |
| I8 `I8-ueberlesener-quellkey` | `TestLinkspurPositiveNachbarn` rot 1/1 | Falsche weitere Seite führt zum Konflikt `ODR-E6101`; erwartet vorläufige positive Nachbarn ohne Folgeschritt. |
| I9 `I9-typ-nur-basis` | `TestLinkspurGeerbteBindung` rot 1/1 | Gültige abgeleitete Ziel-Set-Typen werden abgewiesen. |
| I10 `I10-typ-gleichheit-weg` | `TestLinkspurEndpunkte` rot 1/1 | Abweichender expliziter Typ verbleibt vollständig; erwartet `partial`. |
| P1 `P1-falsche-konfliktfolge` | `TestLinkspur*` grün 0/1 | F-3, `TestReviewerPageConflictOrder` rot 1/1, `ODR-E6101` bleibt erhalten, Konfliktfelder erfüllen die erwartete Start-/Folge-Reihenfolge nicht. |
| P2 `P2-provenienz-fremde-session` | `TestLinkspurManifestHash` rot 1/1 | Exchange-ID im Session-Feld des Belegs. |
| P3 `P3-statehash-metadaten` | `TestLinkspurManifestHash` rot 1/1 | StateHash entspricht dem Metadaten-Hash statt dem geschriebenen Manifest. |
| P4 `P4-technik-code` | `TestLinkspur*` grün 0/1 | F-4, `TestReviewerTechnicalCode` rot 1/1, sechs isolierte Fälle erhalten `ODR-E9001` statt `ODR-E3001`. |
| P4 `P4-folge-context-verpackt` | `TestLinkspur*` grün 0/1 | F-5, `TestReviewerFollowContext` rot 1/1, acht Fälle an Open/Read 1/Read 2/Codec, jeweils einfacher und zusammengesetzter Kontextfehler. |
| P4 `P4-cache-context-weg` | `TestLinkspurCacheKontext` rot 1/1 | Abgebrochener Zugriff auf gespeicherten Befund liefert Erfolg statt Kontextfehler. |
| P5 `P5-abort-weg` | `TestLinkspurPublikationsfolge` rot 1/1 | Abort bei Write und Commit fehlt. |
| P6 `P6-metadaten-fehler-weg` | `TestLinkspurPublikationsfolge` rot 1/1 | Erfolg bei Metadatenfehler nach bestätigt gebliebenem Publish. |
| P7 `P7-freie-id-cache` | `TestLinkspurWiederholungAltbestand` rot 1/1 | Globaler Cache unterdrückt die erneute Lesung der neuen Import-ID. |
| P8 `P8-verlierer-eigene-baseline` | `TestLinkspurParallel` rot 20/20 in einem Prozess | Unterlegener Import liefert unveröffentlichte eigene Kennung und dazu fremden Report; widersprüchliche Baseline-Leseprüfung und ungleiche Rückgaben. |
| P9 `P9-root-slot` | `TestV2LinknachweisRundlauf` rot 1/1 | Ohne V2-Linkslot gewöhnlicher Payloadkonflikt durch eingebettete Werte, Import scheitert. |

**Klassen der ungefangenen Zusagen.** F-1 umfasst die Positionen beider gleichen Namen und ihren Abstand in Listen mit 2 bis 32 Namen sowie roh/kodiert nach Dekodierung. F-2 umfasst das Alphabet der Grammatik (Unicode-Kategorie L, Nd, `_` und die übrigen Zeichen), Anfang/Mitte/Ende, Roh-/Prozentform und die Struktur- und Längengrenze bis 128 Zeichen. Das Raster benennt keine Grenze und keinen akzeptierten Negativwert für die restliche Zeichenmenge, N1 und N2 beziehen sich auf andere Verträge. F-3 umfasst die Prüfungsfolge der Seiten je Kette zusätzlich zu Start-, Quellen- und Navigationsfolge. F-4 umfasst die Fehlerabbildung je aufgerufener technischer Operation und Fehlerart, einschließlich der Erreichbarkeit der Ursache, Code und Status. Die Kausalprobe zeigte den falschen Code bei gleichem Status, eine Statusmutation wurde in dieser Stichprobe nicht gefahren. F-5 umfasst Wertidentität des Kontextfehlers an jeder Aufrufstelle einschließlich Folgeseiten, mit einfachem Kontextfehler und Kombinationen. Alle fünf Gegenbeispiele bestehen als zusätzliche Fänger auf dem unveränderten Produktstand. Die vorliegenden Raster und Logs liefern die übrigen untersuchten Zusagen, mit N1/N2 als benannten Negativgrenzen; die Stichprobe behauptet keine vollständige Ausführung der Implementer-128er-Serie im Reviewer-Kontext.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/bootstrap/` | Geprüft, ohne Befund: M3, tatsächliche Satzbindung V2/V4 und vorhandene Optionen. |
| `src/hexagon/services/baselineimport/` | Produktpfad geprüft, kein nachgewiesener aktueller Vertragsbruch. F-1 bis F-5 betreffen Fänger, übrige geprobte Zusagen I1/I2/I4–I10/P2/P3/P5–P8 ohne weiteren Befund. |
| `tests/integration/` | Geprüft, ohne Befund: echte V2-Leserbindung, Zeit-/Versatzschlüssel, Baseline, bestehende gewöhnliche Workspace-Materialisierung. |
| `spec/lastenheft.md`, `spec/spezifikation.md`, `spec/architecture.md`, `docs/plan/adr/` | Geprüft, ohne weiteren Befund zum Liefergegenstand: Satzvertrag und Auswahl vor Code geklärt, Linkspur getrennt, Publikations-/Gültigkeitsgrenze, V4/Altbestand. |
| `docs/plan/planning/`, `harness/` | Geprüft, ohne weiteren Befund zur Marke, Folgeadresse, Rollenfolge, N1/N2 und Gate-Bindung. F-1 bis F-5 betreffen Zusage/Fänger und Randformraster. |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 5 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Fänger schmaler als Zusage, Menge unbeschränkt oder ohne Achsenliste (2) · Fänger führt nur eine Form der Eingabe (1) · Teil-Zusage ohne isolierende Mutation (1) · Allaussage an jeder Stelle mit Fänger an erster und zweiter Stelle (1).

## Verdikt

**Merge-blockierend:** ja — fünf MEDIUM nach den Regeln des Reviewer-Skills. Der untersuchte Produktstand besteht die unabhängigen Nullproben. Die fünf kausal belegten Fängerlücken bleiben für den Implementer zu schließen.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
