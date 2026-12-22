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

**Verantwortlich:** —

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

**Übernimmt** (Schnitt von [`slice-expand-bausteine`](slice-expand-bausteine.md), ursprünglicher Geber [`slice-expand-ausfuehrung`](slice-expand-ausfuehrung.md), `AGENTS.md` §3.13) den Schreiber eingebetteter Entities samt Modellwert (`SPEC-266` Nr. 1–6): B1–B9/G3, vollständiges Ausgabe-/Fehler-/Wiederholungsraster und Serializer-Contract-Test für `$expand` (`LH-FA-16.a`; Sendungen von `slice-odata-json-schreiben` und `slice-expand-parser` an den ursprünglichen Geber). Der Schreiber verwendet die bestehenden Navigationen des Modells. Die Metadaten-/Resolver-Lieferung ist unabhängig.

**Bedingte Annahme** von [`slice-v2-paging-modi`](slice-v2-paging-modi.md) (`SPEC-177` Nr. 6 i): Ist Snapshot bereits geliefert, hält dieser Slice am ersten gemeinsamen Stand den direkten `PagingFolgen`-Eingang und die Kopien auf strukturelle W beschränkt (B-Paging in §3/6). Nil/leere Erweiterungen sind zulässig und eigenständig, jede nichtleere Eingabe ergibt `model.ErrUngueltig` vor Publikation oder Verdrängung, unabhängig von Inhalt und Position. Wird Snapshot später geliefert, nimmt dessen §1/DoD die Sendung dieses Slice mit S-Paging an und prüft dort denselben Vertrag. Die bedingte Zusage wird einmal am tatsächlich ersten gemeinsamen Stand geliefert. `Entity.Erweiterungen` ist ein reiner Ausgabewert außerhalb von Entity-State und Manifest (`SPEC-129` Nr. 20).

**Sendung:** [`slice-expand-ausfuehrung`](slice-expand-ausfuehrung.md) nimmt direkte Schreiberprüfung, Ausgabe-Wert und Aufruferpflichten in §1 an (C12/C19, tatsächliche Verknüpfung nach `SPEC-265`); [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) nimmt die später zu erweiternde V2-Abweisung (B8) an. [`slice-v2-expand`](slice-v2-expand.md) nimmt die erst bei verbundener W8-Ausführung gelieferte gültige eine Erweiterungsebene mit eigenständigen Eltern-/Erweiterungs-/Kind-Listen und strukturellen Entity-Kopien nach `SPEC-177` Nr. 6 i an, einschließlich Tiefengrenze und eigenem Fänger. Der Ausführungsvertrag dieser Kombination bleibt dort vor Code zu entscheiden.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Metadaten, Referenzbedingungen und Resolver — [`slice-expand-bausteine`](slice-expand-bausteine.md); die Schreiberform verwendet weder die neuen Paarangaben noch den Resolver.
- Ausführen im Mock, Einhängung des URL-Lesers, Datenprüfung, HTTP-Fehler, Fixtures und Handbuch — [`slice-expand-ausfuehrung`](slice-expand-ausfuehrung.md) (§1 und DoD).
- Import, Entity-State, Schema und Snapshot-Manifest — der Ausgabe-Wert bleibt außerhalb der Ablage nach `SPEC-129` Nr. 20. Der gemeinsame direkte Paging-Besitz ist nach der obigen bedingten Kante geprüft.
- Der Leser der Antworten (`ODataCodec`) — er liest die eingebetteten Entities nicht (`SPEC-266` Nr. 6); B7 prüft den bestehenden Leser als Gegenstück.
- V2-Ausgabe der Erweiterungen und kombinierte V2-Expand-/Snapshot-Ausführung — die V2-Weiterführung liefert [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md), die kombinierte Ausführung [`slice-v2-expand`](slice-v2-expand.md).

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

