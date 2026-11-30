# Review-Report: slice-redaction-restformen — 2026-11-30

**Review-Art:** Code — geprüft gegen Plan, Spezifikation, Lastenheft und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `git diff a30ce400..31c73701` ohne die zwei Merges von `main` (Zweig `slice-redaction-restformen`; eigene Commits `79b8b414`, `31c73701`). Die Konfliktauflösungen der Merges `65a5ae8a`, `a8a1a474` sind gegengelesen.

**Skill:** `.harness/skills/reviewer.md` @ `31c73701` ·
**Modell:** claude-sonnet-5-5 · **Datum:** 2026-11-30

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis)*. Dieser Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als Tag und Pfad in Inline-Code statt als Link. Ein `pfad`-Feld
> auf den geprüften Gegenstand ist davon nicht betroffen.

**Eingangs-Kontext:**

- Plan `slice-redaction-restformen` (§1, §3 mit Tabelle, Orakel, Mutationen, Negativen, §6)
- `SPEC-115` Nr. 2, 3, 4, 8, *Ungeprüft*; `SPEC-118` Nr. 8, 13; `SPEC-136` *Ungeprüft*; `LH-FA-14.a`
- `LH-QA-04`, `LH-FA-14` samt Out-of-Scope; keine ADR
- `AGENTS.md` (Hard Rules); frühere Befunde `2026-11-30-slice-redaction-header-query-review` (F-1, F-7)

**Läufe dieses Reviews:** Container aus `odata-recorder:deps`, ohne Netz, ohne Mount, 4 GiB, 4 CPU, unter der Sperre des Hosts. Binaries mit `go build -trimpath` aus `31c73701` und aus `a30ce400` (nicht die Stufe `build` des `Dockerfile`). Mutationen allein in Wegwerfkopien im Container, Nullprobe grün. `make docs-check` nach dem Schreiben. `make gates`, `make lint`, `make test-race` und `make gegenproben` sind nicht gefahren. Nr. 36 der offenen Entscheidungen (`%20` und `+` im Namen in Headern) ist bewusst offen und hier kein Befund.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Im Fragment bleiben gelistete Werte auch in Formen im Klartext, die keine Liste der Reste nennt: `#!/seite/access_token=`, `#!//access_token=`, `#!/!access_token=` und `#seite/access_token=` stehen am Binary im Datenverzeichnis und kommen beim Abspielen zurück. Lastenheft, `LH-FA-14.a`, *Ungeprüft* von `SPEC-115` und das Handbuch zählen allein `#//`, `#!!`, `#/!`, `#/pfad/` und `#%2F` auf; die zwei Formen mit `#!//` und `#!/!` hält der Test der Grenzen als stehenbleibend fest. Wer mit Hashbang-Routing (`#!/seite/…`) arbeitet, findet seine Form weder unter den ersetzten noch unter den genannten bleibenden; die Zeile 19 des Plans misst die ungefangene Klasse an der Aufzählung. Der Code folgt `SPEC-115` Nr. 8 a. Die allgemeine Zeile des Lastenhefts zu Namen, die keine Regel nennt, lässt sich auch auf diese Formen lesen; offen ist, was als Grenze genannt und vom Owner bestätigt ist. | `LH-QA-04`, `AGENTS.md` §3.15 | `docs/user/benutzerhandbuch.md` · „in den Formen `#//access_token=…`, `#!!access_token=…`“; `spec/spezifikation.md` · „Zum Fragment-Routing (Nr. 8 a) `#//name=`“ | ja — Aufnahme mit den vier Formen und Suche im Datenverzeichnis | Aufzählung der bleibenden Formen schmaler als die ungefangene Klasse |
| F-2 | LOW | `SPEC-115` Nr. 2 widerspricht sich: Ein Nicht-Token-Name „wird nur nach seiner ASCII-Schreibweise mit `Namen` verglichen“, der Unterpunkt darunter lässt für denselben Vergleich die Leerzeichen und Tabulatoren am Ende weg, und ein Name mit solchem Ende ist kein Token. Verhalten und Tests folgen dem Unterpunkt; der Diff zieht an derselben Stelle den *Stand*-Satz nach und lässt den Satz stehen. Der offene Punkt §6 Nr. 5 trifft zu und ist weiter ohne Ausgang. | `AGENTS.md` §3.9 | `spec/spezifikation.md` · „wird nur nach seiner ASCII-Schreibweise mit `Namen` verglichen und nie mit einem anderen Namen zusammengeführt“ | nein | Neue Regel lässt den allgemeinen Satz daneben unberichtigt |
| F-3 | INFO | Der Satz, eine Kopfzeile mit Leerzeichen erreiche den Client weder beim Aufzeichnen noch beim Abspielen, trifft am Binary zu (siehe Probe, auch für einen Bestand aus `a30ce400`). Kein Test im Repo hält ihn; er ruht auf dem Verhalten von `net/http`, das `SPEC-136` *Ungeprüft* nennt. | `AGENTS.md` §3.15 | `docs/user/benutzerhandbuch.md` · „eine solche Kopfzeile erhält dein Client weder beim Aufzeichnen noch beim Abspielen“ | ja — Probe | Aussage des Handbuchs ohne Fänger |
| F-4 | INFO | Zu `Content-Encoding` mit Leerzeichen sagt das Handbuch „entpackt er nicht“ und nennt die Folge nicht. Gemessen mit `gzip` bei `application/json` (Stufe 9) und `text/plain` (Stufe 9 und 0): der Body wird nicht gespeichert, das Abspielen ist `ODR-E5008`; kein Wert steht im Datenverzeichnis, auch nicht komprimiert. | `LH-RB-04` | `docs/user/benutzerhandbuch.md` · „nach einem so geschriebenen `Content-Encoding` entpackt er nicht“ | ja — Probe | Folge im Betrieb nicht genannt |

