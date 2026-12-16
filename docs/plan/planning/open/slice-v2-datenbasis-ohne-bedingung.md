# Slice slice-v2-datenbasis-ohne-bedingung: Verknüpfungen ohne Referenzbedingung aus der Aufzeichnung

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt (b) der Entscheidung zur Toleranz (§5 dort); Vorgänger von `slice-v2-expand-bausteine` in dieser Welle und von [`slice-v2-links`](slice-v2-links.md) in [welle-odata-v2-schreiben](../welle-odata-v2-schreiben.md).

**Bezug:** `LH-FA-16`, `LH-FA-17` g, `LH-FA-18`, `LH-FA-11`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-127` Nr. 8–15 und 19 · `SPEC-175` Nr. 4 · `SPEC-172` Nr. 2, 5 (`__next` und Schlüssel) · `SPEC-171` Nr. 6 · `SPEC-264` Nr. 1, 3 a und 5 · `SPEC-044` · `SPEC-129` Nr. 10, 16, 20 und `SPEC-260` (Weitergabe des Zustands, offene Darstellung) · `ARC-011`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Import und Workspace unterscheiden für eine Navigation ohne deklarierte Referenzbedingung vollständig belegte, teilweise beobachtete und unbekannte Verknüpfungen. `SPEC-127` Nr. 19 bestimmt die schlüsselbasierten Beobachtungen aus aufgezeichneten V2-`$expand`-Antworten, `SPEC-264` Nr. 5 die Invariante für ihre Weitergabe. Am Binary bleibt V2-`$expand` bis zur Ausführung unverdrahtet.

**Übernimmt** (`AGENTS.md` §3.13): von [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) §6 W6 die zweite Datenbasis (Antwort des Users vom 2026-12-01) und aus dessen §1 das Lesen eingebetteter Entities beim Import, soweit es die Paare liefert; von [`slice-v2-links`](slice-v2-links.md) §6 S6 die eigene Ablage der Verknüpfungen, schreibbar auch für viele-zu-viele.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Ausführen von `$expand` mit dieser Datenbasis, Schreiber und URL-Leser — [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) und [`slice-v2-expand`](slice-v2-expand.md) (deren §1 nimmt sie an).
- Setzen und Lösen einer Verknüpfung durch einen Client (Navigation im Body, `$links`) — [`slice-v2-links`](slice-v2-links.md); dieser Slice liefert nur den Port, den jener ruft.
- Version `4.0` — dort bleibt die Datenbasis allein die Referenzbedingung (`SPEC-264` Nr. 1); die Antwort des Users gilt V2.
- Eingebettete Entities als Quelle für Entity-Payload oder Set-Coverage: die Linkspur von `SPEC-127` Nr. 19 verwendet sie allein zum Abgleich einer Verknüpfung. Gewöhnliche Beobachtungen liefern die Quell- und Ziel-Entities.
- Aus Namen, fehlenden Beobachtungen oder der Gegenrichtung abgeleitete Links: Der Nachweis aus `SPEC-127` Nr. 19 gilt je beobachteter Richtung. Eine fehlende Beobachtung weist keine leere Navigation nach.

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

- [ ] Modell: das Element der Verknüpfung ohne Bedingung (Paare von Schlüsseln je Navigation, beide Richtungen, 1:1, 1:n, n:m) nach dem Vertrag, vom Architect vor dem Code gegen die Bedingungen (a) bis (d) von [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) geprüft; `model.Beziehungen` liefert für eine beschriebene Navigation weiter die Bedingung, für eine nicht beschriebene die Paare (`LH-RB-01`).
- [ ] Import: gewöhnliche Set-Coverage und Linkspur bleiben getrennt. Belegt leere, teilweise beobachtete und unbekannte Verknüpfungen, Kettenenden, Zielabgleich und Konflikte nach `SPEC-127` Nr. 19 sind nachgewiesen. Version `4.0` bleibt beim Bestand.
- [ ] Ablage: die Paare gehören zum Zustand des Workspace (lesen, schreiben über den Port, Reset, Snapshot und Restore stellen sie her, `LH-FA-16` Boundary); der Port bindet an jeder Aufrufstelle (`BEO-REPO/dienst-erfuellt-den-port-ohne-bindung`).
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
| `src/hexagon/model` | update / neu | Element der Paare, `model.Beziehungen` für eine Navigation ohne Bedingung |
| `src/adapters/driven/odata/jsoncodecv2` (Leser der Antworten) | update | Beobachtungsformen aus eingebetteten Antworten liefern; Darstellungs- und Port-Vertrag noch offen, §6 |
| `src/hexagon/services/baselineimport` | update | gewöhnliche Spur und Linkspur auseinanderhalten, aufgezeichnete Folgeseiten wählen, Zielschlüssel abgleichen, Konflikte vor Veröffentlichung erkennen (`SPEC-127` Nr. 19) |
| Port der Ablage, `src/hexagon/services/workspace`, `src/hexagon/services/snapshot`, `src/adapters/driven/sqlite` | update | Paare im Zustand des Workspace; Form der Ablage legt der Architect fest |
| `tools/schema/schema.yaml` und eingebettete Migration | update, nur falls die Ablage eine Tabelle braucht | `make schema-check`, `make migration-check` |
| Tests der Pakete, Fakes des Ports, `outboundtest` | neu / update | Happy, Boundary, Negative nach `LH-FA-16`, `LH-FA-11` |

**Leser des geänderten Verhaltens** (gesucht am Stand der Anlage nach `ReferentialConstraint` und `__deferred`, `main` `2dec3b07`; `model.Beziehungen` liefert erst [`slice-expand-bausteine`](slice-expand-bausteine.md); der Planner sucht beim Start neu): unter `src/hexagon/ports/outbound/outboundtest` die Dateien `metadata_codec_v2_funde.go`, `metadata_codec_v2_lesen.go`, `odata_codec_v2_lesen.go` (heute verworfene Navigationen im Body); `src/bootstrap/mock_lesen_ende_zu_ende_test.go`; die Tests von Reset, Snapshot und Restore unter `src/hexagon/services/workspace` und `src/hexagon/services/snapshot`; bei einer neuen Tabelle die Prüfungen von `make schema-check` und `make migration-check`.

**Zusage · Fänger für W9** (geplant, `AGENTS.md` §3.15).

| Nr. | Zusage | Geplanter Fänger |
|---|---|---|
| I1 | Gewöhnliche Set-Evidenz und Linkspur getrennt (`SPEC-127` Nr. 19 a) | Import derselben Session mit gewöhnlichen Antworten und einer separaten `$expand`-Kette. Mit und ohne entsprechende gewöhnliche Quell-/Ziel-Beobachtungen, mit leerer Link-Collection und mit einem zusätzlichen nur eingebetteten Key. Vergleicht Coverage-Evidenz, Payload, Entity-Provenienz und Linknachweis. |
| I2 | Eine Linkkette folgt der Aufzeichnung und erkennt jedes Ende (`SPEC-127` Nr. 19 b, c) | Reihenfolge und Match-Keys der aufgezeichneten Seiten kontrollieren. Raster über vollständigen Lauf, frühes Ende, falsche Quell-Collection, Expand-Namen und unabhängigen Quell-Set-Beleg. Erster späterer Treffer unlesbar bei einem weiteren lesbaren Treffer; keine heimliche Ersatzseite. |
| I3 | Nur abgleichbare Schlüssel desselben Modells und der beobachteten Richtung bilden Paare (`SPEC-127` Nr. 19 d) | Fänger mit gleichen expliziten Schlüsseln in zwei Sets, zusammengesetztem und kanonisch äquivalentem Schlüssel, fremdem und mehrdeutigem Binding, fehlender Quell-/Ziel-Entity und Typkonflikt. Modell mit und ohne Referenzbedingung; keine Ableitung der Gegenrichtung. |
| I4 | Leer, teilweise und unbekannt bleiben unterscheidbar, auch mit null Paaren (`SPEC-127` Nr. 19 e) | Kreuzprodukt aus abgeschlossenem/vorläufigem Lauf, fehlendem, verzögertem, redigiertem und explizitem Navigationsmitglied und Kardinalität 1/n. Verschiedene Startsequenzen mit gleicher Positivbeobachtung; Belegstatus und Paare, auch bei unbekannter Set-Coverage. |
| I5 | Widersprüche erkannt, Dubletten ohne Wirkung und nichts veröffentlicht (`SPEC-127` Nr. 19 f, g) | Beide Beobachtungsreihenfolgen für Paare der Tabellenfälle. Zählt Port-Aufrufe nach dem Fehler und liest die zuvor erstellte Baseline zurück. Wiederholung gleicher Import-ID nach Erfolg und nach Fehler. |
| I6 | Weitergabe der Kenntnisstände und keine Änderung im V4-Pfad (`SPEC-264` Nr. 1 und 5) | Nach Festlegung der Darstellung: Tests für Anlage, Änderung, Snapshot, Reset und Restore und V4-Regression im Raster. `SPEC-127` Nr. 19 g bestimmt die fachliche Invariante, die konkrete Darstellung steht noch aus. |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): der Trigger der [Welle](../welle-odata-v2-iam.md) ist eingetreten, [`slice-expand-bausteine`](slice-expand-bausteine.md) liegt in `done/` (liefert `model.Beziehung`, `model.Beziehungen`), der Architect hat das Element gegen die Bedingungen von [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) geprüft, und der Vertrag samt Raster liegt auf `main`; verlangt die Ablage eine eigene ADR (etwa eine zweite Schemaversion), ist sie `Accepted`. Der Teilvertrag für den Nachweis (`SPEC-127` Nr. 19) allein erfüllt die in §6 offenen Vertragsbedingungen des Starts noch nicht.

**Marke und Schnitt:** Die Größenmarke setzt der Planner beim Start (`SPEC-128` Nr. 1); erwartet groß, Schnittfrage wahrscheinlich. Vorab benannte Naht: das Modell und die Ablage (Liefer-Punkte 1 und 3) gegen das Lesen beim Import (Liefer-Punkt 2); der Import ruft den Port und teilt mit der Ablage keinen Code.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke ist überschritten, bevor der Import geschrieben ist.
- `in-progress` → `open` (blockiert): die Ablage braucht eine Migration des Schemas, deren Kette es noch nicht gibt, ohne `Accepted` ADR; oder eine Randform ohne Ort.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Neues Element des Modells** unter [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md): Prüfung gegen die Bedingungen (a) bis (d) vor dem Code — **Ausgang:** offen; Architect.
- **Form der Ablage und Altbestand** — **Ausgang:** offen; Adresse: Architect. Im Bestand schreibt `SPEC-127` Nr. 14 ein Manifest mit festgelegten Feldern und `manifest_version` 1, `SPEC-129` Nr. 20 bindet das Workspace-Manifest. Eine Paarliste allein unterscheidet belegt leer, teilweise ohne Paar und unbekannt nicht. Vor dem Code ist zu entscheiden, wie diese Zustände und die Provenienz in Baseline und Workspace persistiert und atomar weitergegeben werden, wie Leser alte Manifeste behandeln und ob das Schema eine Migration samt eigenem Vertrag oder ADR braucht. Die Migrationskette für eine zweite Schemaversion fehlt ([Harness](../../../../harness/README.md) §Sensors). Der Teilvertrag legt weder Tabelle noch Manifestversion fest.
- **W9-Nachweis für Collections** — **Ausgang:** entschieden (`SPEC-127` Nr. 19, `SPEC-264` Nr. 5). Die Regeln verbinden gewöhnliche Quell-/Ziel-Entities mit separat erfassten Linkbeobachtungen und unterscheiden Abschluss, Abbruch, Konflikt und nicht beobachtete Navigation. Ein öffentlicher Wechsel des Fehlercodes ist dafür nicht nötig.
- **Pflichten des Ports an die Nehmer** (`AGENTS.md` §3.13): die Nummern des Vertrags, die dem Aufrufer eine Pflicht auferlegen, führt der Architect vor dem Code in §1 von [`slice-v2-expand-bausteine`](slice-v2-expand-bausteine.md) und [`slice-v2-links`](slice-v2-links.md) — **Ausgang:** offen; Architect.
- **Aufnahme** — **Ausgang:** entschieden (`SPEC-127` Nr. 19 a–c). Das Aufnahmerezept steht auch im Rundlaufplan [`slice-v2-expand`](slice-v2-expand.md) §6. Link-Evidenz aus Einzelabrufen oder aus separat ausgelieferten eingebetteten Folgeseiten ist in diesem Collection-Teilvertrag offen; Adresse: Architect, falls der weitere Umfang sie braucht.
- Laufzeit der Tests unter dem Detektor im Paket `src/hexagon/model`, das in der CI über der Zeitgrenze lag ([CO-040](../../carveouts/done/CO-040-race-gate-rot-in-der-ci.md), aufgelöst am 2026-12-02 mit 168,521 s für `model`, ein Lauf ohne Zusage über die Maschine; `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze`, 7×) — **Ausgang:** offen; Planner beim Start.
- **Vertrag von Leser und Port** — **Ausgang:** offen; Adresse: Architect. Festzulegen sind die Form der eingebetteten Beobachtungen am Codec-Port, maschinenlesbarer Befund, Belegverweise und Diagnose im Report, Fehlerrang der neuen Leserformen sowie Lesen, Setzen, Lösen, Reset und Restore. Der Nachweis aus `SPEC-127` Nr. 19 g bestimmt das Ergebnis, der vorliegende Teilvertrag bestimmt weder die Darstellung des Reports noch eine neue Reader-Signatur.

**W9-Raster Operation × Argumentart** (`AGENTS.md` §3.12 und 3.16). `127/19` bezeichnet `SPEC-127` Nr. 19.

| Operation | fehlend / leer | fremd oder unbekannt | abgebrochen, unlesbar oder widersprüchlich | Wiederholung | Fänger |
|---|---|---|---|---|---|
| Gewöhnliche Set-Collection auswerten | keine gewöhnliche Antwort: Status nach `SPEC-127` Nr. 12; leere abgeschlossene gewöhnliche Collection kann leer belegen, `127/19 a` | anderes Set kein Kettenschritt, `SPEC-127` Nr. 12 b, c | Ende der Kette nach `SPEC-127` Nr. 12 b–f; Linkspur nie als Ersatz, `127/19 a` | gewöhnliche Zusammenführung nach `SPEC-127` Nr. 10 und 12 | I1 |
| Linklauf beginnen und fortsetzen | ohne Start keine Kette; `__next` fehlt bei gültiger letzter Seite: Abschlussprüfung, `127/19 b, c` | fremder Host/Port/Root, anderer Quellpfad oder andere Expand-Menge: kein Abschluss, `127/19 b, c` | redigierter oder ungültiger Link/Key, Schleife, fehlender oder unlesbarer Treffer, abweichende Anzahl/Quellmenge: vorläufig, `127/19 b, c` | Folge nach dem Match-Key und der kleinsten späteren Sequenz, je Kettenstart getrennt prüfen, `SPEC-127` Nr. 12 b und `127/19 b` | I2 |
| Je Richtung Quell- und Ziel-Identitäten abgleichen | fehlende Quelle bzw. fehlender/redigierter Zielschlüssel: kein Paar; leerer kanonischer Schlüssel ist kein Nachweis (`127/19 d`) | mehrdeutiges oder fehlendes Binding, fremdes Ziel-Set, Typ passt nicht: kein vollständiger Nachweis (`127/19 d`) | andere Query ohne vergleichbare Richtung bleibt ohne Zusammenführung, `127/19 d, f`; Abbruch des Imports `SPEC-127` Nr. 2 | gleiche Identität dedupliziert, unterschiedliche ordentliche Keys bleiben verschieden, `127/19 d, f` | I3 |
| Navigationsmitglied bewerten | fehlt, redigiert oder `__deferred`: keine Beobachtung; explizit leere Collection oder Einzel-`null` nach den Voraussetzungen: belegt leer, `127/19 e` | unerwartete Kardinalität oder nicht zugeordnetes Ziel liefert keinen Leernachweis, `127/19 d, e` | vorläufige Kette oder eingebetteter `__next`: keine vollständig belegte Navigation; positive abgleichbare Paare zählen, `127/19 c–e` | gleicher vollständiger Befund gilt einmal, `127/19 f` | I4 |
| Beobachtungen derselben Richtung vergleichen und veröffentlichen | fehlende Beobachtung erzeugt keinen Widerspruch; leere vollständige Menge kann einer positiven Beobachtung widersprechen, `127/19 f` | anderer Quellschlüssel oder andere Navigation ist eine andere Beobachtung, `127/19 e, f` | Konflikt `ODR-E6101` vor Veröffentlichung; Kontextfehler nach `SPEC-127` Nr. 2, `127/19 g` | `SPEC-127` Nr. 5; gleiche Paare dedupliziert, `127/19 f` | I5 |
| Workspace anlegen, ändern, zurücksetzen, Snapshot lesen oder Restore | Kenntnisstand auch bei null Paaren erhalten, `SPEC-264` Nr. 5. Codierung eines fehlenden Altbestands offen, siehe Form der Ablage | Umgang mit fremden Kennungen, referenzierten Entities und Snapshots offen, Adresse: Architect | Port-Kontext, Nebenläufigkeit und Reihenfolge der Persistenz offen, Adresse: Architect | gleiche Baseline stellt denselben Linkbefund her (`SPEC-264` Nr. 5); Mechanik und Revision offen | I6 |

| Zusatztabelle, Fälle je relevanter Richtung und Reihenfolge | Entscheidung | Fänger |
|---|---|---|
| Kein `$expand`, nur W9-`$expand`, gewöhnliche Vollkette vor/nach Linklauf, gewöhnliche Kette verweist auf Expand-Response, eingebettetes Ziel als einzige Quelle | `127/19 a`: Set-Coverage und Payload ohne Linkbeobachtungen | I1 |
| Gültiges oberstes `__next`, ungültige Redaction/Adresse, frühere/erste-spätere/zweite-spätere Übereinstimmung, abweichende Expand- oder Quellmenge, eingebetteter Folgelink | `127/19 b, c` und `SPEC-127` Nr. 12 b–e; nach eingebettetem Link keine vollständige Zielnavigation | I2, I4 |
| Gleiche und ungleiche vollständige Menge, positive Teilmenge innerhalb/außerhalb, unbekannt neben bekannt, zwei positive Zielschlüssel bei Einzel-Navigation, doppelte Ziele bei Collection | `127/19 f, g`; Konflikte in beiden Abfolgen, keine Veröffentlichung bei Fehler | I4, I5 |
| Richtungen vorwärts/rückwärts, ohne/mit deklarierter und mit nicht verwendbarer deklarierter Bedingung, V2-Linkspur und V4-Bestand | `SPEC-264` Nr. 1 und 5, `127/19 d` | I3, I6 |

Die offenen Rasterzellen zu Codec-Port, dauerhaftem Zustand und Weitergabe brauchen vor dem Code einen Vertrag. Größenmarke, Schnitt und Start bleiben beim Planner.

- **Einplanung** ([Roadmap](../in-progress/roadmap.md)): Der Architect kann den Vertrag für Verknüpfungen aus aufgezeichneten Antworten parallel zum Bedarfspfad vorbereiten. Die Implementierung braucht die gemeinsamen Expand-Bausteine und den Vertrag auf `main` (§4).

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/dienst-erfuellt-den-port-ohne-bindung` (2×) für den neuen Port; `BEO-REPO/paketlaufzeit-unter-race-naehert-sich-der-zeitgrenze` (7×, geplant in [slice-race-laufzeit-modell](../done/slice-race-laufzeit-modell.md)) für Tests unter `src/hexagon/model`; `BEO-REPO/antwort-des-owners-auf-weniger-faelle-als-der-vertrag-traegt` (3×, Ausgang beim Lese-Schritt der nächsten Welle-Closure) für die Antwort des Users, die viele-zu-viele einschließt. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice, keiner erreicht durch ihn 3×.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