- [ ] Schreiber und Serializer-Contract-Test für `$expand` (`SPEC-266`, `LH-FA-16.a`): `model.Erweiterung` mit Prüfung, Ausgabe und Rundlauf mit dem Leser, die Version 2.0 lehnt nichtleere Erweiterungen vor W8 ab (Zeilen B1 bis B9), strukturelle Paging-Kopie im gemeinsamen B-/Snapshot-Stand gemäß B-Paging, wenn B später geliefert wird.
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Unabhängige Verifikation nach dem Review, Report unter `docs/reviews/`, kein offenes HIGH oder MEDIUM.
- [ ] Doku-Update, falls ein öffentlicher Vertrag berührt ist. Ein Handbuch-Kapitel entsteht nicht (das Binary antwortet unverändert, kein neuer Code, Schlüssel oder Befehl); §7 nennt das, und das Kataloge-Gate ist grün.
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
| `src/hexagon/model/entity.go` | update | Ausgabe-Wert `model.Erweiterung`/`Entity.Erweiterungen` |
| `src/adapters/driven/odata/jsoncodec/schreiber_bau.go`, `schreiber_expand.go` | update / neu | Prüfung, eine Ausgabeebene, Zuordnung der Kind-Entity zum Zielset, vorhandene Ausgabepuffer und Schreibgrenze |
| `src/adapters/driven/odata/jsoncodec/schreiber_expand_test.go`, `schreiber_format_test.go` | neu / update | B1–B7/B9/G3, direkte Serializer-Vertragsproben und tatsächlich neue Varianten von TestGleichzeitig |
| `src/adapters/driven/odata/jsoncodecv2/schreiber_bau.go`, `schreiber_expand_test.go` | update / neu | nil/leer erhalten, jede nichtleere Erweiterung abweisen (B8) |
| Bedingt `src/hexagon/model/paging_folgen.go`, `paging_folgen_test.go` | update bei bereits gelieferter Snapshot-Ausführung | B-Paging: additive Ausgabeform darf vor W8 nicht in W eingehen; Kopierbesitz und atomare Abweisung |

