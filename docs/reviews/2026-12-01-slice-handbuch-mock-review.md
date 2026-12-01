# Review-Report: slice-handbuch-mock — 2026-12-01

**Review-Art:** Code — geprüft gegen Plan, Spezifikation, Verträge und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `git diff c0000189..08377e3a` (Zweig `slice-handbuch-mock`; Commits `d637106c`, `08377e3a`).

**Skill:** `.harness/skills/reviewer.md` @ `08377e3a` ·
**Modell:** claude-sonnet-5-5 · **Datum:** 2026-12-01

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis)*. Dieser Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als Tag und Pfad in Inline-Code statt als Link. Ein `pfad`-Feld
> auf den geprüften Gegenstand ist davon nicht betroffen.

**Eingangs-Kontext:**

- Plan `slice-handbuch-mock` (§1, §3 mit Tabelle und Mutationen, §6)
- `SPEC-200` (Nr. 1, 6, 6 a, 6 d, 7 b, 14, Gegenprobe H11), `SPEC-044` Absatz *Handbuch*, `SPEC-102`
- `LH-QA-05`, `LH-FA-06`, `LH-FA-11`, `LH-FA-14`, `LH-FA-15`, `LH-RB-01`, `LH-RB-02`
- `AGENTS.md` (Hard Rules)

**Läufe dieses Reviews** (alle ohne Netz, ohne Mount, 4 GiB, 4 CPU, unter der Sperre des Hosts):

