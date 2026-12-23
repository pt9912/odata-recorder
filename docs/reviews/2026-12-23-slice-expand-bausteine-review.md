# Review-Report: slice-expand-bausteine — 2026-12-23

**Review-Art:** Code

**Gegenstand:** `slice-expand-bausteine`, exakter HEAD `c2dcaddc9d55681c19e94e3e348be9d4962c5bce`, Tree `21c99ba0234f5732da219b540fcb3b4451420bf2`, Messbasis `aa6800c773eec69f4539db852b75065984433795`. Zwölf Blockpfade, Messung 1539 Einfügungen und 9 Löschungen = 1548 von 1900. Der Diff enthält die A-Lieferung sowie Plan-/Verweisnachzüge und den übernommenen gemeinsamen Gegenprobenstand.

**Skill:** `.harness/skills/reviewer.md` @ `c2dcaddc` · **Modell:** GPT-6 (Codex) · **Datum:** 2026-12-23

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

**Eingangs-Kontext** (die Verträge, gegen die geprüft wurde)

- Plan `slice-expand-bausteine` §1, §3 A1–A12/G1/G2 samt Messungen, §4, §6 samt Randformen, Prüfgrenzen und Zusatztabelle. Die Empfänger `slice-expand-ausfuehrung`, `slice-expand-schreiber`, `slice-v2-expand-bausteine` und `slice-v2-datenbasis-ohne-bedingung` tragen die Annahmen ihrer Lieferungen in §1.
- `LH-FA-16`, `LH-RB-01`, `LH-FA-17` (V2-Marker); `SPEC-264` Nr. 1 bis 4, `SPEC-263` Nr. 1 bis 6, `SPEC-262` Nr. 4 und 6, `SPEC-125` Nr. 1, 5, 7, 9 bis 14, `SPEC-171` Nr. 6, `ARC-001` und `ARC-004`.
- [ADR-0001](../plan/adr/0001-implementierungssprache-go.md), [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) sowie der übernommene Gegenprobenstand nach [ADR-0005](../plan/adr/0005-gegenproben-ausserhalb-der-gate-kette.md).
- `AGENTS.md` §3, `harness/README.md`, `v6.18.1` · `regelwerk/modul-08-agentenrollen.md` und `regelwerk/modul-10-review-harness.md`.
- Frühere Review-Findings am Modul (Kennungen der Läufe): `2026-11-18-slice-expand-parser-1`, `2026-11-22-slice-expand-validator-review`, `2026-11-01-slice-v2-metadaten-review`, `2026-12-02-slice-metadata-xml-typen-review`, `2026-12-16-slice-v2-linknachweis-modell-review`, `2026-12-22-slice-v2-linknachweis-baseline-review`. Insbesondere Eingabeachsen, Fehlerwert, vollständiges Positionsraster, Detektor-Zweig, Kommentar/Plan und Bestandstests.

---

## Eigene Mutationen

Quellarchiv direkt aus dem genannten HEAD, SHA256 `c7f5451653d3b87af4dc3b41b9bb8eaff22cb843e03185c441538d05a56662cc`. Getrennte Container für Unit und Race, je Netzwerk aus, ohne Mount, 4 CPU, 4 GiB Speicher ohne zusätzlichen Swap, unter dem gemeinsamen Rechner-Lock und systemd-Scope mit CPUQuota=400%, MemoryMax=4G, MemorySwapMax=0. Archiv und private Belege mit `docker cp`. Quellbaumhash über jede Datei unter `src` und `tests` im Container vor und nach jedem Austausch geprüft, `dba3abc657cd22d6b423f2e92645f0b5f1c069b001d636891d98e694800be0e3`. Der originale Dateihash ist für jede Variante im Log vor und nach dem Austausch gleich. Die beiden temporären Reviewer-Zeugen wurden allein für zusätzliche Testaufrufe eingefügt und danach entfernt. Originalquellen, Git-HEAD und sauberer Worktree sind unverändert.

Der unabhängige Lauf umfasst 85 Variantenbezeichnungen (korrigierte oder pro Klasse getrennt wiederholte Varianten sind ausgewiesen). 83 Unit-Aufrufe auf vorhandene Fänger: 66 kausal rot, 14 grün, drei Aufbaufälle. Er prüft den vorhandenen A-Vertrag und zusätzliche Gegenfälle zur Kombination von Navigationsart, Eingabefeld, Ergebniselement, zulässigem abstraktem Typ und gemeinsamen Argumenten. Normale Rotdiagnosen bestehen aus dem benannten `--- FAIL` mit der fachlichen Wirkung. Bei grünen vorhandenen Fängern dienen die privaten Reviewer-Zeugen als Aussagebeleg: jede Witness-Nullprobe grün, die gezielt verletzte Zusage ergibt dort rot. R10 und R11 sind Aufbaufehler (entfernter Bestandimport `slices`, Compiler `undefined: slices`), keine Rotbelege. S01/S02 sind isoliert korrigierte Fassungen mit unverändertem Import. E11 war ebenso ein Compiler-Befund (falscher Parametername typ statt t); E11b wiederholt ausschließlich die beabsichtigte Änderung mit dem richtigen Namen. Beide Zusatzproben sind Teil desselben Review-Laufs.

