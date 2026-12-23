# Review-Report: slice-v2-paging-modi — 2026-12-23

**Review-Art:** Code — gegen Planung, technische Spezifikation und Hard Rules.

**Gegenstand:** `slice-v2-paging-modi` · `c958de52528f2385b60a309220d942052aacb0c3..9376f6a2c8fe6ae6a6c36f731091742a90f04520` · Tree `57331262cd320dcc906e244be99c3fb95e85c081`. 42 geänderte der 51 Messpfade, unabhängig gemessene 4438 Einfügungen plus Löschungen bei Marke 4900. Der gemeinsame Basis-Merge ist enthalten.

**Skill:** `.harness/skills/reviewer.md` @ c374127428337373b2201417807b612b290aa4dd · <!-- d-check:ignore (Adopter-spezifischer Skill-Pfad, existiert im Ziel-Repo ggf. nicht) -->
**Modell:** GPT-6 · **Datum:** 2026-12-23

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

- `slice-v2-paging-modi` §1, §3 S1–S18/D1–D3/N1–N7/G1–G3, §4 und §6, angenommene Sendung B-Paging an `slice-expand-schreiber` und spätere gültige Erweiterungen an `slice-v2-expand`.
- [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) und [ADR-0005](../plan/adr/0005-gegenproben-ausserhalb-der-gate-kette.md), `ARC-004`, `ARC-011`, `ARC-019`, `ARC-021`.
- `LH-FA-17` d, `LH-FA-09`, `LH-FA-10`, `LH-QA-01`, `LH-QA-02`, `LH-QA-04`, `LH-QA-05`, `LH-RB-01`. `SPEC-177` Nr. 1/2/4a/5–10 (insbesondere 6 a–j und 7 c), `SPEC-114` Nr. 6–11, `SPEC-129` Nr. 1/9–11/14–16/19/20, `SPEC-139` Nr. 11 h, `SPEC-195` Nr. 1/3/5/8/11/12, `SPEC-196`, `SPEC-197`, `SPEC-198`, `SPEC-290` Nr. 1–9, `SPEC-128` und die im Plankopf benannten Verträge.
- `harness/README.md` und die vendorte Baseline `v6.18.1` · `regelwerk/modul-08-agentenrollen.md` §Rollen-Sequenz für einen Slice und §Rollen-Regeln, `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.
- Vorbefunde der Reviews `2026-12-16-slice-v2-paging-konfiguration`, `2026-12-16-slice-v2-paging-bausteine-review`, `2026-12-22-slice-v2-paging-review`, `2026-12-22-slice-v2-paging-cursor-review` und der zugehörigen Verifikationen.
- `AGENTS.md` (Hard Rules)

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v6.18.1` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill
— die Quelle des vorstehenden Schemas.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die im Plan zugesagte Freigabe des Test-Journals wird allein über seine Länge und alte Kopien geprüft. RV35 lässt die Callback- und Kontextreferenzen in den freigegebenen Journalplätzen bestehen, die Bestandsfänger bleiben grün und `TestReviewJournalRefs` beobachtet die erhaltene Referenz in Eintrag 0. | AGENTS.md §3.10/3.11/3.15, Slice §3 | `src/hexagon/ports/support/supporttest/paging_koordination_test.go` · `TestPagingFakeJournal` und `len(e) != 0` nach `p.LeereEreignisse()` | ja — private isolierte Probe RV35 | Fänger schmaler als Zusage, Menge unbeschränkt oder ohne Achsenliste |
| F-2 | MEDIUM | D1/S13 führen die 216 ausgewählten ungültigen Kennungsformen, aber keine Abweichung `:` im Hexsuffix. RV36 nimmt dieses Zeichen an, der direkte Modelltest bleibt grün und `TestReviewKennungsbytes` weist die andere Kennungsform am Modellport nach. | SPEC-114 Nr. 11, SPEC-177 Nr. 6 j.2, AGENTS.md §3.15 | `src/hexagon/model/paging_folgen_test.go` · `pgFalscheKennungen` mit `for _, c := range []byte{'G', 'g', '/', 0, 255}` | ja — private isolierte Probe RV36 | Fänger führt nur eine Form der Eingabe |
| F-3 | MEDIUM | S4/D3 prüfen je Fingerabdruckbyte eine Veränderung durch XOR mit 1, während die ganze Bytefolge zugesagt ist. RV37 ignoriert das höchstwertige Bit des ersten Bytes, die vorhandenen Modellfänger bleiben grün und der eigenständige 32-Byte-mal-8-Bit-Fänger weist eine irrtümlich angenommene fremde Bindung nach. | SPEC-177 Nr. 6 j.1/3, AGENTS.md §3.15 | `src/hexagon/model/paging_folgen_test.go` · `TestPagingFolgenAnnahme`, `fremd.Fingerabdruck[pos] ^= 1` | ja — private isolierte Probe RV37 | Fänger schmaler als Zusage, Menge unbeschränkt oder ohne Achsenliste |
| F-4 | MEDIUM | D2 führt als ungültige Coverage-Werte den Nullwert und `fremd`. RV38 erlaubt gültig klingende Statuswerte mit zusätzlichem Leerraum, der Modellfänger bleibt grün und `TestReviewCoveragerohwerte` weist etwa `complete ` als verbotene Veröffentlichung nach. | SPEC-177 Nr. 6 j.2, AGENTS.md §3.15 | `src/hexagon/model/paging_folgen_test.go` · `f.Coverage = "fremd"` | ja — private isolierte Probe RV38 | Fänger führt nur eine Form der Eingabe |
| F-5 | MEDIUM | Die nichtleeren Property- und Übersprungen-Listen in `pgFolge` stehen allein am ersten W-Element. RV39/RV40 unterlassen die tiefe Eingabe- bzw. Ausgabekopie nach dem ersten Element, die Bestandsfänger bleiben grün und die unabhängigen Proben weisen Aliasing am späteren W- bzw. Seitenelement nach. | SPEC-177 Nr. 6 e/i/j.2–3, AGENTS.md §3.15 | `src/hexagon/model/paging_folgen_test.go` · `f.Entities[0].Properties[0].Wert.Text = "eingaenderung"` und `s.Entities[0].Properties[0].Wert.Text = "ausgaenderung"` | ja — private isolierte Probe RV39 und RV40 | Fixture, Hilfe oder Kommentar verdeckt, was der Test prüft |
| F-6 | MEDIUM | S3 sagt eindeutige kanonische Token-Ausgabe auch gegenüber einer anderen Base64url-Textform derselben Bytes zu. RV41 vergleicht allein dekodierte Bytes, die Bestandsfänger bleiben grün und `TestReviewSnapshotBase64Form` weist im Snapshot-Dienstpfad bei der Position 10 die Annahme eines alternativen Tokens nach. | SPEC-177 Nr. 7 c, AGENTS.md §3.15 | `src/hexagon/services/mock/paging_snapshot_test.go` · `TestSnapshotBindung` und `token + "="` | ja — private isolierte Probe RV41 | Fänger führt nur eine Form der Eingabe |
| F-7 | MEDIUM | N7/S6 unterscheiden die Daten der zwei Sets, aber die beteiligten Workspaces liefern für dasselbe Set dieselben Entity-Werte. RV42 kopiert W aus einer Folge des anderen Workspace desselben Dienstes, die Bestandsfänger bleiben grün und `TestReviewFolgenEigeneDaten` weist an verschiedenem W bei gleicher Setbindung die Verwechslung nach. | SPEC-177 Nr. 6 a/d/e, LH-FA-09, AGENTS.md §3.15 | `src/hexagon/services/mock/paging_snapshot_test.go` · `TestSnapshotPublikationenParallel`, `map[string]string{setProducts: "2", "Kunden": "8"}[set]` | ja — private isolierte Probe RV42 | Fixture, Hilfe oder Kommentar verdeckt, was der Test prüft |
| F-8 | MEDIUM | Die S21-Proben beim Erwerbsfehler führen keinen `ErrBereitsVorhanden`. RV43 bildet allein diesen Portfehler als Workspace-Gegenstand ab, die vorhandenen Verwaltungsfänger bleiben grün und `TestReviewS21Portfehler` weist den unzutreffenden Code je Reset, Restore und Delete nach. | SPEC-129 Nr. 15, SPEC-177 Nr. 6 f, SPEC-109 Nr. 5, AGENTS.md §3.15 | `src/hexagon/services/workspace/paging_fenster_test.go` · `TestPagingVerwaltungsport` und `outbound.ErrNichtGefunden, errPlatte` | ja — private isolierte Probe RV43 | Fänger führt nur eine Form der Eingabe |
| F-9 | MEDIUM | S5/S18 prüfen den Metadaten-Portfehler gegen ein nicht kanonisches Token und in den Portstellen gegen ein gültiges gehaltenes Token. RV44 verdrängt den Portfehler nur beim kanonischen Token einer nicht gehaltenen Folge, die Bestandsfänger bleiben grün und `TestReviewSnapshotRang` sieht ODR-E6005 anstelle von ODR-E9001. | SPEC-195 Nr. 3/9, SPEC-177 Nr. 6 b/7 c, AGENTS.md §3.16 | `src/hexagon/services/mock/paging_snapshot_test.go` · `TestSnapshotRang` und `paging=snapshot&$skiptoken=A` | ja — private isolierte Probe RV44 | Paar von Ursachen ohne Fänger |
| F-10 | MEDIUM | Die aktive Snapshot-Folgeseite wird mit allpages oder fehlender Count-Option geführt, während die bestehende Binary-Probe für explizites none beim Offset-Modus bleibt. RV47 setzt allein bei der angenommenen Snapshot-Folgeseite explizites none auf allpages, die Bestandsfänger bleiben grün und `TestReviewSnapshotCountNone` weist das unerbetene Zählglied über das Schreiberargument nach. | SPEC-172 Nr. 6 b, SPEC-177 Nr. 6 b/8, AGENTS.md §3.15 | `src/hexagon/services/mock/paging_snapshot_test.go` · `TestSnapshotFenster`, `Count: model.WahrOption{Gesetzt: true, Wert: true}` | ja — private isolierte Probe RV47 | Fänger führt nur eine Form der Eingabe |
| F-11 | MEDIUM | Die parallelen Snapshot-Folgenaufrufe führen erfolgreiche Ausgaben, die Schreiberfehler der angenommenen mittleren und letzten Seite laufen seriell. RV49 schreibt allein auf diesem Rückweg dieselbe Dienstgröße in die gemeinsame Konfig zurück, die vorhandenen Detektorprozesse bleiben 5/5 grün und die unabhängige parallele Fehlerprobe meldet das Datenrennen 5/5. | SPEC-195 Nr. 12, SPEC-177 Nr. 6 d/ e, SPEC-290 Nr. 9, AGENTS.md §3.10 | `src/hexagon/services/mock/paging_snapshot_test.go` · `TestSnapshotParallel` und `TestSnapshotFolgeseiteSchreiberfehler` | ja — private isolierte Probe RV49 | Zweig ohne Lauf unter dem Detektor |
| F-12 | MEDIUM | Das Raster in §6 sagt den Erhalt der bereits veröffentlichten Folge bei späterem Abbruch zu, die vorhandenen Kontextabbrüche der Snapshot-Erstanfrage lösen im Schreiber vor Veröffentlichung aus. RV50 verwirft nach erfolgreicher Veröffentlichung beim Kontextende nach der Mit-Freigabe den Bestand, die Bestandsfänger bleiben grün und `TestReviewSnapshotNachPublikation` belegt den Verlust der zuvor bestätigten Folge. | SPEC-177 Nr. 6 a/c/g, AGENTS.md §3.15 | `src/hexagon/services/mock/paging_snapshot_test.go` · `TestSnapshotKennungUndPublikation` und `Kontext_nach_Schreiber` | ja — private isolierte Probe RV50 | Fänger führt nur eine Form der Eingabe |
| F-13 | MEDIUM | S12 prüft die Pflichtportkombinationen allein mit einem Dienst an Index 0. RV51 prüft den fehlenden Paging-Port nur für den ersten Dienst, die Bestandsfänger bleiben grün und `TestReviewSnapshotNewDienstposition` weist einen zu Unrecht erzeugten Mocker mit erst später aktivem Dienst nach. | SPEC-177 Nr. 6 e, SPEC-195 Nr. 1, AGENTS.md §3.15 | `src/hexagon/services/mock/paging_snapshot_test.go` · `TestSnapshotNew` und `u.k.Dienste[0].SnapshotBlaettern = aktiv` | ja — private isolierte Probe RV51 | Fänger führt nur eine Form der Eingabe |
| F-14 | MEDIUM | §6 verspricht die Kombination aller vier nicht angenommenen Folgeformen mit unvollständiger strikter Coverage. RV52 liest nach kanonisch gültiger, aber nicht angenommener Folge allein bei StrictCoverage zusätzlich Coverage, die Bestandsfänger bleiben grün und `TestReviewSnapshotStrictRang` weist den falschen Vorrang von ODR-E6003 vor dem Tokenfehler nach. | SPEC-177 Nr. 6 b/h und 7 c, SPEC-195, AGENTS.md §3.16 | `src/hexagon/services/mock/paging_snapshot_test.go` · `TestSnapshotRang`, `u.p.setzeFehler("Coverage.Get", errors.New("Cover"))` | ja — private isolierte Probe RV52 | Paar von Ursachen ohne Fänger |

