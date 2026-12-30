# Slice slice-expand-schreiber: Erweiterungswert und eingebettete Entities schreiben

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-expand-batch](../welle-expand-batch.md).

**Bezug:** `LH-FA-16`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-266` Nr. 1–6 (eingebettete Entities schreiben), `LH-FA-16.a` (Serializer-Contract-Test) · `SPEC-168` Nr. 1, 3, 4, 6, 9 · `SPEC-169`, `SPEC-126` Nr. 9 c, `SPEC-172` Nr. 6 · `SPEC-177` Nr. 6 i, `SPEC-129` Nr. 20 (Ausgabe-Wert und strukturelle Paging-Kopie) · `ARC-001`, `ARC-004`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-expand-schreiber)

**Autor:** pt9912. **Datum:** 2026-12-22.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Der direkt aufrufbare Ausgabe-Wert `model.Erweiterung`/`model.Entity.Erweiterungen` und der V4-JSON-Schreiber liefern eine Ebene eingebetteter Entities nach `SPEC-266`. Der V2-Schreiber nimmt nil oder leer an und weist nichtleere Erweiterungen vor W8 ab. Das Binary weist `$expand` weiterhin mit `501` ab.

Der direkte Serializer-Vertrag umfasst die Prüfung der Zielset-Hierarchie bis zum Navigationstyp, den Besitz der übergebenen Kindlisten und die Rückleseprüfung der geschriebenen Navigationen mit dem vorhandenen Leser. Bei abgeleiteten Eltern nennt das Testmodell auch die geerbten Navigationen (`SPEC-125` Nr. 11).

Der Schreiber führt `Erweiterungen` ausschließlich an der OData-Ausgabe nach `SPEC-266` Nr. 1 bis 5. Der Leser setzt das Feld gemäß Nr. 6 nie. Für die allgemeine JSON-Ausgabe gelesener Entities gilt weiterhin die strukturelle Form nach `SPEC-126` Nr. 12 mit den vorhandenen Listen und dem unveränderten Ergebnis der Probe I2.

**Übernimmt** (Schnitt von [`slice-expand-bausteine`](../done/slice-expand-bausteine.md), ursprünglicher Geber [`slice-expand-ausfuehrung`](../open/slice-expand-ausfuehrung.md), `AGENTS.md` §3.13) den Schreiber eingebetteter Entities samt Modellwert (`SPEC-266` Nr. 1–6): B1–B9/G3, vollständiges Ausgabe-/Fehler-/Wiederholungsraster und Serializer-Contract-Test für `$expand` (`LH-FA-16.a`; Sendungen von `slice-odata-json-schreiben` und `slice-expand-parser` an den ursprünglichen Geber). Der Schreiber verwendet die bestehenden Navigationen des Modells. Die Metadaten-/Resolver-Lieferung ist unabhängig.

**Annahme** von [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) (`SPEC-177` Nr. 6 i): Snapshot wird zuerst geliefert (Planner-Start am 2026-12-22). Dieser Slice hält am ersten gemeinsamen Stand den direkten `PagingFolgen`-Eingang und die Kopien auf strukturelle W beschränkt (B-Paging in §3/6). Nil/leere Erweiterungen sind zulässig und eigenständig, jede nichtleere Eingabe ergibt `model.ErrUngueltig` vor Publikation oder Verdrängung, unabhängig von Inhalt und Position. `Entity.Erweiterungen` ist ein reiner Ausgabewert außerhalb von Entity-State und Manifest (`SPEC-129` Nr. 20).

**Sendung:** [`slice-expand-ausfuehrung`](../open/slice-expand-ausfuehrung.md) nimmt direkte Schreiberprüfung, Ausgabe-Wert und Aufruferpflichten in §1 an (C12/C19, tatsächliche Verknüpfung nach `SPEC-265`); [`slice-v2-expand-bausteine`](../open/slice-v2-expand-bausteine.md) nimmt die später zu erweiternde V2-Abweisung (B8) an. [`slice-v2-expand`](../open/slice-v2-expand.md) nimmt die erst bei verbundener W8-Ausführung gelieferte gültige eine Erweiterungsebene mit eigenständigen Eltern-/Erweiterungs-/Kind-Listen und strukturellen Entity-Kopien nach `SPEC-177` Nr. 6 i an, einschließlich Tiefengrenze und eigenem Fänger. Der Ausführungsvertrag dieser Kombination bleibt dort vor Code zu entscheiden.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Metadaten, Referenzbedingungen und Resolver — [`slice-expand-bausteine`](../done/slice-expand-bausteine.md); die Schreiberform verwendet weder die neuen Paarangaben noch den Resolver.
- Ausführen im Mock, Einhängung des URL-Lesers, Datenprüfung, HTTP-Fehler, Fixtures und Handbuch — [`slice-expand-ausfuehrung`](../open/slice-expand-ausfuehrung.md) (§1 und DoD).
- Import, Entity-State, Schema und Snapshot-Manifest — der Ausgabe-Wert bleibt außerhalb der Ablage nach `SPEC-129` Nr. 20. Der gemeinsame direkte Paging-Besitz ist nach der angenommenen Sendung geprüft.
- Der Leser der Antworten (`ODataCodec`) — er liest die eingebetteten Entities nicht (`SPEC-266` Nr. 6); B7 prüft den bestehenden Leser als Gegenstück.
- V2-Ausgabe der Erweiterungen und kombinierte V2-Expand-/Snapshot-Ausführung — die V2-Weiterführung liefert [`slice-v2-expand-bausteine`](../open/slice-v2-expand-bausteine.md), die kombinierte Ausführung [`slice-v2-expand`](../open/slice-v2-expand.md).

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

- [x] Schreiber und Serializer-Contract-Test für `$expand` (`SPEC-266`, `LH-FA-16.a`): `model.Erweiterung` mit Prüfung, Ausgabe und Rundlauf mit dem Leser, die Version 2.0 lehnt nichtleere Erweiterungen vor W8 ab (Zeilen B1 bis B9), strukturelle Paging-Kopie im gemeinsamen B-/Snapshot-Stand gemäß B-Paging am ersten gemeinsamen Stand.
- [x] `make gates` grün.
- [x] Review durchgeführt, [2026-12-30-slice-expand-schreiber-review](../../../reviews/2026-12-30-slice-expand-schreiber-review.md) liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Unabhängige Verifikation nach dem Review, Report unter `docs/reviews/`, kein offenes HIGH oder MEDIUM.
- [x] Doku-Update, falls ein öffentlicher Vertrag berührt ist. Ein Handbuch-Kapitel entsteht nicht (das Binary antwortet unverändert, kein neuer Code, Schlüssel oder Befehl); §7 nennt das, und das Kataloge-Gate ist grün.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [x] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/model/entity.go` | update | Ausgabe-Wert `model.Erweiterung`/`Entity.Erweiterungen` |
| `src/adapters/driven/odata/jsoncodec/schreiber_bau.go`, `schreiber_expand.go` | update / neu | Prüfung, eine Ausgabeebene, Zuordnung der Kind-Entity zum Zielset, vorhandene Ausgabepuffer und Schreibgrenze |
| `src/adapters/driven/odata/jsoncodec/schreiber_expand_test.go`, `schreiber_format_test.go` | neu / update | B1–B7/B9/G3, direkte Serializer-Vertragsproben und tatsächlich neue Varianten von TestGleichzeitig |
| `src/adapters/driven/odata/jsoncodecv2/schreiber_bau.go`, `schreiber_expand_test.go` | update / neu | nil/leer erhalten, jede nichtleere Erweiterung abweisen (B8) |
| `src/hexagon/model/paging_folgen.go`, `paging_folgen_test.go` | update | B-Paging: additive Ausgabeform darf vor W8 nicht in W eingehen; Kopierbesitz und atomare Abweisung |

