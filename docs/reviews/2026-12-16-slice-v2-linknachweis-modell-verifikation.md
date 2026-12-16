# Verifikation: slice-v2-linknachweis-modell — 2026-12-16

**Prüfart** · DoD, Entscheidungs-Konformität und Plan gegen Code.

**Gegenstand** · `965b0628..e7ba8bded1b4a510445121a3e6851188afd74aed`, sauberer Prüfstand des Slice-Zweigs. **Rolle** · Verifier, ein Lauf · **Modell** GPT-6.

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

**Eingang**

- `slice-v2-linknachweis-modell` §1–§6 und `slice-v2-linknachweis-baseline` §1. Unabhängiger Review `2026-12-16-slice-v2-linknachweis-modell-review` (`50c2b30f`) und Fix `c567a91f`.
- `LH-FA-11`, `LH-FA-17` g und `LH-FA-18`. `SPEC-127` Nr. 19 e–h und l, Nr. 10 h und Nr. 17 sowie `SPEC-105` Nr. 8. [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md).
- `AGENTS.md` §3.10, §3.12 und §3.15–3.18, `harness/README.md`, `.claude/agents/verifier.md` und `v6.18.1` · `regelwerk/modul-11-verification.md`.

## Verdikt

**Closure blockiert.** Die Produktlogik entspricht der Spezifikation. Sechs eigene Mutationen an den Review-Klassen wurden in den vorhandenen Fängern rot. Zwei weitere Vertragsbrüche blieben im Modellpaket grün. Bei der Mutation zum Teilkonflikt wurde erst die Eingabe des folgenden Untertests ungültig. Die Scratch-Fänger wurden aus dem vorgesehenen Grund rot. V-1 bis V-3 sind MEDIUM.

## DoD

| Punkt aus §2 | Urteil | Beleg |
|---|---|---|
| Kenntnisstand, Zusammenführung und erste kollidierende Belege | erfüllt | Mengenorakel mit 320 Kombinationen, bytebasierte Orakel und `TestLinkErsterKonflikt`. `linkeintrag.widerspruch` wählt den kleinsten Aufrufrang aller einschlägigen Zeugen. Reihenfolge und Fehlerfelder richten sich nach dem Mitglied, der Ausgabebeleg nach der Sequenz. |
| Programmfehler, Wiederholung, Reihenfolge und Eigenständigkeit | Nachweis offen | Beide Belegindizes, stabile Byteordnung und unabhängige Ergebnislisten im Code bestätigt. V-1 bis V-3 betreffen Abweisung vor der ersten Annahme, die unveränderte Eingabe nach Teilkonflikt und die UTF-8-Kennung der Mitgliedsseite. |
| `make gates` grün | erfüllt | Implementer-Lauf `make -k -j1 gates` am Prüfstand mit Exit 0 in 1595 s. Kopf und beide Gate-Stempel stimmen mit HEAD und Arbeitsbaum überein. |
| Unabhängiger Review mit Report | erfüllt | Der Report liegt als Commit `50c2b30f` vor. Die eigene Auflösung der sechs Befundklassen steht unten. |
| Closure-Notiz, Register, Risikoausgänge, Paarungen | offen, Planner | §7 hat einen Platzhalter. Für die Paketmessung des Zeitwerte-Slice nennt §6 den offenen Ausgang und die Adresse Planner. §2 ist vor der Closure unausgefüllt. |

## Sensoren und Messung

Der übernommene Gate-Log liegt unter `/tmp/linknachweis-implementer/review-fix/gates-e7ba8bde.log`. `test` lief frisch in 510,1 s, `race` in 744,2 s und darin das Modellpaket in 183,211 s. 95 Cache-Treffer betreffen vorbereitende Schritte in `lint`, `build`, `test`, `race`, `groessenmarke`, `handbuch`, `katalog` und `zeichen`, darunter `deps`, unveränderte Quellkopien und `pruefung`. Die protokollierten Produkttest- und Race-Schritte melden beide frisch `ok`.

Die Größenmessung über die drei Pfade aus §4 ergibt 252 Zeilen `linknachweis.go`, 890 Zeilen `linknachweis_test.go` und 15 Zeilen `konflikt.go`, insgesamt 1157 Einfügungen und Löschungen bei Marke 1600. Das stimmt mit `make groessenmarke` überein.

