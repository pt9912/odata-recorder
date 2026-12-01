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

**Bezug:** `LH-QA-05` (Fehlerdiagnose), `LH-FA-06` (Mock), `LH-FA-11` (Coverage), `LH-FA-12` (Betriebsarten), `LH-FA-15` (ETag, Beispiel zu `ETAG_ENABLED`), `LH-FA-14` (Folgen der Redaction für den Mock), `LH-RB-01` (unterstützter Teilumfang), `LH-RB-02` (Beispiel zu TLS), [ADR-0004](../../adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md), [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md)

**Berührte Spec-Stellen:** `SPEC-200` Nr. 1, 6, 6 a, 6 d, 7 b, 14 i, Gegenprobe H11 (`harness/vertraege/SPEC-200-handbuch.md`; vom Architect vor dem Code erweitert) · `SPEC-044` Absatz *Handbuch* (neu, Anforderung an das Kapitel) · `SPEC-052` und `SPEC-300` *Ungeprüft* (Wortlaut zur Umgebung) · `SPEC-110` (Startkonfiguration, Zeilen `STRICT_COVERAGE` und `PUBLIC_BASE_URL`) · `SPEC-201` (Kataloge im Abgleich mit dem Handbuch) · `SPEC-291` Nr. 2 und 7 c (Meldung des Beispiels zu TLS) · `SPEC-049` (Teilumfang, vierte Sendung) · `SPEC-280`, `SPEC-281` Nr. 1, `SPEC-283` (ETag und bedingte Änderung im Kapitel, fünfte Sendung) · `LH-FA-14.a` *Redaction und Import* (Tatsachenberichtigung in der Fix-Runde).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** pt9912 (Zweig slice-handbuch-mock)

**Autor:** pt9912. **Datum:** 2026-11-08.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Das Handbuch beschreibt den Modus `mock` (Start ohne Upstream, Antworten aus dem Zustand eines Workspace, die Wirkung von `STRICT_COVERAGE`, `PUBLIC_BASE_URL` und `ETAG_ENABLED`, die Folgen der Schwärzung) in einem Kapitel `Modus mock` mit mindestens einem gebundenen Beispiel; das Kapitel trägt auch ETag und bedingte Änderung, und die Zeile `ETAG_ENABLED` der Tabelle *Einstellungen* verweist dafür auf das Kapitel (fünfte Sendung). Die Zeilen `STRICT_COVERAGE` und `PUBLIC_BASE_URL` stehen in dieser Tabelle. Dafür erweitert der Slice den Vertrag `SPEC-200` und das Werkzeug `pruefung handbuch` um eine Umgebung im Beispiel-Format; seine Beispiele mit Umgebung enden von selbst, bevor ein Listener offen ist.

**Entscheidung zum Schnitt** (Orchestrator nach der Empfehlung des Planners, 2026-11-30, Empfehlungen vom User genehmigt; Variante (b) aus §6): Der Lauf, der den Dauerlauf mit einem Signal beendet, und die Anfragen an den Listener gehen samt der Maske an [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md) (dort eingetragen, `AGENTS.md` §3.13). Die Wirkung der drei Schlüssel auf Antworten steht im Kapitel unter der Ausnahme von `SPEC-200` Nr. 1 mit der Anforderung `SPEC-044` Absatz *Handbuch* (Architect).

**Übernimmt (Sendung von `slice-bootstrap-m3`, Architect 2026-11-08, `AGENTS.md` §3.13):** Das Kapitel zum Modus `mock` samt Beispiel als Datei, die Zeilen `STRICT_COVERAGE` und `PUBLIC_BASE_URL` der Tabelle *Einstellungen* und die Erweiterung von `SPEC-200` Nr. 6 und 7 um Umgebung und einen Lauf, der den Dauerlauf mit einem Signal beendet. Grund beim Geber: `SPEC-200` Nr. 6 d und 7 b erlauben keine Umgebung, ein `start` mit leerer Umgebung läuft im Modus `mock` bis zur Zeitgrenze von 10 s, ein Verstoß gegen `STRICT_COVERAGE` oder `PUBLIC_BASE_URL` braucht eine Umgebung, und `SPEC-200` Nr. 1 lässt ein Verhalten nur als gebundenes Beispiel zu. Geliefert hat der Geber die acht Zeilen des Mock in der Tabelle *Fehlercodes* und die Zeilen `STRICT_COVERAGE` und `PUBLIC_BASE_URL` der Tabelle *Einstellungen* (der Abgleich nach `SPEC-201` verlangt jeden Schlüssel im Handbuch); beide Zeilen beschreiben Verhalten in Prosa (§6). Die Adresse nimmt an: kein Ausschluss eines Nachbarn trifft die Sendung (gelesen: `slice-handbuch-abnahme` §1 schließt Kapitel über Mock aus, weil sein Probelauf prüft, was das Handbuch zum Zeitpunkt der Closure sagt, und trifft damit ein Kapitel eines anderen Slice nicht; `slice-bootstrap-m3-e2e-mock` §1 und DoD schließen das Handbuch aus, ihr Binary ändert für den Anwender nichts; `welle-benutzerhandbuch` §6 schloss Kapitel über Mock aus und führt seit der Entscheidung des Users vom 2026-11-08 diesen Slice in §4; `welle-mock` schließt ohne ihn). **Teil weitergegeben (2026-11-30):** der Lauf mit Signal geht an [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md) (Entscheidung zum Schnitt oben); das Beispiel des Mock braucht ihn nicht.

**Übernimmt (zweite Sendung, von `slice-etag-versionen`, Architect 2026-11-08, `AGENTS.md` §3.13):** das gebundene Beispiel zu `ETAG_ENABLED` (Start mit `ETAG_ENABLED=true`, Lesen, Ändern, neuer ETag; Geber `slice-etag-versionen`). Grund beim Geber: dasselbe Format-Problem wie bei der ersten Sendung, `SPEC-200` Nr. 6 kennt keine Umgebung, und `SPEC-200` Nr. 1 lässt die Aussage, `ETAG_ENABLED=true` liefere ETags, nur als gebundenes Beispiel zu. Dieser Slice trägt das Beispiel als Datei und braucht dafür `slice-etag-versionen` in `done/` (die Zeile `ETAG_ENABLED` der Tabelle *Einstellungen*: fünfte Sendung). Gesamt-Sendung an diesen Slice damit: ein Kapitel mit Beispielen, die eine Umgebung brauchen (`STRICT_COVERAGE`, `PUBLIC_BASE_URL`, `ETAG_ENABLED`; der Dauerlauf endet mit einem Signal), und die Erweiterung von `SPEC-200` Nr. 6 und 7, die alle drei trägt. Gelesen: §1 *Ausdrücklich NICHT* dieses Slice schließt das Beispiel nicht aus (kein Punkt nennt ETag, Lesen oder Ändern). **Grenze, die der Architect entscheidet:** „Lesen, Ändern, neuer ETag“ braucht gegen den laufenden Dauerlauf Anfragen an den Listener, und `SPEC-200` Nr. 6 d kennt weder Eingabe noch Listener. Ob das unter den letzten Ausschluss („Neue Gate-Klassen über Umgebung und Signal hinaus“) fällt, entscheidet der Architect vor dem Code: trägt er Anfragen auf Loopback (kein Netz nach außen, kein Mehrprozess-Lauf) in die Erweiterung, bleibt es in diesem Slice; hält er sie für eine eigene Klasse, geht das Beispiel zu `ETAG_ENABLED` als Rückgabe an den Planner (§6), und `ETAG_ENABLED` bekommt kein gebundenes Beispiel (das Kapitel und die Zeile nach der fünften Sendung hängen nicht daran). Die Auswertung von `If-Match` und `If-None-Match` steht im Binary (`slice-if-match` in `done/`); ihre Beschreibung trägt die fünfte Sendung. **Entschieden (2026-11-30):** Anfragen im Beispiel-Format gehen an [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md). Das Beispiel zu `ETAG_ENABLED` geht **nicht** mit: es braucht außer Anfragen einen Workspace aus einer importierten Baseline, die nur aus einer Aufzeichnung gegen einen Upstream entsteht, und den Upstream schließt auch der Nehmer aus. Es entfällt als akzeptiertes Negativ (Grund wie eben; Folge: die Wirkung von `ETAG_ENABLED` steht im Handbuch ohne gebundenes Beispiel; `SPEC-044` *Handbuch*, *Ungeprüft*).

