# ADR-0037: Jede Einstellung und jeder Verwaltungsvorgang gehen auch über Kommandos und Optionen

**Status:** Proposed

**Datum:** 2026-12-03

**Autor:** Architect

**Bezug:** [`LH-FA-13`](../../../spec/lastenheft.md#lh-fa-13--management-und-diagnose-muss), [`LH-QA-05`](../../../spec/lastenheft.md#lh-qa-05--bedienbarkeit-und-fehlerdiagnose), [`LH-QA-04`](../../../spec/lastenheft.md#lh-qa-04--datensicherheit), [`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--http-schnittstelle), [`LH-RB-04`](../../../spec/lastenheft.md#lh-rb-04--schutz-von-daten-und-zugangsdaten)

**Schärft:** [`SPEC-325`](../../../spec/spezifikation.md#spec-325--optionen-des-dienstes-tabelle-rangfolge-modus-kommandos-und-config), [`SPEC-326`](../../../spec/spezifikation.md#spec-326--admin-client-rahmen-von-adresse-token-anfrage-ausgabe-und-exit-codes), [`SPEC-327`](../../../spec/spezifikation.md#spec-327--admin-client-kommandos-je-endpunkt-und-randformen)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

Das Binary kennt `version`, `start` und (in Arbeit) `help`; alle Einstellungen kommen aus 42 Umgebungsvariablen, und die Verwaltung (17 Endpunkte hinter Token, dazu `GET /healthz`) erreicht man nur mit einem HTTP-Client.
Der Owner hat das beanstandet (2026-12-03): „so viel env-vars ist ungewoehnlich fuer ein cli-tool“, „Bitte jetzt auch zusaetzliche commands mit optionen“, „alles muss auch mit commands und optionen gehen“.
Die Kurzhilfe (`SPEC-138`) ist gerade in Umsetzung und bleibt unverändert gültig; diese Entscheidung baut darauf auf und ist ein Folgeumfang.

Gefunden beim Lesen des Bestands:

- Kein Schlüssel der Startkonfiguration trägt ein Geheimnis als Wert: Token und Schlüsselmaterial liegen in Dateien (`ADMIN_TOKEN_FILE`, `LISTEN_TLS_KEY`, `ADMIN_TLS_KEY`). Die Regel „Geheimnisse nie in argv“ trifft heute allein den Token des Admin-Clients.
- `SPEC-110` Nr. 2 weist jede nicht gelieferte Variable `ADMIN_*` ab; ein Admin-Client darf daher keine neue Umgebungsvariable `ADMIN_…` einführen.
- Das Lastenheft nennt weder Umgebungsvariablen noch eine Kommandozeile. Die Optionen für `start` sind eine Frage der Spezifikation; ein Client der Admin-API ist ein zusätzlicher Zugang zur Verwaltung (`LH-FA-13`) und hängt an der Frage unten.

## Entscheidung

Wir wählen **Optionen und Kommandos neben den Umgebungsvariablen, aus einer Tabelle, ohne neuen Fehlercode und ohne Abhängigkeit**. Die Regeln im Einzelnen stehen in `SPEC-325` bis `SPEC-327`.

1. **Jede Einstellung ist eine Option** von `start` (und `config`, den Modus-Kommandos). Der Name folgt ohne Ausnahme aus dem Schlüssel (`LISTEN_TLS_CERT` → `--listen-tls-cert`). Rangfolge je Schlüssel: Option vor Umgebung vor Standard. Die Umgebung bleibt gültig (Image, Compose, CI), nichts wird abgeschafft.
2. **Eine Tabelle** (Schlüssel, Option, Typ, Standard, Kurztext, Geheim) im Composition Root ist die Quelle für Parser, Hilfe und `config`; ein Test hält sie gegen die Schlüssel der Konfiguration, die Handbuch-Zeilen und die Hilfe. Die Werte prüft weiter allein die Konfiguration, über dieselbe Abfrage mit der Option vor der Umgebung: kein zweiter Prüfer, keine neue Meldung.
3. **Geheimnisse stehen nie als Wert in der Kommandozeile** (Prozessliste, Shell-History): `--<name>-file`, `--<name>-stdin`; der Wert als Option wird mit Exit 2 abgewiesen und nie genannt. Das trifft heute `--token` des Admin-Clients.
4. **Kommandos:** `record`, `replay`, `mock`, `hybrid` sind `start` mit festem `MODE`; `config` zeigt die wirksame Konfiguration mit der Quelle je Schlüssel, `config --check` prüft ohne Start, ohne Anlegen, ohne Socket.
5. **Admin-Client im Paket `cli`:** je Endpunkt der Admin-API ein Kommando (`health`, `diagnostics`, `coverage`, `session`, `import`, `workspace`, `snapshot` mit Verben), Token aus Datei oder stdin, TLS wie der Server (kein Abschalten der Prüfung), Klartext nur an Loopback, keine Weiterleitungen, Zeitgrenze, `--output text|json`, Exit-Code je Fehlerklasse, `--yes` für zerstörende Vorgänge. Ein Test vergleicht die Menge der Routen des Servers mit der Menge der Kommandos in beide Richtungen.
6. **Parser als Eigenbau über der Tabelle** (Standardbibliothek, ~150 Zeilen), keine Fremdbibliothek.
7. **Kein neuer ODR-Code:** Aufrufverstöße bleiben Exit 2 mit festem Text wie bisher (`SPEC-138` Nr. 4, der Adapter führt keinen Code ein); Fehler der Server stehen mit ihrem Code im Katalog. Das weicht von der Empfehlung „eigener Fehlercode für das Geheimnis als Option“ ab: ein Code verlangte Tabelle, Katalog, Handbuch und eine Zeile in `fehler.go` für eine Meldung, die kein Server je liefert.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — nichts tun (nur Umgebung, HTTP-Verwaltung) | kein Aufwand | der Anlass bleibt; die Verwaltung braucht einen fremden HTTP-Client und das Token im Kopf des Aufrufs |
| B — nur Auswahl als Optionen (die neun Schlüssel der Kurzhilfe) | klein | „alles“ ist verlangt; zwei Klassen von Einstellungen erklären sich schlecht |
| C — Fremdbibliothek (`cobra`/`pflag`) | Hilfe und Vervollständigung fertig | Abhängigkeit und Lieferkette für ein Programm, das seine Hilfe und seine Meldungen selbst festlegt (Wortlaut ist Vertrag); `SPEC-138` verlangt nur die Standardbibliothek |
| D — Konfigurationsdatei statt Optionen | wenig Tipparbeit | eine dritte Quelle neben Option und Umgebung, eigene Syntax, eigene Randformen; vom Owner nicht verlangt |
| **E — Optionen und Kommandos aus einer Tabelle, Eigenbau-Parser, Client im Paket `cli` (gewählt)** | eine Quelle gegen Drift; die Prüfung der Werte bleibt unverändert; keine neue Abhängigkeit; Admin-Menge fängt jeder neue Endpunkt | der Parser ist eigener Code mit eigenen Randformen (Raster in `SPEC-325`); das Paket `cli` wächst um einen HTTP-Client |

Parser im Einzelnen:

| Option | Pro | Contra |
|---|---|---|
| `flag` je Kommando | bekannt, ohne Code | nimmt `-name` und `--name` gleich, nimmt Wiederholung still an (letzter gewinnt), gibt Text auf eigene Art aus, kennt kein „gesetzt oder nicht“ ohne Umweg; die Bytegleichheit der Ablehnung (`SPEC-138` Nr. 4) wäre Nacharbeit gegen die Bibliothek |
| **Eigenbau über der Tabelle (gewählt)** | genau die Regeln des Vertrags (eine Schreibweise, Wiederholung abgewiesen, Wert nie in der Meldung); gleiche Tabelle für Hilfe und `config` | eigene Tests für Randformen |

Ort des Admin-Clients: im Paket `cli` (gewählt) gegen ein neues Paket unter `src/adapters/driving/`: ein neues Paket müsste die Tabelle der Optionen und Kommandos an `cli` übergeben, denn `a-check` kennt keine Kante zwischen Driving Adaptern; es brächte zwei Typen für dieselbe Tabelle.

## Konsequenzen

- Positiv: jede Einstellung und jeder Verwaltungsvorgang ist auch ohne Umgebung und ohne HTTP-Client erreichbar; `config` zeigt, woher ein Wert kommt.
- Positiv: die Prüfung der Werte, die Fehlercodes und die Schlüssel ändern sich nicht; `make katalog-check` bleibt unverändert und fängt die neuen Kommandos (Konstanten in `cli.go`, Zeilen im Handbuch).
- Negativ: Optionen stehen in der Prozessliste und der Shell-History; sie tragen keine Geheimnisse (Regel 3), wohl aber Adressen und Pfade. Akzeptiert: dieselben Werte stehen in `docker inspect` bei der Umgebung.
- Negativ: `SPEC-138` ändert sich in fünf Stellen (Menge der Kommandos, Auswahl in der Hilfe, Ablehnung hinter einem Kommando, Konstanten, Raster). Die Folge-Umsetzung zieht sie im selben Commit nach; die Kurzhilfe in Arbeit bleibt bis dahin gültig.
- Negativ: das Paket `cli` liest nach dieser Entscheidung Dateien (Token, Vertrauensanker) und stdin, aber über austauschbare Quellen und nie die Umgebung (`SPEC-326`).
- Negativ: ein Client, der ein Token von der Platte liest, prüft dessen Rechte nicht (der Server prüft sie beim Erzeugen und Laden). Akzeptiertes Negativ: einmaliger, harmloser Blindfleck, Folge: ein weltlesbares Token fällt dem Client nicht auf.

## Vorschlag für das Lastenheft (Entwurf, nicht eingetragen)

Der Owner hat den Umfang ausdrücklich verlangt. Das Lastenheft ist seit 2026-12-02 `Accepted` (Version 1.0.0) und kennt weder Kommandozeile noch Umgebung; ein Client der Verwaltung und die Schalter sind ein **neuer Anforderungsumfang**, keine Tatsachenberichtigung. Nach `Accepted` ist das ein **Change Request** (`spec/lastenheft.md` §Historie): Versionssprung auf `1.3.0` (`1.1.0` und `1.2.0` tragen die Change Requests zu `LH-FA-17`) und Verweis auf den Change Request. Dieser Text steht hier und wird **erst nach der Freigabe des Change Requests durch den Owner** ins Lastenheft eingetragen:

> **LH-FA-19 — Bedienung per Kommandozeile (Muss)**
>
> **Beschreibung:** Jede Einstellung des Betriebs und jeder Verwaltungsvorgang aus `LH-FA-13` ist auch über Kommandos und Optionen des Programms ausführbar. Geheimnisse stehen nie als Wert in der Kommandozeile.
>
> **Akzeptanzkriterien:**
> - **Happy Path:** Given ein Nutzer ohne gesetzte Umgebungsvariablen, when er das Programm mit Kommando und Optionen aufruft, then startet der Dienst mit diesen Einstellungen, und when er Sessions, Workspaces, Snapshots und Imports über Kommandos abfragt oder ändert, then erhält er dieselben Ergebnisse wie über die Verwaltungsschnittstelle.
> - **Boundary:** Given dieselbe Einstellung als Option und als Umgebungsvariable, when der Dienst startet, then gilt die Option.
> - **Negative:** Given eine unbekannte Option oder ein Geheimnis als Wert einer Option, when das Programm aufgerufen wird, then weist es den Aufruf ab, ohne den Wert auszugeben und ohne Zustand zu verändern.
>
> **Out-of-Scope:** Interaktive Eingabe, Shell-Vervollständigung, Konfigurationsdatei, Laufzeit-Modusumschaltung (`LH-FA-13`).
>
> Historie: `1.3.0` · 2026-12-03 · Change Request nach Accepted, Entscheidung des fachlichen Owners: neue Anforderung `LH-FA-19`; der Anforderungsumfang ist damit größer als zuvor; Status bleibt `Accepted`; Verweis: dieser Change Request (Kennung vergibt der Owner).

**Entschieden vom Owner** (Wortlaut 2026-12-03: „alles muss auch mit commands und optionen gehen“): „alles“ heißt alle 17 Endpunkte hinter Token **und** `GET /healthz` (18 Kommandos); die zerstörenden Vorgänge (`session delete`, `workspace delete`, `workspace reset`, `snapshot restore`) laufen nur mit `--yes`, ohne Rückfrage am Terminal.

**Offene Frage an den Owner** (die Slices der Verwaltung warten auf sie): Gibt der Owner den Change Request `LH-FA-19` frei (**Muss**, Empfehlung; alternativ **Soll**, oder kein Change Request und die Kommandos nur als Spezifikation unter `LH-FA-13`)?

Die Slices für `start`, Modus-Kommandos und `config` brauchen die Antwort nicht (Spezifikation, kein Lastenheft-Umfang).

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| Test in `src/bootstrap` | Tabelle der Optionen = Schlüssel der Konfiguration = Handbuch-Zeilen = Hilfe; Routen des Servers = Kommandos des Clients | `make test` |
| `make katalog-check` | jede Konstante `^[a-z]+$` in `cli.go` hat eine Zeile `Kommandos` im Handbuch | `make katalog-check` |
| `make handbuch-check` | Beispiele des Handbuchs gegen das gebaute Binary | `make handbuch-check` |

## Re-Evaluierungs-Trigger

Ein Schlüssel, dessen Wert ein Geheimnis ist (Regel 3 wird dann Tabelle statt Vorschrift); eine zweite Version der Admin-API; der Wunsch nach Vervollständigung der Shell oder einer Konfigurationsdatei.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-03 | Proposed | Wortlaut des Owners (Kontext); Umfang und `--yes` entschieden; Change Request `LH-FA-19` (Lastenheft 1.3.0) wartet auf die Freigabe des Owners |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