| Lauf | Manifest SHA256 | Log SHA256 | Hostlast vor / nach |
|---|---|---|---|
| Hauptserie R01–R42 | `11ea9dd3909830a0514398034d3cebd4b56fdea2100aee48aa9b30bc253419be` | `c9b93e6e57b81f60baccfd464d2aeb479503ad0363df557ff87836bbac5b85a2` | 18.55/14.74/14.11 / 12.67/14.36/14.35 |
| Zusatzserie S01–S14 | `c5d433e00ab660815eaac5e497a153980b0f67d3edecdcb717027d486cfe8492` | `7a7da4b0481cbfbb737adf9ac1d63945cdcf4b7b45af8392398b5e6bbc8dbde6` | 11.85/13.89/14.20 / 9.71/12.26/13.55 |
| Randformen E01–E28 | `51dedb4545b43e3c67adee851558a31cb8ddfe2bd2a61332c2eb931ff87d4334` | `cc519a198447b04ac042994d06bdb7b7907b9309700a422691abe6b14b0c9df9` | 11.02/11.99/13.16 / 10.32/12.23/13.15 |
| E11b Korrektur der Probe | `63b259d020cd0e9b11d28e4232951a0dcac659dfbdb3852ffd75b37a04165f67` | `8c22cc3b89098d328f99276698b6c909c4fa20e8bbfb67df27ef04d9f96c0e1d` | 10.32/12.23/13.15 / 10.05/12.11/13.10 |

Logs im privaten Scratch `review-expand-a-c2dc/run.log` sowie `review-expand-a-c2dc/supplement/run.log` und `review-expand-a-c2dc/edges/run.log` sowie `review-expand-a-c2dc/edge-repair/run.log`, je Exit 0 des Treibers; die Zeilen `RESULT` unterscheiden fachlich rot, grün, Aufbau und Detektor. Zeit und Hostlast je Prozess sind dort protokolliert. Messender: Reviewer. Messende der Läufe 2026-12-23 00:58:57 CET, 2026-12-23 01:02:14 CET, 2026-12-23 01:08:28 CET, 2026-12-23 01:08:38 CET. Unit-Image `sha256:3bc7efdf7ca31575a719045683a46829757c52acf2c97337d3eb424e29dc538a`, Race-Image `sha256:ffb2c14ba9f21e91e4b1fd7b1044f917923b059f5d53a0a365d72522914c87e1`. Der Implementer-Vollgatebeleg für den exakten sauberen HEAD liegt mit Exit 0 und Log-SHA256 `18a6add22dcfc9857d6fa0eac52edca0d22b433153ce360683d3d196fce1e244` vor; Stempel `21cc6e9880ef04fa30b81d5558cebd22834dcc3fa366f918a6ca88d20deb84a7`. Kein erneut gefahrener Vollgate-Lauf in der Reviewer-Rolle.