**Übernimmt (dritte Sendung, bedingt, von `slice-listener-tls-verdrahtung`, Architect 2026-11-21, `AGENTS.md` §3.13):** das gebundene Beispiel zu TLS im Kapitel *TLS* des Handbuchs (Zeile `B22` des Gebers): `start` mit gesetztem `LISTEN_TLS_CERT` und ohne `LISTEN_TLS_KEY`, Ausgangswert 1, in der Fehlerausgabe die zwei Zeilen `ODR-E2001 LISTEN_TLS_CERT: Datei nicht lesbar` und `ODR-E2001 LISTEN_TLS_KEY: erforderlich, wenn LISTEN_TLS_CERT gesetzt ist` (`SPEC-291` Nr. 2 und 7 c; der Lauf des Gebers meldete zwei Zeilen, weil der gesetzte Pfad weiter geprüft wird). Grund beim Geber: `SPEC-200` Nr. 6 d und 7 b erlauben keine Umgebung, und die Aussage steht im Handbuch nur als gebundenes Beispiel (`SPEC-200` Nr. 1). **Anforderung an die Umgebung dieses Slice, damit sie die Sendung trägt:** der Wert eines Schlüssels darf ein Name ohne `/` sein (etwa `zertifikat.pem`), denn die Datei muss nicht bestehen; das Beispiel braucht keine Datei im Arbeitsverzeichnis, keinen Listener und kein Signal (der Start endet vor dem Öffnen eines Listeners). Bedingung: `slice-listener-tls-verdrahtung` liegt beim Start dieses Slice in `done/` (das Kapitel *TLS* steht dann in `main`); sonst geht das Beispiel als Rückgabe an den Planner, und das Kapitel bleibt Prosa und Tabelle (benannt beim Geber). Zuwachs: ein Beispiel mehr, die Prosa-Marke ändert sich nicht (Handbuch zählt nicht, `SPEC-128` Nr. 3 m). Gelesen: der Ausschluss *Kapitel über … TLS* unten meint das Kapitel, das der Geber liefert, und trifft das Beispiel nicht (dort nachgezogen); kein anderer Ausschluss trifft die Sendung. Dasselbe Beispiel ist zugleich das gebundene Beispiel eines `start` mit Konfigurationsfehler und Ausgangswert 1, das `slice-handbuch-record-replay` (Geber, 2026-11-29; dort übernommen von `slice-cli-adapter`) nicht herstellen kann: sein Beispiel-Format kennt keine Umgebung.

**Übernimmt (vierte Sendung, von `slice-handbuch-record-replay`, Architect 2026-11-29, `AGENTS.md` §3.13):** im Kapitel zum Modus `mock` die Tabelle *unterstützt · nicht unterstützt* zum OData-Teilumfang der Abfragen und Änderungen (`SPEC-049` mit `LH-RB-01.a`, `ODR-E6001`, `ODR-E6002`; nicht Unterstütztes steht als nicht unterstützt, nicht als Auslassung), als Prosa und Tabelle; die Anforderung an das Handbuch, die die Ausnahme von `SPEC-200` Nr. 1 dafür verlangt, setzt der Architect dieses Slice in die Spezifikation (Muster: `SPEC-052`, Absatz *Handbuch*; gesetzt: `SPEC-044` Absatz *Handbuch*, Punkt 4). Grund beim Geber: der Teilumfang ist Verhalten des Mock, und der Geber beschreibt allein Aufzeichnen und Wiedergeben, die keine Abfrage deuten. Den Beleg des Verhaltens trägt `make test-contract`. Gelesen: kein Punkt unter *Ausdrücklich NICHT* trifft die Sendung. Das Kapitel zählt nicht in die Größenmarke (`SPEC-128` Nr. 3 m).

**Übernimmt (fünfte Sendung, `slice-handbuch-etag-zeile`, Geber `slice-prefer-return` über diesen Slice, Entscheidung des Architect 2026-11-29, Zusammenlegung durch den Planner, `AGENTS.md` §3.13):** den Gegenstand von [slice-handbuch-etag-zeile](../done/slice-handbuch-etag-zeile.md), die Zeile `ETAG_ENABLED` der Tabelle *Einstellungen* auf die Einstellung zu kürzen, zusammen mit dem Kapitel, das ihre Aussagen aufnimmt. Grund beim Geber: die Zeile beschreibt HTTP-Verhalten ohne gebundenes Beispiel (`SPEC-200` Nr. 1); Form, Ort und Auswertung des ETag beschreibt im Handbuch nur sie, eine Kürzung ohne Kapitel nähme dem Anwender diese Auskunft.

1. **Anforderung an das Kapitel** (gesetzt in `SPEC-044` Absatz *Handbuch*, Punkt 5; das Kapitel steht unter der Ausnahme von `SPEC-200` Nr. 1, die unverändert bleibt): Form des ETag, wo er steht (`SPEC-281` Nr. 1), die Auswertung von `If-Match` und `If-None-Match`, der schwache Vergleich, `412` ohne Änderung und das Verhalten bei `false` (`SPEC-280`, `SPEC-283`). **Die heutige Zeile ist beim Ort ungenau:** eine Collection und die Antwort auf `DELETE` tragen keine Kopfzeile `ETag`; das Kapitel folgt der Tabelle von `SPEC-281` Nr. 1 und übernimmt den Satz der Zeile nicht.
2. **Im selben Commit wie das Kapitel** wird die Zeile zu (der Verweis nennt den Titel, den das Kapitel dann trägt):

   ```text
   | `ETAG_ENABLED` | Wahrheitswert; wirkt in den Modi `mock` und `hybrid` für Services der OData-Version 4.0: `true` schaltet die ETags der Entities und die Auswertung von `If-Match` und `If-None-Match` ein (Abschnitt `Modus mock`). Ohne Angabe gilt `false`. |
   ```

3. **Gebundenes Beispiel** zu ETag: keines (zweite Sendung oben).

Gelesen: kein Punkt unter *Ausdrücklich NICHT* trifft die Sendung (der ETag wirkt auch im Modus `hybrid`; die Sendung verlangt kein Kapitel zu `hybrid`).

**Bestand beim Start** (Planner, 2026-11-30, `main` `f6a9eb47`): Die dritte Sendung ist nicht mehr bedingt, `slice-listener-tls-verdrahtung` liegt in `done/`. Das Handbuch führt inzwischen die Abschnitte *Container-Image*, *Aufzeichnen und Wiedergeben* (darin *Geschwärzte Werte*), *Modus hybrid* (er setzt das Verhalten des Mock voraus), *Admin-Schnittstelle*, *TLS* und *Schutz der Daten*, aber keinen Abschnitt zum Modus `mock`. Den Workspace wählt der Client je Anfrage mit `X-Recorder-Workspace` (`ODR-E5003`, `ODR-E7001`); das Kapitel nennt es. Der Slice fügt keinen Schlüssel und keinen Fehlercode hinzu.

**Redaction-Grenzen, die das Kapitel berührt** (Planner beim Start, vom Architect am 2026-11-30 gegen Code und Vertrag nachgelesen; am Binary hier nicht gemessen):

1. Ein gespeicherter Wert, der genau der Marker ist, gilt nach dem Import als nicht beobachtet; unter einem geschwärzten JSON-Namen (Default etwa `password`, `secret`, `access_token`) macht die Redaction beim Aufzeichnen jeden Text zum Marker, `null`, `true` und `false` bleiben dort beobachtet (Klartext-Grenze aus `LH-FA-14`; `LH-FA-14.a` *Redaction und Import*, berichtigt in der Fix-Runde, §6). Ein nicht beobachteter Wert steht weder im Payload noch in den bekannten Properties der Entity (`SPEC-127` Nr. 10 d und 11 a). Folgen, die das Handbuch bisher nicht sagt (Wortlaut `SPEC-044` *Handbuch*, Punkt 6): `GET` der Entity ohne `$select` oder mit `$select` auf die Property ist `ODR-E6003`. Die **Collection ohne `$select`** antwortet `200`, das Element trägt die Property nicht (weder `null` noch Marker), und `X-Recorder-Coverage` bleibt der Zustand des Sets. `$filter` und `$orderby` auf die Property sind `ODR-E6003`; ein `$select` einer Collection auf sie ist `ODR-E6003` nur, wenn keine Entity des Sets sie kennt, sonst `200` ohne sie. Ein `PATCH` auf die Entity ist `ODR-E6003`, `PUT` und `DELETE` bleiben möglich. Beleg: `src/hexagon/services/mock/lesen.go` (`collection`, `entity`, `vollstaendig`) und `schreiben.go` (Abweisen des `PATCH`), `src/hexagon/model/abfrage.go` (`projiziere`), `SPEC-196` Nr. 4, 5, 7 e, `SPEC-191` Nr. 5 und 6, Tests `TestRedigiertNichtAusgeliefert` und `TestRedigiertAnJederPosition`.
2. Ein geschwärztes Schlüsselfeld lässt den Import scheitern (`ODR-E6101`).
3. Ein String, der den Marker nur als Teil trägt (Adresse mit geschwärztem Parameter), ist ein gewöhnlicher Wert: der Mock liefert ihn mit `[REDACTED]`. Entities, deren Schlüssel sich allein darin unterscheiden, gelten als eine; eine Folgeseite, die nicht trifft, macht die Collection unvollständig (`ODR-E6003`). Das steht schon unter *Adressen in Bodies*; das Kapitel zeigt dorthin.
4. Werte, die ein Client in `mock` oder `hybrid` schreibt, speichert der Dienst unverändert (*Schutz der Daten*); das Kapitel sagt nichts Gegenteiliges.

