# Review-Report: slice-handbuch-record-replay (Kapitel Aufzeichnen und Wiedergeben) — 2026-11-29

**Review-Art:** Code (Doku) gegen Plan, Entscheidungen und Hard Rules. Kein Review gegen die DoD (Aufgabe des Verifiers). Genau ein Lauf.

**Gegenstand:** `git diff cec49799..22a7334f` (`docs/user/benutzerhandbuch.md`, `docs/user/beispiele/aufruf-start-mit-zusatz.txt`, Plan).

**Skill:** `.harness/skills/reviewer.md` @ Stand des Zweigs (`22a7334f`) · **Modell:** claude-sonnet-5-5 · **Datum:** 2026-11-29

**Eingangs-Kontext:** Plan `slice-handbuch-record-replay` (§1, §3, §4, §6); `docs/user/benutzerhandbuch-standard.md`; `LH-FA-02`, `LH-FA-04`, `LH-FA-14`, `LH-QA-05`, `LH-RB-04`; `SPEC-046`, `SPEC-052`, `SPEC-118`, `SPEC-121`, `SPEC-127`, `SPEC-135`, `SPEC-136`, `SPEC-238`; [ADR-0004](../plan/adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md); `AGENTS.md` §3.

**Urteil:** Der Rundlauf läuft am gebauten Binary in der beschriebenen Reihenfolge durch. Ein Befund betrifft den Datenschutz (Links in Bodies), drei betreffen Sätze oder Fehlerbilder, die in einer beobachteten Lage nicht stimmen oder nicht weiterhelfen.

**Vorgehen.** Je Lauf ein Container ohne Netz mit `--memory`, unter `flock /tmp/odata-recorder-heavy.lock`.