## Prüf- und Mutationsbeleg

Die Implementer-Übergabe führte 178 plus 12 isolierte Varianten aus früheren eigenen Blobs und die vollständige Gate-Prüfung auf dem hier geprüften exakten Commit. Der Vollgate-Log `snapshot-vollgate-9376f6a2-nachfrei.log` hat SHA-256 `b90fbfc13b3e9edb350d4ed87a90c33030a7b8c258c99d193d32f167eb397fdb`. Er endet mit Exit 0 und dem Tree des Gegenstands. Der eigene Review verwendet eine unabhängig aus dem Git-Archiv erzeugte private Quellkopie. Der ursprüngliche Scope `odata-review-snapshot-9376f6a2.scope` übernahm um 04:09:28 CET den Lock, prüfte die beiden Archive erfolgreich und endete vor jeder Probe mit Exit 1, weil die parallele lokale Docker-Bereinigung das frühere Race-Image entfernt hatte. SHA-256 dieses Starts: `ad11bdb3327f8789a3d16d2b5b02b26c88590bdb32f9398bc30ab4072c6f4072`.

Der Reviewer-Lauf verwendete anschließend ausschließlich das lokal verfügbare, unveränderlich gepinnte Image `sha256:3a2a3bd45fdc9ad98d1f2d777957a7a83c2cf92dbc0089b66ee47ac0ede40b06` der Lint-Stufe. Der Go-Stand `go1.27.1 linux/amd64` entspricht dem gepinnten Race-Baupfad. Unter derselben Rechnersperre bestätigten `go mod verify`, C-Compiler und je ein tatsächlich ausgeführter normaler und Race-Lauf von `TestPortSignaturen` im exakten privaten Originalarchiv die Eignung. Alle 62 Varianten und fünf Witness-Dateien sind bytegleich aus dem unveränderten vorbereiteten Payload entpackt worden. Systemd-Scope `odata-review-snapshot-9376f6a2-lint.scope`, Invocation `02b63a3028be458aa02e2b3ff98d2a8f`, CPU400%, 4 GiB RAM, kein Swap, Docker vier CPUs/4 GiB, `--network none`, schreibgeschützter Root ohne Mount, private Tmpfs-Kopie. Die Quell- und Variantendateien wurden pro isolierter Probe vor und nach dem Byte-Restore gehasht, Vor- und Nachnullen prüfen ausschließlich das Original.