Das Kapitel verweist für die Regeln der Schwärzung auf *Geschwärzte Werte* und zählt keine Formen auf; [slice-redaction-restformen](../done/slice-redaction-restformen.md) (in `done/`, `ae848091` liegt im Zweig) änderte dort die Formen, nicht diese Folgen. Dieser Slice ändert den Abschnitt *Geschwärzte Werte* nicht.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die Fehlercodes des Mock in der Tabelle *Fehlercodes* und die acht Zeilen in `harness/katalog-ausnahmen.txt` — geliefert von `slice-bootstrap-m3` (A16); dieser Slice setzt sie voraus.
- Binary, Verdrahtung, Konfiguration des Modus `mock` — `slice-bootstrap-m3`; ein Unterschied zwischen Spezifikation und Binary ist ein Befund an den Planner.
- Kapitel über Hybrid, Fallback, Admin-API, Snapshots über HTTP, TLS — das Kapitel entsteht in der Welle, die das Verhalten liefert (`welle-benutzerhandbuch` §6; der Modus `mock` ist davon ausgenommen und gehört in diesen Slice). Die Abschnitte *Modus hybrid*, *Admin-Schnittstelle* und *TLS* stehen beim Start im Handbuch (Bestand oben); dieser Slice zeigt auf sie und schreibt sie nicht um. Ausgenommen ist das gebundene Beispiel im Kapitel *TLS* (dritte Sendung oben, Geber `slice-listener-tls-verdrahtung`), nicht das Kapitel.
- Das Kapitel zu den Logzeilen des Prozesses (Telemetrie), der Lauf, der den Dauerlauf mit einem Signal beendet, Anfragen an den Listener im Beispiel-Format und die Maske der Felder, die kein Lauf gleich schreibt — `slice-handbuch-telemetrie` (Entscheidung des Users vom 2026-11-21 zum Kapitel; Signal, Anfragen und Maske nach der Entscheidung zum Schnitt oben, Nehmer eingetragen, `AGENTS.md` §3.13); dieser Slice liefert ihm die Umgebung.
- Der Probelauf durch eine Rolle ohne Vorwissen — `slice-handbuch-abnahme`; dieser Slice belegt Beispiele durch das Gate, nicht die Verständlichkeit.
- Szenarien des gebauten Binary in `make test-integration` — `slice-bootstrap-m3-e2e-mock`; das Handbuch-Gate fährt seine eigene Stufe `handbuch`.
- Neue Gate-Klassen über die Umgebung hinaus (Signal, Anfragen, Mehrprozess-Läufe, Netz, Upstream, vorbefüllter Zustand von `DATA_DIR`) — die Beispiele dieses Slice brauchen sie nicht; was darüber hinaus nötig scheint, geht als Rückgabe an den Planner.
- `Prefer`, Version `2.0` und eine Änderung am Produktverhalten — die Tabelle des Teilumfangs nennt `Prefer: return=…` als unterstützt (`SPEC-044` *Handbuch*, Punkt 4), mehr nicht; das Kapitel zu V2 gehört [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md).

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

- [x] `pruefung handbuch` liest und fährt die Umgebung im Beispiel-Format nach `SPEC-200` Nr. 6 a und 7 b (Vertrag und Tabelle *Zusage · Fänger* in §3, Raster in §6); die Tests von `pruefung` fangen je Zusage eine Mutation, die Gegenprobe führt zusätzlich den Fall H11, und die fünf Beispiel-Dateien ohne Umgebung bleiben unverändert grün (`LH-QA-05`).
- [x] Kapitel `Modus mock` im Handbuch mit allen Punkten von `SPEC-044` Absatz *Handbuch*, Nr. 1 bis 7 (`LH-FA-06`, `LH-FA-11`, `LH-FA-14`, `LH-FA-15`, `LH-RB-01`), und mit dem gebundenen Beispiel `mock-start-ohne-oeffentliche-basis.txt` (`-e MODE=mock -e LISTEN=0.0.0.0:8080`, `start`, Ausgangswert 1, eine Zeile `ODR-E2001 PUBLIC_BASE_URL: …`); dazu (§1, dritte Sendung) im Kapitel *TLS* das gebundene Beispiel `tls-zertifikat-ohne-schluessel.txt` (`-e LISTEN_TLS_CERT=zertifikat.pem`, `start`, Ausgangswert 1, zwei Zeilen `ODR-E2001`) (`LH-RB-02`). Beide Dateien tragen die Ausgabe, die das gebaute Binary schreibt.
- [x] Tabelle *Einstellungen*, im selben Commit wie das Kapitel: die Zeile `ETAG_ENABLED` trägt den Wortlaut aus §1 (fünfte Sendung, Nr. 2); die Zeile `STRICT_COVERAGE` wird zu `Wahrheitswert; wirkt in den Modi mock und hybrid auf Collection-Abfragen über einen nicht vollständigen Bestand (Abschnitt Modus mock). Ohne Angabe gilt true.` (Schlüssel, Modi und Werte in Inline-Code wie in den Nachbarzeilen); die Zeile `PUBLIC_BASE_URL` bleibt; der Abgleich der Schlüssel nach `SPEC-201` ist grün (`LH-QA-05`, `LH-FA-15`).
- [ ] `make gates` grün, `make gegenproben` grün. (`gates` grün; `gegenproben` ist nicht gefahren und liegt beim Integrationsschritt nach dem Merge, §7.)
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: Handbuch ist das Update; Kopf (Stand, Software-Version) nachgezogen; es entsteht kein Änderungsverlauf (`welle-benutzerhandbuch` §1).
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
| `harness/vertraege/SPEC-200-handbuch.md` | geschrieben (Architect) | Umgebung im Beispiel-Format (Nr. 1, 6 a, 6 d, 7 b, 14 i, Fall H11) |
| `spec/spezifikation.md` | geschrieben (Architect) | `SPEC-044` Absatz *Handbuch*; `SPEC-052` und `SPEC-300` *Ungeprüft* nennen die Umgebung nicht mehr als Grund; Historie |
| `tools/pruefung/handbuch_beispiel.go` | update | `kopfzeile` liest die Paare, `fahre` erhält die Umgebung (Aufrufer: `version` mit leerer Umgebung) |
| `tools/pruefung/handbuch.go` | update | der Lauf von `version` gibt `fahre` die leere Umgebung (`SPEC-200` Nr. 7 b) |
| `tools/pruefung/handbuch*_test.go` | update, neu | Fänger der Tabelle unten (`handbuch_umgebung_test.go` neu; `handbuch_runde5b_test.go` nur an die Signatur von `kopfzeile` angepasst, Prüfungen unverändert) |
| `tools/gegenproben/handbuch.go`, `tools/gegenproben/handbuch_test.go`, `tools/gegenproben/strom_test.go`, `harness/vertraege/SPEC-102-gegenproben.md` | update | Fall H11 als Fall 237 (Zählprüfung 192 auf 193 getrennte Fälle). `harness/gegenproben.stempel` ist unverändert: `make gegenproben` ist weder beim Implementer noch in der Fix-Runde gefahren, der Lauf samt Stempel liegt beim Verifier (Nr. 7 der Übergangsregeln: Kettenpfade) |
| `docs/user/benutzerhandbuch.md`, `docs/user/beispiele/` | update, neu | Kapitel `Modus mock`, Beispiel im Kapitel *TLS*, die zwei Beispiel-Dateien, Zeilen der Tabelle *Einstellungen*, Zeile `ODR-E6003` der Fehlercodes, `Stand` im Kopf |
| `harness/vertraege/SPEC-200-handbuch.md`, `spec/spezifikation.md` | update | die *Stand*-Sätze („noch nicht geliefert“) mit der Lieferung |

Ein `Dockerfile`, `Makefile` oder `harness/mk/` ändert der Slice nicht.

