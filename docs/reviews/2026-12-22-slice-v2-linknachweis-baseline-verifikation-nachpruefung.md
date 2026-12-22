# Verifikation – slice-v2-linknachweis-baseline – Nachprüfung V-1 – 2026-12-22

**Gegenstand:** `slice-v2-linknachweis-baseline`, gezielte unabhängige Nachprüfung des V-1-Fängers. Prüf-HEAD `34c539cf2c57322c7d1cea202c600465dafbf406`, Tree `d9fa95d7f35356784fb81e905447b3a1903ccd42`. Fixcommit `2f2db19c71d3a53ff77ae10508f59c31966684ac`, Tree `8176829b25a03c6adc79a4b1feb0801fe1e54ec9`.

**Rolle:** Verifier · **Modell:** GPT-6 · **Rollenbeschreibung:** `v6.18.1` · `regelwerk/modul-08-agentenrollen.md` und `regelwerk/modul-11-verification.md`.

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

- Vollständige unabhängige Verifikation `2026-12-22-slice-v2-linknachweis-baseline-verifikation`, Prüf-HEAD `d3606d55`, SHA-256 `7e278b1908e40a6dd742328d1d9488f79d564fbfd86f5b235261e4fac81f8f44`; der unveränderte Report bestätigte F-1 bis F-5 und meldete V-1 MEDIUM. Diese Nachprüfung folgt ausschließlich jener offenen V-1-Klasse.
- `LH-FA-17.g`, `LH-FA-18`, `LH-FA-11`, `SPEC-127` Nr. 19 c/j/k; Slice-Plan §1/3/4/6, insbesondere I7 und V-1; [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) (a–d), [ADR-0009](../plan/adr/0009-groessenmarke-als-gate-mit-messung-durch-den-host.md), `SPEC-128` Nr. 1/4.
- `AGENTS.md` §3.10, §3.15–3.18, §6; `harness/README.md` §Schwere lokale Prüfläufe; `v6.18.1` · `regelwerk/modul-11-verification.md` §Bewusstes Brechen für DoD-Testbehauptungen.

## Verdikt

**PASS – V-1 geschlossen, 0 HIGH, 0 MEDIUM, 0 LOW, 0 INFO.** Die zuvor fehlende Kombination einer ersten und letzten Seite mit unbrauchbarer Anzahl besitzt jetzt einen kausalen Fänger. Der neue Fänger prüft die Klasse des unabhängigen Anzahl- und Fortsetzungsbefunds einschließlich benachbarter Seiten, unabhängiger gewöhnlicher Quellmenge und beider konkreter Mitgliedsformen. Die Nachprüfung bestätigt den Fix; der ursprüngliche Verifikationsbericht bleibt unverändert. Damit sind sämtliche zuvor offenen Review- und Verifikationsbefunde geschlossen. Die Nachprüfung erhebt keinen Anspruch auf eine weitere vollständige Verifikation.

## Vertragsabgleich und Prüfgrenze V-1

`SPEC-127` Nr. 19 c/k lässt eine unbrauchbare Anzahl den Abschluss verhindern und einen sonst folgbaren obersten Fortsetzungsbefund wirksam bleiben. Die vorhandene Produktimplementierung `linkspur_kette.go` in `laufe` unterscheidet den akkumulierten Anzahlbefund vom nächsten Folgeschritt. In der Nachprüfung bleibt der Produktcode bytegleich zu `d3606d55`; die Änderungen umfassen 125 zusätzliche Testzeilen in `linkspur_test.go`, den Plan und den eingefrorenen Verifikationsbericht. Der Nachweiscommit nach `2f2db19c` ändert ausschließlich den Plan. Die 14 Messpfade sind bytegleich zum Implementer-Probenstand; unabhängige Messung 2973 Einfügungen + 9 Löschungen = 2982/3000 nach der vor Code gesetzten Marke auf Basis `5da22216`.