**Entscheidungen zum Vertrag:** Gültige eine Ebene im V4-Schreiber nach `SPEC-266` Nr. 1–4; vollständige Prüfung vor Write und unveränderte Kontext-/Schreibgrenze (`SPEC-168` Nr. 1/6/9). V2-Abweisung und nil/leer nach `SPEC-266` Nr. 5, unveränderter Leser nach Nr. 6. B-Paging am ersten gemeinsamen Stand nach `SPEC-177` Nr. 6 i. Kein neuer Fehlercode oder Schlüssel. Alte Golden-, Rücklese-, Fehler- und Gleichzeitigkeitstests bleiben erhalten.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Nummern des ungeschnittenen Plans, B1–B9, G3, B-Paging; Orakel unabhängig von der Funktion):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| B1 | Ein Mitglied je Erweiterung hinter den Properties in der Folge der Navigationen des Typs: Array, `[]`, Objekt, `null`, in Entity und Collection (`SPEC-266` Nr. 3) | `TestSchreiberErweiterung` und `TestSchreiberErweiterungReihenfolge` prüfen null, Objekt und die Längen 0, 1, 2 für eine Sammlung in Entity und Collection bei umgekehrter Übergabe. | Die modellierte Reihenfolge umkehren und beim leeren Einzelpartner false ausgeben. | andere |
| B2 | Verknüpfte Entity: `@odata.id` mit ihrem Set, `@odata.type` und `@odata.etag` wie ein Element, kein Kontext; Stufe `none` ohne Annotationen mit den Mitgliedern (`SPEC-266` Nr. 3) | `TestSchreiberErweiterungAnnotationen` über zwei Stufen, drei Typen, zwei ETag-Formen und beide Zahlformen. `TestSchreiberErweiterungZieltyp` prüft das über zwei Basistypen abgeleitete Zielset. | Set der Anfrage an das Kind reichen und beim zweiten Ableitungsschritt abbrechen. | andere |
| B3 | Zahlform und Escape von `[REDACTED]` gelten in verknüpften Entities (`SPEC-266` Nr. 3) | `TestSchreiberErweiterungWerte` über alle gültigen Texte der acht Wertarten und beide Zahlformen, `TestSchreiberErweiterungAnnotationen` über den Marker im Kind. | Nullform ans Kind reichen und den Marker im Kind überschreiben. | andere |
| B4 | `@odata.context` und `@odata.count` wie ohne Erweiterung; die eingebettete Collection trägt weder Zahl noch Folgelink (`SPEC-266` Nr. 3, 4) | `TestSchreiberErweiterungKontext` mit drei Auswahl- und drei Anzahlformen in beiden Zahlformen. | Bei erweitertem ersten Element auf die äußere Anzahl verzichten. | andere |
| B5 | Jede ungültige Erweiterung ist `ErrUngueltig`, nichts geschrieben: Name, doppelt, Art, Set, Typ des Sets, zwei Entities bei einer Entity, ungültige oder selbst erweiterte Entity (`SPEC-266` Nr. 2) | `TestSchreiberErweiterungUngueltig` und `TestSchreiberErweiterung` über Name, Set, Zieltyp, Sammlung, Anzahl, Kindtyp, Schlüssel, ETag, Properties, Werte, Tiefe und Zyklus. Kindfehler bei Einzel und drei Positionen der Sammlung in Entity und jeder Position der äußeren Collection, bei lebendem und beendetem Kontext. `TestSchreiberErweiterungRundlauf` prüft einen Write. | Eine gültig benannte zweite Ebene mit leerem Einzelpartner zulassen. | andere |
| B6 | Ohne Erweiterungen (`nil`, leer) sind die Bytes unverändert (`SPEC-266` Nr. 1) Der reine Ausgabewert erscheint im strukturellen JSON weder bei einer gelesenen Entity noch in einer gelesenen Seite (`SPEC-126` Nr. 12, `SPEC-266` Nr. 1/6). | Bestehende Golden-Tests und `TestSchreiberErweiterung` für nil und leer. `TestODataCodecVertrag/I2_Ergebnis_gehört_dem_Aufrufer` auf der einzelnen gelesenen Entity. Der Modelltyp beider Wege ist derselbe. | Eine leere Liste mit Speicher ablehnen. Standardausgabe des nil-Feldes liefert null | andere |
| B7 | `ODataCodec` liest den Body zu den Entities der Anfrage, `Uebersprungen` nennt die Navigationen (`SPEC-266` Nr. 6) | `TestSchreiberErweiterungRundlauf` über den Grundtyp und zwei Ableitungen, beide Zahlformen mit je null oder einem Partner, in Entity und Collection. | Der Leser ändert den Namen der übersprungenen Navigation. | andere |
| B8 | `jsoncodecv2` lehnt vor W8 nichtleere Erweiterungen ab, nil und leer bleiben gültig (`SPEC-266` Nr. 5) | `TestSchreiberV2Erweiterung` an allen vier Stellen, nil/leer bytegleich, nichtleer auch bei beendetem Kontext abgewiesen. | Erst zwei Erweiterungen ablehnen. | andere |
| B9 | Der Schreiber ändert die Erweiterungen nicht und behält keinen Verweis, wiederholt und gleichzeitig (`SPEC-266` Nr. 2, `SPEC-168` Nr. 9) | `TestSchreiberErweiterungUnveraendert` und `TestGleichzeitig` mit konkreten unterschiedlichen Erweiterungen auf demselben Schreiber; unabhängige Ausgabe und Argumente je Aufruf; Race-Prozess einzeln und Wirkungs-Fänger ohne Detektor rot in jedem der 20 Läufe | Erste zwei Eingabeelemente vertauschen oder Liste auf Paketebene speichern. | nebenläufig |
| B-Paging | Strukturelle W und eigenständige Kopie (`SPEC-177` Nr. 6 i) | Direkte Veröffentlichung und Seitenübernahme: nil/leer mit freier Kapazität, mutierte Eingabe und Ausgabe; je W-Position nichtleere Erweiterung mit gültiger, fremder und zyklisch verschachtelter Kindform; acht vorhandene Folgen und versuchte neunte, danach gültige Veröffentlichung | Erst zwei Erweiterungen abweisen, leere Liste teilen, Dienst vor Abweisung verwerfen. | andere |
| G3 | Schreiber verwendet die angegebenen gültigen Entities unabhängig von gespeichertem Zustand (`SPEC-266` Nr. 1/2, Ungeprüft) | B1/B5: explizite Argumentwerte und Prüfung ihrer Form; tatsächliche Verknüpfung nach `SPEC-265` bei der Ausführung | Akzeptiertes Negativ: keine zusätzliche Übereinstimmungsprüfung gegen gespeicherte Daten; §6 | andere |