**Leser des geänderten Verhaltens** (Planner beim Start, `grep` nach `pruefung handbuch` und dem Beispiel-Format, 2026-11-30): `tools/pruefung/handbuch*.go` samt Tests (darin `handbuch_beispiel.go`) und `tools/pruefung/main.go`; `tools/gegenproben/handbuch.go` samt Test (Fälle H1 bis H10, Ersatz-Binary); die Stufe `handbuch` im `Dockerfile` und `harness/mk/handbuch.mk`; die Verträge `SPEC-200` und `SPEC-102`; die fünf Dateien unter `docs/user/beispiele/` (sie bleiben ohne Umgebung gültig, sonst nennt der Architect die Änderung).

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; Architect, vor dem Code. Der Implementer trägt die gefahrenen Mutationen mit Zahl der Prozesse und Messendem darunter ein, `AGENTS.md` §3.10). Die Tests liegen in `tools/pruefung`; das Ersatz-Binary schreibt seine Umgebung und Argumente aus. Die Läufe sind je Prozess deterministisch, keine Zusage ist nebenläufig.

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| 1 | Eine Kopfzeile ohne `-e` bleibt gültig und läuft mit leerer Umgebung (`SPEC-200` Nr. 6 a) | vorhandene Tests; `make handbuch-check` über die fünf vorhandenen Dateien | mindestens ein Paar verlangen | andere |
| 2 | Jedes Paar erreicht das Binary unverändert und in der Reihenfolge der Datei, das erste `=` trennt (Nr. 6 a, 7 b) | Test mit null, einem und drei Paaren, Werte mit `=`, `:`, `/`, `.` und mit jedem Zeichen der Wert-Menge | Paare nicht an den Prozess geben; Reihenfolge drehen; am letzten `=` trennen und neu zusammensetzen | andere |
| 3 | Keine Variable des Prozesses der Prüfung erreicht das Binary, mit null und mit mindestens einem Paar (Nr. 7 b) | Test mit gesetzter fremder Variable in der Prüfung, beide Fälle | Umgebung aus `os.Environ` ergänzen; Umgebung `nil` bei null Paaren | andere |
| 4 | Der Lauf von `version` hat die leere Umgebung, auch wenn jede Datei Paare trägt (Nr. 7 b) | Test: Ersatz-Binary schreibt bei `version` seine Umgebung in eine Datei | die Paare einer Beispiel-Datei an `version` geben | andere |
| 5 | Die Paare einer Datei gelten nur für ihren Lauf (Nr. 7 b) | zwei Dateien mit verschiedenen Paaren und eine ohne, in beiden Namensfolgen | Paare über die Läufe sammeln | andere |
| 6 | *Name*: erstes Zeichen `A-Z`, weitere `A-Z 0-9 _`, nicht leer (Nr. 6 a) | Schleife über alle Bytewerte an erster und an späterer Stelle; leerer Name | Kleinbuchstaben zulassen; Ziffer oder `_` an erster Stelle zulassen; leeren Namen zulassen | andere |
| 7 | *Wert*: ein oder mehr Zeichen aus `A-Z a-z 0-9 . _ = - : /` (Nr. 6 a) | Schleife über alle Bytewerte im Wert; leerer Wert; Paar ohne `=` | je ein weiteres Zeichen zulassen (Leerzeichen, `$`, Anführung); leeren Wert zulassen; Paar ohne `=` zulassen | andere |
| 8 | Jede andere Schreibung ist `Beispiel-Datei ungültig`, und das Binary läuft für die Datei nicht (Nr. 6 a, 6 d) | Schleife: `-e` am Ende, `--env`, `-eA=1`, `-e=A=1`, doppeltes Leerzeichen vor und hinter `-e`, andere Option vor und hinter `--rm`, Paar ohne `-e`, Paar hinter dem Image-Namen vor dem Pfad; Zähler der Starts | je Form: sie als Paar oder Präfix durchgehen lassen | andere |
| 9 | Ein Name steht höchstens einmal (Nr. 6 a) | gleiche Namen mit gleichem und verschiedenem Wert, benachbart und mit einem Paar dazwischen | Dublette zulassen | andere |
| 10 | Hinter dem Pfad des Binary ist `-e` ein Argument und setzt keine Umgebung (Nr. 6 a) | Test: Ersatz-Binary erhält `-e` und das Wort danach als Argumente | `-e` an jeder Stelle als Umgebung lesen | andere |
| 11 | Ein Lauf mit Umgebung, der nicht endet, ist `Zeitgrenze überschritten` (Nr. 6 d, 7 c) | Test mit hängendem Ersatz-Binary und einem Paar | den Lauf mit Paaren ohne Zeitgrenze starten | andere |
| 12 | H11: ein Beispiel mit zwei Paaren ist grün, wenn das Binary beide sieht (Gegenprobe) | `tools/gegenproben` Fall H11 | Umgebung nicht weitergeben | andere |
| 13 | Die zwei Beispiele des Handbuchs binden die Meldungen des gebauten Binary (`SPEC-044` *Handbuch*, §1 dritte Sendung) | `make handbuch-check` | je Datei ein Byte der erwarteten Meldung ändern; im Handbuch-Block abweichen | andere |
| 14 | Akzeptiert: die übrigen Sätze des Kapitels sind ungebunden (Grund: Dienst, Anfragen und importierte Baseline; Folge: ein falscher Satz bleibt grün; Maß: ein gebundenes Beispiel zum Kapitel) | Reviewer gegen die Tests, die `SPEC-044` *Ungeprüft* nennt | — | andere |
| 15 | Akzeptiert: Umgebung des Image und Arbeitsverzeichnis beim Anwender (`SPEC-200` Nr. 14 i; Maß: die zwei neuen Beispiele hängen nicht daran) | Reviewer | — | andere |
| 16 | Name, Wert und Zahl der Paare haben keine Grenze (Nr. 6 a; Fix zum Review) | `UmgebungSchluesselDesProdukts` (alle 41 Schlüssel, einzeln und zusammen bis zum Binary), `UmgebungLaengen` | je eine Grenze an Name, Wert, Zahl der Paare; höchstens drei `_` im Namen | andere |
| 17 | Akzeptiert: Prüfgrenze zu Nr. 16 sind Namen bis 256, Werte bis 4096 Zeichen und 128 Paare; die Länge der ganzen Kopfzeile ist damit nur bis 4160 Bytes geprüft, eine Grenze bei 8192 Bytes bleibt grün (Verifikation V-7) (Grund: der Vertrag nennt keine Grenze; Folge: eine Grenze oberhalb bleibt grün und wiese ein solches Beispiel mit rotem Gate ab, nie mit falschem Grün); die Liste der Schlüssel im Test ist von Hand gehalten (ein neuer Schlüssel fehlt dort ohne Befund) | — | — | andere |

**Gefahrene Mutationen** (Implementer, 2026-12-01; je Mutation ein Prozess `go test -count=1 -run Handbuch` auf einer Kopie von `tools/pruefung` im Container ohne Netz, `--memory 4g --cpus 4`, unter der Sperre der schweren Läufe, Load Average (1 Minute) 2,6 vor und 2,3 nach dem Lauf; Nullprobe ohne Mutation grün; jede Zeile deterministisch, keine nebenläufig; roter Test ohne das Präfix `TestHandbuch`):

| Nr. | Mutation | rot |
|---|---|---|
| 1 | mindestens ein Paar verlangen | `KopfzeileTrenner`, `BeispielKopfzeile` und 66 weitere |
| 2 | Paare nicht an den Prozess geben | `BeispielUmgebungWeitergabe`, `-JeDatei`, `-HinterDemPfad`, `UmgebungDublette` (Gutfall) |
| 2 | Reihenfolge drehen · am letzten `=` trennen und neu zusammensetzen | `BeispielUmgebungWeitergabe` (beide); `UmgebungNamen`, `UmgebungWerte` (zweite) |
| 3 | `os.Environ` ergänzen · Umgebung `nil` bei null Paaren | `BeispielUmgebungWeitergabe`, `Umgebung` (beide) |
| 4 | die Paare einer Datei an `version` geben | `BeispielUmgebungWeitergabe`, `-JeDatei` |
| 5 | Paare über die Läufe sammeln | `BeispielUmgebungJeDatei`, `-Weitergabe` |
| 6 | Kleinbuchstaben · Ziffer oder `_` zuerst · leerer Name · `-` im Namen | `UmgebungNamen` (jede) |
| 7 | `$` · Anführung · `,` im Wert · leerer Wert · Paar ohne `=` | `UmgebungWerte` (jede) |
| 8 | `--env`, `-eA=1`, `-e=`, zwei Leerzeichen vor oder hinter `-e`, Option vor oder hinter `--rm`, Paar ohne `-e`, Paar hinter dem Image, doppeltes Leerzeichen hinter dem Paar durchlassen (10) | `UmgebungSchreibung` (jede) |
| 9 | Dublette zulassen | `UmgebungDublette`, `UmgebungEinBefund` |
| 10 | `-e` hinter dem Pfad als Umgebung lesen | `BeispielUmgebungHinterDemPfad` |
| 11 | Lauf mit Paaren ohne Zeitgrenze | `UmgebungZeitgrenze` |
| 12 | `pruefung` gibt die Umgebung nicht weiter | `TestFaelleDesHandbuchsLaufenGegenPruefung`: `handbuch/h11-umgebung` Exit 1, `Standardausgabe weicht ab` (Test von `tools/gegenproben` mit `pruefung` im PATH; `make gegenproben` selbst ist nicht gefahren) |
| Raster | Trennzeilen vor der Kopfzeile prüfen | `UmgebungEinBefund` |