**Entscheidungen zum Vertrag:** Gültige eine Ebene im V4-Schreiber nach `SPEC-266` Nr. 1–4; vollständige Prüfung vor Write und unveränderte Kontext-/Schreibgrenze (`SPEC-168` Nr. 1/6/9). V2-Abweisung und nil/leer nach `SPEC-266` Nr. 5, unveränderter Leser nach Nr. 6. B-Paging bei bereits gelieferter Paging-Funktion nach `SPEC-177` Nr. 6 i. Kein neuer Fehlercode oder Schlüssel. Alte Golden-, Rücklese-, Fehler- und Gleichzeitigkeitstests bleiben erhalten.

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Nummern des ungeschnittenen Plans, B1–B9 und G3, B-Paging bedingt; Orakel unabhängig von der Funktion):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| B1 | Ein Mitglied je Erweiterung hinter den Properties in der Folge der Navigationen des Typs: Array, `[]`, Objekt, `null`, in Entity und Collection (`SPEC-266` Nr. 3) | `TestSchreiberErweiterungForm`: Sammlung und Einzel × 0, 1, 2 × Reihenfolge der Übergabe | Die Folge ist die der Übergabe | andere |
| B2 | Verknüpfte Entity: `@odata.id` mit ihrem Set, `@odata.type` und `@odata.etag` wie ein Element, kein Kontext; Stufe `none` ohne Annotationen mit den Mitgliedern (`SPEC-266` Nr. 3) | `TestSchreiberErweiterungAnnotationen`: Stufen × abgeleiteter Typ × ETag | `@odata.id` mit dem Set der Anfrage | andere |
| B3 | Zahlform und Escape von `[REDACTED]` gelten in verknüpften Entities (`SPEC-266` Nr. 3) | `TestSchreiberErweiterungWerte`: jede einschlägige Property- und Wertfamilie im Kind, nicht nur in der äußeren Entity | Die Zahlform wird nicht durchgereicht | andere |
| B4 | `@odata.context` und `@odata.count` wie ohne Erweiterung; die eingebettete Collection trägt weder Zahl noch Folgelink (`SPEC-266` Nr. 3, 4) | `TestSchreiberErweiterungKontext` | Der Kontext nennt die Navigation | andere |
| B5 | Jede ungültige Erweiterung ist `ErrUngueltig`, nichts geschrieben: Name, doppelt, Art, Set, Typ des Sets, zwei Entities bei einer Entity, ungültige oder selbst erweiterte Entity (`SPEC-266` Nr. 2) | `TestSchreiberErweiterungUngueltig`: Schleife über alle Prüfungen aus Nr. 2 und Nr. 3/4 von SPEC-168 × Entity und jede Position des Collection-Elements/der Kind-Entity; Argumentfehler selbst bei beendetem Kontext vor jedem Write, gültige Kontrolle genau ein Write | Die Prüfung der Tiefe entfällt | andere |
| B6 | Ohne Erweiterungen (`nil`, leer) sind die Bytes unverändert (`SPEC-266` Nr. 1) | Bestehende Golden-Tests; `TestSchreiberOhneErweiterung` | Eine leere Liste schreibt ein Mitglied | andere |
| B7 | `ODataCodec` liest den Body zu den Entities der Anfrage, `Uebersprungen` nennt die Navigationen (`SPEC-266` Nr. 6) | `TestSchreiberErweiterungRundlauf` über alle Typen | Ein Mitglied steht zwischen den Properties unter fremdem Namen | andere |
| B8 | `jsoncodecv2` lehnt vor W8 nichtleere Erweiterungen ab, nil und leer bleiben gültig (`SPEC-266` Nr. 5) | `TestSchreiberV2Erweiterung`: Einzel und Collection, jede Entity-Position, nil/leer/nichtleer; kein Schreiben bei Fehler | Erweiterung still auslassen oder leere Liste abweisen | andere |
| B9 | Der Schreiber ändert die Erweiterungen nicht und behält keinen Verweis, wiederholt und gleichzeitig (`SPEC-266` Nr. 2, `SPEC-168` Nr. 9) | `TestSchreiberErweiterungUnveraendert` und `TestGleichzeitig` mit konkreten unterschiedlichen Erweiterungen auf demselben Schreiber; unabhängige Ausgabe und Argumente je Aufruf; Race-Prozess einzeln und Wirkungs-Fänger ohne Detektor rot in jedem der 20 Läufe | Liste an Ort und Stelle sortieren oder gemeinsamen Puffer halten | nebenläufig |
| B-Paging | Wenn Snapshot schon geliefert ist, strukturelle W und eigenständige Kopie (`SPEC-177` Nr. 6 i) | Direkte Veröffentlichung und Seitenübernahme: nil/leer mit freier Kapazität, mutierte Eingabe und Ausgabe; je W-Position nichtleere Erweiterung mit gültiger, fremder und zyklisch verschachtelter Kindform; acht vorhandene Folgen und versuchte neunte, danach gültige Veröffentlichung | Nichtleere Liste still annehmen, nur erstes Element prüfen, leeren Slice mit Eingabe teilen, vor vollständiger Prüfung verdrängen | andere |
| G3 | Schreiber verwendet die angegebenen gültigen Entities unabhängig von gespeichertem Zustand (`SPEC-266` Nr. 1/2, Ungeprüft) | B1/B5: explizite Argumentwerte und Prüfung ihrer Form; tatsächliche Verknüpfung nach `SPEC-265` bei der Ausführung | Akzeptiertes Negativ: keine zusätzliche Übereinstimmungsprüfung gegen gespeicherte Daten; §6 | andere |

**Größenmarke, Teil des Architect/Planner-Entwurfs:** die Dateipfade des direkten Schreiber-Anteils; Produktcode ca. 115 Zeilen (Wertform 10, V4-Schreiber 95, V2-Abweisung 10). Vorhandene Writer-/Ziel-/Reader-Hilfen, keine neuen Port-Fakes/Testserver. B-Paging wird nur bei bereits gelieferter Snapshot-Funktion gezählt und dann um die tatsächlichen zwei PagingFolgen-Dateipfade sowie ca. 20 Produktcodezeilen ergänzt. Bei späterer Snapshot-Lieferung trägt S-Paging im offenen Snapshot-Plan die Sendung. Der Planner entfernt die bedingte B-Paging-Zeile vor der Marke, wenn sie nicht zu dieser Lieferung gehört. Keine vorsorglichen bedingten Blockpfade.