- Binary: das vorhandene Image `odata-recorder:build`; die Prüfsumme über `src/` und `tests/` im Image gleicht der des Zweigs. Ein eigener Bau lief nicht (der Bau mit Standardnetz wurde von der Berechtigungsschicht abgelehnt); `make handbuch-check` selbst ist damit nicht gefahren.
- Ersatz dafür: `pruefung` aus `tools/pruefung` des Zweigs im Container gebaut, `pruefung handbuch` gegen das Binary: `ok`; `go vet` und `go test` von `tools/pruefung` grün; die Handbuch-Tests von `tools/gegenproben` mit `pruefung` im PATH grün. `make gegenproben` ist nicht gefahren.
- Beide Aufrufzeilen der neuen Beispiele mit `docker run --network none`: Fehlerausgabe und Ausgangswert gleich dem Block.
- Kapitel am Binary: Ersatz-Upstream im selben Container, Aufzeichnung, Import, Workspaces über die Admin-Schnittstelle, dann Modus `mock` mit und ohne `STRICT_COVERAGE=false`, `ETAG_ENABLED=true` und den Einstellungen der Container-Zeile aus Schritt 1. Die `docker run -d`-Zeile aus Schritt 1 selbst (Image `odata-recorder:image`, Volume, Ports) ist nicht gefahren.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die Tabelle *Teilumfang* führt `Edm.Guid` unter den unterstützten Typen und `$orderby`, `gt`, `ge`, `lt`, `le` als unterstützt, ohne Ausnahme. Am Binary sind `$orderby` auf eine Guid-Eigenschaft und `$filter=G gt …` `ODR-E6001` (nur `eq` ging, 200). | `SPEC-044` *Handbuch* Nr. 4 („nie als Auslassung“), `SPEC-166` Nr. 3 f | `docs/user/benutzerhandbuch.md` · „Typen der Eigenschaften“ | nein — kein Gate liest Prosa | Handbuch nennt nicht Unterstütztes nicht |
| F-2 | MEDIUM | Der Satz nennt als Weg zu `complete` allein „ohne Filter“ und alle Folgeseiten. Eine Aufzeichnung `GET /Products?$top=1` ohne Filter ergab `partial`, im Modus `mock` also `ODR-E6003`; ungefiltert ist nach dem Vertrag nur eine Query aus `$format`, `$count`, `$select`, `$orderby`. | `SPEC-127` Nr. 8 i, 12; `LH-FA-11` | `docs/user/benutzerhandbuch.md` · „Für `complete` zeichnest du die Collection ohne Filter“ | nein | Handbuch-Anleitung führt nicht zum zugesagten Zustand |
| F-3 | MEDIUM | Die Länge eines Namens der Umgebung ist unbeschränkt, die Tests führen nur kurze Namen, und der Plan nennt keine Prüfgrenze. Die Mutation `len(n) <= 32` in `umgebungsName` bleibt grün; sie wiese `UPSTREAM_TLS_INSECURE_SKIP_VERIFY` (33 Zeichen), einen Schlüssel des Produkts, ab. Folge wäre ein rotes Gate bei einem späteren Beispiel, kein falsches Grün. | `AGENTS.md` §3.15, §3.17; Skill *Fänger schmaler als Zusage* | `tools/pruefung/handbuch_beispiel.go` · „func umgebungsName(n string) bool“ | ja — Test mit langem Namen | Fänger schmaler als Zusage, Längen-Achse ohne Prüfgrenze |
| F-4 | LOW | „Eine einzelne Entity, die der Bestand kennt, liefert der Mock bei jedem Zustand“ trifft nicht zu: eine bekannte, aber unvollständige Entity eines `complete`-Sets ist ohne `$select` `ODR-E6003` (geschwärzt, oder nur mit `$select` aufgezeichnet). Die Liste zwei Absätze tiefer sagt das Gegenteil des Satzes. | Maintainability, `SPEC-196` Nr. 7 e | `docs/user/benutzerhandbuch.md` · „liefert der Mock bei jedem Zustand“ | nein | Handbuch widerspricht sich |
| F-5 | LOW | `POST`, `PATCH` oder `PUT` mit einem Text, der genau `[REDACTED]` ist, ist `400` mit `ODR-E6007`; nichts wird gespeichert. Das Kapitel sagt zu geschriebenen Werten allein „speichert der Dienst unverändert“, und die Zeile `ODR-E6007` der Tabelle *Ungültige Anfrage* nennt den Fall nicht. | `SPEC-193` Nr. 3 b; `SPEC-044` *Handbuch* Nr. 6 | `docs/user/benutzerhandbuch.md` · „Was ein Client im Modus `mock` schreibt, speichert der Dienst unverändert“ | nein | Abweisung im Handbuch nicht genannt |
| F-6 | LOW | Antworten, die die zwei Tabellen anders erwarten lassen: `$orderby` auf eine unbekannte Eigenschaft ist `ODR-E6005` (die Zeile nennt nur `$filter` und `$select`); ein Ausdruck wie `$orderby=ID mul 2` ist `ODR-E6005` und steht in keiner Zeile; `$filter=Friends/$count gt 1` ist `ODR-E6005`, obwohl „Pfade durch … Navigation“ `ODR-E6001` nennt. | `SPEC-044` *Handbuch* Nr. 4 | `docs/user/benutzerhandbuch.md` · „eine OData-URL, die nicht stimmt“ | nein | Handbuch nennt nicht Unterstütztes nicht |
| F-7 | LOW | Das neue Beispiel steht im Kapitel *TLS* zwischen *Vorgehen* und *Ergebnis*; „Ergebnis: Der Dienst nimmt … über HTTPS an“ folgt unmittelbar auf einen Start, der mit Ausgangswert 1 scheitert. | `SPEC-200` Nr. 1 (K6 Aufbau) | `docs/user/benutzerhandbuch.md` · „Ein Zertifikatspfad ohne Schlüssel beendet den Start.“ | nein | Beispiel trennt Vorgehen und Ergebnis |
| F-8 | LOW | Die Spezifikation führt jeden Wert unter einem geschwärzten JSON-Namen als nicht beobachtet; am Binary sind `null`, `true` und `false` dort bekannt (`"secret":false`, `"password":null` ausgeliefert). Das Handbuch beschreibt das Binary richtig. Dieselbe Aussage steht außer in `SPEC-044` Nr. 6 auch im Absatz *Redaction und Import* und im Plan §1; §6 des Plans führt nur Nr. 6. Der *Stand*-Satz meldet das Kapitel als geliefert. | `AGENTS.md` §3.9; `LH-FA-14` | `spec/spezifikation.md` · „oder ein Wert unter einem redigierten JSON-Pfad gilt im Import als nicht beobachtet“ | nein | Berichtigung erreicht nicht jede Stelle |
| F-9 | INFO | Plan §3 führt `harness/gegenproben.stempel` als geändert; der Diff ändert ihn nicht, und `make gegenproben` ist laut Plan nicht gefahren. Der Nachweis liegt beim Verifier. | `AGENTS.md` §3.9 | Plan §3 · „Stempel nach grünem Lauf“ | ja — `make gegenproben` | Plan nennt eine noch nicht erfolgte Änderung |
| F-10 | INFO | `TestHandbuchZeitgrenzeUndWarten` verlangt je Zelle eine Dauer in einem Fenster von 0,65 s bei 16 parallelen Fällen. Der Diff ändert die Zeitgrenze nicht. Dass die Last die Ursache des gemeldeten roten Laufs ist, folgt aus dem Code und ist nicht gemessen. | Maintainability | `tools/pruefung/handbuch_runde6_test.go` · „dauer > z.dauer+0.6“ | ja — wiederholter Lauf unter Last | Zeitabhängiger Test |
| F-11 | INFO | Ungenannt, aber richtig herum zu lesen: eine mit `POST` angelegte Entity beginnt bei `W/"1"`, eine nach `DELETE` neu angelegte zählt weiter (`W/"3"`); `/$count` antwortet mit `text/plain`, nicht in JSON. | Maintainability | `docs/user/benutzerhandbuch.md` · „Er steht bei der Baseline auf `0`“ | nein | — |

## Am Binary bestätigt