| 13 | je Beispiel: ein Byte der Meldung in Datei und Block · ein Paar allein im Block geändert · das Paar in Datei und Block entfernt | `pruefung handbuch` gegen das gebaute Binary auf einer Kopie der Wurzel (sauber: `ok`): `<Name>: Fehlerausgabe weicht ab` · `Beispiel weicht von … ab` · `<Name>: Zeitgrenze überschritten` |
| `SPEC-200` Nr. 14 h | `geplant` im neuen Kapitel | ebenso: `Planung A1: geplant` |

**Am Binary gemessen** (Implementer, 2026-12-01; Stufe `build`, Container ohne Netz, Ersatz-Upstream im selben Container, Import und Workspace über die Admin-Schnittstelle, danach Modus `mock`): Collection ohne `$select` `200` ohne die geschwärzte Property (weder `null` noch Marker), `X-Recorder-Coverage: complete`; `GET` der Entity ohne `$select` und mit `$select` auf sie `ODR-E6003`; `$select` einer Collection auf sie `ODR-E6003`, wenn keine Entity sie kennt, sonst `200`; `$filter` und `$orderby` auf sie `ODR-E6003`; `PATCH` `ODR-E6003`, `PUT` und `DELETE` `204`; Wert genau Marker unter nicht gelisteter Property ebenso; geschwärztes Schlüsselfeld: Import `ODR-E6101`; eine nur mit `$select` aufgezeichnete Entity verhält sich gleich; die Meldungen beider Beispiele wie in der DoD, ohne Eintrag im Arbeitsverzeichnis; die Zeilen der Tabellen *Teilumfang* und *Ungültige Anfrage* und der ETag je Antwort. Eine Abweichung: §6.

Mengen: Namen jedes Byte an erster und an späterer Stelle und der leere Name (513 Elemente; Orakel `A-Z`, dann `A-Z 0-9 _`, `=` an späterer Stelle ist der Trenner); Werte jedes Byte als ganzer Wert und im Wert, leerer Wert, Paar ohne `=` (514); Schreibungen 21 Formen.

**Fix zum Review** (Implementer, 2026-12-01): Mutationen zu Nr. 16, gleiche Fahrweise (je Mutation ein Prozess `go test -count=1 -run Handbuch`, Nullprobe grün, deterministisch, Load Average 2,6 vor und 2,3 nach dem Lauf). Mengen: 41 Schlüssel (einzeln und zusammen); Namen 256 Längen, Werte 4096 Längen, 128 Zahlen von Paaren.

| Nr. | Mutation | rot |
|---|---|---|
| 16 | Name höchstens 32 Zeichen | `UmgebungSchluesselDesProdukts`, `UmgebungLaengen` |
| 16 | Name höchstens 64 · höchstens 255 · Wert höchstens 2048 · höchstens 4095 · höchstens 127 Paare | `UmgebungLaengen` (jede) |
| 16 | höchstens drei `_` im Namen · höchstens 40 Paare | `UmgebungSchluesselDesProdukts`, `UmgebungLaengen` (jede) |

**Am Binary gemessen im Fix zum Review** (Implementer, 2026-12-01; Binary der Stufe `build` aus `make build`, Container ohne Netz, 4 GiB, 4 CPU, Ersatz-Upstream im selben Container):

- *Typen:* je der acht Typen `eq`, `ne`, `gt`, `ge`, `lt`, `le` in beiden Operandenfolgen und gegen `null`, Eigenschaft gegen Eigenschaft, `$orderby` in beiden Richtungen und als zweites Element, `$select`, Body bei `POST`, `PATCH`, `PUT`, und als Schlüssel (Lesen, Ändern, `$orderby`). Allein `Edm.Guid` weicht ab: `gt`, `ge`, `lt`, `le` und `$orderby` sind `ODR-E6001`. Zwölf andere Typen: nicht ausgeliefert, URL `ODR-E6001`, Body `ODR-E6002`; im Schlüssel Import `ODR-E6004` (vier Typen); erforderlich und nicht unterstützt: nicht geprüft (`SPEC-181` Nr. 7 a).
- *Tabellen:* je Zeile die genannten und weitere Fälle der Klasse (Pfade, Systemoptionen an Collection, Entity, `/$count` und Änderung, Ausdrücke in `$filter`, `$orderby`, `$select`, Methoden, Bodies, Header, Grenzen 32/33 Ebenen, 512/513 und 8192/8193 Bytes, `+` statt `%20`).
- *Coverage:* `complete`, `partial`, `unknown` je Bedingung der Liste des Kapitels, die Folgeseite vor und nach ihrer ersten Seite.
- *Übriges:* bekannte unvollständige Entity mit und ohne `$select`; Marker-Text bei `POST`, `PATCH`, `PUT` je Typ; `null`, `true`, `false` unter geschwärztem Namen; ETag nach `POST` und Neuanlage; `ETAG_ENABLED` und `STRICT_COVERAGE=false` im Modus `hybrid`.
- *Nach der Verifikation* (V-3 bis V-5): 20 Schreibweisen von `$select`, `$orderby`, `$top`, `$skip`, `$count` je an Entity, `/$count`, Collection, `POST`, `PATCH`, `PUT`, `DELETE`; 13 Werte von `$format`; Aufzeichnungen mit `text/plain`, fremdem und UTF-8-`charset` und mit verworfenem Body.
- *Nicht gemessen:* Version `2.0`, `ODR-E6101` (beim Implementer gemessen), die Grenzen der URL außer den drei genannten (Pfad, Segmente, Schlüsselteile, Namenslänge, Elemente von `$select` und `$orderby`; das Kapitel nennt die drei als Beispiele).

Im Block sind `pfad`, `produktcode` und `fakes` der Teil des Architect, `basis`, `schaetzung` und `marke` der des Planners (`SPEC-128` Nr. 3 k).

```groessenmarke
pfad: tools/pruefung
pfad: tools/gegenproben
produktcode: 60
fakes: 0
basis: 913f5d5ed54ec7f2018324f760fd294d8a15c8a5
schaetzung: 1260
marke: 1800
```

**Betriebsregeln für die Rollen dieses Slice:** Dateien des Repos nur mit `Edit` und `Write`, kein `sed -i`, kein Heredoc auf Repo-Dateien (`BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt`). Werte mit Backslash-u-Folge, BOM, NBSP oder Zeichen jenseits von ASCII entstehen aus Bytewerten, die geschriebene Datei wird auf Rohbytes gegengelesen (`AGENTS.md` §3.18). Docker-Läufe mit `--memory` und wenige parallel.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `in-progress`): `slice-etag-versionen` liegt in `done/` (Schlüssel `ETAG_ENABLED` im Binary), `slice-bootstrap-m3` liegt in `done/` (der Modus `mock`, `STRICT_COVERAGE` und `PUBLIC_BASE_URL` und die acht Zeilen der Tabelle *Fehlercodes* liegen damit in `main`) und kein anderer Slice der Gate-Kette liegt in `in-progress/` (Nr. 7 der Übergangsregeln); für das Beispiel zu TLS zusätzlich `slice-listener-tls-verdrahtung` in `done/` (§1, dritte Sendung; sonst Rückgabe an den Planner). Der Architect hat `SPEC-200` erweitert und die Tabelle in §3 sowie das Raster in §6 gefüllt, bevor der erste Code-Commit entsteht (erfüllt, 2026-11-30). Beim Start liest der Planner §1 *Ausdrücklich NICHT* und die DoD der Nachbarn neu (`AGENTS.md` §3.13). Die Marke steht (unten, Planner, 2026-12-01).

**Beim Start geprüft** (Planner, 2026-11-30, `main` `f6a9eb47`): `slice-etag-versionen`, `slice-bootstrap-m3`, `slice-listener-tls-verdrahtung` und `slice-handbuch-record-replay` liegen in `done/`. In `in-progress/` liegt allein [slice-redaction-restformen](../done/slice-redaction-restformen.md) (im Review); er ändert die Gate-Kette nicht. Er ändert das Handbuch (Abschnitt *Geschwärzte Werte*) und die Spezifikation (`SPEC-115`, Änderungs-Tabelle): Textüberschneidung, kein geteilter Mechanismus, keine gemeinsame Werkzeug-Datei. Dieser Slice läuft deshalb neben ihm (Abweichung von der Setzung in `welle-benutzerhandbuch` §5, Drift-Log der Roadmap); er nimmt `main` nach dessen Merge auf, bevor er das Handbuch oder die Spezifikation ändert. Gelesen nach `AGENTS.md` §3.13: §1 und DoD von `slice-handbuch-telemetrie`, `slice-handbuch-abnahme` und `slice-v2-rundlauf`; kein Ausschluss dort widerspricht den Sendungen.