Die übernommene Fixrunde weist eine grüne Nullprobe und 26 rote Varianten aus. Der SHA-256 `d913bb49bbf4927ecfe64e5edf4f51c9c9dbf7db04db4e596b85b74aa1b86e89` bindet den Lauf an die Testdatei des Prüfstands. Der Produktcode stimmt mit `50c2b30f` überein. Die Einzeldiagnosen liegen unter `/tmp/linknachweis-implementer/review-fix/ergebnisse/`. Die 56 ursprünglichen Mutationen sind der Lieferbeleg des Implementers. Der eigene Lauf verwendet die folgende Auswahl.

Das lokal ausgewiesene Testimage diente als Go-Umgebung (`sha256:4ab881c2669fac010d7849cea00e54f66d51ea5ba05cc8ecb691e73b74523433`). Der Prüfbaum stammt per Git-Archiv aus `e7ba8bde`. Der Lauf verglich `go.mod` und `go.sum` mit der Image-Kopie und `go mod verify` war grün. GNU `make` und Docker liefen im systemd-Scope unter `/tmp/odata-recorder-heavy.lock`, netzlos, mit vier Container-CPUs, 4 GiB RAM und ohne zusätzlichen Swap. Nullprobe des Modellpakets grün in 40,015 s, Nullprobe der drei Scratch-Fänger ebenfalls grün. Der eigene Lauf dauerte 200 s ab Erwerb der Sperre. Neun Produktcode-Mutanten in zwölf Testprozessen, je `go test -count=1` ohne Detektor. Der äußere Aufruf endete mit Exit 2, weil sein Auswerter für V8 einen grünen Bestandslauf erwartet hatte. Alle zwölf Prozesse und ihre Diagnosen liegen vor. Ein-Minuten-Hostlast vor den Mutationsprozessen 10,72 bis 14,39, danach 10,50 bis 14,39, gemessen durch den Verifier.

## Gegenproben an den Review-Klassen

| Befund | Klasse und nachgezogene Achsen | Eigene Mutation | Ergebnis |
|---|---|---|---|
| F-1 | Byteidentität der Zielschlüssel. 132 kurze Wörter, 34.848 geordnete Paare und 4.928 weitere Paarvarianten je zwölf Beobachtungskonstellationen. | Prozentdekodiertes `%41` wie ASCII-`A` behandeln. | rot · `TestLinkZielBytevarianten` |
| F-2 | Beide Zuordnungsrichtungen beim Überlappen zweier Ketten. 600 Fälle über Mitglieds- und Prüfposition, Seitenzahl eins oder drei sowie über zwei Quelltripel. | Die Kennung der ersten zusätzlichen Seite eines Vollbelegs bei anderem Quelltripel neu zuordnen. | rot · `TestLinkKettenBelegidentitaet` |
| F-3 | Bindung nach einer Ablehnung unverändert. 160 Nachläufe mit je einer gleichbleibenden Kennung oder Sequenz über die Seitenpositionen und Quelltripel. | Beim Konflikt die Sequenz der ersten zusätzlichen Kettenseite reservieren. | rot · `TestLinkAblehnungBelegtKeineSeite` |
| F-4 | 24 Kombinationen von Bindung und Kenntnisstand, je mit Kontrollaufruf am anderen Tripel. | Bei zwei Vollbelegen von Einzel zu Sammlung wechseln. | rot · `TestLinkBindung` |
| F-5 | Kenntnisstände und Kardinalitäten mit unabhängigen Ziel- und Provenienzlisten. | Beim angenommenen Teilbeleg einer Einzelrelation die Kennung der letzten Provenienzseite in der Eingabe überschreiben. | rot · `TestLinkEigenstaendigeDaten` |
| F-6 | 1898 fehlerhafte einschließlich leere und 960 gültige Repräsentationen an Text- und Listenpositionen. | Die gültige obere Unicode-Grenze U+10FFFF im Navigationsnamen zurückweisen. | rot · `TestLinkGueltigeUTF8Grenzen` |

## Offene Nachweise

