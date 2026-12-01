# Slice slice-handbuch-telemetrie-anfragen: Anfragen an den Listener im Beispiel-Format, Maske der Span-Zeile und das Beispiel zum Gesamtspan im Kapitel Logzeilen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-benutzerhandbuch](../welle-benutzerhandbuch.md) (Teil 2 des Schnitts von [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md) vor dem Code, Planner, 2026-12-01).

**Bezug:** `LH-QA-05` (diagnostischer Kontext der Meldungen), `LH-QA-04` (keine Geheimnisse in regulären Logs), `LH-RB-04` (dokumentierte Schutzmaßnahmen), `LH-RB-01` (Ist-Zustand des Handbuchs), [ADR-0004](../../adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md), [ADR-0005](../../adr/0005-gegenproben-ausserhalb-der-gate-kette.md)

**Berührte Spec-Stellen:** `SPEC-200` Nr. 1 (K1), 6 b, 6 d, 6 e (`anfrage`, `header`, `body`), 7 f (Anfrage ohne Antwort), 7 g, 7 h (Regeln M2 und M3), 14 j, 14 m, Gegenprobe H15 und H16 (`harness/vertraege/SPEC-200-handbuch.md`; Wortlaut aus `c3407bae`, geliefert mit Teil 1) · `SPEC-102` (Fälle H15 und H16, Nummern bei der Lieferung) · `SPEC-231` Nr. 1, 2, 3, 6 (JSON-Zeile, Zeit, Span-Zeile) · `SPEC-232` Nr. 2 (sensible Inhalte) · `SPEC-026` und `SPEC-294` Nr. 2, 3 b (Gesamtspan jeder Anfrage) · `SPEC-110` Nr. 7 (Port 0 in der Umgebung ungültig).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912 (Planner). **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Das Kapitel *Logzeilen* des Handbuchs zeigt als gebundenes Beispiel die Zeile des Gesamtspans `odata.gateway.request` zu einer Anfrage, deren Query-Literal, Header-Wert und Body in der Zeile fehlen; dafür erhalten `SPEC-200` und `pruefung handbuch` Anfragen an den Listener im Beispiel-Format und die Maske der Zeit und der Dauer in der JSON-Zeile.

**Übernimmt:** Teil von [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md) (Schnitt vor dem Code an der vom Architect am Code bestätigten Naht, Planner, 2026-12-01, `AGENTS.md` §3.13). Gesendet ist:

- (a) die Anfragen an den Listener im Beispiel-Format (`SPEC-200` Nr. 6 e, 7 f, 7 g), ursprünglich Sendung von `slice-handbuch-mock` an den Geber;
- (b) die Masken M2 (`timestamp` der JSON-Zeile) und M3 (`duration_ms` der Span-Zeile), `SPEC-200` Nr. 7 h;
- (c) vom Kapitel zu den Logzeilen (Sendung der Einbau-Slices von `welle-betrieb`, Entscheidung des Users vom 2026-11-21) die Zeile des Spans je Anfrage: Form der JSON-Zeile, Felder und Reihenfolge an der Zeile, die das Beispiel zeigt, und was diese Zeile nicht trägt (Query-Literal, Header-Wert, Body, Geheimnis);
- (d) die Fälle H15 und H16 der Gegenprobe;
- (e) die Zeilen 16 bis 25 der Tabelle *Zusage · Fänger* (§3), die Zeile *Anfrage im Lauf stellen* des Rasters (§6), das Beispiel *Anfrage* und das Risiko zum Gesamtspan einer abgewiesenen Anfrage (§6);
- (f) die Streichung des Absatzes *Solange die Anfragen nicht geliefert sind* in `SPEC-200` Nr. 6 e im selben Commit wie die Lieferung, samt dem Fänger von `slice-handbuch-telemetrie`, der `anfrage`, `header` und `body` als Verstoß verlangt (`TestHandbuchAblaufSignalzeile` in `tools/pruefung/handbuch_ablauf_test.go`, die Folgen mit diesen Zeilen und ihre Zählung);
- (g) nachgesendet bei der Closure des Gebers (2026-12-01): die Prosa des gelieferten Kapitels *Logzeilen*. Seine Aufgabe nennt allein die Zeilen des Starts, und die Erklärung *So liest du die Beispiele* sagt, der Abschnitt `--- Ablauf` nenne das Signal, und erklärt allein `<ZEIT>`. Mit dem Beispiel *Anfrage* werden Aufgabe und Erklärung um die Anfrage und `<DAUER>` nachgezogen.