| Variante | Ausgeführter Fänger/Zeuge (Go-Muster) | Beobachtung |
|---|---|---|
| `R01-A1-Partner-Pfad` | `^TestVertrag$/^NavigationPartner$` | rot 1/1 |
| `R02-A1-Collection-Partner` | `^TestVertrag$/^Navigation` · `^TestReviewerCollectionPartner$` | grün 1/1 · Zeuge rot 1/1 |
| `R03-A2-Referenz-vertauscht` | `^TestVertrag$/^NavigationBedingungen$` | rot 1/1 |
| `R04-A2-Kindfremd` | `^TestVertrag$/^NavigationBedingungen$` | rot 1/1 |
| `R05-A2-Collection-Liste` | `^TestVertrag$/^Navigation` · `^TestReviewerCollectionConditions$` | grün 1/1 · Zeuge rot 1/1 |
| `R06-A3-32-Grenze` | `^TestVertrag$/^NavigationBedingungenGrenze$` | rot 1/1 |
| `R07-A3-Collection-Ueberlauf` | `^TestVertrag$/^Navigation` · `^TestReviewerCollectionLimit$` | grün 1/1 · Zeuge rot 1/1 |
| `R08-A4-Konstruktfund` | `^TestVertrag$/^NavigationBedingungen$` | rot 1/1 |
| `R09-A4-Partner-Validierung` | `^TestVertrag$/^NavigationPartner$` | rot 1/1 |
| `R10-A5-Listenalias` | `^TestModellBedingungenKopie$` | Aufbaufehler |
| `R11-A5-nilform` | `^TestModellBedingungenKopie$` | Aufbaufehler |
| `R12-A5-Markerverlust` | `^TestModellBedingungenKopie$` | rot 1/1 |
| `R13-A5-V2-Partner` | `^TestLinkbedingungKeineReferenzangaben$` | rot 1/1 |
| `R14-A5-V2-Marker` | `^TestLinkbedingungDeklaration$` | rot 1/1 |
| `R15-A6-Ziel-FK` | `^TestBeziehungenEntity$` | rot 1/1 |
| `R16-A6-Singular-Partner` | `^TestBeziehungen` · `^TestReviewerSingularPartner$` | grün 1/1 · Zeuge rot 1/1 |
| `R17-G1-Reihenfolge` | `^TestBeziehungenEntity$` | rot 1/1 |
| `R18-A7-Quelle-Ziel` | `^TestBeziehungenCollection$` | rot 1/1 |
| `R19-A7-Eigene-fehlen` | `^TestBeziehungen` · `^TestReviewerCollectionOwnEmpty$` | grün 1/1 · Zeuge rot 1/1 |
| `R20-A7-Eigene-Vorrang` | `^TestBeziehungen` · `^TestReviewerCollectionOwnValid$` | grün 1/1 · Zeuge rot 1/1 |
| `R21-A8-OR-Selektor` | `^TestBeziehungenBinding$` | rot 1/1 |
| `R22-A8-letztes-Binding` | `^TestBeziehungenBindingPositionen$` | rot 1/1 |
| `R23-A8-Typkette` | `^TestBeziehungenBinding$` | rot 1/1 |
| `R24-A9-Null-Keys` | `^TestBeziehungen` · `^TestReviewerZeroKeys$` | grün 1/1 · Zeuge rot 1/1 |
| `R25-A9-Duplikat` | `^TestBeziehungenUntauglich$` | rot 1/1 |
| `R26-A9-EDM-Gleichheit` | `^TestBeziehungenUntauglich$` | rot 1/1 |
| `R27-A9-Unterstuetzt` | `^TestBeziehungenUntauglich$` | rot 1/1 |
| `R28-A9-Einseitige-Property` | `^TestBeziehungenUntauglich$` | rot 1/1 |
| `R29-A10-PartnerCollection` | `^TestBeziehungenPartnerUntauglich$` | rot 1/1 |
| `R30-A10-Rueckbinding` | `^TestBeziehungenPartnerBindingPositionen$` | rot 1/1 |
| `R31-G2-Rueckpartner` | `^TestBeziehungenPartnerUntauglich$` | rot 1/1 |
| `R32-A11-Rang` | `^TestBeziehungenFehler$` | rot 1/1 |
| `R33-A11-Teilergebnis` | `^TestBeziehungenFehler$` | rot 1/1 |
| `R34-A11-Ziel-Sammlung` | `^TestBeziehungen` · `^TestReviewerMixed$` | grün 1/1 · Zeuge rot 1/1 |
| `R35-A11-Fehlerwert` | `^TestBeziehungen` · `^TestReviewerErrorValue$` | grün 1/1 · Zeuge rot 1/1 |
| `R36-A12-Modell-schreibt` | `^TestBeziehungenArgumenteUnveraendert$` | rot 1/1 |
| `R37-A12-Knoten-schreibt` | `^TestBeziehungenArgumenteUnveraendert$` | rot 1/1 |
| `R38-A12-Paaralias-in-Ergebnis` | `^TestBeziehungen` · `^TestReviewerPairOwnership$` | grün 1/1 · Zeuge rot 1/1 |
| `R39-A12-geteilter-Ausgabepuffer` | `^TestBeziehungenEigenstaendig$` · `^TestBeziehungenParallel$` | rot 20/20 · 20/20 Prozesse mit Race |
| `R40-A12-geteilter-Bedingungspuffer` | `^TestVertrag$/^NavigationGleichzeitig$/^Wirkung$` · `^TestVertrag$/^NavigationGleichzeitig$/^Parallel$` | rot 20/20 · 20/20 Prozesse mit Race |
| `R41-A12-gemeinsamer-Knoten` | `^TestBeziehungenParallel$` · `^TestReviewerSameArgs$` | Bestand 0/20 Prozesse mit Race · Zeuge 20/20 Prozesse mit Race |
| `R42-A12-gemeinsames-Modell` | `^TestBeziehungenParallel$` · `^TestReviewerSameArgs$` | Bestand 0/20 Prozesse mit Race · Zeuge 20/20 Prozesse mit Race |
| `S01-A5-Listenalias-korrigiert` | `^TestModellBedingungenKopie$` | rot 1/1 |
| `S02-A5-nilform-korrigiert` | `^TestModellBedingungenKopie$` | rot 1/1 |
| `S03-A5-Konstruktoralias` | `^TestModellBedingungenKopie$` | rot 1/1 |
| `S04-A5-EntityTypesalias` | `^TestModellBedingungenKopie$` | rot 1/1 |
| `S05-A5-EntityTypealias` | `^TestModellBedingungenKopie$` | rot 1/1 |
| `S06-A9-Duplikat-isoliert` | `^TestBeziehungenUntauglich$` | rot 1/1 |
| `S07-A9-Anzahl-isoliert` | `^TestBeziehungenUntauglich$` | rot 1/1 |
| `S08-A11-ZielSet-isoliert` | `^TestBeziehungen` · `^TestReviewerMixed$` | grün 1/1 · Zeuge rot 1/1 |
| `S09-A11-Sammlung-isoliert` | `^TestBeziehungen` · `^TestReviewerMixed$` | grün 1/1 · Zeuge rot 1/1 |
| `S10-G2-widersprechender-Rueckpartner` | `^TestBeziehungenPartnerUntauglich$` | rot 1/1 |
| `S11-A12-geteilter-Berichtspuffer` | `^TestVertrag$/^NavigationGleichzeitig$/^Wirkung$` · `^TestVertrag$/^NavigationGleichzeitig$/^Parallel$` | rot 20/20 · 20/20 Prozesse mit Race |
| `S12-A4-Rang-des-Bestandsfehlers` | `^TestVertrag$/^NavigationBedingungenBericht$` | rot 1/1 |
| `S13-A2-Opaker-Inhalt` | `^TestVertrag$/^NavigationBedingungen$` | rot 1/1 |
| `S14-A9-Null-Keys-beide-Richtungen` | `^TestBeziehungenUntauglich$` · `^TestReviewerZeroKeys$` | grün 1/1 · Zeuge rot 1/1 |
| `E01-A1-Attribut-fehlt` | `^TestVertrag$/^NavigationPartner$` | rot 1/1 |
| `E02-A1-fremdes-Attribut` | `^TestVertrag$/^NavigationPartner$` | rot 1/1 |
| `E03-A1-geerbter-Partner` | `^TestVertrag$/^NavigationPartner$` | rot 1/1 |
| `E04-A2-fehlendes-Paar` | `^TestVertrag$/^NavigationBedingungen$` | rot 1/1 |
| `E05-A2-Quelle-Trim` | `^TestVertrag$/^NavigationBedingungen$` | rot 1/1 |
| `E06-A2-Ziel-Trim` | `^TestVertrag$/^NavigationBedingungen$` | rot 1/1 |
| `E07-A2-fremdes-Attribut` | `^TestVertrag$/^NavigationBedingungen$` | rot 1/1 |
| `E08-A3-Ueberlauf-Singular` | `^TestVertrag$/^NavigationBedingungenGrenze$` | rot 1/1 |
| `E09-A5-V2-Bedingungen` | `^TestLinkbedingungKeineReferenzangaben$` | rot 1/1 |
| `E10-A5-Leerform-nil` | `^TestModellBedingungenKopie$` | rot 1/1 |
| `E11-A6-falsche-Keymenge` | `^TestBeziehungenEntity$` | Aufbaufehler |
| `E12-A9-Kind-statt-Navigationsziel` | `^TestBeziehungenUntauglich$` | rot 1/1 |
| `E13-A7-falsche-Quellkeys` | `^TestBeziehungenCollection$` | rot 1/1 |
| `E14-A8-erster-Slash` | `^TestBeziehungenBinding$` | rot 1/1 |
| `E15-A8-Fehlendes-Binding` | `^TestBeziehungenBinding$` | rot 1/1 |
| `E16-A8-Zieltyp-ungeprueft` | `^TestBeziehungenBinding$` | rot 1/1 |
| `E17-A9-fehlendes-Ziel` | `^TestBeziehungenUntauglich$` | rot 1/1 |
| `E18-A10-leerer-Partner` | `^TestBeziehungenPartnerUntauglich$` | rot 1/1 |
| `E19-A10-Pfad-Partner` | `^TestBeziehungenPartnerUntauglich$` | rot 1/1 |
| `E20-A10-exaktes-Partnerziel` | `^TestBeziehungenPartnerUntauglich$` | rot 1/1 |
| `E21-A10-Pflicht-Rueckbinding` | `^TestBeziehungenPartnerUntauglich$` | rot 1/1 |
| `E22-A10-erster-Rueckbinding` | `^TestBeziehungenPartnerBindingPositionen$` | rot 1/1 |
| `E23-A11-unbekanntes-Set` | `^TestBeziehungenFehler$` | rot 1/1 |
| `E24-A11-unbekannter-Typ` | `^TestBeziehungenFehler$` | rot 1/1 |
| `E25-A11-nil-Knoten` | `^TestBeziehungenFehler$` | rot 1/1 |
| `E26-A11-leerer-Knoten` | `^TestBeziehungenFehler$` | rot 1/1 |
| `E27-A11-Doppelname` | `^TestBeziehungenFehler$` | rot 1/1 |
| `E28-A12-Alias-gleicher-Aufruf` | `^TestBeziehungen` · `^TestReviewerRepeatedOwnership$` | grün 1/1 · Zeuge rot 1/1 |
| `E11b-A6-falsche-Keymenge` | `^TestBeziehungenEntity$` | rot 1/1 |