| ID | Kategorie | Befund | Quelle und Fänger |
|---|---|---|---|
| V-1 | MEDIUM | Ein Programmfehler vor der ersten Annahme darf die Session nicht binden. Eine Mutation reserviert sie beim ersten ungültigen Aufruf. Das Modellpaket bleibt grün. Der Scratch-Fänger wird rot, wenn die anschließende erste gültige Beobachtung in einer anderen Session deshalb `ErrUngueltig` liefert. | `SPEC-127` Nr. 19 l, B9/B10 und F-3. `TestVerifierErsteAblehnungBindetSessionNicht`, Klasse „Fänger führt nur eine Form der Eingabe“. |
| V-2 | MEDIUM | Ein abgelehnter Teilbeleg behält seine Eingabelisten. Eine Mutation überschreibt das erste Ziel allein beim Teilkonflikt. Im Modellpaket scheitert der folgende Untertest `TestLinkErsterKonflikt/Einzelbelege` schon an der ungültig gewordenen, gemeinsam verwendeten Fixture. Der Scratch-Fänger prüft die Eingabe am Teilkonflikt selbst und erkennt die Änderung dort. | `SPEC-127` Nr. 19 l, B11 und F-5. `TestVerifierTeilkonfliktAendertEingabeNicht`, Klasse „Fänger führt nur eine Form der Eingabe“. |
| V-3 | MEDIUM | Die vorhandenen fehlerhaften Kennungen der Mitgliedsseite werden je in der Beobachtung oder Provenienz gesetzt. Dadurch entsteht zugleich eine abweichende Mitgliedskennung. Lässt eine Mutation ungültiges UTF-8 ausschließlich bei bytegleicher Mitglieds- und Seitenkennung passieren, bleibt das Modellpaket grün. Der Scratch-Fänger führt dieselben ungültigen Bytes in beiden Feldern und erwartet `ErrUngueltig`. | `SPEC-127` Nr. 19 l, B9 und F-6. `TestVerifierUngueltigeMitgliedskennung`, Klasse „Fänger führt nur eine Form der Eingabe“. |

Alle drei Scratch-Fänger waren am unveränderten Prüfstand grün. V-2 fällt unter `AGENTS.md` §3.10, weil der Fehler des Bestandsfängers aus dem Aufbau des nächsten Untertests stammt. Die offenen Nachweise betreffen die Testabdeckung.

## Plan gegen Code und Entscheidungen

| Bezug | Befund |
|---|---|
| §1 und `SPEC-127` Nr. 19 d–h, l | Modell nimmt normalisierte Beobachtungen an, führt Kenntnisse je gerichtetem Quelltripel zusammen und liefert logische Nachweise. Auswahl, Schlüsselabgleich, Kettenvalidierung und Manifest-Publikation liegen laut §1 beim konsumierenden `slice-v2-linknachweis-baseline`. |
| §3, B1–B8 | Quelltripel und Ziele bleiben bytegleich. Teilbelege vereinigen positive Ziele, ein kompatibler Teilbeleg erhält vollständige Evidenz und ein widersprechender lässt beide Belegindizes sowie alle bisherigen Nachweise bestehen. Der Konflikttyp erfüllt beide Sentinel und trägt den Mitgliedsexchange für früheste kollidierende und aktuelle Beobachtung. |
| §3/§6, B9–B11 | Repräsentationsprüfung läuft vor fachlichem Vergleich, Ausgabe erstellt neue Listen. Die Zustandsfolgen des Nullwerts, die Übereinstimmung von Mitglied und Seitenkennung und unveränderte Eingaben sind durch Nr. 19 l entschieden. Den Fängern in §3 und §6 fehlen die in V-1 bis V-3 beobachteten Kombinationen. |
| §3 und Größenmarke | `c268b201` brachte Nr. 19 l und den Modell-Schnitt vor Produktcode `6297d6df`. Die Größenmarke liegt in `c8d3e1c9` vor Produktcode. Elf Zusagezeilen der Klasse `andere`, 250 Produktcode-Zeilen und null Fakes stimmen mit der Schätzung 1130 und der Marke 1600 nach `SPEC-128` Nr. 1 überein. Der Fix ändert nur Testdatei und Plan. |
| §6, Prüfgrenzen | Offen gelegte Grenzen betreffen zusätzliche Schlüsselalphabete und -längen, andere Kettenlängen und mehr als eine ungültige Rohbytefolge im selben Feld. Die drei zusätzlichen Fänger-Lücken betreffen bereits geführte Status- und Seitenformen. |

## Übergabe

Die drei offenen Nachweise gehen an den Planner. §5 verlangt eine Verifikation ohne offenes MEDIUM. Der Planner übernimmt die Verifikationskennung `2026-12-16-slice-v2-linknachweis-modell-verifikation` in den Plan und den zugehörigen Evidence-Eintrag.

`verifier_test.go` im Scratchpad und dieser Bericht wurden auf Rohbytes gegengelesen. Prüfbelege und einzelne Diagnosen der eigenen Läufe liegen unter `/tmp/linknachweis-verifier/`.
