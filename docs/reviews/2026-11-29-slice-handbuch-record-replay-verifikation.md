# Verifikationsbericht: slice-handbuch-record-replay (Kapitel Aufzeichnen und Wiedergeben) — 2026-11-29

**Frage:** Ist gebaut, was Plan und DoD zusagen? Einmaliger Lauf, nichts repariert.

**Gegenstand:** `git diff cec49799..94eb77b6` auf dem Zweig `slice-handbuch-record-replay`: `docs/user/benutzerhandbuch.md`, `docs/user/beispiele/aufruf-start-mit-zusatz.txt`, Plan, Review-Report. Kein Pfad unter `src/`, `tests/`, `tools/`, `harness/mk/`, kein `Dockerfile`, kein `Makefile` (§1 des Plans hält).

**Modell:** claude-sonnet-5-5 · **Entscheidungs-Bezug:** [ADR-0004](../plan/adr/0004-vertraege-der-harness-werkzeuge-im-ordner-harness.md) (Handbuch-Anforderung in der Spezifikation, `SPEC-052` Absatz *Handbuch*): eingehalten bis auf V-1 und V-2 (was die Aufzeichnung schwärzt und was nicht).

**Urteil:** DoD 2, 3 und 4 sind erfüllt. DoD 1 ist **nicht vollständig** erfüllt: das Kapitel lässt zwei Stellen aus, an denen Passwort, Token oder Cookie unter den Ausgangswerten im Klartext im Datenverzeichnis stehen (V-1, V-2). F-1 bis F-4 und F-6 des Reviews sind gegen die Klasse gelöst, F-5 bis auf eine Pfadform (V-4).

## DoD

| DoD-Punkt | Ergebnis | Beleg |
|---|---|---|
| 1 Kapitel nach §1 Nr. 1 bis 4, jede Aussage mit Zeile in §3 | teilweise | Rundlauf und Teilumfang erfüllt; Redaction mit V-1, V-2, V-3, V-5; V-6 (Sätze ohne Zeile) |
| 2 Start-Befehl, Ausgangswerte, Signale, Fehlerbilder, zwei Berichtigungen | erfüllt | Text gegen `SPEC-138` Nr. 2 bis 7 gelesen; 22 Zeilen der Tabelle gleich der Menge aus §1 Nr. 5; beide Berichtigungen im Diff |
| 3 Beispiel `start x`, Gate rot bei geändertem Wert | erfüllt | selbst gefahren an Wegwerfkopien: allein der Block geändert: rot `Beispiel weicht von … ab`; Block und Datei: rot `Ausgangswert weicht ab (erwartet 3, erhalten 2)` |
| 4 `handbuch-check`, `katalog-check`, `zeichen-check`, `gates` grün | erfüllt | `make gates` selbst gefahren auf `94eb77b6`, rc=0; Stufen `handbuch` und `katalog` zusätzlich mit `--no-cache-filter` nachgefahren, ok |
| Review-Report | erfüllt | `2026-11-29-slice-handbuch-record-replay-review` |
| Handbuch-Kopf | erfüllt | `Stand: 2026-11-29`, `Software-Version: dev`, kein Änderungsverlauf |
| Closure-Notiz, Register, Risiko-Ausgänge, Paarungen | offen | Closure steht aus; §7 ist leer, §6 trägt Ausgänge |

## Sensoren

`make gates` unter der Sperre, rc=0. Aus dem Cache (`CACHED`, kein `RUN` frisch) kamen die Bau-Stufen `build`, `test`, `race`, `groessenmarke`, `handbuch`, `katalog`, `lint` und `zeichen`. Frisch liefen unter anderem `a-check`, `docs-check`, `workflow-check`, `baseline-verify`, `schema-check`, `migration-check`, `test-integration`, `test-determinism`, `test-contract`, `test-security`, `test-image` und der Prüflauf von `zeichen-check`. Der Diff ändert weder Code noch Tests; `test` und `race` sind deshalb nicht ohne Cache nachgefahren.

## Datenschutz-Sätze am gebauten Binary

Eigener Upstream auf der Loopback, Recorder aus dem Zweig, Container ohne Netz; Kennwerte `CNRY-…` in allen Dateien unter `DATA_DIR` gesucht und beim Abspielen gelesen.

**Zugesagte Mittel wirken:** Standardmengen (`password` im JSON, `$value` von `password`, Query in `Location`) nicht im Datenverzeichnis; `REDACT_HEADERS`, `REDACT_QUERY_PARAMS`, `REDACT_JSON_PATHS` (darunter `$..__next`) mit eigenen Namen: kein Kennwert im Datenverzeichnis, beim Abspielen `[REDACTED]`, der Header fehlt. Ohne die Schlüssel stehen dieselben fünf Kennwerte im Klartext.

