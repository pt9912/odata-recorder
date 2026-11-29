# Slice slice-handbuch-mock: Kapitel zum Modus mock mit gebundenem Beispiel und die Umgebung im Beispiel-Format

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-benutzerhandbuch](../welle-benutzerhandbuch.md) (aus `welle-mock` verlegt, Entscheidung des Users, 2026-11-08).

**Bezug:** `LH-QA-05` (Fehlerdiagnose), `LH-FA-06` (Mock), `LH-FA-12` (Betriebsarten), `LH-FA-15` (ETag, Beispiel zu `ETAG_ENABLED`), `LH-RB-01` (unterstützter Teilumfang), `LH-RB-02` (Beispiel zu TLS), [ADR-0004](../../adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md), [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md)

**Berührte Spec-Stellen:** `SPEC-200` Nr. 1, 6 d, 7 b und die zugehörigen Nummern des Beispiel-Formats und des Laufs (`harness/vertraege/SPEC-200-handbuch.md`; der Architect erweitert sie vor dem Code) · `SPEC-110` (Startkonfiguration, Zeilen `STRICT_COVERAGE` und `PUBLIC_BASE_URL`) · `SPEC-138` (Signalverhalten des Dauerlaufs) · `SPEC-201` (Kataloge im Abgleich mit dem Handbuch) · `SPEC-291` Nr. 2 und 7 c (Meldung des Beispiels zu TLS) · `SPEC-049` (Teilumfang, vierte Sendung) · `SPEC-280`, `SPEC-281` Nr. 1, `SPEC-283` (ETag und bedingte Änderung im Kapitel, fünfte Sendung).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912. **Datum:** 2026-11-08.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Das Handbuch beschreibt den Modus `mock` (Start ohne Upstream, Antworten aus dem Zustand eines Workspace, die Wirkung von `STRICT_COVERAGE`, `PUBLIC_BASE_URL` und `ETAG_ENABLED`) in einem Kapitel mit mindestens einem gebundenen Beispiel; das Kapitel trägt auch ETag und bedingte Änderung, und die Zeile `ETAG_ENABLED` der Tabelle *Einstellungen* verweist dafür auf das Kapitel (fünfte Sendung). Die Zeilen `STRICT_COVERAGE` und `PUBLIC_BASE_URL` stehen in dieser Tabelle. Dafür erweitert der Slice den Vertrag `SPEC-200` und das Werkzeug `pruefung handbuch` um eine Umgebung im Beispiel-Format und um einen Lauf, der einen Dauerlauf mit einem Signal beendet.

**Übernimmt (Sendung von `slice-bootstrap-m3`, Architect 2026-11-08, `AGENTS.md` §3.13):** Das Kapitel zum Modus `mock` samt Beispiel als Datei, die Zeilen `STRICT_COVERAGE` und `PUBLIC_BASE_URL` der Tabelle *Einstellungen* und die Erweiterung von `SPEC-200` Nr. 6 und 7 um Umgebung und einen Lauf, der den Dauerlauf mit einem Signal beendet. Grund beim Geber: `SPEC-200` Nr. 6 d und 7 b erlauben keine Umgebung, ein `start` mit leerer Umgebung läuft im Modus `mock` bis zur Zeitgrenze von 10 s, ein Verstoß gegen `STRICT_COVERAGE` oder `PUBLIC_BASE_URL` braucht eine Umgebung, und `SPEC-200` Nr. 1 lässt ein Verhalten nur als gebundenes Beispiel zu. Geliefert hat der Geber die acht Zeilen des Mock in der Tabelle *Fehlercodes* und die Zeilen `STRICT_COVERAGE` und `PUBLIC_BASE_URL` der Tabelle *Einstellungen* (der Abgleich nach `SPEC-201` verlangt jeden Schlüssel im Handbuch); beide Zeilen beschreiben Verhalten in Prosa (§6). Die Adresse nimmt an: kein Ausschluss eines Nachbarn trifft die Sendung (gelesen: `slice-handbuch-abnahme` §1 schließt Kapitel über Mock aus, weil sein Probelauf prüft, was das Handbuch zum Zeitpunkt der Closure sagt, und trifft damit ein Kapitel eines anderen Slice nicht; `slice-bootstrap-m3-e2e-mock` §1 und DoD schließen das Handbuch aus, ihr Binary ändert für den Anwender nichts; `welle-benutzerhandbuch` §6 schloss Kapitel über Mock aus und führt seit der Entscheidung des Users vom 2026-11-08 diesen Slice in §4; `welle-mock` schließt ohne ihn).