Gelesen am 2026-12-01: §1 *Ausdrücklich NICHT* und die DoD des Gebers schließen die Sendung nach dem Schnitt aus und nennen diesen Slice; `slice-handbuch-abnahme` §1 schließt Kapitel über Hybrid und Admin-API aus, nicht Logzeilen.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Der Lauf mit Signal, die Maske M1 der Textzeile, der Befund zum Platzhalter in der Ausgabe, H12 bis H14, die Änderung an `TestHandbuchZeitgrenzeUndWarten` und die Beispiele zu den Zeilen des Starts — [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md) liefert sie; sie sind die Bedingung dieses Slice (§4), er erweitert Leser, Lauf und Maske und ändert ihr Verhalten nicht.
- Gebundene Beispiele und Kapiteltext zu `odata.mock.query`, `odata.workspace.mutation` und den Einträgen des Dienstes `workspace` — ohne Kapitel, ohne Folge-Slice (Entscheidung zum Geber, dort §6, 2026-12-01).
- Spans `odata.record.capture` und `odata.replay.match` und die Einträge der Dienste `record`, `session` und `maintenance` — sie brauchen Upstream, offene Session oder importierte Austausche; das Beispiel-Format kennt keines davon (`SPEC-200` Nr. 14 m).
- Span und Zähler des Hybrid-Fallbacks — derselbe Grund.
- Metriken, ihr Abruf und der Export von Spans — nicht Teil der Logzeilen (`SPEC-230`); die Zähler je Fehlercode liest die Diagnose der Admin-Schnittstelle (`SPEC-236` Nr. 7).
- Der Vergleich der Antwort und gleichzeitige Anfragen — nicht ausdrückbar (`SPEC-200` Nr. 7 g, 14 m).
- Code unter `src/` und die Auswertung der Span-Zeile durch `make lasttest` — andere Schicht; ein Befund am Binary geht an den Planner.
- Der Probelauf durch eine Rolle ohne Vorwissen — `slice-handbuch-abnahme`, in der Reihenfolge nach diesem Slice (`welle-benutzerhandbuch` §5).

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

- [ ] `SPEC-200` und `pruefung handbuch` kennen Anfragen an den Listener im Abschnitt `--- Ablauf` und die Masken M2 und M3 (`SPEC-200` Nr. 6 e, 7 f bis h); die Fälle H15 und H16 der Gegenprobe fangen die Verdrahtung von Anfrage und Maske der Span-Zeile, jede weitere Zusage der Zeilen 16 bis 24 in §3 fangen die Tests von `pruefung` (Zeile 25 ist ein akzeptiertes Negativ); die Zeile **Stand** des Vertrags ist nachgezogen (`LH-QA-05`).
- [ ] Das Kapitel *Logzeilen* zeigt das Beispiel *Anfrage* (Ist-Zustand, gegen das gebaute Binary in der Stufe `handbuch`): die Zeile des Gesamtspans, ohne das Query-Literal, den Header-Wert und den Body der Anfrage; Aussagen ohne Beispiel stehen nicht im Kapitel; die Prosa erklärt, dass der Abschnitt `--- Ablauf` kein Befehl ist, den der Anwender ausführt (`SPEC-200` Nr. 14 i); `make katalog-check` bleibt grün (`LH-QA-05`, `LH-QA-04`, `LH-RB-04`).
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
| `tools/pruefung/` (Leser, Lauf und Maske, samt Tests) | update | `anfrage`, `header`, `body` lesen, Anfragen stellen, M2 und M3; ohne `anfrage` bleibt das Verhalten von Teil 1 unverändert (`LH-QA-05`) |
| `tools/gegenproben/` (`handbuch.go`; Ersatz-Binary mit Listener für H15 und H16), `harness/vertraege/SPEC-102-gegenproben.md`, `harness/gegenproben.stempel` | update | Fälle H15 und H16 (Nr. 7 der Übergangsregeln: Kettenpfade); der Stempel wird im Zweig nicht committet (Übergangsregeln Nr. 2) |
| `harness/vertraege/SPEC-200-handbuch.md` | update | Zeile **Stand** bei der Lieferung; Absatz *Solange die Anfragen nicht geliefert sind* (Nr. 6 e) streichen (§1 f) |
| `docs/user/benutzerhandbuch.md`, `docs/user/beispiele/` | update, neu | Beispiel *Anfrage* im Kapitel *Logzeilen* (`LH-QA-04`, `LH-RB-04`) |