| Zusage und Klasse | Fänger und konkrete Deckung |
|---|---|
| Erste bzw. spätere Seite × Ende, URL oder unbrauchbare Fortsetzung | `TestLinkspurAnzahlFortsetzung` führt Fokusposition 0–2, aufgezeichnete Folgeseite bei URL, 1–4 gelesene Seiten. Alle neun Strukturformen sind vertreten. Eine weitere losgelöste Aufnahme folgt jeder Kette. `linkOeffnungen` und `linkAufrufe` prüfen die konkreten Blob-Referenzen, Codec-Aufrufe und genau einmal Close pro Strom. |
| Anzahl unabhängig von der Fortsetzung und von späteren/gültigen Zählwerten | `linkAnzahlvarianten` bildet für jede tatsächlich gelesene Seite unabhängig die fünf Befundklassen fehlend, gültig passend, kleiner, größer, unbrauchbar. 1085 Zustandsvektoren innerhalb der Strukturgrenze: 35 am Start, 175 bei erster Folge, 875 bei zweiter Folge. Das Orakel erwartet complete ausschließlich bei beobachtetem Ende, passender oder fehlender erster Anzahl, keinem unbrauchbaren Anzahlbefund und keinem unabhängigen Mengenwiderspruch. |
| Coverage und Mitgliedsformen unabhängig | Je Zustandsvektor drei gewöhnliche Coveragezustände (nichtcomplete, complete mit gleicher, complete mit abweichender Quellmenge) und positive bzw. explizit leere Fokusnavigation. Die konkrete Nachbarnavigation besitzt jeweils die andere Mitgliedsform. Das Testorakel prüft kanonische Manifestbytes, Zielschlüssel und die jeweilige Mitgliedsseite für partial beziehungsweise sämtliche gelesenen Seiten für complete; die Aufnahme hinter der Kette bleibt ungelesen. Insgesamt 1085 × 3 × 2 = 6510 Importfälle, die Zahl ist im Fänger selbst geprüft. |

Die Prüfgrenze im Plan §3 nennt 9/9 Strukturformen und 6510/6510 Kombinationen innerhalb der ersten drei Fokuspositionen und bis zu vier gelesenen Seiten. 0 von unbeschränkt vielen längeren Kettenstrukturen werden geführt. Die Schleifenoperation ist dieselbe; ein künftig längen- oder positionsspezifischer Defekt jenseits der Grenze könnte einen falschen Kenntnisstand oder vorzeitigen bzw. unzulässigen Folgeschritt bewirken. Die Produktzusage setzt keine Kettenlängenbegrenzung. Maß, Grund und Folge sind ausdrücklich verkörpert. N1/N2 wurden in der ursprünglichen Verifikation bestätigt und betreffen weiterhin andere unbeobachtbare beziehungsweise unbeschränkte Klassen.

## Kausalnachweise und exakter Gate-Stand

Alle sieben Implementer-Mutationen sind im Plan §3 mit einzelnem Fänger, Diagnose und Lastwert belegt. Vollprotokoll `/tmp/w9-baseline-mutationen-2f2db19c.log`, SHA-256 `20031d4b624104d3d28f496015115cb39542931630b3e3ecfe9196c9dd178d06`, Detailbericht SHA-256 `1bd37925ce1297bf15032f5831c347de90a70b744a73c6c55f155fc3d571e5d2`, Mutantenmanifest SHA-256 `8ab980ad2295ff83f4dd4f84398d368d1bd600c8e6f5838c4d2f070da5360baa` gegengelesen. Die sieben kausalen 1/1-Raten betreffen erste letzte Seite, dritte Seite mit URL, vierte abschließende Seite, unbrauchbare erste neben gültiger späterer Anzahl, gültige erste neben unbrauchbarer späterer Anzahl, vorzeitig abgebrochene verwendbare Start-URL und unbrauchbare Anzahl bei unbrauchbarer Fortsetzung. Der frühere Verifier-Mutant hat exakt denselben SHA-256 `48358158f6a8380ac4c7e1c85632cb2e3a9d5d506b3f77ca4cacb1d86e8934aa` wie der erste Implementer-Mutant.

`make -k -j1 gates` auf exakt `34c539cf2c57322c7d1cea202c600465dafbf406`, Exit 0, Log `/tmp/w9-baseline-gates-34c539cf.log` SHA-256 `e6f74652233a1fe8bad3ec7b266b165675a09ba538f284d1dd089ff0675e9254`; der Log nennt vor/nach denselben HEAD und Tree. Frische Unit-Stufe 536.3 s und Race-Stufe 815.3 s; Race-Paket baselineimport 86.129 s. Keine Laufzeitdifferenz abgeleitet. `gates-passed.head` entspricht dem Prüf-HEAD, `gates-passed.diffsha` dem frisch selbst berechneten kanonischen Hash über `working-tree-hash.sh`: `f108ab83e5bb26b5d0b13227007a2acf4062b5635714cc7459a6056cc587fed8`. Größenmarke 2982/3000 explizit grün.

## Eigene gezielte Nachproben