**Größenmarke, Teil des Architect/Planner-Entwurfs:** Dateipfade des direkten Schreiber-Anteils und der späteren B-Paging-Kante. Produktcode ca. 135 Zeilen (Wertform 10, V4-Schreiber 95, V2-Abweisung 10, PagingFolgen 20). Vorhandene Writer-/Ziel-/Reader-Hilfen, keine neuen Port-Fakes/Testserver. Die tatsächlichen PagingFolgen-Pfade werden beim späteren Start bestätigt.

```groessenmarke
basis: caeaa3f861a80dd9a439b235a015d3fafb18c6b7
pfad: src/hexagon/model/entity.go
pfad: src/adapters/driven/odata/jsoncodec/schreiber_bau.go
pfad: src/adapters/driven/odata/jsoncodec/schreiber_expand.go
pfad: src/adapters/driven/odata/jsoncodec/schreiber_expand_test.go
pfad: src/adapters/driven/odata/jsoncodec/schreiber_format_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/schreiber_bau.go
pfad: src/adapters/driven/odata/jsoncodecv2/schreiber_expand_test.go
pfad: src/hexagon/model/paging_folgen.go
pfad: src/hexagon/model/paging_folgen_test.go
produktcode: 135
schaetzung: 1020
marke: 1400
fakes: 0
```

**Betriebsregeln** (gelten für jede Rolle dieses Slice):