**Entscheidungen des Architect** (2026-12-01): Sie stehen in [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md) §3 (Maske, Anfragen und Ports, Erreichbarkeit, Aussagen ohne Beispiel), die Regeln im Einzelnen in `SPEC-200`. Der Gesamtspan entsteht nach `SPEC-294` Nr. 2 für jede Anfrage, auch die abgewiesene; am gebauten Binary ist das noch nicht gelaufen, den Beleg liefert das Beispiel *Anfrage*.

**Beispiel des Kapitels** (Dateiname wählt der Implementer):

| Beispiel | Kopfzeile (`-e`), Ablauf | zeigt |
|---|---|---|
| Anfrage | `MODE=mock`; `anfrage` mit Query-Literal, `header` mit Geheimnis, `body` mit Geheimnis (`POST`), ohne Workspace-Header; `signal SIGTERM` | Span-Zeile des Gesamtspans, ohne Literal, Header-Wert und Body |

**Tabelle *Zusage · Fänger*** (`AGENTS.md` §3.15; vom Architect, mit dem Schnitt hierher übernommen, die Nummern bleiben. „Test“ ist ein Test in `tools/pruefung` mit einem Ersatz-Binary; der Implementer trägt Testnamen, Mutationen und Raten mit Zahl der Prozesse und Messendem in einen Absatz darunter ein, `AGENTS.md` §3.10):

| Nr. | Zusage | Fänger | Mutation | Klasse |
|---|---|---|---|---|
| 16 | `anfrage`: sechs Methoden, URL-Form (6 e) | Test: je Methode; je Teil der URL eine Abweichung, Port 0, 1, 65535, 65536, führende Null, `#`, anderer Host, `https` | Host nicht geprüft | andere |
| 17 | `header`, `body`: Stellung, Zahl, Alphabet, gesperrte Namen (6 e) | Test: Schleife je Regel, die vier Namen in zwei Schreibweisen | gesperrter Name angenommen | andere |
| 18 | Anfrage byte-gleich, Methode, Target, Header in Reihenfolge, Body, sonst keine Header außer den genannten (7 g) | Test: der Ersatz-Dienst hält die rohen Bytes fest; Target mit `%27`, `'`, `%20` | Target neu kodiert; `User-Agent` | andere |
| 19 | nacheinander, nächste erst nach der Antwort, Signal nach der letzten (7 f, 7 g) | Test: der Ersatz-Dienst antwortet verzögert und zählt offene Verbindungen und den Zeitpunkt des Signals; zwei gleiche Anfragen ergeben zwei | Anfragen parallel; Signal vor der Antwort | nebenläufig |
| 20 | Anfrage ohne Antwort: allein `Ablauf gescheitert: Anfrage <n>` (7 f) | Test: kein Listener, Abbruch vor dem Kopf, abgeschnittener Body, an Anfrage 1 und 2 | Fehler verschluckt | nebenläufig |
| 21 | jeder Status zählt, Antwort nicht verglichen, keine Weiterleitung, kein Proxy (7 g) | Test: 200, 400, 500, 302 mit Ziel (Ziel bleibt unberührt) | Status ab 400 als Fehler | andere |
| 22 | M2 nur am Zeilenanfang, nur 9 Nachkommastellen (7 h) | Test: je Abweichung der Form und der Stelle | Form beliebig | andere |
| 23 | M3 nur in der Span-Zeile, mit und ohne `parent_id`, nur in der Form (7 h) | Test: Zeile ohne `ereignis` `span`, `duration_ms` als Attribut an anderer Stelle, 2 Stellen, Exponent, negativ, führende Null | jedes `duration_ms` maskiert | andere |
| 24 | Literal, Header-Wert oder Body in der Zeile, `span_id`, `parent_id`, Attribute sind rot (7 h) | Test: je Abweichung ein Fall; H15, H16 | Rest der Span-Zeile ignoriert | andere |
| 25 | Negativ: Antwort, gleichzeitige Anfragen, Upstream, Bestand nicht ausdrückbar (14 m) | keiner; Grund und Folge dort | — | andere |