**Im Klartext gespeichert (Ausgangswerte):**

| Stelle | Kennwerte | Handbuch |
|---|---|---|
| `GET /Users(1)/password`, Antwort `{"value":"…"}`; `PUT` derselben Property mit `{"value":"…"}` | beide | nicht genannt (V-1) |
| `POST /$batch` als `application/json`: `headers.authorization`, `headers.cookie`, Antwort `headers.set-cookie`, Query in `url` | vier | nicht genannt (V-2); `url` fällt unter *Links im Body* |
| `Location`: Benutzerangabe `u:…@host` und Fragment `#access_token=…` | zwei | nicht genannt (V-3) |
| `GET /Products/abc/$value` (`text/plain`) | eins | als nicht aufgezeichnet geführt (V-4) |
| `@odata.deltaLink`, `@odata.context`, `Photo@odata.mediaEditLink` | drei | der allgemeine Satz trägt es, die Aufzählung nennt sie nicht (V-5) |
| Antwort-Header `OData-EntityId` | eins | *andere Header*, trägt |

## Rundlauf mit den `docker run`-Befehlen des Handbuchs

Beide Befehle (Schritte 1 und 8) wortgleich gefahren; Abweichungen allein Image-Tag (eigener Bau der Stufe `image` aus dem Zweig), `--add-host`, `--memory`, `--cpus`. `docker port` und `ss`: `8080` und `8081` allein auf `127.0.0.1`. `docker cp` liefert `admin.token` (Rechte `0600`, lesbar). Schritte 1 bis 9: Session `open`, Aufzeichnung 200, `close` `complete`, Import 201, Workspace 201, `docker stop` Ausgangswert 0, Neustart in `replay` bei gestopptem Upstream, Antwort 200 mit gleichem Body, zweite gleiche Anfrage 410 `ODR-E5002`, nach `reset` wieder 200. Eigene Container und das Volume `odata-daten` sind entfernt.

## Review-Befunde gegen die Klasse

| Befund | Menge, selbst geprüft | Ergebnis |
|---|---|---|
| F-1 Redaction in Links | Stellen eines Geheimnisses außerhalb der Namensmengen (Tabelle oben) | Links gelöst; die Klasse *Ausnahme der Redaction fehlt* hat weitere Elemente: V-1, V-2, V-3 |
| F-2 `strict` hängt | 7 Formen eines nicht abspielbaren Austauschs: Antwort-Typ, Antwort geschwärzt, Anfrage `multipart/mixed`, `nichtstring`, über `MAX_CAPTURE_BODY`, kaputtes JSON, Upstream ohne Antwort | gelöst: jede Form wie beschrieben (`ODR-E5008` oder `ODR-E5001`, danach `ODR-E5007`, auch nach `reset`; `sequential` mit neuer Kennung hilft, mit alter nicht) |
| F-3 Ursachen `ODR-E6004` | Bedingungen des Kandidaten nach `SPEC-127` Nr. 7 und 8 gegen den Satz | gelöst; Mutationen *unvollständiger Austausch zählt als `$metadata`* (rot: `TestZeileD1Kandidat`, `TestZeileD2OhneKandidat`, `TestZeileE8Rangfolge`) und *`metadata_hash` ungeprüft* (rot: `TestZeileD5HashPrueft` u. a.) |
| F-4 Strategie bleibt | Cursor aus `sequential`, `strict`; allein `first`; allein Fehler | gelöst wie beschrieben; Mutation *`first` und `last` schreiben den Cursor* rot (`TestStrategieDesCursors`, `TestAuswahlFirstLast` u. a.) |
| F-5 `$value`-Menge | Eigenschaft, `/$count`, Schlüssel in Klammern (Zahl, Text), Schlüssel als Segment | bis auf das Segment gelöst (V-4) |
| F-6 Container-Befehle | beide Befehle samt Port und Token | gelöst (oben) |

Weitere Mutation zur Zusage *Query in `Location` und `Content-Location`*: nur `Location` redigiert, rot (`TestRedigiereLocation`, `TestKeinGeheimnisImErgebnis`, `TestKeyVaryRedigiert`). Jede Mutation hatte eine grüne Kontrolle, je ein Lauf, ohne Nebenläufigkeit.

## Befunde