- Auf Repo-Dateien kein `sed -i`, kein Heredoc, kein `>>`, kein `awk` und kein Python, nur `Edit`/`Write`; keine Hilfsdateien im Repo-Wurzelverzeichnis (`BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt`).
- Werte mit Escape-Folge, BOM oder Zeichen jenseits von ASCII entstehen aus Bytewerten und werden auf Rohbytes gegengelesen (`AGENTS.md` §3.18); der Bericht nennt die gegengelesene Datei.
- Jeder eigene `docker run` mit `--memory=4g --cpus=4` unter `flock /tmp/odata-recorder-heavy.lock`; Docker sonst nur über `make` (`AGENTS.md` §3.1).
- Mengen sind Generatoren oder Schleifen aus dem Wortlaut der Zusage (Generator-Pflicht, `.claude/commands/implement-slice.md` Schritt 14; Stellen-Regel, Schritt 19; `AGENTS.md` §3.17), nie eine Liste der Fälle, die einfielen.
- Eine Abweichung vom Plan oder eine Rückgabe an eine andere Rolle steht im selben Commit in §6 mit Ausgang *offen* und der Adresse (`AGENTS.md` §3.13). Der Handoff ist **ein Commit für Code und Plan** (`AGENTS.md` §3.9); der Stempel `harness/gegenproben.stempel` entsteht nur im Integrationsschritt, nach dem letzten Commit unter den Eingabepfaden (`BEO-REPO/stempel-gehoert-zu-keinem-committeten-stand`).

**Teilnachweis 2026-12-30 (B1, B2, B5, B6, B8, B-Paging).** Die fokussierten Schreiberprüfungen `TestSchreiberErweiterung` und `TestSchreiberV2Erweiterung` liefen grün. Das erste V4-Orakel erwartete eine doppelte JSON-Maskierung des ETags. Das korrigierte Orakel prüft genau eine Maskierung und den verknüpften Set-Namen. `TestPagingStrukturelleErweiterungen` lief mit Detektor grün. Die übrigen Klassen und der kausale Mutationsnachweis stehen aus.

**Mutationsprobe B1 am 2026-12-30.** Messender Implementer, isolierte Containerkopie der Arbeitsdateien, 4 CPUs und 4 GiB, Hostlast vorher und nachher 11,73/11,00/10,69 → 13,13/11,33/10,80, Protokoll `/tmp/odata-mutationsproben.9nRrri/lauf.log`, SHA256 `309ce67ce4da5a08ac7b9d55f298490d5a5682b4f90091188be726927bf7bbc6`.

| Zusage | Mutation | Roter Fänger | Rate |
|---|---|---|---|
| Eine leere Einzel-Navigation trägt null. | Schreiber setzt false für die leere Einzel-Navigation | `TestSchreiberErweiterungReihenfolge` | 1/1 kausal rot mit Detektor, je ein separater grüner Prozess vor und nach Wiederherstellung, jeweils `-count=1` |

**Ergänzung B1 und B2.** `TestSchreiberErweiterungReihenfolge` stellt die leere, einteilige und zweiteilige Sammlung vor eine leere Einzel-Navigation. Der Aufrufer übergibt die umgekehrte Reihenfolge. Die Ausgabe mit Metadatenstufe `none` wird bytegenau geprüft. Nach Korrektur des Fixture-Helfernamens liefen die V4- und V2-Erweiterungsfälle mit Detektor grün.

**B-Paging, atomare Zurückweisung.** `TestPagingErweiterungenAtomar` belegt bei acht gehaltenen Folgen für jede der drei W-Positionen die Ablehnung der neunten Folge mit Erweiterung, ihre Abwesenheit und den Bestand aller acht Seiten, danach die Verdrängung der ältesten beim nächsten gültigen Eintrag. Der gezielte Detektorlauf mit dem bestehenden FIFO-Fänger und `TestPagingStrukturelleErweiterungen` ist grün.

**Randmutation B5 am 2026-12-30.** Messender Implementer, private Docker-Kopie bei vier CPUs und 4 GiB, Hostlast vor und nach der Probe 13,28/15,25/14,40 → 13,79/15,29/14,42. Log `/tmp/odata-randmutationen.pLxROe/lauf.log`, SHA256 `c0d9901aafa3463e5b9349dccde83fb6aff5b76d87ec3d5098aa00783d8133d3`.

| Zusage | Mutation | Roter Fänger | Rate |
|---|---|---|---|
| Eine doppelte Navigation ergibt einen Fehler vor dem Schreiben. | Doppelprüfung und leeren Namen mit UND verbinden | `TestSchreiberErweiterung` | 1/1 kausal rot mit Detektor und je 1/1 grün vorher und nachher in getrennten Prozessen mit `-count=1` |

**Fokussierter Detektorlauf B1 bis B9 und B-Paging am 30.12.2026.** Der Implementer hat auf `fa39fe3f` mit Arbeitskopie in Docker unter systemd-run und der Rechnersperre bei vier CPUs und 4 GiB die Erweiterungsproben für V4, V2, Paging und `TestGleichzeitig` gefahren. Das erste Rundlaufmodell hatte für die abgeleiteten Typen keine wirksame Navigation. Das Fixture ergänzt die geerbte Navigation nach `SPEC-125` Nr. 11. Die Wiederholung mit `-race -count=1 -trimpath -buildvcs=false` ergab V4 2,268 s, V2 6,207 s und Modell 1,113 s grün. Last vor und nach dem Aufruf 16,68/23,87/22,79 und 19,08/23,98/22,85.

**Gegenproben des Implementers, 30.12.2026.** Private Kopie im gepinnten Race-Container mit vier CPUs und 4 GiB unter der Rechnersperre und systemd-run. Die erste Gruppe begann bei 21,91/24,25/23,11 und endete bei der grünen Gegenprobe B5 vor der Korrektur. Die Last am Abbruch wurde nicht erfasst. Die zweite Gruppe lief von 22,03/23,53/22,99 bis 18,69/22,46/22,66. Die grünen Kontrollen der zweiten Gruppe liefen vor und nach den Mutationen für alle drei Pakete. Jede Zeile B2 bis B8 und B-Paging lief mit Detektor in einem eigenen Prozess mit `-count=1`.