**Gate-Kette (Nr. 7 der Übergangsregeln):** Linie C, Kettenslice. Er ändert `tools/` (Programm `pruefung`, Stufe `handbuch`), `tools/gegenproben/` und den Stempel `harness/gegenproben.stempel`, also Pfade aus Nr. 7; er läuft nie zugleich mit einem anderen Kettenslice. Die früher vor ihm gehaltenen Kettenslices (`slice-test-contract`, `slice-gate-integration-determinism`, `slice-guard-schreibwege`) liegen in `done/`. Reihenfolge der Kette (Planner, 2026-11-29, Drift-Log der Roadmap, nach der Entscheidung des Users zur Handbuch-Welle): kein Vorgänger in der Kette, der Slice läuft vor den Slices von `welle-dev-container`. Reihenfolge der Welle: nach [slice-handbuch-record-replay](../done/slice-handbuch-record-replay.md) in `done/` (erfüllt). Ändert der Architect das `Dockerfile` oder `Makefile` zusätzlich, steht das in §3.

**Größenmarke** (`AGENTS.md` §3.14; Planner, 2026-12-01, nach `SPEC-128` Nr. 1 aus der Tabelle und dem Block in §3, vor dem ersten Code-Commit): 15 Zeilen, *a* = 0, *b* = 15, *f* = 0, *p* = 60, *S* = 1260, Marke **1800**, Basis `913f5d5e` (Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen). Handbuch, Spezifikation und Verträge zählen nicht (`SPEC-128` Nr. 3 m); keine Schnittfrage. Keine Zeile ist nebenläufig: der Lauf mit Signal liegt beim Nehmer.

Stand der Tabelle nach der Fix-Runde: 17 Zeilen (Nr. 16 und 17 dazu); das Gate nennt dazu den Hinweis „Tabelle ergibt 1420, Schätzung 1260“. Die Marke bleibt die vor dem Code gesetzte.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): nur vor dem Code über der Schnittgrenze nach `SPEC-128` Nr. 1; vorab benannter Teil: das Kapitel samt Beispiel als eigener Commit nach dem Werkzeug.
- `in-progress` → `open` (blockiert): ein Teil der Lieferung ist nur mit einer Lockerung eines Gates zu erreichen (der Architect fand beim Vertrag keine: die Ausnahme von `SPEC-200` Nr. 1 bleibt, wie sie ist, und das Gate prüft jedes Beispiel weiter bytegleich).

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

- Die Erweiterung von `SPEC-200` (Umgebung im Beispiel-Format) braucht den Architect vor dem Code; sie ändert `pruefung handbuch`, seine Gegenproben und das Format der Beispiel-Datei und ist keine Entscheidung des Implementers (`AGENTS.md` §3.12) — **Ausgang:** entfallen: der Architect entschied vor dem ersten Code-Commit (2026-11-30): `SPEC-200` Nr. 6 a und 7 b; die Umgebung steht als `-e <Name>=<Wert>` in der Kopfzeile.
- Anfragen an den Listener und das Beispiel zu `ETAG_ENABLED` — **Ausgang:** entfallen: vor dem Code entschieden (Architect, 2026-11-30, nach der Entscheidung zum Schnitt in §1): Anfragen trägt [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md); das Beispiel zu `ETAG_ENABLED` entfällt (§1, zweite Sendung: es bräuchte eine importierte Baseline).
- Die Zeilen `STRICT_COVERAGE` und `PUBLIC_BASE_URL` der Tabelle *Einstellungen* beschreiben Verhalten in Prosa — **Ausgang:** entfallen: entschieden (Architect, 2026-11-30) und geliefert: die Zeile `STRICT_COVERAGE` wird auf die Einstellung gekürzt, die Wirkung steht im Kapitel (DoD, Punkt 3). Die Zeile `PUBLIC_BASE_URL` bleibt: sie nennt Form, Vorgabe und Pflicht der Einstellung wie ihre Nachbarzeilen, und die Pflicht an einem `LISTEN` außerhalb von Loopback bindet jetzt ein Beispiel. Akzeptiertes Negativ: kein Gate hält den Wortlaut (`SPEC-200` Nr. 14 b).
- Die Zeile `ETAG_ENABLED` bleibt bis zum Commit mit dem Kapitel unverändert: sie beschreibt Verhalten ohne gebundenes Beispiel und ohne die Ausnahme und ist beim Ort ungenau (§1, fünfte Sendung). Akzeptiertes Negativ des Architect: die Kürzung vor dem Kapitel kostet Auskunft und ändert am Binary nichts; Folge: kein Gate hält den Wortlaut. Risiko dabei: die Zeile wird gekürzt, ohne dass das Kapitel jede ihrer Aussagen trägt — **Ausgang:** entfallen: das Review fand jede Aussage der früheren Zeile im Kapitel, den Ort genauer, und am Binary bestätigt (Report, *Offene Punkte aus §6*); kein Gate hält den Wortlaut.
- Die Gate-Kette ist beim Start belegt (Nr. 7 der Übergangsregeln) — **Ausgang:** entfallen: beim Start (2026-11-30) liegt kein Kettenslice in `in-progress/`.
- **Signal-Lauf gegen Zeitstempel** (Planner beim Start): Ein gelungener Start schreibt auf die Fehlerausgabe die Zeile `start: bereit` mit Zeitstempel (`src/bootstrap/start.go`, Text-Handler von `slog`; `SPEC-139` Nr. 8) und je Anfrage weitere Zeilen mit Zeit und Dauer (`SPEC-231`). `SPEC-200` Nr. 7 d vergleicht bytegleich; ein Beispiel, das den Dauerlauf mit einem Signal beendet, ist damit ohne Maske nicht ausdrückbar. Die Maske schließt §1 hier aus und gibt sie `slice-handbuch-telemetrie`, dessen §1 wiederum Umgebung und Signal von hier erwartet. Der Architect entscheidet vor dem Code: (a) die Maske, soweit der Signal-Lauf sie braucht, kommt in diesen Slice, oder (b) der Signal-Lauf samt Anfragen geht mit der Maske an `slice-handbuch-telemetrie`, und hier bleibt die Umgebung mit Beispielen, die vor dem Öffnen eines Listeners enden (TLS; ein ungültiger Wert eines Mock-Schlüssels). Empfehlung des Planners: (b), kleinster Weg zu einem lieferbaren Kapitel — **Ausgang:** entfallen: vor dem Code entschieden (Orchestrator nach der Empfehlung, 2026-11-30): (b); §1, DoD und §4 hier und beim Nehmer sind nachgezogen (Architect, vor dem ersten Code-Commit).
- **Beleg der Wirkung** (Planner beim Start): Die Wirkung von `STRICT_COVERAGE`, `PUBLIC_BASE_URL` und `ETAG_ENABLED` zeigt sich erst an Anfragen auf einen Workspace aus einer importierten Baseline; die entsteht allein im Modus `record` mit Upstream, den das Format nicht kennt (§1, letzter Ausschluss). Die DoD verlangt die Wirkung der zwei ersten Schlüssel nur als gebundenes Beispiel; das ist so nicht erfüllbar. Der Architect entscheidet, ob die Wirkung unter die Ausnahme von `SPEC-200` Nr. 1 geht — **Ausgang:** entfallen: die DoD ist vor dem Code angepasst (Architect, 2026-11-30): ja, mit der Anforderung `SPEC-044` Absatz *Handbuch*; gebunden ist der Start, der an `PUBLIC_BASE_URL` scheitert. Das ist keine Lockerung: die Ausnahme steht unverändert in `SPEC-200` Nr. 1 und wird schon genutzt, die Prüfung jedes Beispiels bleibt. Beleg der Wirkung: `make test`, `make test-contract`, `make test-integration`; Folge: ein falscher Satz bleibt grün, den Review und Probelauf lesen (`SPEC-044` *Ungeprüft*). Kein Folge-Slice, kein Register-Eintrag.
- [slice-redaction-restformen](../done/slice-redaction-restformen.md) merged während der Laufzeit in `main` und ändert Handbuch und Spezifikation — Textkonflikt oder ein falsch aufgelöster Satz; sein `slice-mv` bricht Verweise dieses Plans im Zweig — **Ausgang:** entfallen: `ae848091` liegt seit dem 2026-11-30 im Zweig (Fast-forward), vor jeder Änderung an Handbuch und Spezifikation.
- Das Handbuch sagt mehr zu als ein Test prüft (`BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft`, `verkörpert` in `AGENTS.md` §3.15) — **Ausgang:** eingetreten: das Review fand falsche oder unvollständige Sätze zum Teilumfang, zum Weg zu `complete` und zur unvollständigen Entity (F-1, F-2, F-4), die Verifikation einen Rest (V-3); berichtigt in `1fc19e55` und `97046f8d`, am Binary gemessen (§3). Die Sätze aus `97046f8d` hat keine Prüfrunde gesehen, und kein Gate hält die Prosa des Kapitels (§3 Nr. 14, `SPEC-044` *Ungeprüft*). Beleg im Register (§7).
- Der Abgleich der Schlüssel liest die Zeile `Geprüft werden` von `SPEC-110` Nr. 2; eine Zahl, die zwischen Geber und diesem Slice wandert, bricht die Zählstellen — **Ausgang:** entfallen: der Slice fügt keinen Schlüssel hinzu, `STRICT_COVERAGE`, `ETAG_ENABLED` und `PUBLIC_BASE_URL` stehen beim Start in der Zeile und in der Tabelle *Einstellungen*.
- Außerhalb dieses Slice: die DoD von [slice-expand-ausfuehrung](../open/slice-expand-ausfuehrung.md) und [slice-batch-changesets](../open/slice-batch-changesets.md) verlangt ein gebundenes Beispiel zum Verhalten des Mock gegen das Binary. Auch nach diesem Slice drückt das Format das nicht aus (`SPEC-200` Nr. 6 d: kein laufender Dienst, keine importierte Baseline). Empfehlung des Architect: dort Prosa und Tabelle unter der Ausnahme, mit Nachzug der Tabelle des Teilumfangs (`SPEC-044` *Handbuch*, Punkt 4) — **Ausgang:** entfallen: entschieden (Planner, 2026-12-01, `main` `9f8f3e29`): die DoD beider Slices verlangt Prosa und Tabelle unter der Ausnahme und den Nachzug der Tabelle (Sendung dieses Slice, dort eingetragen); sie starten nach diesem Slice. Gate und Vertrag bleiben.
- [welle-benutzerhandbuch](../welle-benutzerhandbuch.md) §4 und §5 nennen bei diesem Slice den Lauf mit Signal und das gebundene Beispiel zu `ETAG_ENABLED`; das Drift-Log der Roadmap führt den Schnitt noch nicht — **Ausgang:** entfallen: Welle §4 und §5 und das Drift-Log sind nachgezogen (Planner, 2026-12-01, `main` `9f8f3e29`).
- **`null`, `true` und `false` unter einem geschwärzten Namen** (Implementer, 2026-12-01, am Binary gemessen): `SPEC-044` Absatz *Handbuch*, Nr. 6, der Absatz *Redaction und Import* (`LH-FA-14.a`) und §1 (*Redaction-Grenzen*, Nr. 1) nannten als nicht beobachtet auch jede Property unter einem geschwärzten JSON-Namen. Für `null` und Wahrheitswerte traf das nicht zu: der Dienst lässt sie beim Aufzeichnen stehen, der Import führt sie als bekannt, der Mock liefert sie. Das Verhalten ist die im Lastenheft bestätigte Grenze (`LH-FA-14`, Out-of-Scope) — **Ausgang:** eingetreten: die drei Stellen waren falsch und sind als Tatsachenberichtigung nachgezogen (Fix zum Review, 2026-12-01), mit Eintrag in der Historie der Spezifikation; Lastenheft und Produkt unverändert. **Kein Architect hat den neuen Wortlaut gelesen.** Gelesen hat ihn der Verifier gegen `SPEC-118` Nr. 5, `SPEC-126` Nr. 10 f, `LH-FA-14` und den Codec und am Binary geprüft: kein Widerspruch (Verifikation, *F-8*); das ist seine Prüfung, keine Entscheidung eines Architect, und eine Frage an den Architect bleibt daraus nicht offen.
- **Zeitabhängiger Test** (Review): `TestHandbuchZeitgrenzeUndWarten` verlangt je Zelle eine Dauer in einem Fenster von 0,65 s bei 16 parallelen Fällen; der Diff ändert die Zeitgrenze nicht, die Last als Ursache ist aus dem Code gelesen und nicht gemessen (Review F-10) — **Ausgang:** weiter offen: Ursache ungemessen, Fenster unverändert. Adresse: [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md) §1 (dort eingetragen, `AGENTS.md` §3.13); Register `BEO-REPO/test-fremden-pakets-flackert-unter-last`.
- **Flackern eines vorhandenen Tests** (Implementer, 2026-12-01): `TestHandbuchZeitgrenzeUndWarten/B1/K1/version` war in einem der Mutationsläufe rot (Mutation *Paare nicht weitergeben*, die den Lauf ohne Paare nicht ändert), in den anderen und in der Nullprobe nicht; Ursache ungeprüft, der Slice ändert die Zeitgrenze nicht — **Ausgang:** eingetreten: ein rotes Ergebnis ist gesehen, in den Läufen des Verifiers keines. Adresse wie beim vorigen Punkt: [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md) §1.
- Randformen (`AGENTS.md` §3.12, §3.16): Raster unten — **Ausgang:** entfallen: entschieden vor dem ersten Code-Commit (Architect, 2026-11-30); jede Zelle nennt ihren Ort.

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Umgebung in der Kopfzeile lesen | kein `-e`: leere Umgebung (`SPEC-200` Nr. 6 a, 7 b) | `-e` ohne Paar, leerer Name, leerer Wert: ungültig (Nr. 6 a, 6 d) | Zeichen oder Schreibung außerhalb der Form: ungültig; unbekannter Name: wird durchgereicht (Nr. 6 a) | gilt nicht: reines Lesen einer Datei ohne Zustand | Name zweimal: ungültig (Nr. 6 a); mehrere Paare in der Reihenfolge der Datei (Nr. 7 b) |
| Binary mit der Umgebung starten | ohne Paar leer, nie die Umgebung der Prüfung (Nr. 7 b) | gilt nicht: ein leerer Wert ist beim Lesen abgewiesen (Nr. 6 a) | keine Variable des Prozesses der Prüfung (Nr. 7 b); Umgebung des Image beim Anwender (Nr. 14 i) | ein Lauf, der nicht endet: Zeitgrenze (Nr. 7 c); Signal an die Prüfung: Nr. 14 g | je Datei einmal, Paare nur für ihren Lauf, `version` immer leer (Nr. 7 a, 7 b) |
| Beispiel mit Umgebung binden (Handbuch gegen Datei) | Datei fehlt: Befund (Nr. 5 d) | leere Datei: ungültig (Nr. 6) | Block weicht von der Datei ab, auch in einem Paar: Befund (Nr. 5 d) | gilt nicht: reiner Lesevorgang | mehrere Blöcke einer Datei: ein Lauf (Nr. 5 d, 7 a) |