Archiv des exakten Prüf-HEAD SHA-256 `4cc80ea871f276233fa1381d891b07a5f7aeb8a029f3af2834420ff4cc25076d`, eigenes Mutantenmanifest SHA-256 `b1ae9b87cde63e8c0d934d9a88d4c56e872fd2338365e1ee1fc98b50f4cb9f80`. Scratch-Quellbaum per `docker cp` in Image-ID `sha256:0e90a95cea6b7c90d466b5cab46cc313bf0bb3decb5010ce489159877c887c39` aus der lokal gebauten Teststufe mit Digest-gepinntem Basisimage; ohne Netz und ohne Mount, 4 CPU, 4 GiB RAM, kein zusätzlicher Swap, 1024 Prozesslimit. GNU make startet die isolierte Linie aus einem Scratch-Makefile; das Repo hat kein neues Target. Scope `run-r4bb7791f8ea0463cbbff8d881ac28add.scope` mit CPUQuota=400%, MemoryMax=4G, MemorySwapMax=0, gemeinsame Rechner-Sperre `/tmp/odata-recorder-heavy.lock`. Hostlast vor der Linie 16.02/14.81/14.83, nach der Linie 16.53/15.07/14.92. Messender Verifier. Je Mutation ein `go test`-Prozess (`-count=1`, `GOMAXPROCS=4`, `GOPROXY=off`, `-trimpath`, `-buildvcs=false`) im Container.

| Eigene Mutation | Kausaler Fänger und Diagnose | Rate · Hostlast vor/nach |
|---|---|---|
| `V1-original-finding`: ungültige Anzahl ausschließlich auf erster abschließender Seite ignorieren (bytegleiche ursprüngliche V-1-Variante) | `TestLinkspurAnzahlFortsetzung` rot. Vier Fälle `0/ende/[4]` mit Coverage nichtcomplete bzw. complete gleiche Quellmenge und beiden Mitgliedsformen liefern `complete`, erwartet `partial`. Schlüssel und Beleg bleiben gleich. | 1/1 · 16.57/14.94/14.87 → 17.41/15.14/14.94 |
| `V1-independent-complete-ending-start`: dieselbe falsche Ausnahme zusätzlich auf vorhandene unabhängige complete Quellmenge beschränken (neues Element der Klasse) | `TestLinkspurAnzahlFortsetzung` rot. Genau die zwei Fälle `0/ende/[4]/1` mit positiver und leerer Navigation liefern fälschlich `complete`. Mutant SHA-256 `21b4e0df89d2134f5f8506596879d253c99a5745c30dd6163c9d56d79d7c2571`. | 1/1 · 17.41/15.14/14.94 → 17.30/15.16/14.94 |
| `V1-independent-complete-follow-start`: bei unbrauchbarer Anzahl ausschließlich auf erster Seite mit unabhängig complete Quellmenge eine sonst folgbare URL abbrechen (neues Element der Klasse) | `TestLinkspurAnzahlFortsetzung` rot. Meldet 5 statt 6 tatsächlicher Blob-Opens, fehlende Codec-Aufrufe und entsprechende fehlende Manifestbelege. Mutant SHA-256 `aaeb12c43952fb557fa2c24bce5b4ac973acb91c54355c4d19ef3cdb556e555b`. | 1/1 · 17.30/15.16/14.94 → 17.27/15.19/14.96 |

Vor und nach der Serie jeweils zwei grüne Nullprozesse, `TestLinkspurAnzahlFortsetzung` (6510 Fälle) sowie `TestLinkspurAbschluss` und `TestLinkspurVorlaeufigeSeiten` in einem Prozess. Die drei Nutztests werden aus den genannten Gründen rot; Gesamt-Exit 0. Vollständiger SHA-256-Quellbaumhash `ec7af9dfafd49c4b85a8940f60b54da234afcdcb8acd53849306f51b6c5f469b` stimmt vor/nach jeder Mutation und am Serienende überein, jede einzelne Originaldatei per `cmp` und SHA-256 restored, `linkspur_kette.go` SHA-256 `580a6d095aa275467861e860349c115061e1a01652c9492de469501c9a01d86e`. Sauberer Produktarbeitsbaum vor und nach auf demselben Prüf-HEAD und Tree. Die gezielte Probenlinie enthält keinen neuen Race-Lauf; der exakte oben genannte Vollgate trägt die frische Race-Ausführung.

**Eigenes Prüfprotokoll** `/tmp/w9-verifier-nachpruefung-34c539cf/probes.log`, SHA-256 `8153b4f2263b79fc8df9074dbe946ea3d6b7d4754f8133fce386a8648545d3a2`. Mutanten und Manifest liegen daneben. Die Mutationsdateien sowie dieser Bericht sind auf Rohbytes und LF/EOF gegengelesen; die Probe verwendet ASCII-Quellterme.

## Übergabe

V-1 ist kausal geschlossen. Der Planner kann die bestätigte Nachweisdeckung in §6 und die Verifikation in der Closure-Notiz verankern. Die Rolle Verifier hat den Produktarbeitsbaum unverändert gelassen und die reine Nachprüfung als diesen separaten Laufbeleg abgelegt.