| Zusage | Mutation | Roter Test | Rate |
|---|---|---|---|
| B2, ID im Zielset | Kind erhält das Set Produkte | `TestSchreiberErweiterungAnnotationen` sieht Produkte(2) anstelle von Produkte2(2) | 1/1 |
| B3, Zahlform des Kindes | Nullform des Formats ans Kind | `TestSchreiberErweiterungWerte` sieht I64 als Zahl in der Zeichenkettenform | 1/1 |
| B4, äußere Anzahl | Anzahl bei erweitertem ersten Element auslassen | `TestSchreiberErweiterungKontext` vermisst die Anzahl | 1/1 |
| B5, Verschachtelung | Eine zweite Ebene mit genau einer leeren Einzel-Navigation erlauben | `TestSchreiberErweiterungUngueltig` erwartet ErrUngueltig und erhält nil | 1/1 |
| B6, leere Liste | Leere Liste mit Speicher zurückweisen | `TestSchreiberErweiterung` erhält ErrUngueltig | 1/1 |
| B7, übersprungene Navigation | Den Namen der Navigation im Leser auf Andere setzen | `TestSchreiberErweiterungRundlauf` sieht Andere anstelle von Kategorie | 1/1 |
| B8, V2-Abweisung | Erst zwei Erweiterungen ablehnen | `TestSchreiberV2Erweiterung` erhält nil | 1/1 |
| B-Paging, Kopie | Leeren Erweiterungsspeicher mitkopieren | `TestPagingStrukturelleErweiterungen` meldet beschreibbaren Speicher | 1/1 |
| B-Paging, atomare Zurückweisung | Erst zwei Erweiterungen ablehnen | `TestPagingErweiterungenAtomar` erhält nil bei Folge neun | 1/1 |
| B9, Eingabe | Ersten und zweiten Eintrag im Aufrufargument vertauschen | `TestSchreiberErweiterungUnveraendert` erkennt eine veränderte Eingabe nach dem ersten Aufruf | 20/20 in 1/1 Prozess ohne Detektor, vorher 20/20 grün |
| B9, Parallelität | Liste vor der Prüfung in eine gemeinsame Paketvariable schreiben | `TestGleichzeitig` meldet ein Datenrennen in `schreiber_expand.go` | 5/5 getrennte Prozesse mit Detektor, je `-count=1`, anschließend beide B9-Fänger grün |

Die erste Tiefenmutation war 0/1 rot im neuen B5-Raster. Die Kindnavigation fehlte im Testmodell. Das korrigierte Raster trennt die wirksame Einzel-Navigation des Kindes vom unbekannten Namen. Für das rekursive Argument verweigert bereits die Tiefe jede Auswertung. Der zweite Mutant behält diese Sperre für den Zyklus. Messender für B9 ist der Implementer. Last der gesamten B9-Gruppe 18,69/22,46/22,66 bis 17,36/21,87/22,46. Je Detektorprozess vorher und nachher in der Folge 18,55/22,31/22,61 → 18,18/22,17/22,56, 18,18/22,17/22,56 → 18,18/22,17/22,56, 18,18/22,17/22,56 → 18,09/22,08/22,53 und zweimal 18,09/22,08/22,53 → 18,09/22,08/22,53.

**Zusätzliche Gegenproben auf dem erweiterten Raster.** Der Implementer prüfte in einer dritten Gruppe unter derselben Sperre, im selben Containerformat und mit denselben Grenzen. Hostlast 13,41/18,22/19,61 bis 13,93/17,72/19,37. Die Kontrolle mit Detektor für V4, V2 und Modell war vorher und nachher grün. Jeder Mutant lief mit `-race -count=1` in einem eigenen Prozess.

| Zusage | Mutation | Roter Test | Rate |
|---|---|---|---|
| B1, Modellfolge | Navigationen rückwärts durchlaufen | `TestSchreiberErweiterungReihenfolge` sieht Einzel vor Zielen | 1/1 |
| B2, Vererbung | Die Basissuche am Typ Sonder2 abbrechen | `TestSchreiberErweiterungZieltyp` erhält ErrUngueltig beim gültig abgeleiteten Set | 1/1 |
| B3, Marker | String im Kind durch x ersetzen | `TestSchreiberErweiterungAnnotationen` sieht x im Kind | 1/1 |
| B5, Name | Einen unbekannten Eintrag still auslassen | `TestSchreiberErweiterungUngueltig` erhält nil | 1/1 |
| B5, Ziel | Fehlende Ableitung als gültig behandeln | `TestSchreiberErweiterungUngueltig` erhält nil | 1/1 |
| B-Paging, Bestand | Den Dienst beim Formfehler verwerfen | `TestPagingErweiterungenAtomar` findet Folge eins nicht mehr | 1/1 |

Der vorab gemessene Umfang über die neun Planpfade beträgt 613 Zeilen aus 598 Einfügungen und 15 Löschungen einschließlich Tests. Die Marke beträgt 1400. Die Verifikation bestätigt 613 Zeilen auf denselben Pfaden.