```groessenmarke
pfad: src/hexagon/model/entity.go
pfad: src/adapters/driven/odata/jsoncodec/schreiber_bau.go
pfad: src/adapters/driven/odata/jsoncodec/schreiber_expand.go
pfad: src/adapters/driven/odata/jsoncodec/schreiber_expand_test.go
pfad: src/adapters/driven/odata/jsoncodec/schreiber_format_test.go
pfad: src/adapters/driven/odata/jsoncodecv2/schreiber_bau.go
pfad: src/adapters/driven/odata/jsoncodecv2/schreiber_expand_test.go
produktcode: 115
fakes: 0
```

**Betriebsregeln** (gelten für jede Rolle dieses Slice):

- Auf Repo-Dateien kein `sed -i`, kein Heredoc, kein `>>`, kein `awk` und kein Python, nur `Edit`/`Write`; keine Hilfsdateien im Repo-Wurzelverzeichnis (`BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt`).
- Werte mit Escape-Folge, BOM oder Zeichen jenseits von ASCII entstehen aus Bytewerten und werden auf Rohbytes gegengelesen (`AGENTS.md` §3.18); der Bericht nennt die gegengelesene Datei.
- Jeder eigene `docker run` mit `--memory=4g --cpus=4` unter `flock /tmp/odata-recorder-heavy.lock`; Docker sonst nur über `make` (`AGENTS.md` §3.1).
- Mengen sind Generatoren oder Schleifen aus dem Wortlaut der Zusage (Generator-Pflicht, `.claude/commands/implement-slice.md` Schritt 14; Stellen-Regel, Schritt 19; `AGENTS.md` §3.17), nie eine Liste der Fälle, die einfielen.
- Eine Abweichung vom Plan oder eine Rückgabe an eine andere Rolle steht im selben Commit in §6 mit Ausgang *offen* und der Adresse (`AGENTS.md` §3.13). Der Handoff ist **ein Commit für Code und Plan** (`AGENTS.md` §3.9); der Stempel `harness/gegenproben.stempel` entsteht nur im Integrationsschritt, nach dem letzten Commit unter den Eingabepfaden (`BEO-REPO/stempel-gehoert-zu-keinem-committeten-stand`).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Die [Welle](../welle-expand-batch.md) ist gestartet; `welle-mock` liegt in `done/` (vorhandene Schreiber und Modell). `SPEC-266` Nr. 1–6, `SPEC-177` Nr. 6 i und `SPEC-129` Nr. 20 liegen auf main, die bedingte B-/Snapshot-Kante steht in beiden offenen Plänen. Einplanung auf der Nebenlinie erst nach bestätigter Closure von [`slice-v2-linknachweis-baseline`](../in-progress/slice-v2-linknachweis-baseline.md); Bedarf B2/B3 hat bei konkurrierender Arbeit Vorrang. Vor Code prüft der Planner den tatsächlichen Lieferstand von Snapshot und setzt Pfade/Marke. Bei gemeinsamem aktivem Paging-Modellpfad integriert er die Slices nacheinander. Die Lieferung von [`slice-expand-bausteine`](slice-expand-bausteine.md) ist keine Code-Voraussetzung.