## Auflösung der Planzeilen

| Zusage | Eigene Proben, kausaler Nachweis und Grenze |
|---|---|
| A1 | R01 Pfad verändert, E01 fehlendes Attribut, E02 fremdes Attribut und E03 geerbter Partner → rot. R02 nur Collection-Partner getrimmt → bestehende Navigation-Vertragstests grün, Zeuge rot bei Partner mit Leerraum. Die übrigen Wert-/Namespaceformen und geerbten Modellzugriffe sind in der vorhandenen Suite ablesbar; unbeschränkte Wertfolgen mit Grund und Folge in §6. F-1. |
| A2 | R03 vertauschte Attributwerte → rot; R04 fremder EDMX-Constraint gelesen → rot; S13 opaker Nachfahre gelesen, E04 fehlende Paarangabe, E05/E06 getrimmte Werte, E07 fremdes Attribut → rot. R05 bei Collection allein erstes Paar bewahrt → Bestand grün, Zeuge rot. Die vorhandenen Positions- und Attributgeneratoren führen N als Singular, M als Collection mit einer festen Angabe; §6 nennt weitere Wertfolgen und Positionskombinationen. F-1. |
| A3 | R06 Grenze 32 ausgeschlossen, E08 Überlauf behält Präfix → rot. R07 Collection-Überlauf behält 32 Paare → Bestand grün, Zeuge rot. Die Längen 0–65 und Nachbar-/Namensraumpositionen sind für N im Raster geführt; über 65 als Negativ mit Folge und Grund in §6. F-1. |
| A4 | R08 Fund entfällt, R09 Partner-Pfad als Verstoß, S12 derselbe Verstoß verdeckt bestehenden Metadatenfehler → rot. Die unveränderten Fund-/Decoderpfade und die Fehler-Nullwerte des Readers aus SPEC-125 stehen unter den Bestandstests; neue Angaben bleiben reine Metadatenwerte. |
| A5 | R12/R13/R14 und E09 Marker-, V2-Partner- und V2-Bedingungs-Verletzungen rot. S01/S02 sowie E10 Kopie und beide Leerformen, S03–S05 jeder der drei Zugriffspfade isoliert rot. Der V2-Contractvergleich bleibt vollständig (DeepEqual) und die V2-Angaben leer; die Grenze nicht modellierter weiterer Formen steht in §6. |
| A6 | R15 falsches Zielpaar und E11b falsche Zielschlüsselmenge rot; G1 R17 Reihenfolge rot. R16 fälschliche Pflicht eines leeren Partners bei Singular grün; gültige eigene Bedingung mit Partner-Angabe im Zeugen rot. F-2. |
| A7 | R18 Umkehrung fehlt, E13 falsche Quellschlüsselmenge rot. R19 leere eigene Bedingungen verboten sowie R20 taugliche eigene Bedingungen bevorzugt grün; Zeugen weisen Fehlabweisung bzw. falschen Paarwert nach. F-2. |
| A8 | R21 ODER-Selektor, R22 letzte Bindung statt Eindeutigkeit, R23 Typkette falsch, E14 Slash-Position, E15 fehlendes Binding und E16 Typverträglichkeit → rot. Der vorhandene Generator setzt die Einzel-/Doppelpositionen; Mischungen höherer Multiplizität, weitere Typ-/Namensfolgen und Listen über 32 haben explizite Grenzen und Folgen in §6. Singleton ist aus Sicht des Modells ein nicht vorhandenes Entity-Set, der Fehlerwert ist identisch. |
| A9 | R25, S06 Duplikat und fremder Schlüssel, S07 Anzahl, R26 Typgleichheit, R27 Unterstützung, R28 fehlende Quelle, E17 fehlendes Ziel und E12 gebundener Kindtyp statt N.Target → rot. Mehr Bedingungen als Schlüssel sind bei zugleich unverletzter Eindeutigkeits-/Mitgliedschaftszusage unmöglich (Schubfachprinzip): ein isoliertes Entfernen der oberen Anzahlschranke kann keine weitere gültige Menge erzeugen, die Suite führt die Überzahl mit doppeltem Schlüssel. R24/S14 leere Bedingungen bei schlüssellosem abstraktem Typ → Bestand grün, Zeugen rot. F-3. |
| A10 | R29 Collection-Partner akzeptiert, R30 falsche Rückbindung, E18 leerer Partner, E19 Partner-Pfad, E20 nur exakter Partnerzieltyp, E21 Rückbinding-Pflicht, E22 nur erste Rückbindung → rot. A10-Generator prüft jede Position eines Widerspruchs; mehrere Fehler-Bindings mit identischem Fehlerwert und ungeführte gemischte Positionen stehen mit Maß, Grund und Folge in §6. G2 separat. |
| A11 | R32 Rang eines unbekannten Namens hinter früherem fachlichen Verstoß, R33 echtes nichtleeres Teilresultat, E23/E24 unbekanntes Set/Typ, E25/E26 nil/leerer Knoten, E27 Doppelname → rot. R34/S08/S09 Ergebnis-ZielSet bzw. Kardinalität vom ersten Element übernehmen sowie R35 indirekter Fehlerwert → Bestand grün, Zeugen rot. Gleiche fachliche Fehlertypen haben auf jedem der 5456 Positionspaare identischen vollständigen Rückgabewert; interne Reihenfolge unbeobachtbar, §6 benennt 0 von 5456, Grund und Folge. Die direkten längeren Knoten sind bis 33 belegt, weitere Längen ausdrücklich negativ. F-4/F-5. |
| A12 | R36/R37 sichtbare Argumentänderungen → rot. R39, R40 und S11 geteilte Ausgabe, Bedingungen, Fund-Slots → je 20 Wirkungsläufe und 20 einzelne Race-Prozesse; R38 Alias gleichartiger Paarlisten innerhalb eines Ergebnisses und E28 gleiches Paarergebnis bei wiederholtem Aufruf bleiben im Bestand grün, Zeugen rot. R41/R42 gleiche Knoten- bzw. Modellargumente je Aufruf schreiben lassen, ohne sichtbaren Wertunterschied: 20/20 Detektorprozesse im Bestand grün, je 20/20 Race-Prozesse beim gemeinsamen Argument-Zeugen rot. F-6/F-7. |
| G1 | R17 Reihenfolge vertauscht → rot. 2P−1 von (n!)² Ordnungspaaren je Richtung, nicht geführte Kombinationen in §6 mit Grund (Wachstum) und Folge (abweichende Paarliste). |
| G2 | R31 Pflicht des Rückpartners und S10 widersprechender nichtleerer Rückpartner abgewiesen → rot. Der Vertrag prüft Gegenseitigkeit nicht (explizites Negativ SPEC-264 Nr. 3 c und *Ungeprüft*), mögliche widersprüchliche Dokumente werden gemäß N und P aufgelöst. |