- Git-Quellarchiv SHA-256 `7444dcef72162d3edcec522c637bba84e4606ecf0f6bd3d3140161438ebf502b`.
- Payload SHA-256 `9c1319a0736b2c6cf6ac8b6c6ce4862d24a167c754a0fc8c94c218d581eddff9`, Manifest der 62 Varianten SHA-256 `d8a905ec64a209ab376ee90ab13d9e41a3c6cc1cdc19c723c0e8190ac5fb53dc`, Hashliste der 13 veränderten Originalpfade SHA-256 `49a9333795981086916c5a3164b85bffdd4e1032bbfa4653f594bacc21de2b4e`.
- Runner SHA-256 `1e996dd1bfceababd7ecd25484ed8126ae0741a4b97f5d1776c85b551dff673c`, Launcher für den tatsächlich ausgeführten Image-Stand SHA-256 `f50e10201c54c315a30d9fbd3a4197f59eafc539d1a29b060958ca87d9b95f74`.
- Laufbeleg `/tmp/snapshot-review-9376f6a2/host-lint.log`, SHA-256 `3c3457375de653caeb66f3d3e47ba0c049224c437206a3291b6c96bfb089c024`. Messender Reviewer. Lockbeginn 2026-12-23T04:11:19+01:00, Rückkehr 2026-12-23T04:24:17+01:00, Hostlast (1/5/15 min) vor 26.69/15.54/14.08, nach 14.07/13.44/13.73. Containerpeak 2589831168 Bytes, OOM-Kill-Zähler 0.