**Übernimmt (zweite Sendung, von `slice-etag-versionen`, Architect 2026-11-08, `AGENTS.md` §3.13):** das gebundene Beispiel zu `ETAG_ENABLED` (Start mit `ETAG_ENABLED=true`, Lesen, Ändern, neuer ETag; Geber `slice-etag-versionen`). Grund beim Geber: dasselbe Format-Problem wie bei der ersten Sendung, `SPEC-200` Nr. 6 kennt keine Umgebung, und `SPEC-200` Nr. 1 lässt die Aussage, `ETAG_ENABLED=true` liefere ETags, nur als gebundenes Beispiel zu. Dieser Slice trägt das Beispiel als Datei und braucht dafür `slice-etag-versionen` in `done/` (die Zeile `ETAG_ENABLED` der Tabelle *Einstellungen*: fünfte Sendung). Gesamt-Sendung an diesen Slice damit: ein Kapitel mit Beispielen, die eine Umgebung brauchen (`STRICT_COVERAGE`, `PUBLIC_BASE_URL`, `ETAG_ENABLED`; der Dauerlauf endet mit einem Signal), und die Erweiterung von `SPEC-200` Nr. 6 und 7, die alle drei trägt. Gelesen: §1 *Ausdrücklich NICHT* dieses Slice schließt das Beispiel nicht aus (kein Punkt nennt ETag, Lesen oder Ändern). **Grenze, die der Architect entscheidet:** „Lesen, Ändern, neuer ETag“ braucht gegen den laufenden Dauerlauf Anfragen an den Listener, und `SPEC-200` Nr. 6 d kennt weder Eingabe noch Listener. Ob das unter den letzten Ausschluss („Neue Gate-Klassen über Umgebung und Signal hinaus“) fällt, entscheidet der Architect vor dem Code: trägt er Anfragen auf Loopback (kein Netz nach außen, kein Mehrprozess-Lauf) in die Erweiterung, bleibt es in diesem Slice; hält er sie für eine eigene Klasse, geht das Beispiel zu `ETAG_ENABLED` als Rückgabe an den Planner (§6), und `ETAG_ENABLED` bekommt kein gebundenes Beispiel (das Kapitel und die Zeile nach der fünften Sendung hängen nicht daran). Die Auswertung von `If-Match` und `If-None-Match` steht im Binary (`slice-if-match` in `done/`); ihre Beschreibung trägt die fünfte Sendung.

**Übernimmt (dritte Sendung, bedingt, von `slice-listener-tls-verdrahtung`, Architect 2026-11-21, `AGENTS.md` §3.13):** das gebundene Beispiel zu TLS im Kapitel *TLS* des Handbuchs (Zeile `B22` des Gebers): `start` mit gesetztem `LISTEN_TLS_CERT` und ohne `LISTEN_TLS_KEY`, Ausgangswert 1, in der Fehlerausgabe die zwei Zeilen `ODR-E2001 LISTEN_TLS_CERT: Datei nicht lesbar` und `ODR-E2001 LISTEN_TLS_KEY: erforderlich, wenn LISTEN_TLS_CERT gesetzt ist` (`SPEC-291` Nr. 2 und 7 c; der Lauf des Gebers meldete zwei Zeilen, weil der gesetzte Pfad weiter geprüft wird). Grund beim Geber: `SPEC-200` Nr. 6 d und 7 b erlauben keine Umgebung, und die Aussage steht im Handbuch nur als gebundenes Beispiel (`SPEC-200` Nr. 1). **Anforderung an die Umgebung dieses Slice, damit sie die Sendung trägt:** der Wert eines Schlüssels darf ein Name ohne `/` sein (etwa `zertifikat.pem`), denn die Datei muss nicht bestehen; das Beispiel braucht keine Datei im Arbeitsverzeichnis, keinen Listener und kein Signal (der Start endet vor dem Öffnen eines Listeners). Bedingung: `slice-listener-tls-verdrahtung` liegt beim Start dieses Slice in `done/` (das Kapitel *TLS* steht dann in `main`); sonst geht das Beispiel als Rückgabe an den Planner, und das Kapitel bleibt Prosa und Tabelle (benannt beim Geber). Zuwachs: ein Beispiel mehr, die Prosa-Marke ändert sich nicht (Handbuch zählt nicht, `SPEC-128` Nr. 3 m). Gelesen: der Ausschluss *Kapitel über … TLS* unten meint das Kapitel, das der Geber liefert, und trifft das Beispiel nicht (dort nachgezogen); kein anderer Ausschluss trifft die Sendung. Dasselbe Beispiel ist zugleich das gebundene Beispiel eines `start` mit Konfigurationsfehler und Ausgangswert 1, das `slice-handbuch-record-replay` (Geber, 2026-11-29; dort übernommen von `slice-cli-adapter`) nicht herstellen kann: sein Beispiel-Format kennt keine Umgebung.