| ID | Kategorie | Befund | Quelle | Adresse |
|---|---|---|---|---|
| V-1 | HIGH | Der Einzelzugriff auf eine Property ohne `$value` (OData 4.0: `{"value":"…"}`) und das Schreiben darauf legen ein Passwort unter den Ausgangswerten im Klartext ab. Das Kapitel sagt, `password` werde im JSON geschwärzt und `/<Property>/$value` ebenso; dass dieselbe Property ohne `$value` nicht geschützt ist, steht nirgends (nur mittelbar unter *andere Namen*). Ein taugliches Mittel gibt es nicht: `REDACT_JSON_PATHS=$..value` verwirft auch eine Sammlung (selbst gesehen: `GET /List` danach `ODR-E5008`, Kennwert nicht im Datenverzeichnis). | `LH-FA-14`, `LH-RB-04`, `SPEC-052` | Implementer (Satz); Architect und User (Verhalten des Produkts, in §6 nicht geführt) |
| V-2 | MEDIUM | `$batch` als JSON wird aufgezeichnet; `Authorization`, `Cookie`, `Set-Cookie` im Body stehen im Klartext, obwohl die Tabelle diese Namen als geschwärzte Header führt. Das Kapitel nennt `$batch` allein als `multipart/mixed`. Mittel vorhanden: `$..authorization,$..cookie,$..set-cookie` (selbst gesehen in einem Lauf zusammen mit `$..url`: kein Kennwert im Datenverzeichnis, Abspielen ohne `REPLAY_REDACTED_BODIES` dann `ODR-E5008`). | `LH-FA-14`, `SPEC-052` | Implementer |
| V-3 | LOW | In `Location` bleiben Benutzerangabe und Fragment stehen und kommen beim Abspielen zurück; geschwärzt wird allein die Query, die Liste *Nicht geschwärzt* nennt beides nicht. `Content-Location` nicht gemessen (gleicher Codeweg). | `SPEC-115` Nr. 3 | Implementer |
| V-4 | LOW | *Der Text eines `$value` direkt hinter einem Schlüssel* ist als nicht unterstützt geführt; beim Schlüssel als Segment (`/Products/abc/$value`) wird er abgelegt und abgespielt. Die Spezifikation führt die Form unter *Ungeprüft* samt Mittel (`$..abc`, selbst gesehen). | `SPEC-118` | Implementer |
| V-5 | LOW | Die Aufzählung der Link-Angaben liest sich geschlossen und lässt `@odata.deltaLink`, `@odata.context`, `@odata.mediaEditLink` aus. | `LH-FA-14.a` | Implementer |
| V-6 | LOW | Drei Sätze zum Verhalten haben keine Zeile in der Tabelle *Zusage · Fänger* (§3): Warten höchstens `SHUTDOWN_TIMEOUT`, nichts auf der Standardausgabe, offene Sessions beim nächsten Start `incomplete`. | DoD 1, `AGENTS.md` §3.15 | Implementer |
| V-7 | INFO | Schritt 1 des Rundlaufs benutzt Container-Name und Volume wie Schritt 2 im Abschnitt `Container-Image`; wer jenen vorher ausgeführt hat, muss den Container erst entfernen, das steht nicht da (nicht gefahren). | `docs/user/benutzerhandbuch-standard.md` §5 | Implementer oder Probelauf |
| V-8 | INFO | `$metadata` als `%24metadata` angefragt: der Upstream antwortet 200, der Import meldet `ODR-E6004`; die Ursachenliste führt auf diese Form nicht. | `SPEC-127` Nr. 7 | Probelauf |

## Plan-vs-Code-Diff

| Plan §3 | geliefert |
|---|---|
| Handbuch: Kapitel, Fehlerbilder, zwei Schlüssel-Zeilen, Lösung *Unbekanntes Kommando*, `Stand` | ja |
| Beispiel `start x` | ja; kein `CR` (gegengelesen), Zeichenprüfung grün |
| `spec/spezifikation.md` (Architect) | vor der Basis, nicht im Diff |
| nicht geplant | keine Datei außer Plan und Review-Report |

Die in §3 genannten Testnamen existieren alle. Im hinzugefügten Handbuch-Text steht nichts Geplantes, keine Chronik, keine Kennung der Planung oder der Spezifikation (Suche über die hinzugefügten Zeilen; `handbuch-check` grün ohne Cache).

## Nicht geprüft

Ausgangswerte 130 und 143 am Prozess (allein Text gegen den Vertrag), Kopfgrenze und `HEAD` (Review und Handlauf des Implementers), die Mutationen des Implementers (nicht wiederholt), `make gegenproben`, die Modi `mock` und `hybrid`, TLS.

## Übergabe an den Planner

V-1 vor dem Schließen von DoD 1 klären: ein Satz im Kapitel, dazu die Frage zum Produktverhalten mit Ausgang *offen* in §6 (`AGENTS.md` §3.13). V-2 bis V-6 sind Sätze im selben Zug. Finding-Klasse: *Ausnahme der Redaction fehlt im Handbuch* (dieselbe Klasse wie F-1).