| Bereich des Kapitels | Ergebnis |
|---|---|
| Start ohne `MODE`, `UPSTREAM_URL` und Session; `ODR-E5003`, `ODR-E7001` | wie beschrieben |
| Adressen aus `PUBLIC_BASE_URL`, Header `Host` ohne Wirkung; `@odata.context`, `@odata.id`, `Location`, `OData-EntityId` | wie beschrieben |
| Ordnung nach dem Schlüssel (numerisch), `$metadata` byte-gleich, `odata.metadata=none`, anderes `Accept` bleibt JSON | wie beschrieben |
| Coverage-Tabelle für `complete`, `partial`, `unknown`, beide Werte von `STRICT_COVERAGE`, `X-Recorder-Coverage`; unbekannte Entity und unbekanntes Set | wie beschrieben |
| Schwärzung: Marker und Text unter geschwärztem Namen unbekannt; die vier Regeln samt `$select` einer Collection; Marker als Teil eines Textes ausgeliefert; `PUT`, `DELETE` möglich | wie beschrieben |
| Ändern: Statuscodes, `ODR-E6009`, `ODR-E6007`, `Prefer`, `Preference-Applied`; Wirkung je Workspace, nach Neustart, `reset` | wie beschrieben |
| Teilumfang: jede Zeile mit mindestens einem Fall, `$batch` mit neun Methoden, `ODR-E6001` und `ODR-E6002` | wie beschrieben bis auf F-1, F-6 |
| ETag: Form, Ort je Antwort, `If-Match`, `If-None-Match`, `*`, schwacher Vergleich, unlesbar, `412` ohne Änderung, Rang anderer Fehler, Snapshot und `reset`, `false` ohne Wirkung | wie beschrieben |
| Beide gebundenen Beispiele | gleich dem Binary |
| `ODR-E6101` bei geschwärztem Schlüsselfeld; `ETAG_ENABLED` im Modus `hybrid`; Version `2.0` | nicht gemessen |

## Werkzeug-Änderung (`-e` im Beispiel-Format)

Kein Durchlass und keine Lockerung gefunden. Neu angenommen ist allein ein Paar ` -e Name=Wert` vor dem Image; die Alphabete der Argumente, das Präfix, die Deckung des Aufrufpräfixes und der Byte-Vergleich sind unverändert. Die Umgebung des Laufs ist die der Kopfzeile, auch ohne `PWD`; `version` läuft mit leerer Umgebung. Zählstellen in `SPEC-102` (237, 193 getrennte Fälle) stimmen mit dem Test.

### Eigene Mutationen (je Mutation `go test -count=1 -run Handbuch` auf einer Kopie)

| Mutation | Ergebnis |
|---|---|
| mehr als drei Paare ablehnen; nur drei Paare weitergeben | rot, rot |
| Länge des Werts auf 64 begrenzen | rot |
| Länge des Namens auf 32 begrenzen | **grün** (F-3) |
| Prüfung des Zeichens hinter dem Image-Teil entfernen | rot |
| Dublette nur gegen den Vorgänger prüfen | rot |
| Wert mit `-` oder `/` am Anfang ablehnen | rot, rot |
| `PWD` der Umgebung voranstellen; bei Paaren `HOME` ergänzen | rot, rot |
| Namen über alle Dateien hinweg als Dublette werten | rot |

## Offene Punkte aus §6 des Plans

| Punkt | Bewertung |
|---|---|
| Kürzung der Zeile `ETAG_ENABLED` | Das Kapitel trägt jede Aussage der früheren Zeile (Modi, Version, Form, Zähler, Ort, Auswertung, schwacher Vergleich, `412`, `false`), den Ort genauer; am Binary bestätigt. Risiko nicht eingetreten. |
| Handbuch sagt mehr zu, als ein Test prüft | eingetreten in F-1, F-2, F-4 |
| `null`, `true`, `false` unter geschwärztem Namen (Architect) | Beobachtung bestätigt; Umfang größer als in §6 genannt (F-8) |
| Flackern eines Tests (Planner) | nicht vom Diff verursacht, soweit aus dem Code lesbar (F-10) |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/user/beispiele/` | geprüft, ohne Befund |
| `tools/gegenproben/` | geprüft, ohne Befund |
| `harness/vertraege/` | geprüft, ohne Befund |
| `tools/pruefung/` außer F-3 und F-10 | geprüft, ohne Befund |
| Tabellen *Einstellungen* und *Fehlercodes* | geprüft, ohne Befund |
| Kommentare im Diff (`AGENTS.md` §3.7, §3.11) | geprüft, ohne Befund |
| Sicherheit: Klartext in Senken, Admin-Authentisierung | geprüft, ohne Befund; der Diff ändert keinen Produktcode |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 5 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Handbuch nennt nicht Unterstütztes nicht · Handbuch-Anleitung führt nicht zum zugesagten Zustand · Fänger schmaler als Zusage · Handbuch widerspricht sich · Abweisung im Handbuch nicht genannt · Berichtigung erreicht nicht jede Stelle

## Verdikt

**Merge-blockierend:** ja — F-1 und F-2 sind falsche oder unvollständige Auskünfte an den Anwender, die kein Gate hält; F-3 blockiert nach der Kategorie des Skills.

**Übergabe:** F-1 bis F-7 an den Implementer, F-8 an den Architect, F-9 an den Verifier, F-10 an den Planner. Die DoD prüft der Verifier.