**Gate-Befunde am 30.12.2026 auf der Startbasis mit Arbeitskopie.** Der Implementer fuhr `make -k -j1 gates` in einem begrenzten systemd-Scope mit Docker-Wrapper und Rechnersperre von 16:47:11 bis 17:23:17, Last 20,41/19,84/21,82 bis 16,00/18,79/20,72. Unit und Race meldeten I2 in `src/hexagon/ports/outbound/outboundtest/odata_codec_allaussagen.go` Zeile 284. Die allgemeine Ausgabe trug das neue Feld mit null. Die Markierung am Modellwert beschränkt die Ausgabe auf den direkten OData-Schreiber (§1, §6). Die Größenprüfung zählte den I2-Nachweis als zusätzliche Zeile. Der Nachweis steht mit dem Leerfall in der bestehenden Zeile B6, Schätzung und Marke sind unverändert. Die Lint-Probe meldete im Entity-Schreiber 17 Entscheidungswege und den kognitiven Wert 23 sowie die Übergabe des Testkontexts. Der Leertest steht am Eintritt der Navigationsausgabe. Der Fehlerhelfer beendet den vom Testziel übergebenen Kontext für die Abbruchfälle direkt vor dem Schreiben.

**I2, Wiederholung am 30.12.2026.** Der Implementer prüfte in einer privaten Kopie unter der Rechnersperre mit vier CPUs und 4 GiB im Race-Container. Last 10,63/11,34/15,00 bis 10,59/11,27/14,84. I2 war grün in 1/1 Prozess mit Detektor. Die Entfernung des Tags am Ausgabefeld war in 1/1 eigenem Prozess rot mit der Diagnose `Erweiterungen` gleich null bei I2, Zeile 284. Nach Wiederherstellung bestanden die gezielten Prüfungen mit Detektor und `-count=1` in den vier Paketen Codecvertrag 1,045 s, V4 3,010 s, V2 6,967 s und Modell 1,136 s.

**Größen- und Lintprüfung.** Der erste Wiederholungslauf am 30.12.2026 mit `make -k -j1 lint groessenmarke` von 17:44:02 bis 17:45:24 ergab unter denselben Grenzen 11 Zeilen, S1020, M1400 und Messung 0 vor Commit. Der Sensor misst die Commits. Die Kontextprobe war grün. Die Entity-Ausgabe lag noch bei 16 Entscheidungswegen und einem kognitiven Wert von 21. Die Typsicht prüft die Properties und bildet die Positionstabelle in `pruefeProperties` vor dem Öffnen des Objekts.

Der Detektor meldete im ungeteilten Modellpaket den Abbruch nach 600,091 s bei `TestLiesRueckgabeBackslashStellen`. Die Zeitgrenze bleibt bei 600 s. Der Befund gehört zur laufenden Laufzeitprüfung der Modellpakete. Eine grüne Gesamtprüfung auf dem zusammengeführten Stand steht aus.

**Wiederholung nach der Auslagerung.** Der Implementer fuhr am 30.12.2026 `make -k -j1 lint groessenmarke` von 18:28:06 bis 18:29:38 unter derselben Scope-Grenze. Last 3,87/5,38/7,51 bis 5,87/5,85/7,49. Beide Targets waren grün, die Marke auf der Startbasis 1400 bei elf Zeilen und einer nebenläufigen Zeile. Der anschließende Lauf mit `-race -count=1 -trimpath -buildvcs=false` von 18:29:39 bis 18:29:49 unter derselben Sperre und denselben Grenzen prüfte I2, Erweiterungen, Parallelität, Entities, Properties, ETags, Collections, Rundlauf, Wiederholung, V2 und strukturelle Paging-Fälle. Last 5,87/5,85/7,49 bis 5,74/5,83/7,47. Die Pakete waren grün. Codecvertrag 1,045 s, V4 2,591 s, V2 3,825 s, Modell 1,234 s.

**Unabhängiger Review** auf `bc52d996`: [2026-12-30-slice-expand-schreiber-review](../../../reviews/2026-12-30-slice-expand-schreiber-review.md), neun kausal rote Varianten und grüne Kontrollen, ohne Befund.

**Verifikation** auf dem Review-Stand mit frischem Test- und Race-Lauf, ohne Befund. [2026-12-30-slice-expand-schreiber-verifikation](../../../reviews/2026-12-30-slice-expand-schreiber-verifikation.md)

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Die [Welle](../welle-expand-batch.md) ist gestartet, `welle-mock` liegt in `done/` (vorhandene Schreiber und Modell). `SPEC-266` Nr. 1–6, `SPEC-177` Nr. 6 i und `SPEC-129` Nr. 20 liegen auf main. Einplanung auf der Nebenlinie nach bestätigter Closure von [`slice-v2-linknachweis-baseline`](../done/slice-v2-linknachweis-baseline.md) und Lieferung von [`slice-v2-paging-modi`](../done/slice-v2-paging-modi.md) in `done/`: die gemeinsame direkte PagingFolgen-Formprüfung ist an B übertragen. Bedarf B2/B3 hat bei konkurrierender Arbeit Vorrang. Vor Code bestätigt der Planner die tatsächlichen Pfade und Marke. [`slice-expand-bausteine`](../done/slice-expand-bausteine.md) ist keine Code-Voraussetzung.