## Probe am gebauten Binary

Roher TCP-Upstream, Dienst im selben Container; Modus `record`, danach Session beendet, Import, Workspace, Modus `replay` mit `REPLAY_REDACTED_BODIES=true`; `REDACT_HEADERS=X-Extra`, `MATCH_VARY_HEADERS=Referer`. Danach Suche in allen Dateien unter `DATA_DIR` (auch in darin liegenden `gzip`-Strömen), in den Antworten beim Client und in der Ausgabe des Prozesses.

| Weg | `31c73701` | `a30ce400` |
|---|---|---|
| Antwort-Header mit Leerzeichen vor dem `:` (14 Kopfzeilen: Default-Namen, `X-Extra`, `Location`, `Link`, `Refresh`, `OData-EntityId`, `REFERER`, `Content-Location`, `X-Original-Url`, `OData-Location`; mit `#!/;`, `#/%61…`) | kein Wert in `DATA_DIR` | alle in `DATA_DIR` |
| Fragment `#/`, `#!`, `#!/` in JSON (roh, `\/`, in der Form `\` + `u0023`/`0021`/`002F`), `#!/?`, `#!/$filter=x;`, `?x=1#!`, hinter Benutzerangabe; `$value` | kein Wert | im Klartext (außer `#!/?` und hinter `;`) |
| `Referer` und POST-Body der Anfrage mit `#!/` | kein Wert; gleicher und anderer Wert treffen (200), `Referer` mit `#//` und anderem Wert ist `ODR-E5001` | im Klartext |
| `#//`, `#!//`, `#!/seite/`, `#seite/`, `#!/!`, `#\`, `%3D` hinter `#!/` | im Klartext (F-1; `%3D` ist ein kodiertes Trennzeichen, bestätigt) | im Klartext |
| Header mit Leerzeichen beim Client: `record` und `replay`, GET, HEAD (nur `record`), HTTP/1.0 | keine davon in der Antwort | keine |
| Bestand aus `a30ce400`, abgespielt mit `31c73701` | keine der Kopfzeilen mit Leerzeichen beim Client; Anfragen mit `Referer` oder Body der Fragment-Form finden nicht (`ODR-E5001`), wie das Handbuch sagt; der Antwort-Body kommt mit dem Klartext des Bestands | — |
| `Content-Type` mit Leerzeichen; `Content-Encoding` mit Leerzeichen | Body nicht gespeichert, `ODR-E5008` (F-4) | ebenso |
| Tabulator vor dem `:` in der Antwort | 502 `ODR-E4001` | ebenso |
| Anfrage eines Clients mit `Referer :` oder `Cookie :` | Klartext-400 von `net/http` | ebenso |
| Ausgabe des Prozesses | kein Wert | kein Wert |

Der Import lief (201) über der Session mit `$metadata` allein; Entities aus Antworten mit den neuen Formen hat die Probe nicht importiert (den Weg führt der Rundlauf-Test). `hybrid`, `mock` und TLS sind nicht gemessen.

## Eigene Mutationen

Auswahl der Läufe: Tests zu Fragment, Leerzeichen, Inhaltstyp, `RedigiereHeader`, Schlüssel und Rundlauf aus `hexagon/model`, `services/record` und `tests/integration`.

| Nr. | Mutation | Ergebnis |
|---|---|---|
| A | erst `/`, dann `!` entfernen | rot: 5 Tests der Fragment-Regel, `TestSchluesselFragmentRouting`, `TestKopfnameMitLeerzeichenAmEnde`, `TestRundlaufGeschwaerzterNextLink` |
| B | jede Folge von `!` entfernen | rot: `…Grenzen`, `…EigenerName` |
| C | Regel auch hinter `&` nach einem `#` | rot: `…Grenzen` |
| D | Regel nicht hinter einem früheren `?` | rot: `TestURLRegelFragmentRouting`, `…Grenzen` |
| E | Regel allein im Profil *einzeln* | rot: u. a. `TestRedigiereBodyURLFragmentRouting`, Rundlauf |
| F | erst Leerzeichen, dann Tabulatoren je einmal kürzen | rot: `TestRedigiereHeaderLeerzeichenAmEnde`, `…URLHeader` |
| G | unter gekürztem Namen allein den ersten Wert eines URL-Headers lesen | rot: `TestRedigiereHeaderLeerzeichenURLHeader` |
| I | Rest ohne Dekodierung vergleichen | rot: `TestURLRegelFragmentRouting`, `…Laenge`, Body-Test |
| J | Zuschlag der Sammelgrenze nur auf die Länge der Ausnahme | rot: `…Laenge`, Body-Test |
| K | gelisteten Header zusätzlich unter dem gekürzten Namen führen | rot: drei Tests `TestRedigiereHeaderLeerzeichen…` |

Keine Mutation blieb grün.

## Weitere Prüfpunkte

- **Orakel:** `urlOrakelFragment` zählt die drei Anfänge mit `strings.CutPrefix` auf und vergleicht über `urlOrakelTrifft` (`url.PathUnescape`, eigene Kleinschreibung); kein Aufruf von Code des Lesers. Es entspricht dem Absatz *Orakel der Fragment-Regel* im Plan.
- **Match-Key und Wiederholbarkeit:** Anfrage-Seite am Binary gleich in `record` und `replay`; die zweite Anwendung führen der Generator (zwei Parameter-Mengen) und `TestRedigiereHeaderLeerzeichenZweiEintraege`. Port, Dienst und Format des Keys sind unberührt.
- **Angepasster Bestandstest:** `TestRedigiereHeaderURLHeader` führt `Location ` jetzt mit dem erwarteten Ergebnis statt unter den nicht untersuchten Namen; keine Lockerung.
- **Merges:** In der Spezifikation stehen beide Zeilen der Änderungs-Tabelle; die offenen Entscheidungen weichen von `main` allein in der Zeile 37 (Stand aus `a30ce400`, Teil (b) erledigt) und im Zeilenende ab; im Plan sind die Links auf `done/` nachgezogen; keine Konfliktmarken.
- **Import:** Der Import liest den gespeicherten, geschwärzten Bestand; `RedigiereHeader` rufen allein der Record-Dienst und die Bildung des Match-Keys.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model` (Produktcode: `redaction.go`, `redaktor_url.go`; Kommentare, Grenze, Schichten, keine Unterdrückung) | geprüft, ohne Befund |
| `src/hexagon/model` (Tests, Orakel, Zählprüfungen) | geprüft, ohne Befund |
| `src/hexagon/services/record` (`kopfname_test.go`) | geprüft, ohne Befund |
| `tests/integration` (`kopfname_test.go`, `link_test.go`) | geprüft, ohne Befund |
| `spec/spezifikation.md` (*Stand*-Sätze, *Ungeprüft*, Änderungs-Tabelle, genannte Testnamen) | geprüft, ohne Befund außer F-1 und F-2 |
| `docs/user/benutzerhandbuch.md` | geprüft, ohne Befund außer F-1, F-3 und F-4 |
| `docs/plan/planning` (Plan, offene Entscheidungen, Merge-Auflösung) | geprüft, ohne Befund außer F-1 (Zeile 19) |
| `src/adapters`, `src/bootstrap`, `tests/e2e`, Gate-Kette | im Diff unberührt |
| Commit-Messages (`LH-*`, keine Struktur-Kennung) | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 1 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Aufzählung der bleibenden Formen schmaler als die ungefangene Klasse · neue Regel lässt den allgemeinen Satz daneben unberichtigt · Aussage des Handbuchs ohne Fänger · Folge im Betrieb nicht genannt.

## Verdikt

**Merge-blockierend:** ja, allein wegen F-1 (MEDIUM). Am Verhalten des Binary ist ohne Befund: Auf keinem geprüften Weg liegt ein gelisteter Wert in den zwei Formen des Slice noch im Datenverzeichnis. F-1 betrifft, welche bleibenden Formen genannt und bestätigt sind.

**Übergabe:** F-1 an Implementer (Wortlaut) und Planner (Frage an den Owner, ob die genannten Formen unter die bestätigte Grenze fallen), F-2 an den Architect (§6 Nr. 5). Die Finding-Klassen gehen in die Closure-Notiz des Slice (§7). Der Report ersetzt keine Verifikation.