**Übernimmt (vierte Sendung, von `slice-handbuch-record-replay`, Architect 2026-11-29, `AGENTS.md` §3.13):** im Kapitel zum Modus `mock` die Tabelle *unterstützt · nicht unterstützt* zum OData-Teilumfang der Abfragen und Änderungen (`SPEC-049` mit `LH-RB-01.a`, `ODR-E6001`, `ODR-E6002`; nicht Unterstütztes steht als nicht unterstützt, nicht als Auslassung), als Prosa und Tabelle; die Anforderung an das Handbuch, die die Ausnahme von `SPEC-200` Nr. 1 dafür verlangt, setzt der Architect dieses Slice in die Spezifikation (Muster: `SPEC-052`, Absatz *Handbuch*). Grund beim Geber: der Teilumfang ist Verhalten des Mock, und der Geber beschreibt allein Aufzeichnen und Wiedergeben, die keine Abfrage deuten. Den Beleg des Verhaltens trägt `make test-contract`. Gelesen: kein Punkt unter *Ausdrücklich NICHT* trifft die Sendung. Das Kapitel zählt nicht in die Größenmarke (`SPEC-128` Nr. 3 m).

**Übernimmt (fünfte Sendung, `slice-handbuch-etag-zeile`, Geber `slice-prefer-return` über diesen Slice, Entscheidung des Architect 2026-11-29, Zusammenlegung durch den Planner, `AGENTS.md` §3.13):** den Gegenstand von [slice-handbuch-etag-zeile](../done/slice-handbuch-etag-zeile.md), die Zeile `ETAG_ENABLED` der Tabelle *Einstellungen* auf die Einstellung zu kürzen, zusammen mit dem Kapitel, das ihre Aussagen aufnimmt. Grund beim Geber: die Zeile beschreibt HTTP-Verhalten ohne gebundenes Beispiel (`SPEC-200` Nr. 1); Form, Ort und Auswertung des ETag beschreibt im Handbuch nur sie, eine Kürzung ohne Kapitel nähme dem Anwender diese Auskunft.

1. **Anforderung an das Kapitel** (der Architect dieses Slice setzt sie in die Spezifikation, wie bei der vierten Sendung; das Kapitel steht unter der Ausnahme von `SPEC-200` Nr. 1, `SPEC-200` bleibt dafür unverändert): Form des ETag, wo er steht (`SPEC-281` Nr. 1), die Auswertung von `If-Match` und `If-None-Match`, der schwache Vergleich, `412` ohne Änderung und das Verhalten bei `false` (`SPEC-280`, `SPEC-283`). **Die heutige Zeile ist beim Ort ungenau:** eine Collection und die Antwort auf `DELETE` tragen keine Kopfzeile `ETag`; das Kapitel folgt der Tabelle von `SPEC-281` Nr. 1 und übernimmt den Satz der Zeile nicht.
2. **Im selben Commit wie das Kapitel** wird die Zeile zu (der Verweis nennt den Titel, den das Kapitel dann trägt):

   ```text
   | `ETAG_ENABLED` | Wahrheitswert; wirkt in den Modi `mock` und `hybrid` für Services der OData-Version 4.0: `true` schaltet die ETags der Entities und die Auswertung von `If-Match` und `If-None-Match` ein (Abschnitt `Modus mock`). Ohne Angabe gilt `false`. |
   ```