- **Schnitt vor Code:** Der bisherige gemeinsame A/B-Umfang ergibt S2280/M3100 aus 24 Grundzeilen und p350/f0 vor B-Paging. A und B haben getrennte vollständige direkte Verträge. B braucht weder die neuen Modellangaben von A noch den Resolver. Der reine Ausgabe-Wert und seine Schreiberprüfung mit eingebetteter Darstellung werden gemeinsam geliefert. B übernimmt beim ersten gemeinsamen Snapshot-Stand die strukturelle Paging-Kopie und atomare Abweisung (B-Paging).
- **Größenrechnung auf der Startbasis:** a1/b10/f0/p135, S1020/M1400 (11 Zeilen einschließlich B-Paging). Keine Schnittfrage. Metrik: Summe der Einfügungen und Löschungen aus `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Blockpfade, Tests eingeschlossen. Paging-Modi und Linknachweis sind integriert. Der Pfadabgleich mit Zeitscheiben ergibt keine gemeinsamen Blockdateien.
- **Kollisionen:** Die auf fb62a064 geprüften unmittelbaren Cursor-/W9-Baseline-Produktpfade sind disjunkt; A schreibt eigene Modell-/CSDL-Pfade. Das additive Entity-Feld koppelt bei bereits gelieferter Snapshot-Funktion an die strukturelle Paging-Kopie nach `SPEC-177` Nr. 6 i; falls Snapshot aktiv ist, muss der erste gemeinsame Stand vor Code und anhand tatsächlicher Pfade geordnet werden. Keine Root-/Mock-/Workspace-Transaktion oder öffentlich aktive Expand-Fähigkeit. Später W8 und V4-Ausführung übernehmen den neuen Schreibervertrag. Weitere tatsächliche Pfade beim Start abgleichen.

**Rückführungen:** `in-progress` → `next` bei abtrennbarer Lieferung nach `SPEC-128`; eine gemessene Überschreitung erhält `ueberschreitung` mit Grund. `in-progress` → `open` bei einer Randform ohne Vertragsort.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make gates` ist grün, unabhängiger Review und Verifikation sind ohne offenes HIGH/MEDIUM, und je zugesagter geprüfter Klasse ist eine Mutation rot gesehen (`AGENTS.md` §3.10); die Closure-Notiz mit Lerneintrag liegt vor.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- G3, Datenabgleich im direkten Schreiber — **Ausgang:** entschieden durch `SPEC-266` Nr. 1/2 und *Ungeprüft*. 0 von unbeschränkt vielen Abweichungen zwischen gegebenen gültigen Entities und gespeichertem Zustand werden dort verglichen, da der Schreiber keinen State-Port hat. Die direkte Ausgabe beruht auf ihren Argumenten; den tatsächlichen Paarabgleich nimmt der Ausführungsplan nach `SPEC-265` an.
- B-Paging, Form und Besitz von W beim ersten gemeinsamen Stand — **Ausgang:** entschieden (`SPEC-177` Nr. 6 i), angenommen vom zuerst gestarteten [Snapshot-Slice](../done/slice-v2-paging-modi.md). Beide Seiten der Kopie prüfen, vollständige Abweisung vor Publikation/Verdrängung, kein neuer Zustand. Die spätere genau eine Erweiterungsebene ist erst bei verbundener W8-Ausführung zu kopieren ([`slice-v2-expand`](../open/slice-v2-expand.md) §1 dort). `TestPagingStrukturelleErweiterungen` prüft je Position das nichtleere Argument in den drei Formen und den Speicherbesitz bei Länge null mit freier Kapazität. `TestPagingErweiterungenAtomar` prüft den vollständigen Bestand nach dem Fehler und die spätere FIFO-Verdrängung.
- Der Ausgabe-Wert ist bis zu seinen Nehmern direkt prüfbar und im Binary ohne Expand-Ausführung nicht aktiv — **Ausgang:** weiter offen bis zur Einbindung. Die Aufruferpflichten bei [`slice-expand-ausfuehrung`](../open/slice-expand-ausfuehrung.md) und [`slice-v2-expand-bausteine`](../open/slice-v2-expand-bausteine.md) sind in deren §1 angenommen.
- Pflichten des Aufrufers gehen bei der Übergabe verloren (`BEO-REPO/sendung-nennt-nicht-alle-pflichten-des-vertrags`): sie stehen mit den Nummern des Vertrags in §1 des Nehmers — **Ausgang:** geprüft durch `2026-12-30-slice-expand-schreiber-review` gegen die drei Empfänger in §1.
- Randformen (`AGENTS.md` §3.12, §3.16): Raster und Zusatztabelle unten; eine Zelle ohne Ort geht an den Architect — **Ausgang:** geprüft durch die Raster B1 bis B9 und B-Paging. Der Tiefenfall B5 hat ein eigenes Modell mit wirksamer Navigation, damit das Argument allein an der zweiten Ebene scheitert.
- Allgemeine JSON-Ausgabe der Entity — **Ausgang:** entschieden durch `SPEC-126` Nr. 12, `SPEC-266` Nr. 1/6 und I2. Bei der strukturellen Ausgabe gilt die vorhandene Form. Der V4-Schreiber setzt Navigationen selbst. Der V2-Schreiber prüft jede Entity vor der Ausgabe. Im Paging gelten die direkte Abweisung und die eigenständige Kopie nach `SPEC-177` Nr. 6 i. Der Manifestpfad verwendet den eigenen `EntityState` nach `SPEC-129` Nr. 20. Der Dienst kodiert seine Paging-Position mit einer eigenen Struktur. Die Admin- und Fehlerausgaben haben eigene Antwortformen.

**Raster *Operation × Argumentart*:**