**Betriebsregeln für die Rollen dieses Slice:** Dateien des Repos nur mit `Edit` und `Write`, kein `sed -i`, kein Heredoc auf Repo-Dateien (`BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt`). Werte mit Backslash-u-Folge, BOM, NBSP oder Zeichen jenseits von ASCII entstehen aus Bytewerten, die geschriebene Datei wird auf Rohbytes gegengelesen (`AGENTS.md` §3.18). Docker-Läufe mit `--memory` und wenige parallel; schwere Läufe unter der Sperre und Dateien im Scratchpad nur unter `handbuch-telemetrie-anfragen-<rolle>/` (Übergangsregeln Nr. 1 und 8).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [slice-handbuch-telemetrie](../in-progress/slice-handbuch-telemetrie.md) liegt in `done/` und ist in `main`, und kein anderer Slice der Gate-Kette liegt in `in-progress/` (Nr. 7 der Übergangsregeln); er startet nie neben Teil 1, weil beide dieselben drei Stellen erweitern (Leser, Lauf, Maske). Beim Start liest der Planner §1 *Ausdrücklich NICHT* und die DoD der Nachbarn neu (`AGENTS.md` §3.13) und setzt `basis` und die Marke; der Architect gleicht Tabelle, Raster und `SPEC-200` gegen den gelieferten Teil 1 ab, bevor der erste Code-Commit entsteht (`AGENTS.md` §3.12).

**Gate-Kette (Nr. 7 der Übergangsregeln):** Linie C, Kettenslice (`tools/pruefung`, `tools/gegenproben`, Stempel). In der Reihenfolge der Kette steht er unmittelbar nach Teil 1 (Drift-Log der Roadmap, 2026-12-01).

**Größenmarke** (`AGENTS.md` §3.14): Der Block unten trägt den Teil des Architect (Zeilen 16 bis 25: zwei nebenläufig, acht andere; ein Port-Fake, der Ersatz-Dienst; 140 Zeilen Produktcode; nach seiner Rechnung Schätzung 1150, Marke 1600, ohne Schnittfrage). `basis`, `schaetzung` und `marke` setzt der Planner beim Start in eigenem Commit vor dem ersten Code-Commit (Metrik: Summe aus Einfügungen und Löschungen von `git diff --numstat <Basis>..<letzter Commit des Slice>` über die Pfade des Blocks, Tests eingeschlossen).

```groessenmarke
pfad: tools/pruefung
pfad: tools/gegenproben
produktcode: 140
fakes: 1
```

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): nur vor dem Code über der Schnittgrenze nach `SPEC-128` Nr. 1; nach der Rechnung des Architect nicht erwartet.
- `in-progress` → `open` (blockiert): Das gebaute Binary schreibt den Gesamtspan für die abgewiesene Anfrage nicht oder anders, als `SPEC-294` Nr. 2 sagt (dann erreicht kein Beispiel eine Span-Zeile; Rückgabe an den Planner und den User).

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, `make gates` und `make gegenproben` sind grün, `make handbuch-check` fährt das Beispiel *Anfrage* gegen das gebaute Binary, und je Zusage der Zeilen 16 bis 24 ist eine Mutation rot gesehen (`AGENTS.md` §3.10); die Closure-Notiz mit Lerneintrag liegt vor.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Der Gesamtspan entsteht nicht für eine abgewiesene Anfrage (ohne Workspace-Header oder mit unbekanntem Workspace), oder er hat eine andere Form, als `SPEC-200` Nr. 7 h annimmt (übernommen vom Geber) — **Ausgang:** offen; Adresse: Implementer (Beleg am Binary mit dem Beispiel *Anfrage*; Rückführung in §4).
- Die Maske macht das Beispiel wertlos (ein maskiertes Feld, dessen Wert die Aussage trägt, oder eine Maske, die jede Zeile gleich macht), `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` — **Ausgang:** offen; Fänger: Zeilen 22 bis 24.
- Der Lauf mit Anfragen hängt an Zeit und Ports (Bereitschaft vor der ersten Anfrage, belegter Port, Last durch parallele Läufe), `BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen` — **Ausgang:** offen; Adresse: Implementer (Rate mit Last und Messendem; die Tests wählen freie Ports).
- Teil 1 weist `anfrage`, `header` und `body` als Verstoß ab; mit dieser Lieferung fallen diese Fälle. Die übrigen Fälle des Formats und des Laufs dürfen dabei nicht schwächer werden (`BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger`) — **Ausgang:** offen; Adresse: Implementer, Reviewer.
- Das Kapitel verallgemeinert über die gezeigte Zeile hinaus („keine Zeile trägt …“) — **Ausgang:** offen; Adresse: Reviewer (Entscheidung des Architect: nur Aussagen über die gezeigte Zeile).
- Das Kapitel unterliegt den Mengen A bis C von `SPEC-200` (Nr. 10 bis 12, 13 c; die Zeilen des Ablaufs fallen nur unter C) — **Ausgang:** offen; Adresse: Implementer (`make handbuch-check`).
- Randformen (`AGENTS.md` §3.12, §3.16): Raster unten; alle Nummern in `SPEC-200` — **Ausgang:** offen; Adresse: Implementer (hält an einer Form ohne Ort an), Reviewer.