3. **Gebundenes Beispiel:** ob zusätzlich eines mit Anfragen entsteht, bleibt die offene Entscheidung in §6 (zweite Sendung); die Zeile und das Kapitel hängen nicht daran.

Gelesen: kein Punkt unter *Ausdrücklich NICHT* trifft die Sendung (der ETag wirkt auch im Modus `hybrid`; die Sendung verlangt kein Kapitel zu `hybrid`).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die Fehlercodes des Mock in der Tabelle *Fehlercodes* und die acht Zeilen in `harness/katalog-ausnahmen.txt` — geliefert von `slice-bootstrap-m3` (A16); dieser Slice setzt sie voraus.
- Binary, Verdrahtung, Konfiguration des Modus `mock` — `slice-bootstrap-m3`; ein Unterschied zwischen Spezifikation und Binary ist ein Befund an den Planner.
- Kapitel über Hybrid, Fallback, Admin-API, Snapshots über HTTP, TLS — Folgewellen; das Kapitel entsteht in der Welle, die das Verhalten liefert (`welle-benutzerhandbuch` §6; der Modus `mock` ist davon ausgenommen und gehört in diesen Slice); ausgenommen vom Ausschluss ist das gebundene Beispiel im Kapitel *TLS* (dritte Sendung oben, Geber `slice-listener-tls-verdrahtung`), nicht das Kapitel.
- Das Kapitel zu den Logzeilen des Prozesses (Telemetrie) und die Maske der Felder, die kein Lauf gleich schreibt — `slice-handbuch-telemetrie` (Entscheidung des Users vom 2026-11-21, Nehmer vor dem Geber eingetragen, `AGENTS.md` §3.13); dieser Slice liefert ihm Umgebung und Lauf mit Signal und entscheidet zu Anfragen an den Listener (§6), die Maske ändert er nicht.
- Der Probelauf durch eine Rolle ohne Vorwissen — `slice-handbuch-abnahme`; dieser Slice belegt Beispiele durch das Gate, nicht die Verständlichkeit.
- Szenarien des gebauten Binary in `make test-integration` — `slice-bootstrap-m3-e2e-mock`; das Handbuch-Gate fährt seine eigene Stufe `handbuch`.
- Neue Gate-Klassen über Umgebung und Signal hinaus (Mehrprozess-Läufe, Netz, Upstream) — das Beispiel des Mock braucht sie nicht; was der Architect darüber hinaus für nötig hält, geht als Rückgabe an den Planner.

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