## Raten der Nebenläufigkeitsproben

Je Wirkungsprobe R39, R40 und S11 genau 20 Wiederholungen eines gezielten Fängers in einem Prozess. Die Detektorläufe verwenden `go test -race -count=1` je Prozess. Der Hauptlauf enthält 120 getrennte Mutations-Race-Prozesse (40 mit geteilten Puffern und 80 für die gemeinsame-Argument-Klasse, jeweils Bestand und Zeuge), das Supplement 20. Die Nullproben im jeweiligen Container vor und nach den Serien sind grün. Die Wirkungsläufe sind 20/20 je Variante rot. Die Race-Läufe der geteilten Puffer sind 20/20 rot je Variante mit Detektorwarnung aus der veränderten Speicherstelle. R41/R42 sind je 0/20 mit Detektor im vorhandenen Fänger, je 20/20 mit Detektor beim gemeinsamen-Argument-Zeugen. Kein Rate-Schluss aus einem einzigen Prozess mit mehreren Race-Wiederholungen. Last vor und nach jedem Prozess, Messende und vollständige Diagnose stehen in den Logs. Die Werte beziehen sich auf die gemessene Hostlast und den Reviewer als Messenden.

## Rohbytes

Die zwölf geänderten Produkt-/Testpfade sowie die privaten Dateien model-witness.go und csdl-witness.go aller Serien sind auf Rohbytes gegengelesen (LC_ALL=C grep -P für Backslash-u-Folgen, BOM, NBSP und die Nullbreiten-/Zeilentrenner; kein Treffer). Die Unicode-Fälle der gelieferten Fixtures entstehen u. a. aus den Rune-Werten 0x03b1 und 0x00a0; der Reviewer-Zeuge in der Hauptserie enthält die anhand seiner Bytes gegengelesene gewöhnliche Zeichenkette Verändert (UTF-8 c3 a4 für ä). Der geschriebene Review-Report trägt die unveränderte Normvorlage und ist ebenfalls auf Rohbytes gegengelesen.

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill
— diese Zeile gehört zum eingefrorenen Report.


| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | A1–A3 führen die Attribut-, Listen- und Grenzformen nur an der Singularnavigation N, während Collection M stets Partner Nachbar und genau ein Paar hat. R02, R05 und R07 bleiben in den Navigation-Vertragstests grün (je 1/1) und verlieren bzw. verändern beim Collection-Zeugen den Partner mit Leerraum, das zweite Paar oder lassen bei 33 Kindern 32 Paare stehen (je 1/1 rot); die ungeführte Navigationsart kann damit eine ungültige Collection als auflösbar oder eine gültige zusammengesetzte Beziehung als nicht unterstützt erscheinen lassen. | AGENTS.md §3.15, §3.17; SPEC-264 Nr. 2 a–c | `src/hexagon/ports/outbound/outboundtest/metadata_codec_expand.go` · `func navDokument`, `Type="Collection(Ns.T)" Partner="Nachbar"` | ja — R02/R05/R07 plus eigene Zeugen | Fänger führt nur eine Form der Eingabe |
| F-2 | MEDIUM | Für A6 steht Partner in Singular-Fixtures durchweg leer, für A7 sind die eigenen Bedingungen von N stets nichtleer und untauglich. R16/R19/R20 bleiben in allen TestBeziehungen grün und liefern im Zeugen E6001 bei gültigem Singular-Partner oder leerer eigener Collection-Bedingung bzw. QK0/ZK0 statt QK0/ZF0 bei tauglicher eigener Collection-Bedingung (je 1/1 rot). | AGENTS.md §3.15; SPEC-264 Nr. 3 b, c | `src/hexagon/model/beziehung_test.go` · `n := model.NavigationProperty{Name: "N"`, `n.Bedingungen = []model.Referenzbedingung{{Property: "fremd"` | ja — R16/R19/R20 plus eigene Zeugen | Fänger führt nur eine Form der Eingabe |
| F-3 | MEDIUM | A9 führt Schlüssellängen ab 1 und lehnt leere Bedingungen dadurch auch allein mittels Längenvergleich ab. R24/S14 entfernen ausschließlich das Nichtleer-Prädikat, bleiben im vorhandenen Fänger grün und liefern bei gültigem abstraktem Typ ohne Schlüssel eine erfolgreiche Beziehung mit leerer Paarliste (Zeuge E6001 erwartet); SPEC-125 Nr. 9 g und dessen Ungeprüft lassen abstrakte Entity-Sets ohne Schlüssel zu. | AGENTS.md §3.12, §3.15; SPEC-264 Nr. 3 b, c | `src/hexagon/model/beziehung_test.go` · `func TestBeziehungenUntauglich`, `for n := 1; n <= 32; n++` | ja — R24/S14 plus eigene Zeugen | Fänger führt nur eine Form der Eingabe |
| F-4 | MEDIUM | A11 stellt Mehrfachknoten durchweg als Singularnavigationen auf dasselbe Zielset zusammen, sodass R34 und die einzeln isolierten S08/S09 (ZielSet oder Sammlung aus dem ersten Ergebnis) im bestehenden Fänger grün bleiben. Der Zeuge mit den zwei gültigen Navigationen N/M zu Ziele/Weitere und Singular/Collection zeigt jeweils falsches Ergebnis in der zweiten Beziehung. | AGENTS.md §3.15; SPEC-264 Nr. 4 | `src/hexagon/model/beziehung_test.go` · `func bezMehrfach()`, `Target: "Ziele"` | ja — R34/S08/S09 plus eigene Zeugen | Fänger führt nur eine Form der Eingabe |
| F-5 | MEDIUM | Der Fehlerfänger A11 verwendet errors.As und Text-/Sentinel-Vergleiche; R35 gibt bei unverändertem E6001 und Fehlertext einen Wrapper zurück und bleibt in allen TestBeziehungen grün. Der Zeuge sieht den dynamischen Typ `*fmt.wrapError` anstelle des in SPEC-264 Nr. 4 genannten `*model.ExpandFehler` (SPEC-263 Nr. 3 fordert genau diesen Fehlerwert, keinen anderen Fehler). | AGENTS.md §3.15; SPEC-264 Nr. 4, SPEC-263 Nr. 3 | `src/hexagon/model/beziehung_test.go` · `func bezFehler`, `!errors.As(err, &e)` | ja — R35 plus eigener Zeuge | Zusage über Fehlerform ohne Typ-Fänger |
| F-6 | MEDIUM | A12 und §1 versprechen eigene Paarlisten je Beziehung und unabhängige Ergebnisse bei Wiederholung; der vorhandene Wirkungstest ändert allein die Ausgabe eines anderen Aufrufs mit abweichenden Paarwerten. R38 und E28 bleiben in allen TestBeziehungen grün und ändern im Zeugen beim Ändern einer Paarliste zugleich eine weitere Beziehung desselben Ergebnisses bzw. die Paarliste eines früheren identischen Aufrufs. | AGENTS.md §3.15, SPEC-264 Nr. 4, Plan §1 und A12 | `src/hexagon/model/beziehung_test.go` · `func TestBeziehungenEigenstaendig` | ja — R38/E28 plus eigene Zeugen | Ergebnis-Eigentum bei gleichen Paarwerten ungeführt |
| F-7 | MEDIUM | A12 führt in TestBeziehungenParallel je Goroutine ein eigenes Modell und einen eigenen Knoten, sodass identische Argumente nur nacheinander benutzt werden. R41/R42 schreiben den unveränderten Stringwert des Knotens bzw. Modelltyps bei jedem Aufruf; im vorhandenen Fänger 0/20 Race-Prozesse, beim Zeugen mit gemeinsamem Modell und Knoten jeweils 20/20 echte Konflikte: gleichzeitige Aufrufer desselben Modell-/Knotenwertes hätten ein Datenrennen. | AGENTS.md §3.10, §3.15; SPEC-264 Nr. 4 | `src/hexagon/model/beziehung_test.go` · `func TestBeziehungenParallel`, `m := f.modell()`, `o := bezKnoten("N")` | ja — R41/R42 plus eigener Race-Zeuge | Achse gemeinsame Argumente unter dem Detektor ungeführt |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driven/odata/csdl/` (Leser, Member-Rahmen, Auflösung und Fundfolge) | geprüft, ohne Befund im Produktcode; F-1 betrifft Fänger. |
| `src/adapters/driven/odata/csdlv2/` | geprüft, ohne Befund; V2-Marker bleibt unabhängig von leeren neuen Angaben, Gegenproben R13/R14. |
| `src/hexagon/model/` (ServiceModel, Resolver, ExpandFehler; Typ-, Binding- und Property-Pfade) | geprüft, ohne Befund im Produktcode; F-2 bis F-7 betreffen Fänger. Die Kopiepfade, reiner Resolver ohne Port und ctx, abhängige Typkette und vollständige Fehlerform sind im Original nachvollziehbar. |
| `src/hexagon/ports/outbound/outboundtest/` | geprüft; F-1 betrifft die fehlende Navigationstyp-Kreuzachse, bestehender V2-Modellvergleich vollständig. |
| `docs/plan/planning/` | geprüft, ohne weiteren Befund neben F-1 bis F-7; Scope A, B und Ausführung getrennt, aufnehmende Adressen in den Folgeplänen, Messbasis und Marke nachvollziehbar. |
| `harness/` | geprüft, ohne Befund; übernommener Gegenprobenstand, keine Gate-Senkung oder Suppression. |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 7 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Fänger führt nur eine Form der Eingabe · Zusage über Fehlerform ohne Typ-Fänger · Ergebnis-Eigentum bei gleichen Paarwerten ungeführt · Achse gemeinsame Argumente unter dem Detektor ungeführt

## Verdikt

**Merge-blockierend:** ja — sieben MEDIUM-Findings zur Fangweite. Die mutierten Varianten zeigen ausschließlich Verletzungen des Prüfvertrags, keine nachgewiesene Fehlfunktion im unveränderten Produktcode.

**Übergabe:** Findings an den Implementer und die Finding-Klassen an die Slice-Closure §7. Dieser eigenständige Lauf-Beleg ersetzt keine Verifikation; die DoD und Spec-Konformität bleiben Aufgabe des Verifiers.