Die Vor- und Nachnullen der sechs Zielpakete, der vier Wirkungs-Pakete je 20 Wiederholungen und der beiden Race-Pakete je fünf getrennte Prozesse liefen grün. Die 17 eigenen Witness-Tests liefen im Originalstand vor und nach den Mutationen grün. Die neue parallele Fehlerklasse war in fünf getrennten echten Race-Nullprozessen vor und nach dem Lauf grün. Der vorhandene Binary-Untertest `TestE2EMock/V2_Offset` lief im Originalstand mit tatsächlich neu gebautem Recorder- und Übergangs-Binary grün. RV46 machte seinen vorhandenen Untertest `literal_snapshot` rot. 47 Varianten werden von den bestehenden Fängern einschließlich Cross-Paket- bzw. Binary-Fänger kausal erkannt. 15 weitere Varianten bleiben in den Bestandsproben grün und werden durch eigene Witnesses rot. Alle 62 Originaldateien-Restores sind bytegleich. Die vollständigen Testmeldungen und die tatsächlichen jeweiligen Gruppen- und Prozess-Lastwerte stehen im Laufbeleg.

| Probe · Zusage | Eigenständige isolierte Mutation | Beobachteter kausaler Fänger bzw. Witness |
|---|---|---|
| RV01 · S1 | Fähigkeit auch außerhalb mock | `TestPagingRootModi` meldet Paging-Bindung im unbeteiligten Modus. |
| RV02 · S2 | Doppelter Paging-Kopf | `TestSnapshotFenster` meldet zwei Werte im Paging-Kopf. |
| RV03 · S3 | Prüfsumme bei Snapshot unterdrückt | `TestSnapshotBindung` meldet angenommene Token mit falscher Prüfsumme. |
| RV04 · S4 | Workspace-Bindung ausgelassen | `TestPagingFolgenAnnahme` und `TestPagingFolgenBindung` melden fremd gebundene Seiten. |
| RV05 · S5 | Coverage erneut lesen nach gültigem Token | `TestSnapshotPortstellen` meldet den zusätzlichen Coverage-Port auf Folgeseite. |
| RV06 · S6 | Neun Plätze je Dienst | `TestPagingFolgenFIFO` erwartet Verdrängung bei neunter Veröffentlichung. |
| RV07 · S7 | Restore nur workspaceweit | `TestPagingVerwaltungsverfall` meldet weiterhin angenommene Dienstfolgen nach Restore. |
| RV08 · S8 | Verfall nach Delete über falsche Kennungsart | `TestPagingVerwaltungsverfall` und `TestPagingLoeschfreigabe` melden überlebende Workspace-Folgen. |
| RV09 · S9 | Letzte Seite verbraucht alle Folgen | `TestPagingFolgenKopie` 20/20 rot: Wiederholung der letzten Seite wird abgewiesen. |
| RV10 · S10 | Grenze exakt 300000 fälschlich abgelehnt | `TestSnapshotGrenzorte` weist 300000 fälschlich als Größenfehler ab. |
| RV11 · S11 | Mock erhält eigene Koordination | `TestPagingRootModi` meldet unterschiedliche Paging-Instanzen. |
| RV12 · S12 | Ein fehlender Pflichtport genügt zur Annahme | `TestSnapshotNew` erwartet bei einem fehlenden Port einen Konfigurationsfehler. |
| RV13 · S13 | Falscher Präfix der konkreten Zufallsquelle | `TestZufallsIDsLiestCryptoRand` sieht `snp` statt `pgf` bei den unveränderten Zufallsbytes. |
| RV14 · S14 | Kontextschluss nach Schreiber ignoriert | `TestSnapshotKennungUndPublikation` erhält 200 trotz Kontextende im Schreiber. |
| RV15 · S15 | Property- und Übersprungsslices bei Eingabe geteilt | `TestPagingFolgenKopie` sieht geänderte Properties und Uebersprungen im gehaltenen W. |
| RV16 · S16 | Bestätigten Callback nach Kontextende in Fehler umgeformt | `TestPagingRootMit` 20/20 rot: bestätigter Callback ergibt Kontextfehler. |
| RV17 · S17 | Prozessweiter statt Build-lokaler tatsächlich gemeinsam gehaltener Bestand | `TestPagingRootGetrennteBuilds` meldet die Folge im getrennten Build, Quelltext-Fänger die Paketvariable. |
| RV18 · S18 | Snapshot-Koordination auf Nicht-Collections | `TestSnapshotPortstellen` meldet S29/S30 auf unbeteiligter Ressourcenart. |
| RV19 · D1 | Kollidierende gehaltene Kennung angenommen | `TestPagingKennung` unterscheidet den Dienst bei bereits gehaltener ID nicht. |
| RV20 · D2 | Beliebiger nichtleerer Coverage-Status angenommen | `TestPagingFolgenPublikation` meldet ungültige Veröffentlichung angenommen. |
| RV21 · D3 | Programmfehler als Tokenablehnung zurückgegeben | `TestPagingFolgenAnnahme` meldet fehlenden Programmfehler bei unzulässiger Bindung bzw. G. |
| RV22 · N1 | Workspace vor Eintritt S29 lesen | `TestSnapshotFensterOrdnung` 20/20 rot: Workspace-Port vor Ordnung, neuer Bestand bzw. falscher Token-Ausgang. |
| RV23 · N2 | Publikation desselben gelesenen W nach Freigabe und erneutem Erwerb | `TestSnapshotFensterOrdnung` 20/20 rot: alte Folge nach bestätigtem Verfall noch gültig. Zusätzlich zweiter Mit-Aufruf. |
| RV24 · N3 | Veröffentlichen vor Darstellung | `TestSnapshotFehlerFenster` 20/20 rot: Kennung 1 fehlt und 9 wird nach Schreiber-/Darstellungs-/Kontextfehler angenommen. |
| RV25 · N4 | Seite erst nach Freigabe nochmals übernehmen | `TestSnapshotAnnahmeFenster` 20/20 rot: bereits angenommene Seite nach Reset ergibt E6005. |
| RV26 · N5 | Verfall nach Commit in zweitem Erwerb | `TestPagingVerwaltungsfenster` 20/20 rot: alte Folge nach bestätigtem Verfall angenommen, neue Folge nach Reset verworfen. |
| RV27 · N6 | Delete-Verfall nach Audit und Cleanup | `TestPagingLoeschfreigabe` 20/20 rot: alte Folge bei Audit angenommen und neue Folge nach Freigabe verworfen. |
| RV28 · N7 | Bei neunter Veröffentlichung falsche Reihenfolge der Verdrängung | `TestSnapshotPublikationenParallel` 20/20 rot: bei neunter Publikation wird der zweite Platz verworfen und der älteste bleibt. |
| RV29 · S16/N7 | Zugriff ohne gehaltene Ordnung | `TestPagingRootParallel` 5/5 eigene Race-Prozesse rot; Warnungen je Prozess 10/12/9/9/9. |
| RV30 · S12 | Restore-Callbackfehler erneut abbilden | `TestPagingVerwaltungCallbackfehler` meldet erneut abgebildete Fehlercodes. |
| RV31 · S15 | Gehaltene Statuswerte im Span vereinheitlicht | `TestSnapshotGehalteneKopie` sieht unzutreffenden gehaltenen Coveragestatus im Span. |
| RV32 · S13 | Fest-Paging-Zähler mit Snapshot-Zähler gekoppelt | `TestFestVertrag`/`TestFestIDsFolge` melden falschen Präfix bzw. Kennungszähler. |
| RV33 · S15 | Fehlende tatsächliche T4-Quellstelle | `TestTelemetrieImQuelltext` meldet entfallene T4-Quellstelle und unzutreffende End-/Set-Zahl. |
| RV34 · S12 | Entfall der äußeren S21-Fehlerweitergabe | `TestZweigeRestore` meldet entfallene Fehlerwert-Rückgabe in der Restore-Hülle. |
| RV35 · S12/S15 | Journalreferenzen nach Leerung im internen Puffer belassen | Beide Journal-Bestandsfänger grün. `TestReviewJournalRefs` rot: Referenz im freigegebenen Eintrag 0. |
| RV36 · D1/S13 | Zusätzliches ASCII-Doppelpunktzeichen im Kennungsalphabet | Alle direkten Paging-Modellfänger grün. `TestReviewKennungsbytes` rot: Stelle 4, Byte 0x3a, unzulässig und dennoch nil Fehler. |
| RV37 · S4/D3 | Höchstwertiges Bit eines Digestbytes ignoriert | Alle direkten Paging-Modellfänger grün. `TestReviewDigestbits` rot: Byte 0, Bit 7, fremde Seite angenommen. |
| RV38 · D2 | Abweichende Coverage-Werte mit Leerraum als gültig behandelt | Alle direkten Paging-Modellfänger grün. `TestReviewCoveragerohwerte` rot: `complete ` veröffentlicht. |
| RV39 · S15 | Tiefe Kopie bei Publikation allein am ersten W-Element | Direkte Modell- und gezielte Mock-Verbraucherproben grün. `TestReviewKopieEingabe` rot: geänderte Listen am W-Element 1 sichtbar. |
| RV40 · S15 | Tiefe Kopie bei Annahme allein am ersten Seitenelement | Direkte Modell- und gezielte Mock-Verbraucherproben grün. `TestReviewKopieAusgabe` rot: geänderte Listen an Seitenelement 1 sichtbar. |
| RV41 · S3 | Andere Base64url-Textform derselben Bytes als kanonisch angenommen | Gezielte und breite Mock-Bestandsproben grün. `TestReviewSnapshotBase64Form` rot: alternative Textform derselben Bytes angenommen statt E6005. |
| RV42 · N7/S6 | Gleich großer Bestand eines anderen Workspace in neu gehaltener Folge übernommen | Direkte Modell- und gezielte Mock-Verbraucherproben grün. `TestReviewFolgenEigeneDaten` rot: zweiter Workspace erhält Entity der ersten Folge. |
| RV43 · S12 | Erwerbsfehler ErrBereitsVorhanden fälschlich als Workspace-Gegenstand | Beide S21-Bestandsfänger grün. `TestReviewS21Portfehler` rot: Reset, Restore und Delete melden E7007/409 statt E9001. |
| RV44 · S5/S18 | Nur bei kanonischem Token Metadaten-Portfehler nachrangig | Gezielte und breite Mock-Bestandsproben grün. `TestReviewSnapshotRang` rot: E6005 statt E9001 am Metadaten-Portfehler. |
| RV45 · S15 | Neuer Trace-Kontext im Spanstart statt Request-Kontext | `TestSnapshotSpanfolge` weist abweichenden Span-Kontext nach. |
| RV46 · S11/S1 | Snapshot-Fähigkeit bei expliziter Plus-Lesart literal entzogen | Root-Bestandsproben grün. Vorhandener tatsächlicher Binary-Fänger `V2_Offset/Querygrenzen/literal_snapshot` rot, eigener Root-Witness ebenfalls rot. |
| RV47 · S2/S9 | Explizites inlinecount=none auf Folgeseite als allpages ausgegeben | Gezielte und breite Mock-Bestandsproben grün. `TestReviewSnapshotCountNone` rot: `Anzahl.Vorhanden=true` bei explizitem none auf Folgeseite. |
| RV48 · S6/D1/D2/D3 | Nicht angenommener Token am leeren Nullwert liefert nicht Nullseite | Direkte Paging-Modellfänger grün. Vorhandener Root-Fänger `TestPagingRootGetrennteBuilds` sieht die unzulässige Nullseite und ist rot, direkter Witness ebenfalls rot. |
| RV49 · S9/S15 | Ungeordneter identischer Schreibzugriff bei Schreiberfehler einer angenommenen Folgeseite | Vorhandene Detektorproben 5/5 grün. Eigene parallele Schreiberfehlerprobe 5/5 Race-FAIL, je eine Warnung und kein Aufbaufehler. |
| RV50 · S14/S9 | Bereits publizierte Folge bei Kontextende nach Freigabe zurückgenommen | Gezielte und breite Mock-Bestandsproben grün. `TestReviewSnapshotNachPublikation` rot: E6005 beim Wiederabruf der vor Kontextende bestätigten Folge. |
| RV51 · S12 | Pflichtports nur bei aktiver Snapshot-Fähigkeit des ersten Dienstes geprüft | Gezielte und breite Mock-Bestandsproben grün. `TestReviewSnapshotNewDienstposition` rot: aktiver zweiter Dienst ohne Paging-Port angenommen. |
| RV52 · S5/S18 | Bei StrictCoverage wird gebundener aber unpassender Token gegen unvollständige Coverage geprüft | Gezielte und breite Mock-Bestandsproben grün. `TestReviewSnapshotStrictRang` rot: E6003 statt E6005. |
| RV53 · S2/S3 | Leere übrige Rohquerysegmente im ausgegebenen Link ausgelassen | `TestSnapshotFenster` meldet abweichende rohe Folgequery. |
| RV54 · S3 | Nichtkanonische Positionszahl mit führender Null | `TestSnapshotBindung` meldet angenommene nichtkanonische Positionszahl. |
| RV55 · S7/S8 | Workspace-Verfall nicht bytegleich | `TestPagingFolgenVerfall` meldet Verfall bei fremder Großschreibweise. |
| RV56 · S7/N5 | Bestätigten Reset bei anschließendem Kontextende nicht invalidieren | `TestPagingBestaetigteKontextgrenze` 20/20 rot: Folge nach bestätigtem Reset und beendetem Kontext noch gehalten. |
| RV57 · S10 | Rohbestand vor Filter statt W gegen die Mengengrenze geprüft | `TestSnapshotMengengrenze` meldet E6006 beim gültigen gefilterten W. |
| RV58 · S11 | Zusätzliche konkrete Generatorerzeugung | `TestPagingRootZustand` meldet zusätzliche konkrete Generatorstelle. |
| RV59 · S12 | S29 mit fremdem Kontext aufgerufen | `TestSnapshotPortstellen` meldet falschen Kontext an S29. |
| RV60 · S12 | S21 mit fremdem Kontext aufgerufen | `TestPagingVerwaltungsport` meldet falschen Kontext an S21. |
| RV61 · S16 | Zweite Abbruchprüfung unmittelbar vor Callback fehlt | `TestPagingRootMit` 20/20 rot: Callback tritt nach Abbruch am Erwerb ein. |
| RV62 · S15 | T4 bei abgewiesener Folgeseite ausgelassen, Quellstellenzahl intakt | `TestSnapshotSpanfolge` meldet fehlendes Span-Ende nach abgewiesenem Token. |