- [ ] `SPEC-200` und `pruefung handbuch` kennen eine Umgebung im Beispiel-Format und einen Lauf, der den Dauerlauf mit einem Signal beendet (Vertrag vom Architect vor dem Code; Tabelle *Zusage · Fänger* in §3, Raster in §6); die Gegenproben zu `pruefung` fangen je Zusage eine Mutation (`LH-QA-05`).
- [ ] Kapitel zum Modus `mock` im Handbuch mit mindestens einem gebundenen Beispiel (Ist-Zustand, belegt durch eine Datei gegen das gebaute Binary in der Stufe `handbuch`); die Aussagen zur Wirkung von `STRICT_COVERAGE` und `PUBLIC_BASE_URL` stehen nur als gebundenes Beispiel (`SPEC-200` Nr. 1), vorbehaltlich der Entscheidung des Architect zu den beiden Zeilen der Tabelle *Einstellungen* (§6) (`LH-FA-06`, `LH-RB-01`); dazu das gebundene Beispiel zu `ETAG_ENABLED` (Start mit `ETAG_ENABLED=true`, Lesen, Ändern, neuer ETag; Geber `slice-etag-versionen`), vorbehaltlich der Entscheidung des Architect zu Anfragen im Beispiel-Format (§1, §6) (`LH-FA-15`); dazu, bedingt (§1, dritte Sendung), das gebundene Beispiel im Kapitel *TLS*: Start mit nur `LISTEN_TLS_CERT`, Ausgangswert 1, zwei Zeilen `ODR-E2001` (`LH-RB-02`); dazu im selben Kapitel die Tabelle *unterstützt · nicht unterstützt* zum OData-Teilumfang der Abfragen und Änderungen (§1, vierte Sendung) (`LH-RB-01`); dazu im selben Kapitel ETag und bedingte Änderung nach der Anforderung der fünften Sendung (§1, Nr. 1): Form, Ort je Antwort nach `SPEC-281` Nr. 1, `If-Match` und `If-None-Match`, schwacher Vergleich, `412` ohne Änderung, Verhalten bei `false` (`LH-FA-15`).
- [ ] Tabelle *Einstellungen*: die Zeile `ETAG_ENABLED` trägt im selben Commit wie das Kapitel den Wortlaut aus §1 (fünfte Sendung, Nr. 2), der Verweis nennt den Titel des Kapitels; die Zeilen `STRICT_COVERAGE` und `PUBLIC_BASE_URL` stehen in der Tabelle; der Abgleich der Schlüssel nach `SPEC-201` ist grün (`LH-QA-05`, `LH-FA-15`).
- [ ] `make gates` grün, `make gegenproben` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Doku-Update: Handbuch ist das Update; Kopf (Stand, Software-Version) nachgezogen; es entsteht kein Änderungsverlauf (`welle-benutzerhandbuch` §1).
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
| `harness/vertraege/SPEC-200-handbuch.md` | update | Umgebung im Beispiel-Format (Nr. 6), Lauf mit Signal (Nr. 7); der Architect schreibt sie vor dem Code |
| `tools/` (Programm `pruefung`, Stufe `handbuch`) | update | Umgebung und Signal im Lauf gegen das Binary; Pfade nennt der Architect |
| `tools/gegenproben/` und `harness/gegenproben.stempel` | update | je Zusage der Erweiterung ein Fall der Gegenprobe (Nr. 7 der Übergangsregeln: Kettenpfade) |
| `docs/user/benutzerhandbuch.md`, `docs/user/beispiele/` | update, neu | Kapitel zum Modus `mock` samt ETag und bedingter Änderung, Zeile `ETAG_ENABLED` der Tabelle *Einstellungen* im selben Commit (§1, fünfte Sendung), Zeilen `STRICT_COVERAGE` und `PUBLIC_BASE_URL` (§6), Beispiel-Datei(en), zu `ETAG_ENABLED` nur nach der Entscheidung in §6 |
| `spec/spezifikation.md` | update | Anforderung an das Kapitel unter der Ausnahme von `SPEC-200` Nr. 1: OData-Teilumfang (vierte Sendung) sowie ETag und bedingte Änderung (fünfte Sendung); der Architect schreibt sie vor dem Handbuch |

Der Architect füllt die Tabelle *Zusage · Fänger* (`AGENTS.md` §3.15) und ergänzt die Zeilen oben; sie ist beim Start leer.

| Zusage | Fänger |
|---|---|
| — | — (Architect) |

**Betriebsregeln für die Rollen dieses Slice:** Dateien des Repos nur mit `Edit` und `Write`, kein `sed -i`, kein Heredoc auf Repo-Dateien (`BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt`). Werte mit Backslash-u-Folge, BOM, NBSP oder Zeichen jenseits von ASCII entstehen aus Bytewerten, die geschriebene Datei wird auf Rohbytes gegengelesen (`AGENTS.md` §3.18). Docker-Läufe mit `--memory` und wenige parallel.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `in-progress`): `slice-etag-versionen` liegt in `done/` (Schlüssel `ETAG_ENABLED` im Binary), `slice-bootstrap-m3` liegt in `done/` (der Modus `mock`, `STRICT_COVERAGE` und `PUBLIC_BASE_URL` und die acht Zeilen der Tabelle *Fehlercodes* liegen damit in `main`) und kein anderer Slice der Gate-Kette liegt in `in-progress/` (Nr. 7 der Übergangsregeln); für das Beispiel zu TLS zusätzlich `slice-listener-tls-verdrahtung` in `done/` (§1, dritte Sendung; sonst Rückgabe an den Planner). Der Architect hat `SPEC-200` erweitert und die Tabelle in §3 sowie das Raster in §6 gefüllt, bevor der erste Code-Commit entsteht. Beim Start liest der Planner §1 *Ausdrücklich NICHT* und die DoD der Nachbarn neu (`AGENTS.md` §3.13).