| Operation | Fehlender, leerer, unbekannter, fremder Wert | Navigation leer | Ziel fehlt oder gelöscht | Ziel nicht nachweislich vollständig | Selbstbezug, Zyklus, Tiefe | Property-Maske, abgeleiteter Typ | Abbruch (Kontext), Wiederholung |
|---|---|---|---|---|---|---|---|
| Ausgabe im OData-JSON | `SPEC-266` Nr. 2 | `SPEC-266` Nr. 3 | `SPEC-266` Nr. 3 (`null`) | gilt nicht: der Schreiber kennt keine Coverage | `SPEC-266` Nr. 2 (keine zweite Ebene) | `SPEC-266` Nr. 3 | `SPEC-168` Nr. 1, 6, 9 |
| Direkte W-Veröffentlichung bei bereits geliefertem Snapshot | Fehlende/nil/leere Erweiterung zulässig und eigene Liste, jede nichtleere Eingabe (gültige, fremde oder zyklische Kindform) `ErrUngueltig` vor Bestandsänderung (`SPEC-177` Nr. 6 i) | gilt nicht: W enthält vor W8 allein Strukturwerte | gilt nicht: keine Auswertung von Zielen | gilt nicht: Coverage bleibt aus der übergebenen Folge | Tiefe > 0 vor W8 ungültig, kein Traversieren (`SPEC-177` Nr. 6 i) | strukturelles W und eigenständige Listen (`SPEC-177` Nr. 6 a/e/i) | kein Modell-ctx; vollständige Prüfung vor Verdrängung, Übernahme/erneute Ausgabe selbständig nach Nr. 6 e–i |
| V2-Ausgabe vor W8 | nil/leer zulässig, nichtleer `ErrUngueltig` (`SPEC-266` Nr. 5) | gilt nicht: keine Erweiterung ausgegeben | gilt nicht: kein Lookup | gilt nicht: kein Coverage-Port | nichtleere Erweiterung abweisen (`SPEC-266` Nr. 5) | unveränderte strukturelle Entity (`SPEC-172` Nr. 6) | `SPEC-168` Nr. 1, 6, 9 |

**Zusatztabelle** (mehrere Verstöße und Modi):

| Paar oder Modus | Ergebnis | Fänger |
|---|---|---|
| zwei ungültige Erweiterungen | `ErrUngueltig`, nichts geschrieben; ein Rang ist nicht beobachtbar (`SPEC-266` Nr. 2) | `B5` |
| Direkte W-Veröffentlichung, B und Snapshot vorhanden | nil/leer strukturell und eigenständig, nichtleer `ErrUngueltig` vor Bestandsänderung (`SPEC-177` Nr. 6 i) | B-Paging |
| Stufe `none` | Mitglieder der Navigationen ohne Annotationen | `B2` |
| Version 2.0 vor W8 | nil/leer gültig, nichtleere Erweiterungen abgewiesen (`SPEC-266` Nr. 5) | B8 |
| Ungültige Erweiterung und beendeter ctx | `ErrUngueltig` vor Kontext-/Schreiboperation (`SPEC-168` Nr. 1/6) | B5/B8 |
| Gleicher Schreiber, verschiedene Erweiterungswerte | unabhängige Ausgabe, unveränderte Eingaben (`SPEC-168` Nr. 9) | B9 |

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

**Lieferung.** Das Vollgate auf 400a8925 einschließlich Katalogprüfung ist grün. [Review](../../../reviews/2026-12-30-slice-expand-schreiber-review.md) und [Verifikation](../../../reviews/2026-12-30-slice-expand-schreiber-verifikation.md) auf dem Lieferstand bis ce02cbcf schließen ohne offene Befunde. Das Binary hat denselben Befehlsumfang und dieselben Antworten. Damit entfällt ein Handbuchkapitel.

**Lerneintrag.** Eine ungültige Navigation auf der ersten Ebene kann die fehlende Tiefenprüfung verdecken. B5 verwendet deshalb eine gültige Navigation und lässt allein die zweite Ebene scheitern. Bei der Prüfung verschachtelter Eingaben jede äußere Ebene zuerst als gültigen Fall belegen.

**Architektur und Folge.** Der direkte Schreiber erhält die Ziele als Argumente. Der Abgleich mit dem gespeicherten Zustand gehört zu [slice-expand-ausfuehrung](../open/slice-expand-ausfuehrung.md) gemäß §6 G3. Der V2-Schreiber und die Paging-Kopie weisen bis zur Einbindung in W8 nichtleere Erweiterungen ab.

**Register.** Keine neue Beobachtung. Der Review hat die Übernahme der Pflichten gemäß `BEO-REPO/sendung-nennt-nicht-alle-pflichten-des-vertrags` bei allen drei Empfängern geprüft.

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

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*` aus der Modus-Deklaration in `harness/conventions.md`; es gibt keine feinere Sub-Area, die zu prüfen wäre.

**Vorgelagert — offene Beobachtungen sichten:** Register auf fb62a064 gesichtet (Planner, 2026-12-22; Zähler je Zahl der Dateien unter `evidence/`). Beim Start nach den vorausgehenden Closures erneut abgleichen.

- `BEO-REPO/sendung-nennt-nicht-alle-pflichten-des-vertrags` (5×), `schreiber-und-leser-nicht-als-paar-geprueft` (5×), `regel-in-zwei-adaptern-ohne-sensor` (3×) für B7/B8 und die bedingte Sendung.
- `BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen` (27×), `bedingter-blockpfad-zaehlt-fremde-zeilen` (9×), `schnitt-laesst-keinen-gruenen-stand-zwischen-den-slices` (1×): B9, tatsächlicher Paging-Stand vor der Marke, getrennte direkte Verträge. Die bestehenden verkörperten Positions-/Mutations-/Randformregeln gelten.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