- **Schnitt vor Code:** Der bisherige gemeinsame A/B-Umfang ergibt S2280/M3100 aus 24 Grundzeilen und p350/f0 (ohne bedingten B-Paging-Fänger). A und B haben getrennte vollständige direkte Verträge; B braucht weder die neuen Modellangaben von A noch den Resolver. Der reine Ausgabe-Wert und seine Schreiberprüfung mit eingebetteter Darstellung werden gemeinsam geliefert. Bei B nach Snapshot übernimmt B im selben Slice die strukturelle Paging-Kopie und atomare Abweisung; bei Snapshot nach B übernimmt S-Paging diese Kante.
- **Vorläufige Größenrechnung:** ohne B-Paging a1/b9/f0/p115, S920/M1300 (10 Zeilen). Mit B-Paging a1/b10/f0/p135, S1020/M1400 (11 Zeilen, einschließlich ca. 20 zusätzlicher Produktcodezeilen für die vorhandene direkte Paging-Modellebene, kein zusätzlicher Fake). Der Planner stellt die Tabelle und den Block auf die tatsächliche Semantik vor Code ein: bei Snapshot bereits `done/` beide PagingFolgen-Dateipfade aufnehmen, andernfalls die bedingte B-Paging-Zeile aus dem Größenraster in die Sendung an Snapshot überführen. Keine Schnittfrage in beiden Fällen. Metrik: Summe der Einfügungen und Löschungen aus `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Blockpfade, Tests eingeschlossen. Basis, schaetzung und marke stehen aus bis zum tatsächlichen Start.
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
- B-Paging, Form und Besitz von W beim ersten gemeinsamen Stand — **Ausgang:** entschieden (`SPEC-177` Nr. 6 i). Falls Snapshot schon geliefert ist, Fänger und konkrete `PagingFolgen`-Dateipfade in diesem Plan, andernfalls Fänger S-Paging im ausdrücklich annehmenden [Snapshot-Plan](slice-v2-paging-modi.md). Beide Seiten der Kopie prüfen, vollständige Abweisung vor Publikation/Verdrängung, kein neuer Zustand. Die spätere genau eine Erweiterungsebene ist erst bei verbundener W8-Ausführung zu kopieren ([`slice-v2-expand`](slice-v2-expand.md) §1 dort).
- Der Ausgabe-Wert ist bis zu seinen Nehmern direkt prüfbar und im Binary ohne Expand-Ausführung nicht aktiv — **Ausgang:** offen; die Aufruferpflichten bei [`slice-expand-ausfuehrung`](slice-expand-ausfuehrung.md) und [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) sind in deren §1 angenommen.
- Pflichten des Aufrufers gehen bei der Übergabe verloren (`BEO-REPO/sendung-nennt-nicht-alle-pflichten-des-vertrags`): sie stehen mit den Nummern des Vertrags in §1 des Nehmers — **Ausgang:** offen; der Reviewer hält die gelieferten Signaturen dagegen.
- Randformen (`AGENTS.md` §3.12, §3.16): Raster und Zusatztabelle unten; eine Zelle ohne Ort geht an den Architect — **Ausgang:** offen.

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
| Direkte W-Veröffentlichung, B und Snapshot vorhanden | nil/leer strukturell und eigenständig, nichtleer `ErrUngueltig` vor Bestandsänderung (`SPEC-177` Nr. 6 i) | B-Paging bzw. S-Paging |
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

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*` aus der Modus-Deklaration in `harness/conventions.md`; es gibt keine feinere Sub-Area, die zu prüfen wäre.

**Vorgelagert — offene Beobachtungen sichten:** Register auf fb62a064 gesichtet (Planner, 2026-12-22; Zähler je Zahl der Dateien unter `evidence/`). Beim Start nach den vorausgehenden Closures erneut abgleichen.

- `BEO-REPO/sendung-nennt-nicht-alle-pflichten-des-vertrags` (5×), `schreiber-und-leser-nicht-als-paar-geprueft` (5×), `regel-in-zwei-adaptern-ohne-sensor` (3×) für B7/B8 und die bedingte Sendung.
- `BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen` (27×), `bedingter-blockpfad-zaehlt-fremde-zeilen` (9×), `schnitt-laesst-keinen-gruenen-stand-zwischen-den-slices` (1×): B9, tatsächlicher Paging-Stand vor der Marke, getrennte direkte Verträge. Die bestehenden verkörperten Positions-/Mutations-/Randformregeln gelten.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