| Zwei Verstöße am selben Schlüssel oder Modus | Ort | Fänger |
|---|---|---|
| zwei Verstöße in einer Kopfzeile (etwa Form und Dublette) | höchstens ein Befund je Datei, Wortlaut des Grundes frei (`SPEC-200` Nr. 6 d) | Test: eine Datei mit zwei Verstößen ergibt genau eine Zeile |
| Verstoß der Kopfzeile und der Trennzeilen | Kopfzeile geht vor (Nr. 6 d) | vorhandener Test der Reihenfolge, um ein Paar ergänzt |
| Modus | gilt nicht: die Prüfung kennt keinen Modus | — |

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

**Closure** (Planner, 2026-12-01, Zweig `slice-handbuch-mock`, Stand `97046f8d`; `main` `8045f419` ist enthalten). Geliefert:

- die Umgebung im Beispiel-Format (`SPEC-200` Nr. 6 a und 7 b) in `pruefung handbuch`, mit Gegenprobe H11 (`LH-QA-05`);
- das Kapitel `Modus mock` samt Teilumfang, ETag und bedingter Änderung (`LH-FA-06`, `LH-FA-11`, `LH-FA-14`, `LH-FA-15`, `LH-RB-01`) und die Zeilen `STRICT_COVERAGE` und `ETAG_ENABLED` der Tabelle *Einstellungen*;
- zwei gebundene Beispiele zu Starts mit Umgebung (Mock ohne `PUBLIC_BASE_URL`; TLS-Zertifikat ohne Schlüssel, `LH-RB-02`);
- die Tatsachenberichtigung in `LH-FA-14.a` *Redaction und Import* und `SPEC-044` *Handbuch* Nr. 6 (§6).

Produktcode unter `src/` ändert der Slice nicht. Hingenommen und benannt: Nr. 14, 15 und 17 der Tabelle in §3.

**Prüfrunden und ihre Reichweite** (je einmal):

- Review `2026-12-01-slice-handbuch-mock-review` (Stand `08377e3a`): 0 HIGH, 3 MEDIUM, 5 LOW, 3 INFO. F-1 bis F-8 und F-11 berichtigt (`1fc19e55`) und von der Verifikation als geschlossen bestätigt. F-9 (Stempel der Gegenproben) liegt beim Integrationsschritt, F-10 (zeitabhängiger Test) in §6.
- Verifikation `2026-12-01-slice-handbuch-mock-verifikation` (Stand `1fc19e55`): Liefer-Punkte 1 bis 3 erfüllt, kein blockierender Befund. Auflagen V-3 bis V-7 umgesetzt (`97046f8d`: Handbuch und Plan). V-1 (`make gegenproben`) ist der Integrationsschritt, V-2 diese Closure.
- **Nicht erneut geprüft:** `97046f8d` haben weder Review noch Verifikation gesehen; die zwei neuen und die zwei geänderten Stellen des Kapitels sind allein vom Implementer am Binary gemessen (§3, *Nach der Verifikation*). Der Planner hat die Berichte gelesen und keine Mutation und keine Probe am Binary gefahren.
- **Nicht gemessen:** Version `2.0` und die Grenzen der URL außer den drei im Kapitel genannten; `ODR-E6101` und die Sätze zum Modus `hybrid` allein beim Implementer.