**Gate-Kette (Nr. 7 der Übergangsregeln):** Linie C, Kettenslice. Er ändert `tools/` (Programm `pruefung`, Stufe `handbuch`), `tools/gegenproben/` und den Stempel `harness/gegenproben.stempel`, also Pfade aus Nr. 7; er läuft nie zugleich mit einem anderen Kettenslice. Die früher vor ihm gehaltenen Kettenslices (`slice-test-contract`, `slice-gate-integration-determinism`, `slice-guard-schreibwege`) liegen in `done/`. Reihenfolge der Kette (Planner, 2026-11-29, Drift-Log der Roadmap, nach der Entscheidung des Users zur Handbuch-Welle): kein Vorgänger in der Kette, der Slice läuft vor den Slices von `welle-dev-container`. Reihenfolge der Welle: nach [slice-handbuch-record-replay](../done/slice-handbuch-record-replay.md) in `done/` (erfüllt). Ändert der Architect das `Dockerfile` oder `Makefile` zusätzlich, steht das in §3.

**Größenmarke** (`AGENTS.md` §3.14, vorläufig als Prosa, keine Rechnung des Architect): grob S rund 900 und M rund 1250, nach der Art der Änderung (Erweiterung eines Werkzeugs samt Gegenproben, Handbuch zählt nicht, `SPEC-128` Nr. 3 m), keine Schnittfrage erwartet. Der Block `groessenmarke` fehlt bewusst; der Planner setzt `basis`, `schaetzung` und `marke` nach `SPEC-128` Nr. 1 aus der Tabelle des Architect in eigenem Commit vor dem ersten Code-Commit (Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Pfade des Plans, Tests eingeschlossen). Das Beispiel zu `ETAG_ENABLED` ist ein Beispiel mehr und ändert die Prosa-Marke nicht; ob Anfragen im Beispiel-Format sie ändern, nennt der Architect (§6), die Marke setzt dann der Planner. Nebenläufig zählt der Lauf mit Signal, weil das Werkzeug ein Binary startet und beendet.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): nur vor dem Code über der Schnittgrenze nach `SPEC-128` Nr. 1; vorab benannter Teil: das Kapitel samt Beispiel als eigener Commit nach dem Werkzeug.
- `in-progress` → `open` (blockiert): der Architect findet, dass die Erweiterung ein Gate lockert oder das `Dockerfile` ändern muss, während `slice-gate-integration-determinism` oder ein anderer Kettenslice die Kette hält.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make gates` und `make gegenproben` sind grün, `make handbuch-check` fährt das Beispiel des Mock gegen das gebaute Binary, und je Zusage der Erweiterung ist eine Mutation rot gesehen (`AGENTS.md` §3.10); die Closure-Notiz mit Lerneintrag liegt vor. Der Slice gehört zu `welle-benutzerhandbuch` (Kapitel zum Modus `mock`, Closure-Trigger dort §3) und ist kein Kriterium von `welle-mock` mehr.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Die Erweiterung von `SPEC-200` (Umgebung im Beispiel-Format, Lauf mit Signal) braucht den Architect vor dem Code; sie ändert `pruefung handbuch`, seine Gegenproben und das Format der Beispiel-Datei und ist keine Entscheidung des Implementers (`AGENTS.md` §3.12) — **Ausgang:** offen; Adresse: Architect (vor dem ersten Code-Commit).
- Das Beispiel zu `ETAG_ENABLED` braucht Anfragen an den laufenden Listener, die das Format nicht kennt (`SPEC-200` Nr. 6 d); der Architect entscheidet vor dem Code, ob sie in die Erweiterung gehören (dann nennt er den Zuwachs für die Marke, der Planner setzt sie nach `SPEC-128` Nr. 1 neu) oder ob das Beispiel zurück an den Planner geht; die Prosa-Marke in §4 gilt für Umgebung und Signal. Der Slice startet erst, wenn `slice-etag-versionen` in `done/` liegt (der Schlüssel muss im Binary stehen). Anfragen an den Listener braucht auch `slice-handbuch-telemetrie` (das Beispiel zu den Logzeilen stellt eine Anfrage); gibt der Architect sie hier zurück, trägt sie dieser Nehmer in §1 (*Übernimmt bedingt*, Geber `slice-handbuch-mock`, `AGENTS.md` §3.13), und die Rückgabe an den Planner nennt ihn — **Ausgang:** offen; Adresse: Architect (Entscheidung), Planner (Start, Marke).
- Die Zeilen `STRICT_COVERAGE` und `PUBLIC_BASE_URL` der Tabelle *Einstellungen* beschreiben Verhalten in Prosa (Wirkung auf Collection-Abfragen und auf Links), die DoD verlangt diese Wirkung nur als gebundenes Beispiel. Offen ist, ob die Zeilen wie bei `ETAG_ENABLED` im selben Commit wie das Kapitel auf die Einstellung gekürzt werden und die Wirkung ins Kapitel geht (gebundenes Beispiel, soweit das Format Anfragen trägt, sonst die Ausnahme von `SPEC-200` Nr. 1 samt Anforderung in der Spezifikation), oder ob die DoD enger gefasst wird. Kein Gate hält den Wortlaut (`SPEC-200` Nr. 14 b) — **Ausgang:** offen; Adresse: Architect (vor dem ersten Code-Commit).
- Die Zeile `ETAG_ENABLED` bleibt bis zum Commit mit dem Kapitel unverändert: sie beschreibt Verhalten ohne gebundenes Beispiel und ohne die Ausnahme und ist beim Ort ungenau (§1, fünfte Sendung). Akzeptiertes Negativ des Architect: die Kürzung vor dem Kapitel kostet Auskunft und ändert am Binary nichts; Folge: kein Gate hält den Wortlaut. Risiko dabei: die Zeile wird gekürzt, ohne dass das Kapitel jede ihrer Aussagen trägt — **Ausgang:** offen; Fänger: DoD (Kapitel und Zeile) und Review, kein Gate.
- Die Gate-Kette ist gehalten (`slice-test-contract`; `slice-gate-integration-determinism`, `slice-guard-schreibwege` warten), der Slice startet erst, wenn Nr. 7 frei ist — **Ausgang:** offen; Adresse: Planner (Reihenfolge beim Start).
- Das Handbuch sagt mehr zu als ein Test prüft (`BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft`, `verkörpert` in `AGENTS.md` §3.15) — **Ausgang:** offen; Fänger: Tabelle *Zusage · Fänger* und Mutationen am Beispiel.
- Der Abgleich der Schlüssel liest die Zeile `Geprüft werden` von `SPEC-110` Nr. 2 (K 29, im Code 28 nach `slice-bootstrap-m3`); eine Zahl, die zwischen Geber und diesem Slice weiter wandert (etwa durch `slice-admin-authentisierung`), bricht die Zählstellen — **Ausgang:** offen; Adresse: Planner (Integrationsschritt beim Start, Zahl gegen `main` prüfen).
- Randformen (`AGENTS.md` §3.12, §3.16): Raster unten als Gerüst; die Zellen füllt der Architect vor dem ersten Code-Commit, eine leere Zelle ist ein Fehler des Plans — **Ausgang:** offen.

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Umgebung im Beispiel-Format lesen | Architect | Architect | Architect | Architect | Architect |
| Lauf mit Signal beenden | Architect | Architect | Architect | Architect | Architect |
| Beispiel des Mock binden (Handbuch gegen Datei) | Architect | Architect | Architect | gilt nicht: reiner Lesevorgang, Architect bestätigt | Architect |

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

**Vorgelagert — offene Beobachtungen sichten:** Der Planner liest das Register (`../observations/`) beim Start neu, denn bis dahin schreiben andere Slices es fort; zu erwarten sind `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft`, `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` und `BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt`.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