| Operation | fehlender Wert | leerer Wert | unbekannter oder fremder Wert | Abbruch | Wiederholung |
|---|---|---|---|---|---|
| Anfrage im Lauf stellen | Nr. 6 e (ohne `anfrage` nur das Signal) | Nr. 6 e (leerer Wert, Text, Rest hinter `/` erlaubt) | Nr. 6 e (Methode, URL, Name), 7 g (jeder Status) | Nr. 7 f (`Ablauf gescheitert`, Zeitgrenze), 7 g | Nr. 7 g (gleiche Anfragen einzeln, nacheinander), 6 e (Header-Name je Anfrage einmal) |
| Maske M2 und M3 anwenden und vergleichen | Nr. 7 h („Fehlt der Wert …“) | Nr. 7 h (Form nicht erfüllt) | Nr. 7 h (andere Form, Stelle oder Zeile bleibt unverändert; Platzhalter in der Ausgabe) | Nr. 7 d, 7 f (Zeile ohne Zeilenende wird byte-gleich verglichen) | Nr. 7 h (je Zeile, je Regel höchstens einmal) |
| Beispiel des Kapitels binden | Nr. 5 b, 5 d | Nr. 5 b, 6 | Nr. 5 d, 13 c (Zeilen des Ablaufs im Zaun) | gilt nicht: reiner Lesevorgang | Nr. 5 d, 7 a |

Zusatztabelle (mehrere Verstöße und Befunde):

| Paar oder Fall | Folge | Fänger (Zeile der Tabelle in §3) |
|---|---|---|
| zwei Verstöße des Formats in den Zeilen einer Anfrage | ein Befund `Beispiel-Datei ungültig` (Nr. 6 d) | 16, 17 |
| Zeitgrenze und Anfrage ohne Antwort | allein `Zeitgrenze überschritten` (Nr. 7 f) | Zeile 7 des Gebers, dazu 20 |
| M2 greift, M3 nicht (Dauer in falscher Form) | Vergleich rot, die Meldung zeigt die maskierte Ausgabe (Nr. 7 h) | 23 |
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

**Vorgelagert — offene Beobachtungen sichten** (`../observations/`; Zähler = Dateien unter `evidence/`, Stand 2026-12-01, `main` `17d6696a`; beim Start neu zu zählen):

- Vertrag und Fänger: `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (99×, `AGENTS.md` §3.15), `BEO-REPO/fix-deckt-die-genannte-mutation-nicht-die-klasse` (86×, §3.17), `BEO-REPO/randform-erst-im-review-entschieden` (50×, §3.16), `BEO-REPO/unbeschraenkte-menge-ohne-benannte-pruefgrenze` (44×), `BEO-REPO/menge-ohne-ihre-positionen` (31×), `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (18×).
- Lauf und Dateien: `BEO-REPO/nebenlaeufiger-lauf-nur-im-glueck-gruen` (27×, §3.10), `BEO-REPO/anpassung-eines-bestehenden-tests-lockert-seinen-faenger` (6×), `BEO-REPO/werkzeug-eingabe-setzt-escape-in-zeichen-um` (5×, §3.18), `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×).
- Aus der Closure von Teil 1: `BEO-REPO/form-eines-behobenen-flackerns-steht-in-weiteren-tests` (3×; Tests, die gleichzeitig ausführbare Skripte schreiben und Prozesse starten, `text file busy`; H15 und H16 kommen in `tools/gegenproben` hinzu, das Fälle nebenläufig führt) und die Lehre zur neuen Aufrufstelle (jede Zusage der Aufrufstellen hat auch für die Anfrage einen Fänger, `AGENTS.md` §3.15).

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