**Was funktioniert hat:** Die Messung am gebauten Binary mit Ersatz-Upstream, Import und Workspace im selben Container. Sie widerlegte Sätze, die aus dem Vertrag gelesen waren (`null` und Wahrheitswerte unter geschwärztem Namen, `Edm.Guid`, der Weg zu `complete`).

**Was anders ging als geplant:**

- Der Lauf mit Signal und die Anfragen an den Listener sind vor dem Code an [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md) gegangen (§1).
- §4 sagt, der Slice laufe nie zugleich mit einem anderen Kettenslice. Das gilt für den Code: [slice-gegenproben-ohne-export](../done/slice-gegenproben-ohne-export.md) wurde während der Laufzeit gestartet und ohne Commit am Code zurückgeführt (dort §4, *Rückführung ohne Code*). Die Übergangsregel Nr. 7 war für die Dauer dieses Starts verletzt; die Abweichung ist nicht gedeckt und ist zurückgenommen.

**Größe:** Messung **531** gegen Marke 1800 (`make groessenmarke`: ok; Basis `913f5d5e`), Schätzung vor dem Code 1260 (die Tabelle ergibt nach der Fix-Runde 1420). Ende ÷ *S* 0,42.

**Abweichung zu §5 und zur DoD:** `make gegenproben` ist weder vom Implementer noch vom Verifier gefahren, `harness/gegenproben.stempel` ist unverändert, `tools/` ist geändert. Der Punkt der DoD bleibt deshalb offen; der Lauf samt Stempel gehört dem Integrationsschritt nach dem Merge. Der Fall H11 ist allein im Test von `tools/gegenproben` gesehen. Ist `make gegenproben` dort rot, geht der Befund an den Planner.

**Gates:** `make gates` grün (Verifier an `1fc19e55`, mit frischen Läufen von `test`, `race` und `handbuch`; `lint` aus dem Cache). Der Stempel `.harness/state/gates-passed.head` nennt `97046f8d`; welche Stufen dabei aus dem Cache kamen, liegt dem Planner nicht vor. Für die Closure sind `make docs-check`, `make zeichen-check` und `make groessenmarke` gefahren, `make gates` auf den Commits der Closure nicht. Ein CI-Lauf liegt nicht vor.

**Lerneintrag** (`modul-05-planning-harness.md` §Closure- und Lerneintrag-Regeln; keine Regel ist verkörpert, darum kein Anker):

- Neuer Sensor (`LH-QA-05`, `LH-RB-02`): `make handbuch-check` bindet Beispiele mit Umgebung (`SPEC-200` Nr. 6 a, 7 b); damit steht ein Start, der an der Konfiguration scheitert, als geprüftes Beispiel im Handbuch. Fall H11 in `tools/gegenproben`.
- Benannte Spec-Lücke (`LH-FA-14`): `LH-FA-14.a` *Redaction und Import* und `SPEC-044` *Handbuch* Nr. 6 führten jeden Wert unter einem geschwärzten JSON-Namen als nicht beobachtet; für `null` und Wahrheitswerte war das falsch (§6). Aufgefallen ist es erst an der Messung für das Handbuch.
- Gezählt, nicht verkörpert: Eine Tabelle *unterstützt* im Handbuch ist das Produkt zweier Mengen (Typen mal Operatoren, Optionen mal Art der Ressource). Ein Fall je Zeile am Binary prüft sie nicht: die Ausnahme `Edm.Guid` (F-1) und die wirkungslosen Optionen bei Änderungen (V-3) fanden erst die Prüfrunden.

**Register:** je eine Datei `evidence/slice-handbuch-mock.md` in `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (F-1, F-2, F-4), `folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (F-5, V-3), `unbeschraenkte-menge-ohne-benannte-pruefgrenze` (F-3, V-7), `berichtigung-erreicht-nicht-jede-stelle` (F-8), `test-fremden-pakets-flackert-unter-last` (F-10 und der rote Lauf; `state.md` nennt den neuen Ausgang) und `schaetzformel-ueberschaetzt-den-slice`. Kein Eintrag erreicht mit diesem Slice neu die Schwelle von drei.

**Finding-Klassen des Reviews:** Handbuch nennt nicht Unterstütztes nicht · Handbuch-Anleitung führt nicht zum zugesagten Zustand · Fänger schmaler als Zusage · Handbuch widerspricht sich · Abweisung im Handbuch nicht genannt · Berichtigung erreicht nicht jede Stelle.

**Folge-Slices:** keiner neu angelegt. Sendungen: an [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md) Signal und Anfragen (§1) und der Test `TestHandbuchZeitgrenzeUndWarten` (§6); an [slice-expand-ausfuehrung](../open/slice-expand-ausfuehrung.md) und [slice-batch-changesets](../open/slice-batch-changesets.md) die Form des Belegs (§6, dort eingetragen).

**Risiken aus §6:** jede Zeile trägt *eingetreten*, *entfallen* oder *weiter offen*; die eine *weiter offen* zeigt auf [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md).

**Drei Paarungen:** Anker (kein Feld `liegt in`, nichts zu prüfen) · Folge-Slice (jeder genannte besteht als Datei im Planungs-Baum) · Register (jede genannte Kennung besteht als Verzeichnis mit nicht leerem `evidence/`). Die Welle-Closure prüft erneut; [welle-benutzerhandbuch](../welle-benutzerhandbuch.md) bleibt offen (`slice-handbuch-telemetrie`, `slice-handbuch-abnahme`).

**Offen für den Integrationsschritt:** Merge nach `main`; `make gates` im Hauptbaum mit frisch ausgeführten Stufen `test`, `race` und `handbuch`; `make gegenproben` samt Stempel (`tools/` ist geändert); CI-Lauf nach einem Push auf Anweisung des Users.

**Nach dem Merge startbar** (Trigger am Stand dieser Closure gelesen):

- [slice-gegenproben-ohne-export](../done/slice-gegenproben-ohne-export.md): Trigger erfüllt, sobald der Merge liegt und kein anderer Kettenslice in Arbeit ist.
- [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md): Vorgänger erfüllt; Kettenslice, nicht neben dem vorigen; vor dem Code erweitert der Architect `SPEC-200`, und der Planner setzt die Marke.
- [slice-handbuch-abnahme](../open/slice-handbuch-abnahme.md): nach der Reihenfolge der Welle (§5) erst nach `slice-handbuch-telemetrie`, auch wenn sein eigener Trigger nur `slice-handbuch-record-replay` nennt.
- [slice-batch-changesets](../open/slice-batch-changesets.md): die Bedingung *Binary und Handbuch* ist erfüllt; kein Kettenslice.
- [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md): war nicht an diesen Slice gebunden; die Bedingung für das gebundene Beispiel zu V2 (dort Sendung 5) ist jetzt erfüllt, der Planner trägt es beim Start ein.
- [slice-expand-ausfuehrung](../open/slice-expand-ausfuehrung.md) ist nicht startbar: [slice-expand-bausteine](../open/slice-expand-bausteine.md) liegt nicht in `done/`.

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

**Vorgelagert — offene Beobachtungen sichten** (Zähler = Dateien unter `evidence/`, Stand beim Start am 2026-11-30):

- `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (5×): die Folgen der Redaction für den Mock stehen in der Spezifikation, nicht im Handbuch (§1, *Redaction-Grenzen*).
- `BEO-REPO/luecke-gegen-die-anforderung-erst-beim-beschreiben-gefunden` (1×): ein Kapitel kann eine Lücke gegen die Anforderung zeigen; sie geht als Befund an den Planner, nicht in den Text.
- `BEO-REPO/gate-lauf-stufen-aus-dem-schicht-cache` (23×): ein grüner Lauf der Stufe `handbuch` kann aus dem Cache stammen; die Mutationen am Beispiel zählen nur mit frischem Lauf.
- Weiter einschlägig: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (98×), `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (66×), `BEO-REPO/randform-erst-im-review-entschieden` (49×), `BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt` (25×), `BEO-REPO/werkzeug-eingabe-setzt-escape-in-zeichen-um` (5×).
- Zum Parallelbetrieb: `BEO-REPO/image-tag-race-von-allen-worktrees-geteilt` (2×; schwere Läufe unter der Sperre), `BEO-REPO/roadmap-links-brechen-im-zweig-nach-dem-start-move` (2×) und `BEO-REPO/verweis-aus-dem-slice-zweig-ueberlebt-den-slice-mv-von-main` (1×): der Start-Move liegt auf `main` vor dem Zweig.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