Die elf Wirkungsvarianten mit `-count=20` zählen je tatsächlicher Testwiederholung. RV29 und RV49 zählen Race-Meldungen pro eigenem Prozess bei `-race -count=1`. Die Wirkung der fehlenden Koordinationsordnung RV29 wurde in fünf von fünf Prozessen erkannt. RV49 wurde in null von fünf Bestandsprozessen und fünf von fünf eigenen Witness-Prozessen erkannt. Die Testklasse führt je GET und HEAD acht mittlere und acht letzte Folgeseiten mit dem Schreiberfehler, also 32 fehlerhafte Ausgaben je Prozess. Der Log nennt die Hostlastwerte an den Mutationsgrenzen und den vorhandenen Race-Prozessen. Die Rate gehört zu dieser Messung.

**Prüfgrenzen und Randformraster.** Die in §6 ausgewiesenen akzeptierten Negative G1, G2 und G3 haben Grund, Maß und Betriebsfolge. G1 trägt 0 gemessene von unbeschränkt vielen Byte-/RSS-Belegungen, die Menge gehaltener Entities ist durch S6/S10/N7 geprüft. G2 führt keine bevorzugte Publikationsordnung gleichzeitig eintreffender Aufrufe, N7 prüft deren beobachtete Ordnung. G3 führt keine Historie bereits verfallener Zufallskennungen bei 128 Bit, die gehaltene Kennung ist unabhängig geprüft. S3/S5 benennen 87071 von 10777537 Kreuzkombinationen je Ausgang und Methode, S10 führt sämtliche 599040 reinen Grenz-Orts-Kombinationen und 5 von 998400 tatsächlichen W-Ort-Kombinationen je Methode. Die ungeführten Kreuzkombinationen und ihre Folgen sind als vor Code bestätigte Prüfgrenzen ausgewiesen. Die Rückkante RV41 liegt außerhalb dieser Namen-/Ortgrenze, denn sie betrifft die andere Base64url-Textform bei derselben Token-Bytefolge. Die direkte Modellargument-/Rangprüfung, sämtliche modellgebundenen Token-/Bindungsentscheidungen, die ersten und folgenden Leserpfade, beide Methoden, die drei Verwaltungsvorgänge und die sieben Ordnungsfenster sind gegen das Raster in §6 gelesen und mit den vorstehenden isolierten Klassen aufgelöst. Die konkreten über den Bestandsfängern verbliebenen Klassen stehen in den Findings.