- Image `hb-review:build` (Stufe `build` des Zweigs). Drei Probeläufe des Binary mit einem eigenen Upstream auf der Loopback des Containers: Rundlauf, Redaction mit Suche im Datenverzeichnis, `$metadata` mit vier Formen, `strict`, Strategiewechsel, Signale, Kopfgrenze, Fehlercodes.
- `make handbuch-check` grün.
- Zwölf Stichproben-Mutationen gegen die Tabelle *Zusage · Fänger* an Wegwerfkopien, alle rot (Zeilen 2, 4, 5, 6, 7, 8, 9, 11, 12, 16). Die Mutation „jede Replay-Kennung gilt" bleibt gegen `TestSteuerheader` allein grün und wird von `TestReplaySessionForm` im selben Paket gefangen.
- Nicht gefahren: `make gates`, `make test`, `make test-race`, `make gegenproben`; die Mutationen des Implementers sind nicht wiederholt.

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Query-Werte in URLs innerhalb von JSON-Bodies (`@odata.nextLink`, ebenso `@odata.id`) werden nicht geschwärzt; das Kapitel sagt es nicht und führt `access_token` und die anderen Namen als geschwärzte Query-Parameter. Beobachtet: `access_token=<Wert>` in einem `nextLink` steht im Klartext in einem Blob und kommt beim Abspielen im Klartext zurück. Versagen: wer sich auf das Kapitel verlässt, gibt ein Datenverzeichnis mit Token weiter. Handbuchfehler; das Verhalten folgt der Spezifikation (siehe auch F-10). | `LH-FA-14.a`, `SPEC-052` (*Handbuch*), `LH-RB-04` | `docs/user/benutzerhandbuch.md` · „Nicht geschwärzt werden der Pfad der Anfrage, Werte in `$filter`" | nein — kein Gate liest die Sätze | Ausnahme der Redaction fehlt im Handbuch |
| F-2 | MEDIUM | Der Satz gilt nicht für einen Austausch, dessen Request-Body nicht aufgezeichnet ist (etwa `$batch` mit `multipart/mixed`): beobachtet unter `strict` erhält die Anfrage selbst `ODR-E5001` und die nächste aufgezeichnete `ODR-E5007`, nicht `ODR-E5008`. Die Lösung zu `ODR-E5007` (Reihenfolge einhalten oder neue Replay-Kennung) hilft dann nicht. Zeile 7 der Tabelle in §3 nennt `TestAuswahlStrict`, der allein den Austausch mit Match-Key führt. | `SPEC-135` Nr. 9, `LH-QA-05`, `AGENTS.md` §3.15 | `docs/user/benutzerhandbuch.md` · „An einem Austausch, den der Dienst nicht abspielen kann, kommt die Replay-Session nicht vorbei" | nein | Zusage gilt nur für eine Form der Eingabe |
| F-3 | MEDIUM | Ursachen von `ODR-E6004` fehlen in Schritt 3 und im Fehlerbild: beobachtet scheitert der Import mit `$metadata?sap-client=100` (Query außer `$format`) und mit `application/xml;charset=us-ascii`, obwohl die Session im zweiten Fall `complete` ist. Wer eine solche Meldung hat, findet unter „Es fehlt, hat nicht den Content-Type, ist ungültig, oder es gibt mehrere verschiedene" keine zutreffende Ursache. | `SPEC-127` Nr. 7 a, 8 g; `LH-QA-05` | `docs/user/benutzerhandbuch.md` · „Die Session enthält kein brauchbares `$metadata`" | nein | Fehlerbild nennt nicht alle Ursachen |
| F-4 | MEDIUM | Eine bestehende Replay-Session behält die Strategie, mit der sie begann, auch nach einem Neustart mit anderem `REPLAY_STRATEGY` und nach `reset`; das Kapitel nennt allein den Schlüssel. Beobachtet: Neustart mit `last`, gleiche Kennung — zweite Anfrage `ODR-E5002` statt der letzten Antwort „wie oft du auch fragst"; nach `reset` weiter `sequential`. | `SPEC-135`; Maintainability (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`, im Plan §6 als Risiko geführt) | `docs/user/benutzerhandbuch.md` · „und ob die Reihenfolge zählt, entscheidet `REPLAY_STRATEGY`" | nein | Folge im Betrieb fehlt im Handbuch |
| F-5 | LOW | `$value` ist allein als `/<Property>/$value` aufzeichenbar; `…/Products(1)/$value` (Medien-Entity) wird verworfen (Grund `typ`, beim Abspielen `ODR-E5008`). Die Tabelle nennt „der Text der Antworten auf `$count` und `$value`". | `SPEC-046` Nr. 3, `SPEC-052` | `docs/user/benutzerhandbuch.md` · „der Text der Antworten auf `$count` und `$value`" | nein | Unterstützte Menge zu weit benannt |
| F-6 | LOW | Für den Container steht kein vollständiger Startbefehl des Rundlaufs: das einzige Beispiel (`Container-Image`, Schritt 2) setzt weder `LISTEN` noch `ADMIN_LISTEN`, und kein Satz nennt das Veröffentlichen des Admin-Ports; mit dem Beispiel allein ist die Admin-Schnittstelle von außen nicht erreichbar, und das Image hat keine Shell. Die Schritte 1 und 8 tragen keinen Host-Befehl. | `benutzerhandbuch-standard.md` §5 (*Anpassung*: ein Schritt ist ein Host-Befehl) | `docs/user/benutzerhandbuch.md` · „Du erreichst den Dienst (`LISTEN`) und die Admin-Schnittstelle" | nein | Anleitung ohne vollständigen Befehl |
| F-7 | INFO | Abweichung *Kopfgrenze*: bestätigt (67 KiB angenommen, 68 KiB abgewiesen, am Datenlistener gemessen). Spezifikationsfehler: `SPEC-238` Nr. 10 sagt „ein Kopf über 64 KiB ergibt 431" (Admin-Listener, nicht gemessen), `SPEC-136` Nr. 11 „über der Grenze" bei 65536. „rund 64 KiB" im Handbuch ist kein Befund. Plan §6 führt den Punkt an den Architect. | `SPEC-136` Nr. 11, `SPEC-238` Nr. 10 | `spec/spezifikation.md` · „ein Kopf über 64 KiB ergibt 431" | nein | Grenze der Bibliothek ungenau benannt |
| F-8 | INFO | Abweichung *`X-Correlation-Id` bei 431*: bestätigt, kein Fehler. `SPEC-136` (*Ungeprüft*) und `SPEC-238` sagen, dass `net/http` ohne Fehlerobjekt und ohne Header antwortet; das Handbuch sagt den Header nur für Antworten mit Fehlercode zu. Daneben: eine `HEAD`-Anfrage mit Fehler erhält den Status ohne Body, also ohne Code (Satz „ist ein JSON-Objekt"). | `SPEC-136` Nr. 11 | `docs/user/benutzerhandbuch.md` · „eine Anfrage mit 100 KiB Kopf erhält `431` ohne Fehlercode" | nein | kein Fehler |
| F-9 | INFO | Abweichungen *`close` ergibt `incomplete`* und *`$metadata` als `text/xml`*: Das erste ist kein Fehler (`SPEC-124` Nr. 12, `LH-FA-13.a`; Handbuch richtig, beobachtet bei verworfenem Body und nicht erreichbarem Upstream). Das zweite ist ein Spezifikationsfehler: `SPEC-127` Nr. 7 a und 8 g nennen `text/xml` als Kandidaten, `SPEC-046` Nr. 3 und `SPEC-118` Nr. 3 legen ihn nicht ab, der Kandidat ist über eine Aufzeichnung nicht erreichbar (beobachtet: Session `incomplete`, Import `ODR-E6004`). Das Handbuch sagt das Verhalten des Binary. Ob `text/xml` unterstützt sein soll, entscheiden Planner und Architect; Plan §6 führt den Punkt. | `SPEC-127`, `SPEC-046` | `spec/spezifikation.md` · „Content-Type `application/xml` oder `text/xml` (Nr. 8 g)" | nein | Spezifikation widerspricht sich |
| F-10 | INFO | Außerhalb des Diffs, an den Architect: `LH-FA-14.a` sagt, Link-Annotationen im Body seien über `REDACT_JSON_PATHS` schwärzbar; die Form `$..name` nimmt weder `@` noch `.` an. Beobachtet: `REDACT_JSON_PATHS=$..@odata.nextLink` beendet den Start mit `ODR-E2001`. Für `@odata.nextLink` gibt es damit kein Mittel gegen F-1. Plan §6 führt den Punkt nicht (`AGENTS.md` §3.13). | `LH-FA-14.a`, `SPEC-115` | `spec/spezifikation.md` · „Link-Annotationen im Body (`@odata.nextLink`, `@odata.id`) nur über `REDACT_JSON_PATHS`" | nein | Zugesagtes Mittel nicht einstellbar |
| F-11 | INFO | Außerhalb des Diffs, an Planner und Architect: Bei `close` mit einer auf den Upstream wartenden Anfrage (`SHUTDOWN_TIMEOUT=1s`) sah der Client einen Verbindungsabbruch, nicht 504 `ODR-E4001`. Einmal beobachtet. `SPEC-121` Nr. 11 sagt 504, `SPEC-136` Nr. 7 a stellt den Kontextfehler in der Kette davor. Plan §6 führt den Punkt nicht (`AGENTS.md` §3.13). | `SPEC-121` Nr. 11, `SPEC-136` Nr. 7 | `src/adapters/driving/httpodata/fehler.go` · „if finde(err, istKontextfehler) {" | nein | zwei Verträge an einer Fehlerkette |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/user/benutzerhandbuch.md`, Start, Signale, Ausgangswerte | geprüft, ohne Befund: 0 nach SIGTERM und SIGINT, 130, 143, 1 bei fehlender `UPSTREAM_URL`, 2 bei `start x`; Standardausgabe leer; offene Session nach erzwungenem Ende beim nächsten Start `incomplete` |
| Rundlauf, Schritte 1 bis 9 | geprüft, bis auf F-3 und F-6 ohne Befund: Felder, Statuscodes, Import, Workspace, Neustart ohne `UPSTREAM_URL`, drei Header |
| Namenslisten der Redaction, Groß- und Kleinschreibung, `X-Recorder-Match-Redacted`, `REPLAY_REDACTED_BODIES`, Header beim Abspielen | geprüft, bis auf F-1 ohne Befund: Pfad, `$filter`, nicht gelistete Query und Header stehen wie beschrieben im Datenverzeichnis, die gelisteten nicht |
| Tabelle der Fehlerbilder: Codes, Texte, Statuswerte | geprüft gegen die Tabelle im Modell, bis auf F-2 und F-3 ohne Befund |
| Zeile `REPLAY_ASSIGNMENT`, Lösung zu *Unbekanntes Kommando* | geprüft, ohne Befund (`ordered` ohne Header: `ODR-E5003`) |
| Sätze jenseits des Plans (`start` als Vorgabe des Image, Container neu anlegen, Einstellungen beim Abspielen beibehalten, Beispiel `Accept`) | geprüft, ohne Befund |
| Ausblick, Chronik, Kennungen der Planung oder Spezifikation im Handbuch | geprüft, ohne Befund |
| `docs/user/beispiele/` | geprüft, ohne Befund (`make handbuch-check` grün) |
| Plan §3, §4, §6 | geprüft, bis auf F-2, F-10 und F-11 ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 3 |
| LOW | 2 |
| INFO | 5 |

**Finding-Klassen dieses Laufs:** Ausnahme der Redaction fehlt im Handbuch · Zusage gilt nur für eine Form der Eingabe · Fehlerbild nennt nicht alle Ursachen · Folge im Betrieb fehlt im Handbuch · Unterstützte Menge zu weit benannt · Anleitung ohne vollständigen Befehl

## Verdikt

**Merge-blockierend:** ja — F-1 (HIGH) und F-2 bis F-4 (MEDIUM).

**Übergabe:** F-1 bis F-6 an den Implementer; F-7 und F-9 an Architect und Planner, wie im Plan §6; F-10 und F-11 an den Architect. Die Finding-Klassen gehen in die Slice-Closure §7. Der Report ersetzt keine Verifikation.