Der Review prüfte die neue direkte W-Kopiergrenze vor der späteren additiven Ausgabeform gemäß `SPEC-177` Nr. 6 i. `slice-expand-schreiber` nimmt die Zusatzform in §1 und DoD an, `slice-v2-expand` die spätere gültige einzelne Ebene. Die Repository-Quelle und ihre Git-Arbeitsbäume wurden ausschließlich lesend verwendet, die Original-SHA-Prüfung der 13 modifizierten Pfade ist vor und nach dem Containerlauf erfolgt. Die 70 geschriebenen Scratch-Dateien (Varianten, Witnesses, Manifest und Treiber) wurden auf Rohbytes gegengelesen, gültiges UTF-8 ohne BOM/NBSP/Ersatzzeichen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driven/clock` und `src/hexagon/ports/support` | geprüft, ohne Befund: separater flüchtiger Kennungsport, bestehende fünf Operationen, Form, Zufallsquelle und Portsignaturen. |
| `src/bootstrap` | geprüft, ohne Befund: gemeinsame Root-Koordination, exakter eine Generatorerzeugung, getrennte Builds, aktive Dienstzuordnung einschließlich Plus-Literal, Freigabe nach Callback und Kontextgrenzen dieser Proben. |
| `src/hexagon/model` | geprüft, Findings zur Form, Digestbindung und tiefen Kopie sowie zu Datenfixtures. Ohne weiteren Befund zu gemessener FIFO-Kapazität, direkten Null-/Fehlerrückgaben, Restordnung und Verfallsgrenzen. |
| `src/hexagon/ports/support/supporttest` | geprüft, Finding zur Referenzfreigabe. Ohne weiteren Befund zu Journalphasen, eigenständiger Kopie der Aufzeichnungen und FestID-Zählern. |
| `src/hexagon/services/mock` | geprüft, Findings zu Pfad-/Wertformen, Rang, Wiederholung, Konfigpositionen und Detektorabdeckung. Ohne weiteren Befund zu den tatsächlichen Sperrfenstern, Ausgabeköpfen, Folgelink-Rohsegmenten, W-Grenze und eigener T1–T4-Telemetrie-Inventur. |
| `src/hexagon/services/workspace` | geprüft, Finding zur S21-Erwerbsfehlerform. Ohne weiteren Befund zu bestätigtem dienst-/workspacebezogenem Verfall, Reihenfolge vor Audit/Cleanup, Restore-Quelltextzählung und Erhalt der bestehenden Verwaltungsoperationen. |
| `tests/e2e`, `tests/integration` | geprüft, ohne weiteren Befund zu neuem Binary-Snapshot-Beleg, lebenszeitlich getrennten Prozessen, Reset und Restore und V4-Bestandsgrenze. |
| `spec`, `docs/plan`, `docs/user`, `harness` | geprüft, ohne weiteren Befund zu den vor Code festgelegten Randformen und Nachzügen, der Größenmarke, aufgenommenen Folgeslice-Sendung und dokumentierten Betriebsgrenzen. |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 14 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Fänger schmaler als Zusage, Menge unbeschränkt oder ohne Achsenliste · Fänger führt nur eine Form der Eingabe · Fixture, Hilfe oder Kommentar verdeckt, was der Test prüft · Paar von Ursachen ohne Fänger · Zweig ohne Lauf unter dem Detektor

## Verdikt

**Merge-blockierend:** ja — die MEDIUM-Befunde betreffen verbindliche Zusagen mit grün bleibenden Bestandsfängern trotz isolierter Verletzung. Alle Original-Nullen liefen grün.

**Übergabe:** Findings an den Implementer (Rückkante Review → Plan bei Plan-Defekt), Finding-Klassen an die Slice-Closure §7. Dieser eingefrorene Report ist der Laufbeleg des Reviewers. Die unabhängige DoD-/Spec-Verifikation folgt als eigene Rolle nach Review-Schluss.
