# Benutzerhandbuch OData Recorder

Software-Version: dev
Gültigkeitsbereich: das Binary, das `make build` erzeugt
Stand: 2026-12-03

## Einleitung

Dieses Handbuch richtet sich an Anwendungsentwickler und die Testautomatisierung (QA), die den OData Recorder aufrufen, und an das Plattform- und CI-Team, das ihn baut.

Voraussetzungen: ein Linux-Rechner mit Docker und GNU `make`.

## Bauen

Aufgabe: das Binary aus dem Quellstand bauen.

Voraussetzung: Docker und GNU `make` sind installiert, und das aktuelle Verzeichnis ist die Wurzel des Repos.

Vorgehen:

1. Rufe `make build` auf.
2. Setze die Software-Version mit der Variable `VERSION`, zum Beispiel mit `make build VERSION=1.2.3`. Ohne Angabe ist die Version `dev`.

Ergebnis: Das Image `odata-recorder:build` enthält das Binary unter `/out/odata-recorder`.

## Aufruf und Version

Aufgabe: das Binary aufrufen, die Kurzhilfe lesen und die Software-Version lesen.

Das Binary läuft im Image. Der Aufruf lautet `docker run --rm odata-recorder:build /out/odata-recorder`, danach steht das Kommando.

Ohne Argument zeigt das Binary die Kurzhilfe; dasselbe zeigen das Kommando `help` und die Schalter `--help` und `-h`. Die Kurzhilfe beginnt mit der Zeile der Software-Version, nennt die Kommandos und eine Auswahl der Einstellungen mit ihren Standardwerten und verweist für alle Einstellungen auf dieses Handbuch. Die Einstellungen sind Umgebungsvariablen; für Adresse und Port gibt es keine Option. Das Kommando `version` gibt allein die Zeile der Software-Version aus.

Das erste Beispiel ruft das Binary ohne Argument auf, das zweite mit dem Kommando `version`. Beide zeigen die Standardausgabe, die Fehlerausgabe und den Ausgangswert.

Datei: [beispiele/aufruf-ohne-argument.txt](beispiele/aufruf-ohne-argument.txt)
```
$ docker run --rm odata-recorder:build /out/odata-recorder
--- Standardausgabe
odata-recorder dev

Aufruf: odata-recorder [Kommando]

Kommandos:
  start    Startet den Dienst mit den Einstellungen aus den Umgebungsvariablen.
  version  Gibt die Software-Version aus.
  help     Zeigt diese Hilfe; ebenso --help und -h.
Ohne Argument zeigt der Aufruf diese Hilfe. Hinter einem Kommando steht kein weiteres Argument.

Einstellungen (Umgebungsvariablen, Auswahl):
Es gibt keine Optionen für Adresse oder Port; sie kommen aus diesen Variablen.
  MODE                   Betriebsart: record, replay, mock oder hybrid. Standard: mock
  UPSTREAM_URL           URL des Upstreams; Pflicht in record.
  LISTEN                 Adresse und Port des OData-Listeners. Standard: 127.0.0.1:8080
  ADMIN_LISTEN           Adresse und Port der Verwaltungsschnittstelle. Standard: 127.0.0.1:8081
  ADMIN_TLS_CERT         PEM-Datei mit dem Zertifikat der Verwaltungsschnittstelle.
  ADMIN_TLS_KEY          PEM-Datei mit dem privaten Schlüssel dazu.
  ADMIN_ALLOW_PLAINTEXT  Erlaubt ADMIN_LISTEN außerhalb von Loopback ohne TLS. Standard: false
  DATA_DIR               Verzeichnis der Daten. Standard: data
  PUBLIC_BASE_URL        Öffentliche Basis der Links; Pflicht in mock und hybrid bei einem LISTEN außerhalb von Loopback.

Beispiel: LISTEN=127.0.0.1:9000 odata-recorder start
Alle Einstellungen: docs/user/benutzerhandbuch.md
--- Fehlerausgabe
--- Ausgangswert
0
```

Datei: [beispiele/aufruf-version.txt](beispiele/aufruf-version.txt)
```
$ docker run --rm odata-recorder:build /out/odata-recorder version
--- Standardausgabe
odata-recorder dev
--- Fehlerausgabe
--- Ausgangswert
0
```

## Container-Image

Aufgabe: den Dienst als Container aus dem Laufzeit-Image betreiben.

Voraussetzung: Docker und GNU `make` sind installiert, und das aktuelle Verzeichnis ist die Wurzel des Repos.

Vorgehen:

1. Rufe `make image` auf, für eine Software-Version zum Beispiel `make image VERSION=1.2.3`. Ohne Angabe ist die Version `dev`.
2. Starte einen Container mit einem Volume an `/data`: `docker run -d --name recorder -v odata-daten:/data -e MODE=record -e UPSTREAM_URL=http://upstream.example/odata odata-recorder:image`.
3. Beende ihn mit `docker stop recorder` und starte ihn mit `docker start recorder` wieder.

Ergebnis: Das Image `odata-recorder:image` enthält das Programm unter `/odata-recorder`. Ohne Argument führt der Container das Kommando `start` aus; ein anderes Kommando steht hinter dem Image, zum Beispiel `docker run --rm odata-recorder:image version`. Das Image hat keine Shell und kein Werkzeug zur Diagnose.

Datenverzeichnis: Das Image setzt `DATA_DIR=/data`. Dort liegen die Datenbank, die Blobs, die Token-Datei `admin.token` und das Audit-Log. Hänge an `/data` ein Volume oder ein Verzeichnis ein: Ein leeres Verzeichnis ist ein gültiger Start, ein vorhandener Bestand wird übernommen. Ohne eingehängtes Volume liegen die Daten im Container; sie überstehen Stopp und Start desselben Containers und enden mit seinem Entfernen.

Netz: Ohne Angabe von `LISTEN` und `ADMIN_LISTEN` nimmt der Dienst Anfragen allein auf der Schleife des Containers an; ein veröffentlichter Port antwortet dann nicht.

- Für Anfragen von außen setze `LISTEN=0.0.0.0:8080` und veröffentliche den Port, zum Beispiel mit `-p 127.0.0.1:8080:8080`. In den Modi `mock` und `hybrid` verlangt der Start dann zusätzlich `PUBLIC_BASE_URL`.
- Für die Admin-Schnittstelle von außen setze `ADMIN_LISTEN` und dazu `ADMIN_TLS_CERT` und `ADMIN_TLS_KEY` oder `ADMIN_ALLOW_PLAINTEXT=true` (Kapitel `TLS`).
- Das Token der Admin-Schnittstelle liest du aus dem Container mit `docker cp recorder:/data/admin.token .`.

Rechte: Der Dienst läuft im Container als Nutzer und Gruppe `65532`, nie als Root. Ein neues, leeres benanntes Volume erhält beim ersten Einhängen den Eigentümer von `/data`. Ein eingehängtes Verzeichnis des Rechners muss für `65532` beschreibbar sein, sonst endet der Start mit dem Ausgangswert 1. Zertifikats- und Schlüsseldateien, die du einhängst, müssen für `65532` lesbar sein, ebenso eine eigene Token-Datei.

Stopp: Der Dienst erhält beim Stopp `SIGTERM`, beendet sich geordnet und endet mit dem Ausgangswert 0. Docker wartet ohne Angabe 10 Sekunden und beendet den Container danach erzwungen; `SHUTDOWN_TIMEOUT` beträgt ohne Angabe ebenfalls 10 Sekunden. Sollen laufende Austausche abgewartet werden, setze die Wartezeit höher, zum Beispiel mit `docker stop -t 30 recorder`. Nach einem erzwungenen Ende setzt der nächste Start offene Sessions auf `incomplete`.

Die [Compose-Konfiguration](../../compose.yaml) nutzt das lokal mit `make image` gebaute Image. Setze `UPSTREAM_URL` auf den OData-Dienst und starte mit `docker compose up -d`. Der Recorder lauscht am Host auf `127.0.0.1:8080`, speichert unter `/data` in einem benannten Volume und ist auf vier CPUs und 4 GiB Arbeitsspeicher begrenzt. Das RAM-Limit schließt zusätzlichen Swap aus.

Das Image selbst deklariert weder ein Volume noch einen Port und keine Prüfung des Zustands.

Bezug des veröffentlichten Image: Zu jeder Version gibt es ein Image auf `ghcr.io/pt9912/odata-recorder` und auf `docker.io/pt9912/odata-recorder`, jeweils für die Plattformen `linux/amd64` und `linux/arm64`; Docker wählt die Plattform des Rechners. Das Tag `latest` zeigt allein auf eine stabile Version. Wer das Image in einer Pipeline nutzt, pinnt den Digest des Index, den der Text des Release nennt, statt eines Tags.

Homebrew: Für eine stabile Version gibt es ein Paket im Tap `pt9912/odata-recorder`; installiere es mit `brew install pt9912/odata-recorder/odata-recorder`. Wer den Tap zuerst mit `brew tap pt9912/odata-recorder` einbindet und die Formel mit dem Kurznamen installiert, gibt ihn vorher mit `brew trust pt9912/odata-recorder` frei; sonst lehnt Homebrew die Formel ab (`untrusted tap`). Es liefert das Programm für Linux und macOS, je `amd64` und `arm64`. Das Programm auf macOS ist nicht geprüft.

## Kommandos

Dieser Abschnitt führt die Kommandos des Binary.

| Kommando | Bedeutung |
|---|---|
| `start` | Startet den Dienst mit den Einstellungen aus den Umgebungsvariablen. |
| `version` | Gibt die Software-Version aus. |
| `help` | Zeigt die Kurzhilfe; ebenso die Schalter `--help` und `-h`. |

## Einstellungen

Dieser Abschnitt führt die Einstellungen, die der Dienst aus den Umgebungsvariablen liest. Jeder Schlüssel ist der Name einer Variablen.

| Schlüssel | Bedeutung |
|---|---|
| `MODE` | Betriebsart des Dienstes: `record` nimmt Austausche mit dem Upstream auf, `replay` spielt aufgezeichnete Austausche ab. `mock` beantwortet Anfragen allein aus dem Bestand, ohne Upstream. `hybrid` beantwortet Anfragen zuerst aus dem Bestand wie `mock` und wendet sich nur dann an die aufgezeichneten Austausche oder an den Upstream, wenn der Mock mit einem freigegebenen Fehlercode scheitert; die vier Schlüssel `HYBRID_FALLBACK`, `HYBRID_REPLAY_FALLBACK`, `FALLBACK_ALLOW_HOSTS` und `FALLBACK_WRITE_ALLOW` gehören zu ihm (Abschnitt `Modus hybrid`). Ohne Angabe gilt `mock`. |
| `LISTEN` | Host und Port, an dem der Dienst Anfragen annimmt, in der Form `host:port`. Ohne Angabe gilt `127.0.0.1:8080`. |
| `LISTEN_TLS_CERT` | Pfad einer PEM-Datei mit dem Zertifikat des Dienstes; zuerst steht das Zertifikat des Dienstes, danach stehen die Zwischenzertifikate. Mit `LISTEN_TLS_CERT` und `LISTEN_TLS_KEY` nimmt der Dienst Anfragen über HTTPS an; beide oder keiner (Abschnitt `TLS`). Ohne Angabe nimmt der Dienst Anfragen über HTTP an. |
| `LISTEN_TLS_KEY` | Pfad einer PEM-Datei mit dem privaten Schlüssel zum Zertifikat. Beide Pfade dürfen auf dieselbe Datei zeigen. Ohne Angabe nimmt der Dienst Anfragen über HTTP an. |
| `DATA_DIR` | Verzeichnis, in dem der Dienst seine Daten ablegt, absolut oder relativ zum Arbeitsverzeichnis. Ohne Angabe gilt `data`. |
| `SERVICE_ID` | Kennung des einzigen Services, 1 bis 64 Zeichen aus Buchstaben, Ziffern, `.`, `_` und `-`. Ohne Angabe gilt `default`. |
| `SERVICE_ROOT_PATH` | Pfad, unter dem der einzige Service Anfragen annimmt: `/` oder Segmente wie `/a/b` ohne abschließenden Schrägstrich. Ohne Angabe gilt `/`. |
| `UPSTREAM_URL` | URL des Upstreams, absolut mit `http` oder `https`, ohne Zugangsdaten, Query und Fragment. Der Modus `record` verlangt sie, ebenso der Modus `hybrid` bei `HYBRID_FALLBACK=enabled`; im Modus `hybrid` ist sie das Ziel des Upstream-Fallbacks. |
| `SERVICE_ODATA_VERSION` | OData-Version des einzigen Services: `4.0` oder `2.0`, genau in dieser Schreibweise. Ohne Angabe gilt `4.0`. Der Modus `hybrid` startet nicht mit einem Service der Version `2.0`. |
| `SERVICE_QUERY_PLUS` | Wie der Modus `mock` ein `+` im Wert einer Option der Abfrage an einem Service der Version `2.0` liest: `space` als Leerzeichen oder `literal` als `+`, genau in dieser Schreibweise. Ohne Angabe gilt `space` (Abschnitt `Pluszeichen in der Abfrage`). An einem Service der Version `4.0`, auch ohne Angabe der Version, verhindert ein gesetzter Wert den Start. |
| `SERVICE_PAGE_SIZE` | Seitengröße eines Services der Version `2.0`. Erlaubt sind `1` bis `1000` aus ASCII-Ziffern ohne führende Null, die Vorgabe ist `1000`. An einem Service der Version `4.0`, auch bei fehlender Versionsangabe, verhindert ein gesetzter Wert den Start. Im Modus `mock` bestimmt sie die Seitengröße einer Collection, soweit die Anfrage kein `customPageSize` nennt. |
| `SERVICE_DATETIME_FORMAT` | Ausgabe von `Edm.DateTimeOffset` im V2-Mock. Erlaubt sind `sap` und `iso8601` in genau dieser Schreibweise. Ohne Angabe gilt `sap`. Ein fremder Wert oder eine gesetzte Zeitform für Version `4.0` verhindert den Start mit `ODR-E2001`. |
| `SERVICES_FILE` | Pfad einer JSON-Datei, die mehrere Services beschreibt, ein Objekt je Service mit den Feldern `id`, `service_root`, `upstream_url`, `odata_version`, `query_plus`, `page_size` und `datetime_format`. Für `odata_version` und `query_plus` gelten die jeweiligen Einzelschlüssel. `page_size` ist eine Zeichenkette nach den Regeln von `SERVICE_PAGE_SIZE`, etwa `"250"`. `null` und ein leeres Feld verwenden die Vorgabe. Für `datetime_format` gelten die Werte von `SERVICE_DATETIME_FORMAT`. `null` und ein leeres Feld gelten als ungesetzt. Zugleich gesetzte `SERVICE_ID`, `SERVICE_ROOT_PATH`, `UPSTREAM_URL`, `SERVICE_ODATA_VERSION`, `SERVICE_QUERY_PLUS`, `SERVICE_PAGE_SIZE` oder `SERVICE_DATETIME_FORMAT` verhindern den Start. |
| `REPLAY_STRATEGY` | Strategie, mit der das Abspielen wiederholte gleiche Anfragen beantwortet: `sequential`, `strict`, `first` oder `last`. Eine Replay-Session behält die Strategie, mit der sie unter `sequential` oder `strict` begann (Abschnitt `Aufzeichnen und Wiedergeben`). Ohne Angabe gilt `sequential`. |
| `REPLAY_ASSIGNMENT` | Wie eine Anfrage einem Workspace und einem Replay zugeordnet wird: `explicit` oder `ordered`. Beide Werte verlangen im Modus `replay` die drei Header der Zuordnung (Abschnitt `Aufzeichnen und Wiedergeben`). Ohne Angabe gilt `explicit`. |
| `REPLAY_REDACTED_BODIES` | Wahrheitswert `true` oder `false`: ob das Abspielen auch Austausche liefert, deren Antwort-Body geschwärzt ist. Ohne Angabe gilt `false`. |
| `MATCH_VARY_HEADERS` | Header-Namen, die in den Match-Key eingehen, durch Komma getrennt; `none` steht für keinen Header. Ohne Angabe gilt `Accept, OData-Version, Content-Type, If-Match, Prefer, X-HTTP-Method, X-HTTP-Method-Override, X-Method-Override`. Eine gesetzte Liste ersetzt diese Vorgabe (Abschnitt `Schreibzugriffe aufzeichnen und abspielen`). |
| `MATCH_INVALID_ENCODING` | Umgang mit einer ungültigen Kodierung der Anfrage beim Zuordnen: `literal` oder `reject`. Ohne Angabe gilt `literal`. |
| `MATCH_BODY_MODE` | Wie der Body einer Anfrage in den Match-Key eingeht: `bytes` oder `json-canonical`. Ohne Angabe gilt `bytes`. |
| `REDACT_HEADERS` | Zusätzliche Header-Namen, deren Werte der Dienst bei der Aufnahme schwärzt, durch Komma getrennt. Die Liste ergänzt die eingebaute Liste. |
| `REDACT_QUERY_PARAMS` | Zusätzliche Namen von Query-Parametern, deren Werte der Dienst schwärzt, durch Komma getrennt. Die Liste ergänzt die eingebaute Liste. Ein Name besteht aus den druckbaren ASCII-Zeichen ohne Leerzeichen und ohne `=`, `&`, `#`, `,` und `%`, also kein `%`, und enthält nicht die Folge `//` (ein einzelnes `/` ist erlaubt); ein Name mit einem anderen Zeichen oder mit `//` beendet den Start mit `ODR-E2001`. Die Namen gelten auch für Parameter in Adressen in Headern (Abschnitt `Geschwärzte Werte`). |
| `REDACT_JSON_PATHS` | Zusätzliche JSON-Pfade der Form `$..name`, deren Werte der Dienst schwärzt, durch Komma getrennt. Die Liste ergänzt die eingebaute Liste. |
| `MAX_CAPTURE_BODY` | Größte Länge eines Bodys, die der Dienst aufnimmt: eine Zahl, optional mit `B`, `KiB`, `MiB` oder `GiB`, von 1 Byte bis 1 GiB. Ohne Angabe gilt `8 MiB`. |
| `UPSTREAM_TIMEOUT` | Wartezeit bis zum Kopf der Antwort des Upstreams: eine Zahl mit der Einheit `ms`, `s`, `m`, `h` oder `d`. Ohne Angabe gilt `30s`. |
| `UPSTREAM_CA_FILE` | Pfad einer PEM-Datei mit Zertifikaten, denen der Dienst beim Upstream zusätzlich vertraut. |
| `UPSTREAM_TLS_VERIFY` | Wahrheitswert: ob der Dienst das Zertifikat des Upstreams prüft. Ohne Angabe gilt `true`; `false` verlangt `UPSTREAM_TLS_INSECURE_SKIP_VERIFY=true`. |
| `UPSTREAM_TLS_INSECURE_SKIP_VERIFY` | Wahrheitswert: `true` schaltet die Prüfung des Zertifikats des Upstreams ab. Ohne Angabe gilt `false`; `true` widerspricht `UPSTREAM_TLS_VERIFY=true`. |
| `SHUTDOWN_TIMEOUT` | Frist, die laufende Austausche beim Beenden bekommen: eine Dauer wie bei `UPSTREAM_TIMEOUT`. Ohne Angabe gilt `10s`. |
| `RETENTION_MAX_AGE` | Löschfrist für Sessions: eine Dauer wie bei `UPSTREAM_TIMEOUT`, `0` schaltet sie aus. Ohne Angabe gilt `0`. |
| `SQLITE_BUSY_TIMEOUT` | Wartezeit der Datenbank bei gleichzeitigem Zugriff: eine Dauer wie bei `UPSTREAM_TIMEOUT`, höchstens 2147483647 ms. Ohne Angabe gilt `5000ms`. |
| `VOLATILE_HEADERS` | Header-Namen, die der Vergleich der Antworten übergeht, durch Komma getrennt; `none` steht für keinen Header. Ohne Angabe gilt `Date, Server, Via, Age, X-Request-Id, X-Correlation-Id, Traceparent`. |
| `LINK_REWRITE` | Umschreiben absoluter Links; der Dienst nimmt nur `off` an, und `off` gilt ohne Angabe. |
| `STRICT_COVERAGE` | Wahrheitswert; wirkt in den Modi `mock` und `hybrid` auf Collection-Abfragen über einen nicht vollständigen Bestand (Abschnitt `Modus mock`). Ohne Angabe gilt `true`. |
| `ETAG_ENABLED` | Wahrheitswert; wirkt in den Modi `mock` und `hybrid` für Services der OData-Version 4.0: `true` schaltet die ETags der Entities und die Auswertung von `If-Match` und `If-None-Match` ein (Abschnitt `Modus mock`). Ohne Angabe gilt `false`. |
| `PUBLIC_BASE_URL` | Öffentliche Basis der Links, die der Dienst in den Modi `mock` und `hybrid` erzeugt: `http://` oder `https://`, Host, optional Port und Segmente, ohne abschließenden Schrägstrich, höchstens 2048 Bytes. Ohne Angabe leitet der Dienst sie aus `LISTEN` ab, wenn dessen Host `127.0.0.1`, `[::1]` oder `localhost` ist, mit dem Schema `https`, wenn `LISTEN_TLS_CERT` und `LISTEN_TLS_KEY` gesetzt sind, sonst mit `http`; bei jedem anderen Host verlangen beide Modi sie. Eine gesetzte Basis gleicht der Dienst nicht mit TLS ab: Setze sie auf die Adresse, die der Client sieht. |
| `HYBRID_FALLBACK` | Hauptschalter des Upstream-Fallbacks im Modus `hybrid`: `disabled` oder `enabled`, in dieser Schreibweise. Mit `enabled` verlangt die Prüfung mindestens einen Eintrag in `FALLBACK_ALLOW_HOSTS` und je Service eine `UPSTREAM_URL`. Ohne Angabe gilt `disabled`: dann geht keine Anfrage an den Upstream, auch wenn die übrigen Schlüssel gesetzt sind. |
| `HYBRID_REPLAY_FALLBACK` | Kategorien, für die im Modus `hybrid` der Replay-Fallback gilt, durch Komma getrennt: `unsupported` und `coverage_insufficient`, in dieser Schreibweise. Ein anderer Eintrag, auch ein leerer, verhindert den Start. Ohne Angabe ist die Liste leer. Eine Anfrage, die der Mock nicht beantwortet, erhält für die Kategorie dann die Antwort aus den aufgezeichneten Austauschen. |
| `FALLBACK_ALLOW_HOSTS` | Hosts, zu denen im Modus `hybrid` der Upstream-Fallback gehen darf, durch Komma getrennt: ein Name oder eine IPv6-Adresse in eckigen Klammern, optional mit `:` und Port, ohne Schema und Pfad. Ein ungültiger Eintrag, auch ein leerer, verhindert den Start. Ohne Angabe ist die Liste leer. Ein Eintrag gilt nur für den Host der `UPSTREAM_URL` des Services der Anfrage, mit dem Port, den die URL nennt oder ihr Schema voraussetzt. |
| `FALLBACK_WRITE_ALLOW` | Routen, für die im Modus `hybrid` ein schreibender Upstream-Fallback gilt, durch Komma getrennt: eine Methode (`POST`, `PUT`, `PATCH`, `DELETE` oder `MERGE`), ein Leerzeichen und ein Pfadmuster, das mit `/` beginnt, je Segment höchstens ein `*` trägt und am Ende `**` tragen darf. Ein ungültiger Eintrag, auch ein leerer, verhindert den Start. Ohne Angabe ist die Liste leer. Ein Eintrag gilt nur für eine Anfrage, deren Methode und Pfad er deckt, und nur zu einem Host, den `FALLBACK_ALLOW_HOSTS` freigibt. |
| `ADMIN_LISTEN` | Host und Port, an dem der Dienst die Admin-Schnittstelle annimmt, in der Form `host:port` wie bei `LISTEN`. Loopback sind allein die Hosts `127.0.0.1`, `[::1]` und `localhost`, genau in dieser Schreibweise; jeder andere Host verlangt `ADMIN_TLS_CERT` und `ADMIN_TLS_KEY` oder `ADMIN_ALLOW_PLAINTEXT=true` (Kapitel `TLS`). Ohne Angabe gilt `127.0.0.1:8081`. |
| `ADMIN_TOKEN_FILE` | Pfad der Datei mit dem Token der Admin-Schnittstelle, absolut oder relativ zum Arbeitsverzeichnis (Abschnitt `Admin-Schnittstelle`). Ohne Angabe gilt die Datei `admin.token` im Verzeichnis von `DATA_DIR`. |
| `ADMIN_TLS_CERT` | Pfad einer PEM-Datei mit dem Zertifikat der Admin-Schnittstelle; zuerst steht ihr Zertifikat, danach stehen die Zwischenzertifikate. Mit `ADMIN_TLS_CERT` und `ADMIN_TLS_KEY` nimmt die Admin-Schnittstelle Anfragen über HTTPS an; setze beide oder keinen (Kapitel `TLS`). Ohne Angabe nimmt sie Anfragen über HTTP an. |
| `ADMIN_TLS_KEY` | Pfad einer PEM-Datei mit dem privaten Schlüssel zum Zertifikat von `ADMIN_TLS_CERT`. Beide Pfade dürfen auf dieselbe Datei zeigen. |
| `ADMIN_ALLOW_PLAINTEXT` | Wahrheitswert `true` oder `false`: ob die Admin-Schnittstelle auf einem Host außerhalb von Loopback ohne TLS laufen darf. Ohne Angabe gilt `false`. Bei Loopback und bei gesetztem Zertifikatspaar bleibt der Wert ohne Wirkung (Kapitel `TLS`). |

## Aufzeichnen und Wiedergeben

Aufgabe: die Antworten eines OData-Dienstes einmal aufzeichnen und sie danach ohne diesen Dienst wiedergeben, zum Beispiel für Tests.

Begriffe dieses Kapitels:

- Upstream: der OData-Dienst, dessen Antworten du aufzeichnest.
- Austausch: eine Anfrage und die Antwort darauf.
- Aufnahme-Session: die Sammlung der Austausche einer Aufnahme.
- Baseline: ein unveränderlicher Datenstand, den ein Import aus einer Aufnahme-Session erzeugt.
- Workspace: ein Arbeitsstand, den du aus einer Baseline anlegst; das Abspielen braucht ihn.
- Replay-Session: ein Abspiel-Durchgang mit einer Kennung, die du selbst wählst. Für ihn merkt sich der Dienst, wie weit der Durchgang ist.

### Dienst starten und beenden

Das Kommando `start` startet den Dienst; seine Einstellungen liest er aus den Umgebungsvariablen (Abschnitt `Einstellungen`). Die Betriebsart wählt `MODE`: `record` zum Aufzeichnen, `replay` zum Wiedergeben. Im Image `odata-recorder:image` ist `start` die Vorgabe (Abschnitt `Container-Image`). Auf die Standardausgabe schreibt der Dienst nichts; seine Meldungen stehen auf der Fehlerausgabe.

Hinter `start` steht kein weiteres Argument. Das Beispiel zeigt, wie das Binary einen solchen Aufruf abweist:

Datei: [beispiele/aufruf-start-mit-zusatz.txt](beispiele/aufruf-start-mit-zusatz.txt)
```
$ docker run --rm odata-recorder:build /out/odata-recorder start x
--- Standardausgabe
--- Fehlerausgabe
Unbekanntes Kommando: start
Hilfe: odata-recorder help
--- Ausgangswert
2
```

Zum Beenden schickst du dem Prozess `SIGTERM` oder `SIGINT`; `docker stop` sendet `SIGTERM`. Beim ersten Signal nimmt der Dienst keine neuen Anfragen an, lässt laufenden Austauschen höchstens `SHUTDOWN_TIMEOUT` Zeit und beendet im Modus `record` die offenen Aufnahme-Sessions. Ein zweites Signal, während der Dienst beendet, erzwingt das Ende sofort. Sessions, die dabei offen bleiben, setzt der nächste Start auf `incomplete`.

| Ausgangswert | Bedeutung |
|---|---|
| `0` | Der Dienst ist geordnet beendet, auch nach einem ersten Signal. |
| `1` | Der Start, der Betrieb oder das Beenden ist gescheitert, etwa an einer ungültigen Einstellung; die Meldung steht auf der Fehlerausgabe. |
| `2` | Der Aufruf ist unbekannt, wie im Beispiel. |
| `130` | Ein zweites `SIGINT` hat das Ende erzwungen. |
| `143` | Ein zweites `SIGTERM` hat das Ende erzwungen. |

### Rundlauf: aufzeichnen, importieren, abspielen

Voraussetzung:

- Der Dienst erreicht den Upstream.
- Das Datenverzeichnis bleibt über den Neustart erhalten; im Container ist das ein Volume an `/data` (Abschnitt `Container-Image`). Starte je Datenverzeichnis nur einen Prozess.
- Du erreichst den Dienst (`LISTEN`) und die Admin-Schnittstelle (`ADMIN_LISTEN`) und hast ihr Token (Abschnitte `Container-Image` und `Admin-Schnittstelle`). Für den Container stehen die Befehle in den Schritten 1 und 8; das Image baust du mit `make image`.

Vorgehen:

1. Starte den Dienst mit `MODE=record` und `UPSTREAM_URL`. Gibt es schon einen Container mit dem Namen `recorder`, etwa aus dem Abschnitt `Container-Image`, entferne ihn vorher mit `docker stop recorder` und `docker rm recorder`. Der Dienst legt beim Start je Service eine offene Aufnahme-Session an. Ihre Kennung liest du mit `GET /__admin/sessions`: Es ist das Feld `id` des Eintrags mit dem `status` `open`, bei mehreren Services mit der passenden `service_id`. Im Container startest du ihn mit `docker run -d --name recorder -v odata-daten:/data -p 127.0.0.1:8080:8080 -p 127.0.0.1:8081:8081 -e MODE=record -e UPSTREAM_URL=http://upstream.example/v4 -e LISTEN=0.0.0.0:8080 -e ADMIN_LISTEN=0.0.0.0:8081 -e ADMIN_ALLOW_PLAINTEXT=true odata-recorder:image` und liest das Token mit `docker cp recorder:/data/admin.token .`. Deine Anfragen gehen dann an `http://127.0.0.1:8080`, die an die Admin-Schnittstelle an `http://127.0.0.1:8081`. Diese Schnittstelle läuft dabei ohne TLS (Abschnitt `TLS der Admin-Schnittstelle`, `Verantwortung für den Klartext`).
2. Schicke deine Anfragen an den Dienst statt an den Upstream. Den Pfad hinter `SERVICE_ROOT_PATH` hängt der Dienst an `UPSTREAM_URL` an: Mit `SERVICE_ROOT_PATH=/odata` und `UPSTREAM_URL=http://upstream.example/v4` geht `GET /odata/Products` an `http://upstream.example/v4/Products`. Dein Client erhält die Antwort des Upstreams.
3. Rufe in derselben Aufnahme auch die Beschreibung der Daten ab, `$metadata` unter dem Service-Root: im Beispiel `GET /odata/$metadata`, ohne `SERVICE_ROOT_PATH` `GET /$metadata`. Für den Import muss die Anfrage ein `GET` sein, ohne andere Query-Parameter als `$format` (auch `sap-client` zählt), und der Upstream muss mit dem Status `200` und einem XML-Typ als Content-Type antworten, ohne `charset` oder mit `charset=utf-8`. XML-Typen sind `application/xml`, `text/xml` und die Typen auf `+xml` unter `application/` und `text/`, etwa `application/atom+xml`. Das Dokument muss das Element `Edmx` als Wurzel tragen, mit oder ohne Präfix wie in `edmx:Edmx`. Davor dürfen nur eine Byte-Order-Mark am Anfang, Leerraum, die XML-Deklaration, weitere Verarbeitungsanweisungen und Kommentare stehen, und das Zeichen, das den Namen der Wurzel beendet (Leerraum, `/` oder `>`), muss unter den ersten 16 384 Bytes des Dokuments stehen. Jede andere Antwort auf `$metadata` speichert der Dienst nicht, auch eine Fehlerseite in XML oder HTML und ein Dokument mit `DOCTYPE`: Auf der Fehlerausgabe steht eine Meldung mit `ODR-E2401`, und die Session endet beim Beenden mit dem `status` `incomplete`. Schreibe `$metadata` unkodiert: Bei `%24metadata` speichert der Dienst das XML nicht. Ohne einen solchen Austausch scheitert der Import. Im Modus `mock` kommt das Dokument als `application/xml`, gleich unter welchem XML-Typ es aufgezeichnet ist.
4. Zeichne gegen einen ruhenden Upstream auf: Liest die Aufnahme eine Eigenschaft derselben Entity mit zwei verschiedenen Werten, scheitert der Import (`ODR-E6101`).
5. Beende die Session mit `POST /__admin/sessions/{id}/close`. Die Antwort nennt den `status` `complete`, oder `incomplete`, wenn ein Austausch nicht vollständig aufgezeichnet ist (Abschnitt `Was unterstützt ist`). Beide kannst du importieren und abspielen. Ist danach keine Session des Service offen, weist der Dienst dessen Anfragen mit `ODR-E5009` ab.
6. Importiere die Session im selben Prozess (den Import gibt es nur im Modus `record`): `POST /__admin/imports` mit dem Body `{"import_id":"import-1","service_id":"default","source_session_ids":["<Session>"]}`. Die `import_id` wählst du selbst, aus 1 bis 64 Zeichen `a` bis `z`, `0` bis `9` und `-`. Die `service_id` ist der Wert von `SERVICE_ID`, ohne Angabe `default`. `source_session_ids` nennt genau eine Session. Die Antwort hat den Status `201` und nennt `baseline_snapshot_id`.
7. Lege einen Workspace an: `POST /__admin/workspaces` mit dem Body `{"baseline_snapshot_id":"<Baseline>"}`. Die Antwort hat den Status `201`, ihr Feld `id` ist die Kennung des Workspace.
8. Beende den Dienst und starte ihn mit `MODE=replay` auf demselben Datenverzeichnis und mit denselben Einstellungen zum Service (`SERVICE_ID`, `SERVICE_ROOT_PATH`, `SERVICE_ODATA_VERSION` oder `SERVICES_FILE`). `UPSTREAM_URL` braucht das Abspielen nicht. Behalte auch die Einstellungen zum Suchen und Schwärzen bei (`MATCH_VARY_HEADERS`, `MATCH_BODY_MODE`, `MATCH_INVALID_ENCODING`, `VOLATILE_HEADERS`, `REDACT_HEADERS`, `REDACT_QUERY_PARAMS`, `REDACT_JSON_PATHS`, `MAX_CAPTURE_BODY`): Mit anderen Werten kann es sein, dass der Dienst einen Austausch nicht findet. Docker legt die Umgebungsvariablen beim Anlegen eines Containers fest: Entferne den Container und lege ihn mit demselben Volume neu an, mit `docker stop recorder`, `docker rm recorder` und dann `docker run -d --name recorder -v odata-daten:/data -p 127.0.0.1:8080:8080 -p 127.0.0.1:8081:8081 -e MODE=replay -e LISTEN=0.0.0.0:8080 -e ADMIN_LISTEN=0.0.0.0:8081 -e ADMIN_ALLOW_PLAINTEXT=true odata-recorder:image`. Einstellungen zum Service, Suchen und Schwärzen, die du beim Aufzeichnen gesetzt hast, gibst du je mit `-e` vor `odata-recorder:image` an.
9. Schicke die Anfragen der Aufnahme an den Dienst, jede mit diesen drei Headern:

| Header | Wert |
|---|---|
| `X-Recorder-Workspace` | die Kennung des Workspace aus Schritt 7 |
| `X-Recorder-Recording-Session` | die Kennung der Aufnahme-Session aus Schritt 1 |
| `X-Recorder-Replay-Session` | eine Kennung, die du selbst wählst, zum Beispiel eine UUID: 1 bis 128 Zeichen aus den Buchstaben `A` bis `Z` und `a` bis `z`, den Ziffern, `.`, `_` und `-` |

Ergebnis: Der Dienst antwortet mit dem Status und dem Body der Aufzeichnung, ohne den Upstream zu erreichen. Von den Headern der Aufzeichnung fehlen die geschwärzten, die aus `VOLATILE_HEADERS` und `Content-Encoding`; eine gepackte Antwort liefert der Dienst entpackt.

### Welche Antwort beim Abspielen kommt

Der Dienst sucht zu einer Anfrage den aufgezeichneten Austausch mit demselben Match-Key. Diesen Schlüssel bildet er aus der Methode, dem Pfad unter dem Service-Root, der Query, den Headern aus `MATCH_VARY_HEADERS` und dem Body (`MATCH_BODY_MODE`). Sende deshalb dieselbe Anfrage wie beim Aufzeichnen: Fehlt zum Beispiel der Header `Accept`, den die aufgezeichnete Anfrage trug, findet der Dienst den Austausch ohne Angabe von `MATCH_VARY_HEADERS` nicht.

Welchen Austausch eine Anfrage erhält, wenn mehrere passen, etwa weil du dieselbe Anfrage mehrmals aufgezeichnet hast, und ob die Reihenfolge zählt, entscheidet `REPLAY_STRATEGY`:

| `REPLAY_STRATEGY` | Antwort |
|---|---|
| `sequential` (ohne Angabe) | Wiederholte gleiche Anfragen erhalten die Antworten in der Reihenfolge der Aufzeichnung. Sind sie verbraucht, ist die Antwort `ODR-E5002`. |
| `strict` | Die Anfragen müssen in der Reihenfolge der ganzen Aufnahme-Session kommen, auch die auf `$metadata`. Eine aufgezeichnete Anfrage, die nicht an der Reihe ist, erhält `ODR-E5007`; nach dem letzten Austausch erhält sie `ODR-E5002`. An einem Austausch, den der Dienst nicht abspielen kann, kommt die Replay-Session nicht vorbei. |
| `first` | Der erste passende Austausch, den der Dienst abspielen kann, wie oft du auch fragst. |
| `last` | Der letzte passende Austausch, den der Dienst abspielen kann, wie oft du auch fragst. |

Bei `strict` hängt die Replay-Session also an einem Austausch, den der Dienst nicht abspielen kann:

- Ist allein der Body der Antwort betroffen (nicht aufgezeichnet oder geschwärzt), erhält die passende Anfrage `ODR-E5008`.
- Ist der Body der Anfrage nicht aufgezeichnet, zum Beispiel bei `$batch`, erhält diese Anfrage `ODR-E5001`.

Danach erhält jede andere aufgezeichnete Anfrage `ODR-E5007`. Eine neue Kennung der Replay-Session oder `reset` hilft nicht, weil der Durchgang wieder an dieselbe Stelle kommt. Zeichne ohne diesen Austausch erneut auf, oder spiele mit `REPLAY_STRATEGY=sequential` und einer neuen Kennung ab. Ist der Body der Antwort geschwärzt, hilft auch `REPLAY_REDACTED_BODIES=true`.

Eine Replay-Session, die unter `sequential` oder `strict` eine Antwort aus der Aufzeichnung erhalten hat, behält diese Strategie, auch nach einem Neustart mit anderem `REPLAY_STRATEGY` und nach `reset`. Ein anderer Wert wirkt für sie nicht: Nimm eine neue Kennung der Replay-Session. Hat eine Replay-Session allein unter `first` oder `last` Antworten erhalten, gilt der Wert, mit dem der Dienst läuft.

Von vorn beginnst du mit einer neuen Kennung der Replay-Session, oder du setzt den Workspace mit `POST /__admin/workspaces/{id}/reset` zurück.

### Geschwärzte Werte

Beim Aufzeichnen ersetzt der Dienst die Werte dieser Namen durch `[REDACTED]`, bevor er sie speichert; dein Client erhält die Antwort unverändert. Bei den Namen zählt die Groß- und Kleinschreibung nicht.

| Wo | Namen ohne Angabe | Schlüssel für weitere Namen |
|---|---|---|
| Header | `Authorization`, `Proxy-Authorization`, `Cookie`, `Set-Cookie`, `X-API-Key`, `X-Auth-Token`, `X-CSRF-Token` | `REDACT_HEADERS` |
| Query-Parameter der Anfrage und Parameter in den Adressen der Header und Bodies (Absätze `Adressen in Headern` und `Adressen in Bodies`) | `access_token`, `token`, `api_key`, `apikey`, `key`, `sig`, `signature`, `code`, `client_secret`, `password`, `passwd`, `secret`, `refresh_token` | `REDACT_QUERY_PARAMS` |
| Namen in JSON-Bodies, auch in verschachtelten Objekten | `password`, `passwd`, `secret`, `client_secret`, `access_token`, `refresh_token`, `api_key` | `REDACT_JSON_PATHS`, in der Form `$..name` |

**Header-Name mit Leerzeichen am Ende.** Sendet der Upstream Leerzeichen zwischen Name und Doppelpunkt, wie in `Set-Cookie : …` oder `Location : …`, zählt der Name für die Header der Tabelle, für `REDACT_HEADERS` und für die Header des Absatzes `Adressen in Headern` wie ohne sie. Der Name wird so gespeichert, wie er kam; eine solche Kopfzeile erhält dein Client weder beim Aufzeichnen noch beim Abspielen. Steht so `Content-Encoding` oder `Transfer-Encoding` da, wie in `Content-Encoding : gzip`, speichert der Dienst den Body dieser Antwort nicht: bei jedem Wert, auch `identity`, `chunked` oder leer, auch wenn dieselbe Kopfzeile ohne Leerzeichen daneben steht, und auch wenn der Body lesbar gewesen wäre. Das gilt für jeden Body, auch für JSON, `$metadata`, `$value`, `$count` und einen leeren; eine Antwort, die nach HTTP keinen Body hat (auf `HEAD`, mit dem Status `204` oder `304`), ist davon nicht betroffen. Dein Client erhält beim Aufzeichnen die Bytes, wie der Upstream sie sendet, ohne diese Kopfzeile: gepackte Bytes bleiben gepackt, und Rahmen einer stückweisen Übertragung bleiben im Body. Das Abspielen ergibt `ODR-E5008`, auch mit `REPLAY_REDACTED_BODIES=true`; auf der Fehlerausgabe steht beim Aufzeichnen eine Meldung mit `ODR-E2401`. Korrigiere die Kopfzeile am Upstream und zeichne neu auf. `Content-Type` liest der Dienst so geschrieben nicht: Steht daneben kein `Content-Type` ohne Leerzeichen, ist der Typ unbekannt, und er speichert den Body nicht. Ein Leerzeichen im Inneren, wie in `Set Cookie`, ergibt einen anderen Namen, den keine Liste nennt.

**HTTP unter 1.1.** Trägt eine Nachricht eine Protokollversion unter HTTP/1.1, etwa `HTTP/1.0`, speichert der Dienst beim Aufzeichnen ihren Body nicht. Das gilt für jede Richtung für sich: für die Anfrage deines Clients an `LISTEN` und für die Antwort des Upstreams. Die Version allein entscheidet, auch wenn die Nachricht protokollgerecht ist und weder `Transfer-Encoding` noch eine Packung trägt: mit und ohne `Content-Length`, mit `Connection: keep-alive`, für jeden Typ, auch JSON, `$metadata`, `$value` und `$count`, bei jedem Status und auch für einen leeren Body. Nicht betroffen sind Anfragen ohne Body und Antworten, die nach HTTP keinen Body haben (auf `HEAD`, mit dem Status `204` oder `304`). Weitergeleitet wird wie sonst: Dein Client erhält die Antwort und der Upstream die Anfrage unverändert. Der Grund: Bei `HTTP/1.0` wertet der Dienst `Transfer-Encoding` nicht aus und sieht die Kopfzeile nicht; Rahmen einer stückweisen Übertragung oder gepackte Bytes kämen als Inhalt in das Datenverzeichnis. Die Folgen:

- Antwortet dein Upstream mit `HTTP/1.0`, speichert der Dienst keinen Body seiner Antworten. Das Abspielen eines solchen Austauschs ergibt `ODR-E5008`, auch mit `REPLAY_REDACTED_BODIES=true`, und seine Aufnahme-Session endet `incomplete`. Sein `$metadata` taugt nicht für `import`: Liefert die Session kein anderes, scheitert der Import mit `ODR-E6004`, und für `mock` entsteht keine Baseline. Lass den Upstream, oder einen Proxy davor, mit `HTTP/1.1` antworten und zeichne neu auf.
- Sendet dein Client oder ein Reverse-Proxy vor dem Dienst beim Aufzeichnen mit `HTTP/1.0`, wird kein so aufgezeichneter Austausch abgespielt, dessen Anfrage einen Body trägt: Er hat keinen Schlüssel für das Suchen, und eine Anfrage, zu der sonst nichts passt, erhält `ODR-E5001`. Beim Abspielen entscheidet die Version nicht: Was mit `HTTP/1.1` aufgezeichnet ist, spielt der Dienst auch einem Client ab, der mit `HTTP/1.0` sendet und den Body mit `Content-Length` überträgt. nginx sendet je nach Version ohne weitere Angabe mit `HTTP/1.0` an den nächsten Server; `proxy_http_version 1.1` stellt das um.
- Auf der Fehlerausgabe steht zu jedem verworfenen Body eine Meldung mit `ODR-E2401` und dem Grund `encoding`. Sie nennt die Protokollversion nicht: Prüfe bei diesem Grund auch, mit welcher Version Client und Upstream sprechen.
- Was ein vorhandenes Datenverzeichnis schon trägt, bleibt dort (Absatz `Vorhandene Datenverzeichnisse`).

Sendet ein Client mit `HTTP/1.0` ein `Transfer-Encoding` ohne `Content-Length`, liest der Dienst keinen Body: Der Upstream erhält keinen, und der Austausch ist eine Anfrage ohne Body. Bittet der Client dabei mit `Connection: keep-alive` um eine offene Verbindung, liest der Dienst, was danach auf ihr steht, als nächste Anfrage: Stehen dort die Rahmen des Bodys, erhält der Client nach der Antwort zusätzlich `400 Bad Request`, und der Dienst schließt die Verbindung.

**Eigenschaft im Pfad.** Nennt der Pfad nach dem Service-Root ab seinem zweiten Teil einen der Namen für JSON, auch einen eigenen aus `REDACT_JSON_PATHS`, ersetzt der Dienst in Anfrage und Antwort jeden Text des Bodys durch `[REDACTED]`, in jeder Tiefe und gleich unter welchem Namen, auch im Fehlerdokument des Upstreams und im Text eines `$value`. Das trifft zum Beispiel `GET /Users(1)/password` und `PUT /Users(1)/password` mit `{"value":"…"}`, eine zusammengesetzte Eigenschaft wie `/Users(1)/secret` und `/Users(1)/secret/pw/$value`. Für den Vergleich löst der Dienst in jedem Segment die `%`-Kodierung bis zu zweimal auf und teilt den Text an `/` und `\`, außer zwischen einfachen Hochkommas wie in `Files('a%2Fpassword')`; so entstehen die Teile des Pfads. Steht in einem der zwei Durchgänge ein `%` ohne zwei Hex-Ziffern dahinter, löst dieser Durchgang im ganzen Segment nichts auf: In `/Users(1)/%2570assword;q=50%25` bleibt `%70assword` stehen, und der Name trifft nicht. Von jedem Teil zählt der Text vor der ersten Klammer `(` oder dem ersten `;`, ohne Punkte, Leerzeichen und Steuerzeichen am Ende und ohne Beachtung der Groß- und Kleinschreibung. So treffen auch `/Users(1)/password;v=1`, `/Users(1)/password.`, `/Users(1)/%2570assword` und `/Users(1)%2Fpassword`. Der erste Teil, etwa die Sammlung, zählt nicht, ein leerer Teil zählt gar nicht. Die Anfrage an den Upstream bleibt unverändert. `true`, `false` und `null` bleiben stehen. Mitglieder, deren Name mit `@` beginnt, nimmt diese Regel samt ihrem Inhalt aus; dort gelten allein die Namen für JSON. Die Folgen:

- Steht in einem solchen Body eine Zahl, speichert der Dienst den Body nicht.
- Ist dadurch der Body der Antwort geschwärzt, spielt der Dienst den Austausch allein mit `REPLAY_REDACTED_BODIES=true` ab.
- Eine Anfrage mit einem anderen Wert derselben Eigenschaft findet denselben Austausch.
- Der Pfad allein unterscheidet eine Eigenschaft nicht von einer Navigation oder Aktion: Trägt eine solche ab dem zweiten Teil einen dieser Namen, gilt dasselbe auch für die Entity, die sie liefert. Ebenso schwärzt ein Schlüssel als Segment, aus dem ein solcher Teil entsteht, wie in `/Files/secret.` oder `/Files/a%2Fsecret`.

**`$batch` als JSON.** Eine Anfrage oder Antwort mit `application/json` oder einem Typ auf `+json` auf einem Pfad, in dem ein Teil `$batch` ist, speichert der Dienst nicht; verglichen werden die Teile wie im Absatz `Eigenschaft im Pfad`, hier zählt aber auch der erste. Das trifft zum Beispiel `/$batch`, `/$batch;jsessionid=1`, `/%2524batch` und `/x%2F$batch`. Der Grund: In ihr stehen die Header, Adressen und Bodies der Teilanfragen. Er leitet sie unverändert weiter und meldet `ODR-E2401` auf der Fehlerausgabe. Beim Abspielen erhält die Anfrage `ODR-E5001`, wie bei `multipart/mixed`; `REPLAY_REDACTED_BODIES=true` ändert daran nichts.

**Adressen in Headern.** Die Header `Location`, `Content-Location`, `Link`, `Refresh`, `OData-EntityId`, `OData-Location`, `Referer` und `X-Original-URL`, in Anfrage und Antwort, liest der Dienst als Text, ohne ihn als URL zu deuten:

- Den Wert jedes Parameters, den die Zeile der Query-Parameter oder `REDACT_QUERY_PARAMS` nennt, ersetzt er durch `[REDACTED]`. Ein Name beginnt hinter `?`, `&` oder `#`, auch im Fragment wie `#access_token=…`, und endet am ersten `=`; der Wert reicht bis zum nächsten `&` oder `#`. Hinter `#` zählt der Name auch ohne ein `!` und danach ein `/` davor, wie Anwendungen mit Fragment-Routing sie schreiben: `#/access_token=…`, `#!access_token=…` und `#!/access_token=…` ersetzt er wie `#access_token=…`. Dort zählt allein der Name, der unmittelbar dahinter steht: Steht davor noch etwas anderes, wie in `#!/seite/access_token=…`, bleibt der Wert stehen (Liste unten).
- Hinter einem `?` oder `#` beginnt auch ein `;` einen Namen, wie in `?x=1;access_token=…` (Absatz `Name hinter ;`).
- Eine Benutzerangabe wie `name:passwort@` in `http://name:passwort@host.example/` entfernt er ersatzlos: an ihrer Stelle steht nichts. Er erkennt sie hinter jedem `//`, auch im Pfad.
- In `Link` und `Refresh`, die Adressen in einem Text tragen, beenden auch Leerzeichen, Steuerzeichen, `"`, `<` und `>` einen Wert und eine Benutzerangabe.

Weil er Text liest, ändert er auch Text, der keine Adresse ist, etwa `?code=…` oder `//name@…`. Liegt das `@` im Wert eines Namens der Liste, bevor der Pfad der Adresse beginnt, wie in `http://app.example&password=p@ssw0rd`, entfällt der Host mit, und es bleibt `http://[REDACTED]`. Steht in einem Query-Wert eine Adresse ohne Pfad (hinter dem Host kein `/`, `?` oder `#`) und steht dahinter ein Parameter, den die Liste nicht nennt, mit einem `@`, entfällt der Text bis zu diesem `@` ohne `[REDACTED]`, Host und Parametername eingeschlossen: Aus `?redirect_uri=https://app.example&login_hint=user@corp.example` wird `?redirect_uri=https://corp.example`, und beim Abspielen nennt die Adresse im Wert den falschen Host. Mit `REDACT_HEADERS` schwärzt der Dienst einen dieser Header ganz. Er fehlt dann beim Abspielen; fehlt `Location`, kann ein Client einer Weiterleitung nicht folgen.

**Adressen in Bodies.** In jedem Text eines JSON-Bodys, in Anfrage und Antwort, und im Text eines `$value` gelten die Regeln der Adressen in Headern so wie in `Link` und `Refresh`: Der Dienst ersetzt den Wert hinter einem gelisteten Namen und entfernt die Benutzerangabe einer Adresse. Ein Zeichen in der Schreibweise mit `\` zählt wie das Zeichen selbst, etwa `\/` in `http:\/\/host.example`. Das trifft zum Beispiel `@odata.nextLink`, `@odata.deltaLink`, `@odata.id`, `__next` und `uri`. Namen von Mitgliedern liest er so nicht. Was er nicht ersetzt, speichert er Byte für Byte. Die Folgen:

- Eine so geänderte Antwort gilt als geschwärzt: Der Dienst spielt sie allein mit `REPLAY_REDACTED_BODIES=true` ab, sonst `ODR-E5008`.
- Beim Abspielen blätterst du wie beim Aufzeichnen weiter: Der ausgelieferte Link trägt `[REDACTED]` und keine Benutzerangabe, und die Anfrage dazu findet die nächste Antwort, gleich ob dein Client `[REDACTED]` oder `%5BREDACTED%5D` schickt; sie trägt dann `X-Recorder-Match-Redacted: true`. Ein Client, der `[` und `]` in der Query nicht annimmt, kann dem Link nicht folgen.
- Das gilt nicht, wenn in der Query des Links selbst eine Adresse steht, bei der etwas ersetzt wird: eine Benutzerangabe (auch wenn ein Filter wie `…'http://a.example'%20or%20Mail%20eq%20'x@y.example'` nur so aussieht) oder ein gelisteter Name hinter einem zweiten `?`. Dann findet die Anfrage zum Link nichts (`ODR-E5001`), und nach `import` bleibt die Collection unvollständig. Steht beides erst im Wert eines Namens der Liste, den der Dienst ohnehin ganz ersetzt, gilt diese Einschränkung nicht.
- Es gilt auch nicht, wenn der Dienst im Pfad des Links etwas ersetzt oder entfernt, also zwischen Host und erstem `?`: bei einem `&` mit einem Namen der Liste, wo aus `Customers('M&Code=5')/Orders?$skiptoken=2` die Adresse `Customers('M&Code=[REDACTED]` ohne Rest und Query wird, und bei einem `@` hinter `//` im Pfad, wo aus `/odata//Users('a@b.example')/Orders` die Adresse `/odata//b.example')/Orders` wird. Auch dann findet die Anfrage zum Link nichts (`ODR-E5001`), und nach `import` bleibt die Collection unvollständig.
- Eine Anfrage, deren Body sich allein in einem so ersetzten Wert oder in der Benutzerangabe unterscheidet, findet denselben Austausch.
- Weil er Text liest, ändert er auch Text, der keine Adresse ist, etwa `?code=…` oder `//name@…` in einer Fehlermeldung. Zeigt dein Client einen solchen Text an, sieht er beim Abspielen die geänderte Fassung.
- Nach `import` trägt ein Wert, auch in einem Schlüssel, die Adresse mit `[REDACTED]`. Zwei Entities, deren Schlüssel sich allein im ersetzten Teil unterscheiden, gelten als dieselbe. Haben sie verschiedene Werte, scheitert der ganze Import (`ODR-E6101`); sind alle Werte gleich, bleibt nur eine Entity. Nennt die erste Seite dazu `@odata.count` mit der Zahl beider Entities, ist die Collection dann `partial` (im Bericht des Imports `anzahl_abweichend`), und `mock` weist eine Abfrage auf sie ohne `STRICT_COVERAGE=false` mit `ODR-E6003` ab. Zeichne ein solches Entity-Set in einer eigenen Session auf und importiere diese nicht.

Willst du statt eines Parameters den ganzen Link ersetzen, nenne sein Mitglied in `REDACT_JSON_PATHS`, wenn sein Name allein aus Buchstaben, Ziffern, `_` und `-` besteht, etwa `$..__next,$..uri`; dein Client kann dem Link dann nicht folgen. Ein Name trifft jedes Mitglied dieses Namens in jeder Tiefe, ohne Beachtung der Groß- und Kleinschreibung: `$..id` träfe auch eine Eigenschaft `ID`.

**Name hinter `;`.** In der Query der Anfrage und in den Adressen der Header und Bodies beginnt auch ein `;` einen Namen, in Adressen allein hinter einem `?` oder `#`. Steht dort ein Name der Liste mit `=`, ersetzt der Dienst alles dahinter bis zum Ende des Werts, in der Query der Anfrage bis zum nächsten `&`. Im Wert von `$filter`, `$search` und `$apply` tut er das nicht. Die Folgen:

- Anfragen, die sich allein darin unterscheiden, finden denselben Austausch, auch wenn der Text zu einem Filter in Klammern gehört, wie `$expand=A($filter=name eq 'a;code=1')`.
- `$expand` mit Optionen wie `$expand=Items($select=Id;$top=1)` bleibt unverändert, solange hinter `;` kein Name der Liste steht.
- In einer Adresse endet die Ausnahme für `$filter`, `$search` und `$apply` auch dort, wo eine Benutzerangabe entfällt.

**Vorhandene Datenverzeichnisse.** Geschwärzt wird beim Aufzeichnen; ein vorhandenes Datenverzeichnis schreibt der Dienst nicht um. Trägt es ein Geheimnis im Klartext, bleibt es dort: Zeichne in ein leeres Datenverzeichnis neu auf. Beim Abspielen schwärzt der Dienst die Anfrage nach denselben Regeln wie beim Aufzeichnen; einen Austausch, dessen Query, Header aus `MATCH_VARY_HEADERS` oder Body der Anfrage den Klartext tragen, findet eine solche Anfrage nicht. Das trifft auch eine ältere Aufzeichnung, deren Anfrage-Body oder Header aus `MATCH_VARY_HEADERS` ein Geheimnis hinter `#/`, `#!` oder `#!/` trägt: Zeichne sie neu auf.

**Die Namen der Tabelle schützen auch mit diesen Regeln nicht jede Stelle, an der ein Passwort, Token oder Cookie stehen kann.** Die folgenden Absätze nennen Stellen, an denen ein solches Geheimnis im Klartext im Datenverzeichnis steht.

In JSON ersetzt der Dienst Texte; `true`, `false` und `null` bleiben stehen. Die Antwort auf `/<Property>/$value` schwärzt er, wenn die Property einen der Namen für JSON trägt oder der Pfad einen nennt (Absatz `Eigenschaft im Pfad`). Steht ein Schlüssel ohne Klammern als eigenes Segment vor `$value` und beginnt er nicht mit einer Ziffer, wie `abc` in `/Products/abc/$value`, behandelt der Dienst ihn wie den Namen einer Property: Er speichert den Text und schwärzt ihn nur, wenn `abc` oder ein anderer Teil des Pfads ab dem zweiten einer der Namen für JSON ist.

**Auch in den Adressen in Headern und Bodies bleibt manches stehen.** Im Klartext bleiben und beim Abspielen zurück kommen:

- eine Adresse, deren Trennzeichen `%`-kodiert sind, wie `%3Ftoken%3D…`, auch wenn sie in einer anderen Adresse steht, etwa in `?weiter=http%3A%2F%2Fhost.example%2F%3Ftoken%3D…`, und ebenso HTML-kodierte Trennzeichen wie `&amp;`. Hinter einem `?` oder `#` ersetzt der Dienst den Wert hinter `&amp;token=` wegen des `;` darin; verlass dich bei kodierten Trennzeichen auf keins von beidem;
- eine Adresse im Namen eines Mitglieds eines JSON-Bodys;
- eine Benutzerangabe mit unkodiertem `/`, `?` oder `#` oder mit mehr als 4096 Bytes;
- eine Benutzerangabe, die statt hinter `//` hinter `\\` oder nur einem `/` steht, wie `https:\\name:passwort@host.example` oder `https:/name:passwort@host.example`;
- in Headern, in den Texten eines JSON-Bodys und im Text eines `$value` der Wert hinter einem Parameternamen mit Leerraum, wie `?password =…`, `?a=1& token=…` oder `? access_token=…`, auch mit einem Tabulator oder Zeilenumbruch statt des Leerzeichens, etwa in einer umgebrochenen Adresse, und auch wenn der Leerraum durch eine auf mehrere Zeilen umgebrochene Kopfzeile entsteht;
- dort ebenso der Wert hinter einem Parameternamen mit kodiertem Leerraum, wie `?access_token%20=…`, `?+token=…` oder `?%20token=…`: Der Dienst vergleicht den Namen samt diesem Zeichen, und so steht er nicht in der Liste;
- ein Wert hinter `;` im Pfad vor dem ersten `?` oder `#` oder im Wert von `$filter`, `$search` und `$apply`, und ein Fragment ohne `name=`;
- im Fragment der Wert unter einem Namen der Liste, wenn der Name nicht unmittelbar hinter `#`, `#!`, `#/`, `#!/`, `?`, `&` oder `;` steht. Davor steht dann etwas anderes, etwa ein Pfad, weitere `/` oder `!` oder `%21` und `%2F`, wie in `#!/seite/access_token=…`, `#seite/access_token=…`, `#/seite/access_token=…`, `#//access_token=…`, `#!//access_token=…`, `#!/!access_token=…`, `#!!access_token=…`, `#/!access_token=…` und `#%2Faccess_token=…`. Das trifft also auch eine Hashbang-Adresse mit einer Seite vor dem Namen. Mit einem `?`, `&` oder `;` unmittelbar vor dem Namen, wie in `#!/seite?access_token=…`, ersetzt der Dienst den Wert (zu `;` siehe Absatz `Name hinter ;`);
- der Wert unter einem eigenen Namen aus `REDACT_QUERY_PARAMS`, der ein `?` enthält, in `Link`, `Refresh` und Bodies auch unter einem mit `"`, `<` oder `>`;
- in `Link`, `Refresh` und Bodies der Rest eines Parameter-Werts ab einem Leerzeichen, Steuerzeichen, `"`, `<` oder `>` und eine Benutzerangabe, die eines dieser Zeichen enthält: Aus `0; url=https://host.example/?token=abc def` wird `0; url=https://host.example/?token=[REDACTED] def`, und `0; url=https://name:pass wort@host.example/` bleibt unverändert. Kann dein Upstream ein solches Zeichen in `Link` oder `Refresh` unkodiert senden, nenne den Header in `REDACT_HEADERS`; er fehlt dann beim Abspielen.

**In der Query der Anfrage** bleiben im Datenverzeichnis im Klartext: der Wert hinter einem Namen der Liste, der direkt hinter `??` steht, wie `??password=…`, der Wert hinter einem Parameternamen mit kodiertem Leerraum, wie `?access_token%20=…` oder `?+token=…`, und eine Adresse, die dort unkodiert als Wert eines nicht genannten Parameters steht, wie `?redirect_uri=https://host.example/cb?token=…` oder `?next=//name:passwort@host.example`. Das gilt auch, wenn dein Client eine solche Adresse aus einem Link einer Antwort übernimmt und selbst wieder sendet, etwa beim Weiterblättern: Im gespeicherten Link ist das Geheimnis dann ersetzt, in der gespeicherten Anfrage nicht. Nennst du den äußeren Parameter, etwa `redirect_uri`, in `REDACT_QUERY_PARAMS`, ersetzt der Dienst seinen Wert bis zum nächsten `&`.

**Kopfzeile ohne Doppelpunkt.** Fehlt hinter dem Namen einer Kopfzeile der Doppelpunkt, wie in `Location https://host.example/?secret=…`, behandelt der Dienst sie nicht als `Location`: Ihr Wert steht im Datenverzeichnis im Klartext.

**Gepackt ohne Kopfzeile.** Dass ein Body gepackt ist oder Chunk-Rahmen trägt, erfährt der Dienst allein aus `Content-Encoding` und `Transfer-Encoding`. Fehlt die passende Kopfzeile, trägt sie einen anderen Namen oder ist sie als eingerückte Zeile an die Kopfzeile davor angehängt, prüft er die Bytes, wie sie kommen (anders bei Leerzeichen am Ende des Namens: Absatz `Header-Name mit Leerzeichen am Ende`; anders auch bei einer Nachricht unter HTTP/1.1, deren Body er in keinem Fall speichert: Absatz `HTTP unter 1.1`). Bestehen sie die Prüfung ihres Typs, etwa als Text eines `$value`, speichert er sie so, und ein Geheimnis darin erkennt er nicht.

**Anderer Zeichensatz in `$value`.** Den Text eines `$value` prüft der Dienst als UTF-8. UTF-16 und UTF-32 ohne BOM sowie UTF-7 können diese Prüfung bestehen, auch ohne `charset` oder mit einem unzutreffenden `charset=utf-8` oder `charset=us-ascii`. Der Dienst speichert den Text dann, wie er kommt, und erkennt darin keine Adresse: Der Wert hinter einem Parameternamen der Liste und eine Benutzerangabe stehen im Datenverzeichnis im Klartext und kommen beim Abspielen zurück. Trägt die Property einen der Namen für JSON oder nennt der Pfad einen (Absatz `Eigenschaft im Pfad`), ersetzt er den Text auch dann. Liefert dein Upstream eine solche Property so aus, nenne sie deshalb in `REDACT_JSON_PATHS`.

Nicht geschwärzt werden außerdem der Pfad der Anfrage, Werte in `$filter` und in anderen Query-Parametern, die die Liste nicht nennt (zum Namen hinter `;` siehe den Absatz `Name hinter ;`), andere Header samt den Adressen darin, andere Namen im JSON-Body und Freitext wie eine Fehlermeldung, die einen Wert wiederholt (beides außer auf den Pfaden des Absatzes `Eigenschaft im Pfad`), sowie das Dokument `$metadata`. Steht dort ein Geheimnis, speichert der Dienst es im Datenverzeichnis. Gib ein Datenverzeichnis nur weiter, wenn du weißt, dass an keiner der genannten Stellen ein Geheimnis steht. Das Schwärzen gilt für aufgezeichnete Austausche; für Werte, die ein Client in den Modi `mock` und `hybrid` schreibt, gilt der Abschnitt `Schutz der Daten`.

**Auch an diesen Adressen schwärzt der Dienst die Bodies nicht.** Einen Namen, den der Pfad mit vorangestelltem Namensraum nennt, wie `/Users(1)/NS.password`, erkennt er nicht. Die JSON-Antwort eines asynchronen `$batch`, die du unter einer Statusadresse ohne den Teil `$batch` abholst, speichert er wie jede andere Antwort. Ebenso erkennt er keine Schreibweise, die erst der Upstream als `$batch` oder als einen der Namen für JSON deutet, etwa eine dreifache `%`-Kodierung oder Leerzeichen am Anfang eines Teils. Bei einem `$batch` stehen dann auch die Kopfzeilen seiner Teile im Klartext im Datenverzeichnis, darunter `Authorization`, `Cookie` und `Set-Cookie`. Zeichnest du einen solchen Dienst auf, nenne `$..authorization`, `$..cookie` und `$..set-cookie` in `REDACT_JSON_PATHS`.

Beim Abspielen wirkt das Schwärzen so:

- Die geschwärzten Werte zählen beim Suchen nicht: Eine Anfrage mit einem anderen Token oder Passwort findet denselben Austausch, auch wenn sich in einem Header mit Adresse aus `MATCH_VARY_HEADERS` allein unterscheidet, was der Dienst dort schwärzt oder entfernt: der Wert eines Parameters, den die Zeile der Query-Parameter oder `REDACT_QUERY_PARAMS` nennt, oder die Benutzerangabe. Der Wert eines anderen Parameters zählt dort beim Suchen mit. Ist beim gefundenen Austausch ein Wert der Query oder des Bodys der Anfrage geschwärzt, trägt die Antwort den Header `X-Recorder-Match-Redacted: true`.
- Geschwärzte Header, zum Beispiel `Set-Cookie`, fehlen in der Antwort. Die Header des Absatzes `Adressen in Headern` kommen dagegen mit: an der Stelle eines geschwärzten Parameter-Werts steht `[REDACTED]`, und eine entfernte Benutzerangabe fehlt. Ein Client, der `[` und `]` in der Query nicht annimmt, kann einer solchen Adresse nicht folgen. Wo der Absatz `Adressen in Bodies` sagt, dass die Anfrage zu einem Link nichts findet (ersetzt oder entfernt im Pfad, oder eine Adresse in der Query), findet auch die Anfrage zu einer solchen Adresse aus einem Header wie `Location` oder `Link` nichts (`ODR-E5001`).
- Ist der Body der Antwort geschwärzt, spielt der Dienst den Austausch nicht ab (`ODR-E5008`). Mit `REPLAY_REDACTED_BODIES=true` liefert er ihn, mit `[REDACTED]` an den geschwärzten Stellen.

### Schreibzugriffe aufzeichnen und abspielen

Schreibende Anfragen wie Insert (`POST` an eine Sammlung), `PUT`, `PATCH`, `MERGE`, `DELETE` und Upsert zeichnet der Dienst auf wie lesende. Beim Abspielen erhält jede Anfrage Status und Body ihrer Aufnahme; der Dienst ändert dabei keine Daten, er liefert die aufgezeichnete Antwort.

**Methode im Header.** Manche Clients senden statt `MERGE`, `PUT` oder `DELETE` ein `POST` und nennen die Methode im Header `X-HTTP-Method`, `X-HTTP-Method-Override` oder `X-Method-Override`. Beim Aufzeichnen reicht der Dienst diese Header mit allen Werten unverändert an den Upstream, auch an einem `POST` ohne Body. Ohne Angabe von `MATCH_VARY_HEADERS` gehen die drei in den Match-Key ein: Ein `POST` mit `X-HTTP-Method: MERGE` und eines mit `X-HTTP-Method: PUT` an dieselbe Adresse mit demselben Body erhalten beim Abspielen je ihre eigene Antwort. Beim Namen zählt die Groß- und Kleinschreibung nicht, beim Wert schon: `MERGE` und `merge` sind verschieden. Den Wert deutet der Dienst nicht als Methode; für das Suchen bleibt die Anfrage ein `POST`.

**Eigene Liste.** Ein gesetztes `MATCH_VARY_HEADERS` ersetzt die Vorgabe. Nenne darin die Header zum Überschreiben der Methode, die dein Client sendet, etwa `MATCH_VARY_HEADERS=Accept,OData-Version,Content-Type,If-Match,Prefer,X-HTTP-Method`. Fehlen sie in der Liste, unterscheidet das Abspielen zwei solche Anfragen mit derselben Adresse und demselben Body nicht: Unter `REPLAY_STRATEGY=sequential` erhalten sie die Antworten in der Reihenfolge der Aufzeichnung, gleich welche Methode der Header nennt. Ein Header, den `REDACT_HEADERS` oder `VOLATILE_HEADERS` nennt, geht nicht in den Match-Key ein.

**Ältere Aufzeichnungen.** Eine Aufzeichnung, bei der die drei Header nicht in den Match-Key eingingen, etwa mit `MATCH_VARY_HEADERS=Accept,OData-Version,Content-Type,If-Match,Prefer`, spielt der Dienst ohne Angabe von `MATCH_VARY_HEADERS` so ab: Eine Anfrage, die einen der drei Header trägt, auch mit leerem Wert, findet ihren Austausch nicht und erhält `ODR-E5001`; Anfragen ohne die drei finden ihn. Spiele eine solche Aufzeichnung mit genau dieser Liste in `MATCH_VARY_HEADERS` ab, oder zeichne sie erneut auf. Der Match-Key eines Austauschs entsteht beim Aufzeichnen mit der Liste, mit der der Dienst dabei läuft, und ändert sich danach nicht, auch nicht beim Import. Beim Abspielen bildet der Dienst den Key der Anfrage mit der Liste, mit der er dann läuft; trägt die Anfrage einen Header, den nur eine der beiden Listen nennt, findet sie ihren Austausch nicht (`ODR-E5001`). Ein Prozess hat eine Liste für alle Services, Sessions und Workspaces.

**Aufzeichnungen unter verschiedenen Listen.** Hältst du in einem Datenverzeichnis Aufzeichnungen unter verschiedenen Listen, etwa eine ältere mit den fünf Namen `Accept, OData-Version, Content-Type, If-Match, Prefer` und eine unter der Vorgabe, spielt ein Prozess sie nicht zusammen ab: Mit den fünf Namen erhalten die Anfragen der Aufzeichnung unter der Vorgabe, die einen der drei Header tragen, `ODR-E5001`; ohne Angabe von `MATCH_VARY_HEADERS` trifft es die der älteren. Anfragen ohne die drei Header finden in beiden Fällen ihren Austausch. Du hast drei Wege:

- Spiele die Aufzeichnungen nacheinander ab, jede mit der Liste ihrer Aufnahme: Beende den Dienst und starte ihn auf demselben Datenverzeichnis mit dem anderen Wert von `MATCH_VARY_HEADERS`.
- Halte sie in getrennten Datenverzeichnissen, mit je einer eigenen Instanz des Dienstes.
- Zeichne die ältere erneut auf.

**Geschwärzte Bodies.** Die Bodies von Schreibzugriffen schwärzt der Dienst wie jeden JSON-Body (Abschnitt `Geschwärzte Werte`): Trägt der Body eines Insert oder Upsert ein Kennwort unter `password`, steht im Datenverzeichnis `[REDACTED]`, und eine Anfrage, die sich allein im Kennwort unterscheidet, findet denselben Austausch. Wiederholt der Upstream das Kennwort in seiner Antwort, etwa in der angelegten Entity, ist die Antwort geschwärzt: Der Dienst spielt sie allein mit `REPLAY_REDACTED_BODIES=true` ab, mit `[REDACTED]` an der Stelle des Kennworts, sonst erhält die Anfrage `ODR-E5008`.

**`$batch` und XML.** Einen `$batch`, mit `multipart/mixed` oder als JSON, und einen Body in Atom oder einem anderen XML speichert der Dienst nicht (Abschnitt `Was unterstützt ist`). Beim Abspielen erhält eine solche Anfrage `ODR-E5001`. Sende Schreibzugriffe, die du abspielen willst, einzeln und als JSON.

### Was unterstützt ist

| Gegenstand | Unterstützt | Nicht unterstützt |
|---|---|---|
| Anfragen | Methode, Pfad unter dem Service-Root und Query gehen an den Upstream; die OData-Abfrage deutet der Dienst beim Aufzeichnen und Abspielen nicht | Anfragen in absoluter Form, wie sie ein Client an einen HTTP-Proxy schickt |
| Bodies | JSON (`application/json` und Typen auf `+json`); das XML der Antwort auf `$metadata` in einem XML-Typ (`application/xml`, `text/xml` und Typen auf `+xml` unter `application/` und `text/`, etwa `application/atom+xml`) mit der Wurzel `Edmx` (Schritt 3 des Rundlaufs); der Text (`text/*` in UTF-8 oder US-ASCII) der Antworten auf `$count` hinter einer Sammlung und auf das `$value` einer Eigenschaft, wie `/Products(1)/Name/$value` | andere Typen, darunter `$batch` mit `multipart/mixed` und Atom oder anderes XML auf jedem anderen Pfad als `$metadata`; eine Antwort auf `$metadata` ohne die Wurzel `Edmx`, auch eine Fehlerseite und ein Dokument mit `DOCTYPE`; `$batch` als JSON; JSON mit einer Zahl auf einem Pfad, der ab dem zweiten Teil einen geschwärzten Namen nennt (Absatz `Eigenschaft im Pfad`); der Text eines `$value` direkt hinter einem Schlüssel in Klammern, wie `/Products(1)/$value`, oder hinter einem Segment, das mit einer Ziffer beginnt, wie `/Products/1/$value`; Bodies über `MAX_CAPTURE_BODY`; fehlerhaftes JSON; JSON, in dem ein geschwärzter Name eine Zahl, ein Objekt oder eine Liste trägt |
| Dauer und Größe der Aufnahme | Bodies, deren Aufnahme höchstens 30 Sekunden dauert | ein Body, dessen Aufnahme länger dauert; ein gepackter Body, der entpackt mehr als das Zwanzigfache seiner gepackten Größe hat; ein abgebrochener Austausch |
| Gepackte Bodies | Antworten mit `gzip` oder `deflate`: entpackt gespeichert und abgespielt | andere Verfahren wie `br`; eine gepackte Anfrage beim Abspielen: schicke sie ungepackt |
| Protokollversion | Bodies von Nachrichten ab HTTP/1.1 speichern; Nachrichten mit einer Version davor leitet der Dienst weiter | den Body einer Nachricht mit einer Version vor HTTP/1.1 speichern, etwa `HTTP/1.0` (Absatz `HTTP unter 1.1` im Abschnitt `Geschwärzte Werte`) |
| Absolute Links | gespeichert und abgespielt, wie der Upstream sie lieferte, bis auf geschwärzte Werte und entfernte Benutzerangaben | Umschreiben: ein Client, der über einen solchen Link weiterliest, erreicht den Upstream |
| Zuordnung beim Abspielen | die drei Header (`explicit`) | `ordered`: wirkt wie `explicit` |
| Datenverzeichnis | ein Prozess | zwei Prozesse auf demselben Datenverzeichnis |

Einen Body, den der Dienst nicht aufzeichnen kann, leitet er unverändert weiter, speichert ihn aber nicht; auf der Fehlerausgabe steht dazu eine Meldung mit `ODR-E2401`. Beim Abspielen ist die Antwort `ODR-E5001`, wenn der Body der Anfrage betroffen ist, und `ODR-E5008`, wenn allein der Body der Antwort betroffen ist.

## Modus mock

Aufgabe: Anfragen allein aus dem Bestand eines Workspace beantworten, ohne den Upstream, und diesen Bestand mit Anfragen ändern.

Voraussetzung: ein Workspace aus einer Baseline. Den Weg dorthin (aufzeichnen, Session beenden, importieren, Workspace anlegen) zeigt der Abschnitt `Rundlauf: aufzeichnen, importieren, abspielen` im Kapitel `Aufzeichnen und Wiedergeben`, Schritte 1 bis 7. Die Aufzeichnung muss `$metadata` enthalten.

Vorgehen:

1. Beende den aufzeichnenden Dienst und starte ihn auf demselben Datenverzeichnis und mit denselben Einstellungen zum Service (`SERVICE_ID`, `SERVICE_ROOT_PATH`, `SERVICE_ODATA_VERSION` oder `SERVICES_FILE`). `mock` ist der Modus ohne Angabe von `MODE`; der Start verlangt weder `UPSTREAM_URL` noch eine Session. Im Container entfernst du den Container mit `docker stop recorder` und `docker rm recorder` und startest ihn mit `docker run -d --name recorder -v odata-daten:/data -p 127.0.0.1:8080:8080 -p 127.0.0.1:8081:8081 -e MODE=mock -e LISTEN=0.0.0.0:8080 -e PUBLIC_BASE_URL=http://127.0.0.1:8080 -e ADMIN_LISTEN=0.0.0.0:8081 -e ADMIN_ALLOW_PLAINTEXT=true odata-recorder:image`.
2. Nimmt der Dienst Anfragen an einem Host außerhalb von Loopback an, setze `PUBLIC_BASE_URL` auf die Adresse, die der Client sieht.
3. Sende jede Anfrage mit dem Header `X-Recorder-Workspace` und der Kennung des Workspace. Fehlt er, antwortet der Dienst mit `ODR-E5003`, ist der Workspace unbekannt, mit `ODR-E7001`.

Ergebnis: Der Mock antwortet aus dem Bestand des Workspace und kontaktiert keinen Upstream. Eine Änderung wirkt allein in diesem Workspace und bleibt nach einem Neustart erhalten; die Baseline und andere Workspaces bleiben unverändert. `POST /__admin/workspaces/{id}/reset` stellt den Stand der Baseline wieder her; Snapshots eines Workspace legst du über die Admin-Schnittstelle an und stellst sie dort wieder her (Abschnitt `Admin-Schnittstelle`).

Ohne `PUBLIC_BASE_URL` an einem `LISTEN` außerhalb von Loopback startet der Dienst nicht, wie das Beispiel zeigt:

Datei: [beispiele/mock-start-ohne-oeffentliche-basis.txt](beispiele/mock-start-ohne-oeffentliche-basis.txt)
```
$ docker run --rm -e MODE=mock -e LISTEN=0.0.0.0:8080 odata-recorder:build /out/odata-recorder start
--- Standardausgabe
--- Fehlerausgabe
ODR-E2001 PUBLIC_BASE_URL: im Modus mock oder hybrid bei diesem Host erforderlich
--- Ausgangswert
1
```

### Adressen in den Antworten

Die Adressen, die der Mock in einer Antwort erzeugt (`@odata.context`, `@odata.id`, die Kopfzeilen `Location` und `OData-EntityId`), bildet er aus `PUBLIC_BASE_URL` und dem Service-Root, nie aus dem Header `Host` der Anfrage.

### Lesen und Abdeckung

`GET` und `HEAD` lesen eine Collection, ihre Anzahl (`/$count`), eine Entity über ihren einfachen oder zusammengesetzten Schlüssel und das Dokument `$metadata`, wie es aufgezeichnet ist. Eine Collection kommt ohne `$orderby` nach dem Schlüssel geordnet; bei gleichem Wert ordnet auch `$orderby` nach dem Schlüssel. Der Mock antwortet in JSON, nur `/$count` mit der Zahl als `text/plain` und `$metadata` als `application/xml`. Der Header `Accept` wählt allein die Stufe der Metadaten: mit `odata.metadata=none` fehlen `@odata.context` und `@odata.id`, jede andere Stufe beantwortet er wie `minimal`; `$format` wählt keine Stufe.

Der Import hält je Entity-Set fest, ob die Aufzeichnung es vollständig belegt: `complete`, `partial` oder `unknown` (`GET /__admin/coverage?baseline_id=<Baseline>`; `evidence.reason` nennt dort den Grund). `unknown` ist ein Entity-Set, zu dem der Import keine Antwort gelesen hat. Für `complete` braucht die aufgezeichnete Session alles Folgende:

- eine mit `200` beantwortete Anfrage `GET` auf die Collection (`/<Entity-Set>`), deren Query keine anderen Parameter trägt als `$format`, `$count`, `$select` und `$orderby`; ein `$select` nennt alle Eigenschaften des Schlüssels oder `*`. Jede andere Option, auch `$top`, `$skip` und `$filter`, und jeder Parameter ohne `$`, etwa `sap-client`, lässt die Anfrage nicht zählen. Ebenso wenig zählt eine Antwort mit `odata.metadata=none`, mit einem anderen `Content-Type` als `application/json`, mit einem anderen `charset` als `utf-8` oder eine, deren Body der Dienst nicht aufgezeichnet hat;
- zu jedem `@odata.nextLink` dieser Anfrage die Folgeseite, aufgezeichnet nach der Seite, die den Link nennt;
- nennt die erste Seite `@odata.count`, genau so viele verschiedene Entities auf den Seiten;
- bei mehreren solchen Anfragen auf das Entity-Set jedes Mal dieselben Entities;
- in keiner anderen Antwort eine Entity des Entity-Sets, die auf diesen Seiten fehlt.

Änderungen im Workspace ändern den Zustand nicht. `STRICT_COVERAGE` entscheidet, was eine Abfrage auf die Collection oder auf `/$count` erhält:

| Zustand des Entity-Sets | `STRICT_COVERAGE=true` (ohne Angabe) | `STRICT_COVERAGE=false` |
|---|---|---|
| `complete` | die Antwort | die Antwort |
| `partial` oder `unknown` | `ODR-E6003` | die Antwort aus den bekannten Entities |

Jede Antwort mit dem Status `200` auf eine Collection oder `/$count` nennt den Zustand im Header `X-Recorder-Coverage`. Im Modus `hybrid` gibt es mit `STRICT_COVERAGE=false` für die Collection-Abfrage keinen Fallback, weil der Mock sie ohne Fehler beantwortet.

Eine einzelne Entity, die der Bestand kennt und der keine Eigenschaft eines unterstützten Typs fehlt (Abschnitt `Teilumfang`), liefert der Mock bei jedem Zustand; fehlt ihr eine, gelten die vier Regeln im nächsten Absatz. Kennt der Bestand die Entity nicht, ist die Antwort bei `complete` `404` mit `ODR-E6008`, sonst `ODR-E6003`; das gilt bei beiden Werten von `STRICT_COVERAGE` und ebenso für `PATCH`, `PUT` und `DELETE`. Eine gelöschte Entity ist `404`. Ein unbekanntes Entity-Set ist `404` mit `ODR-E6008`.

Kennt der Bestand bei einer Entity eine Eigenschaft eines unterstützten Typs nicht, etwa weil die Aufzeichnung sie nur mit `$select` ohne diese Eigenschaft las oder weil der Dienst sie geschwärzt hat (Abschnitt `Geschwärzte Werte im Mock`), gilt:

- Ein `GET` der Entity ohne `$select` und mit einem `$select`, das die Eigenschaft nennt, ist `ODR-E6003`.
- Eine Collection ohne `$select` antwortet mit `200`, und das Element trägt die Eigenschaft nicht, weder als `null` noch als Marker. `X-Recorder-Coverage` nennt weiter den Zustand des Entity-Sets; nichts kennzeichnet das Fehlen.
- Bei einer Collection ist ein `$filter` oder `$orderby`, das die Eigenschaft nennt, `ODR-E6003`, bei `/$count` ein solches `$filter`. Ein `$select` einer Collection, das sie nennt, ist `ODR-E6003`, wenn keine Entity des Entity-Sets sie kennt, sonst `200` ohne die Eigenschaft in den Entities, die sie nicht kennen.
- Ein `PATCH` auf eine solche Entity ist `ODR-E6003`, weil sie unvollständig ist; `PUT` und `DELETE` bleiben möglich.

Diese vier Regeln gelten bei beiden Werten von `STRICT_COVERAGE`; eine Collection über ein Entity-Set, das nicht `complete` ist, weist `true` schon vorher ab.

### Geschwärzte Werte im Mock

Eine Eigenschaft, deren Wert der Dienst beim Aufzeichnen durch den Marker `[REDACTED]` ersetzt hat, kennt der Bestand nicht, wenn keine Antwort der Aufzeichnung einen anderen Wert dieser Entity für sie trägt. So steht es mit jedem Text unter einem geschwärzten JSON-Namen und mit jedem Text, der genau `[REDACTED]` ist. Es gelten die vier Regeln aus `Lesen und Abdeckung`. `true`, `false` und `null` unter einem geschwärzten Namen bleiben beim Aufzeichnen stehen; der Mock kennt sie und liefert sie aus.

Ist eine Eigenschaft des Schlüssels geschwärzt, scheitert schon der Import (`ODR-E6101`). Welche Werte der Dienst schwärzt, beschreibt der Abschnitt `Geschwärzte Werte`; steht der Marker nur als Teil eines Textes, etwa in einer Adresse, ist der Text ein gewöhnlicher Wert, den der Mock mit `[REDACTED]` liefert (Absatz `Adressen in Bodies` dort).

Einen Text, der genau `[REDACTED]` ist, kannst du nicht schreiben: `POST`, `PATCH` und `PUT` mit ihm sind `400` mit `ODR-E6007`, und nichts wird gespeichert. Was ein Client im Modus `mock` sonst schreibt, auch unter einem geschwärzten JSON-Namen, speichert der Dienst unverändert (Abschnitt `Schutz der Daten`).

### Ändern

| Anfrage | Wirkung | Antwort ohne `Prefer` |
|---|---|---|
| `POST` auf die Collection | legt die Entity an; ein vergebener Schlüssel ist `409` mit `ODR-E6009` | `201` mit der Entity und `Location` |
| `PATCH` auf die Entity | ändert die genannten Eigenschaften | `204` |
| `PUT` auf die Entity | ersetzt die Entity; nicht genannte nullbare Eigenschaften werden `null`, eine fehlende erforderliche eines unterstützten Typs ist `ODR-E6007` | `204` |
| `DELETE` auf die Entity | entfernt die Entity | `204` |

Der Body ist JSON mit `Content-Type: application/json`; die Eigenschaften des Schlüssels nennt er bei `POST` und `PUT`, und er ändert sie nie. Mit `Prefer: return=minimal` antwortet `POST` mit `204`, mit `Prefer: return=representation` antworten `PATCH` und `PUT` mit `200` und der Entity; der Header `Preference-Applied` nennt die angewendete Wahl.

### Teilumfang

Die Tabellen gelten für einen Service der Version `4.0`; für die Version `2.0` gilt das Kapitel `OData V2`.

| Gegenstand | Unterstützt | Nicht unterstützt | Antwort darauf |
|---|---|---|---|
| Lesende Zugriffe | `GET` und `HEAD` auf eine Collection, eine Entity (einfacher oder zusammengesetzter Schlüssel), `/$count` und `$metadata` | das Service-Dokument, Eigenschaften und `$value` im Pfad, Navigation im Pfad, `$ref`, Typen und Funktionen als Segment | `ODR-E6001` |
| Optionen der Abfrage | `$filter`, `$select`, `$orderby`, `$top`, `$skip`, `$count` und `$format` mit `json` oder `application/json`; Parameter ohne `$`, etwa `sap-client`, bleiben ohne Wirkung | `$expand`, `$search`, `$apply`, `$compute`, `$skiptoken`, `$deltatoken`, `$levels`, `$schemaversion`, `$index`, `$id`, `$format` mit einem anderen Wert, `$filter` an einer einzelnen Entity | `ODR-E6001` |
| `$filter` | `eq`, `ne`, `gt`, `ge`, `lt`, `le`, `and`, `or`, `not` und Klammern | Funktionen wie `startswith` oder `contains`, Rechenoperatoren, `has`, `in`, `any` und `all`, Parameter-Aliase wie `@p`, Literale anderer Typen, Navigationen und Pfade durch Eigenschaften oder Navigation | `ODR-E6001` |
| `$orderby` | Namen von Eigenschaften, je mit oder ohne `asc` oder `desc`, durch Komma getrennt | Funktionen, Navigationen und Pfade durch Eigenschaften oder Navigation | `ODR-E6001` |
| `$select` | Namen von Eigenschaften und `*` | Navigationen und Pfade durch Eigenschaften oder Navigation | `ODR-E6001` |
| `$batch` | – | jede Anfrage auf `$batch`, mit jeder Methode | `ODR-E6001` |
| Typen der Eigenschaften | `Edm.String`, `Edm.Boolean`, `Edm.Int32`, `Edm.Int64`, `Edm.Decimal`, `Edm.Date`, `Edm.DateTimeOffset` und `Edm.Guid`; auf `Edm.Guid` in `$filter` allein `eq` und `ne` | `gt`, `ge`, `lt`, `le` und `$orderby` auf `Edm.Guid` (`ODR-E6001`); andere Typen, etwa `Edm.Int16`, `Edm.Double`, Aufzählungen, Sammlungen und komplexe Typen, und in einem offenen Typ jeder Name, den das Modell nicht nennt: der Mock liefert sie nicht aus | in `$filter`, `$orderby` und `$select` `ODR-E6001`, in einem Body `ODR-E6002` |
| Ändernde Zugriffe | `POST` auf eine Collection, `PATCH`, `PUT` und `DELETE` auf eine Entity | `POST` auf eine Entity, `PATCH`, `PUT` und `DELETE` auf eine Collection, ändernde Anfragen auf `/$count` und `$metadata`, `MERGE` und andere Methoden | `ODR-E6002` |
| Änderungen in Pfaden | – | Änderungen an einer Eigenschaft oder Navigation im Pfad, an `$value` oder an `$ref` | `ODR-E6001` |
| Bodies | Eigenschaften der unterstützten Typen, `null`, fehlende Eigenschaften | eingebettete Entities (Deep Insert), `@odata.bind` und eine Navigation im Body, auch mit `null` | `ODR-E6002` |
| Header der Anfrage | `Accept` (Stufe der Metadaten), `Content-Type` eines Bodys, `Prefer: return=minimal` und `return=representation`, `If-Match` und `If-None-Match` (nur mit `ETAG_ENABLED=true`) | ein anderes Format als JSON über `Accept` | das Format der Antwort bleibt |

Dazu gilt:

- An einer einzelnen Entity bleiben `$top`, `$skip`, `$orderby` und `$count` ohne Wirkung. Bei `/$count` wirkt von diesen Optionen und `$select` keine auf die Zahl; `$filter` wirkt.
- Bei `POST`, `PATCH`, `PUT` und `DELETE` bleiben `$select`, `$orderby`, `$top`, `$skip`, `$count`, `$format=json` und Parameter ohne `$` ohne Wirkung. `$filter` ist dort `ODR-E6002`; die anderen oben genannten Optionen und `$format`-Werte, die nicht unterstützt sind, sind `ODR-E6001`.
- Wo `$select` oder `$orderby` ohne Wirkung bleibt, gleicht der Mock die Namen darin nicht mit dem Modell ab: `PATCH` oder `DELETE` mit `$select=Nix` ändert oder löscht die Entity. Was schon an der Schreibweise erkennbar ist, bleibt auch dort ein Fehler, etwa ein negatives `$top` oder `ID mul 2` in `$orderby` (`ODR-E6005`) und ein Pfad mit `/` oder eine Funktion in `$orderby` (`ODR-E6001`).
- `$format` mit `application/json` darf Zusätze hinter `;` tragen, sie bleiben ohne Wirkung; `json` mit einem `;` ist `ODR-E6001`.
- Eine erforderliche Eigenschaft eines nicht unterstützten Typs prüft der Mock nicht: `POST` und `PUT` gelingen ohne sie.
- Steht eine Eigenschaft eines nicht unterstützten Typs im Schlüssel eines Entity-Typs, scheitert schon der Import (`ODR-E6004`).

Ungültig ist eine Anfrage, die unabhängig vom Umfang nicht stimmt; ihr Fehlercode ist ein anderer:

| Ungültige Anfrage | Antwort |
|---|---|
| eine OData-URL, die nicht stimmt, etwa ein negatives `$top`, eine unbekannte Option mit `$`, eine Option zweimal, ein Schlüssel mit falschem Typ oder ohne alle Teile, ein Schrägstrich am Ende des Pfads, eine unbekannte Eigenschaft in `$filter`, `$orderby` oder `$select`, wo die Option wirkt, oder ein Vergleich verschiedener Typen | `ODR-E6005` |
| ein Ausdruck, den die Syntax an dieser Stelle nicht liest: in `$orderby` etwa `ID mul 2`, in `$select` etwa eine Funktion oder `NS.*`, in `$filter` und `$orderby` ein `/$count` hinter einer Navigation oder Sammlung wie `Friends/$count`, und ein Pfad, der mit einem Typnamen wie `NS.Typ` beginnt | `ODR-E6005` |
| `+` statt `%20` als Leerzeichen in `$filter` und `$orderby` | `ODR-E6005` |
| eine URL über den Grenzen, etwa eine Query über 8192 Bytes, eine Zeichenkette in `$filter` über 512 Bytes samt Anführungszeichen oder mehr als 32 Ebenen aus Klammern und `not` | `ODR-E6005` |
| ein Body, der nicht lesbar ist oder gegen das Modell verstößt, etwa eine unbekannte Eigenschaft, ein falscher Typ, ein fehlender oder geänderter Schlüssel, eine fehlende erforderliche Eigenschaft oder `null` für sie, ein anderer `Content-Type` als `application/json` oder der Text `[REDACTED]` | `ODR-E6007` |

### ETag und bedingte Änderung

`ETAG_ENABLED=true` wirkt in den Modi `mock` und `hybrid` und allein für Services der Version `4.0`. Jede Entity hat dann einen ETag der Form `W/"<n>"`; die Zahl ist der Zähler der Entity. Er steht bei der Baseline auf `0` und wächst mit jeder erfolgreichen Änderung um eins, auch bei einem `PATCH` ohne Eigenschaften. Eine mit `POST` angelegte Entity beginnt deshalb bei `1`; legst du eine gelöschte Entity neu an, zählt ihr Zähler weiter. `reset` und das Wiederherstellen eines Snapshots stellen den Zähler mit dem Bestand wieder her.

| Antwort | Kopfzeile `ETag` | Mitglied `@odata.etag` |
|---|---|---|
| `GET` oder `HEAD` einer Entity | ja | ja |
| `GET` oder `HEAD` einer Collection | nein | je Element |
| `POST`, `PATCH` oder `PUT` mit der Entity im Body | ja | ja |
| `POST`, `PATCH` oder `PUT` mit `204` | ja | kein Body |
| `DELETE` | nein | kein Body |
| `/$count`, `$metadata` und jede Fehlerantwort | nein | nein |

Mit `odata.metadata=none` fehlt das Mitglied, die Kopfzeile bleibt.

Bei `PATCH`, `PUT` und `DELETE` wertet der Mock `If-Match` und `If-None-Match` gegen den ETag der Entity vor der Änderung aus. `If-Match` ist erfüllt, wenn ein genannter ETag passt oder der Wert `*` ist; `If-None-Match` ist erfüllt, wenn kein genannter ETag passt, und `*` ist für eine vorhandene Entity nicht erfüllt. Der Vergleich ist schwach: `W/` zählt nicht. Ein unlesbarer Wert ist nicht erfüllt. Eine nicht erfüllte Bedingung ist `412` mit `ODR-E6010`, und die Änderung unterbleibt. Scheitert die Änderung schon aus einem anderen Grund, etwa weil die Entity fehlt, kommt dessen Fehlercode. Beim Lesen und bei `POST` bleiben beide Kopfzeilen ohne Wirkung.

Bei `ETAG_ENABLED=false` (ohne Angabe) liefert der Mock keinen ETag, und beide Kopfzeilen bleiben ohne Wirkung: Eine Änderung geschieht unabhängig von ihnen.

## Modus hybrid

Aufgabe: Anfragen aus dem Bestand beantworten und nur dort auf aufgezeichnete Austausche oder den Upstream zurückgreifen, wo der Mock sie nicht beantwortet.

Voraussetzung: `MODE=hybrid`. Der Start verlangt weder eine Session noch einen Workspace. Jede Anfrage nennt den Workspace im Header `X-Recorder-Workspace`; fehlt er, antwortet der Dienst mit `ODR-E5003`, ist er unbekannt, mit `ODR-E7001`.

Ablauf einer Anfrage:

1. Der Mock antwortet zuerst. Ist seine Antwort kein Fehler, geht sie unverändert an den Client, ohne Kennzeichnung.
2. Scheitert der Mock mit `ODR-E6001` (nicht unterstützte Abfrage), `ODR-E6002` (nicht unterstützte Änderung) oder `ODR-E6003` (Bestand nicht vollständig), entscheiden `HYBRID_REPLAY_FALLBACK`, `HYBRID_FALLBACK`, `FALLBACK_ALLOW_HOSTS` und `FALLBACK_WRITE_ALLOW`, ob ein Fallback stattfindet. Entschieden wird am Fehlercode, nie am HTTP-Status.
3. Jeder andere Fehler kehrt unverändert zurück und löst nie einen Fallback aus: die fachlichen Fehler `ODR-E6008` (404), `ODR-E6009` (409) und `ODR-E6010` (412), die ungültigen Anfragen `ODR-E6005` und `ODR-E6007` sowie jeder Fehler des Replays außer `ODR-E5001`, darunter `ODR-E5002`.

Replay-Fallback: Steht die Kategorie des Fehlercodes in `HYBRID_REPLAY_FALLBACK` (`unsupported` für `ODR-E6001` und `ODR-E6002`, `coverage_insufficient` für `ODR-E6003`), antwortet der Dienst aus den aufgezeichneten Austauschen, für lesende und für ändernde Methoden, und sendet nichts an den Upstream. Der Client nennt dafür die Header `X-Recorder-Recording-Session` und `X-Recorder-Replay-Session`; fehlt einer, ist die Antwort `ODR-E5003`. Diese Prüfung geschieht erst im Replay-Fallback: eine Anfrage, die der Mock beantwortet, braucht die beiden Header nie.

Upstream-Fallback: Nur mit `HYBRID_FALLBACK=enabled` und nur zum Host der `UPSTREAM_URL` des Services, den `FALLBACK_ALLOW_HOSTS` nennt.

- Lesende Anfragen (`GET`, `HEAD`) gehen bei `ODR-E6001` und `ODR-E6003` an den Upstream, ebenso nach einem Replay-Fallback ohne Treffer (`ODR-E5001`).
- Ändernde Anfragen (`POST`, `PUT`, `PATCH`, `DELETE`, `MERGE`) gehen bei `ODR-E6001`, `ODR-E6002` und `ODR-E6003` nur an den Upstream, wenn ein Eintrag von `FALLBACK_WRITE_ALLOW` ihre Methode und ihren Pfad deckt. Nach einem Replay-Fallback ohne Treffer erreicht eine ändernde Anfrage den Upstream nie.
- Jede andere Methode (etwa `OPTIONS`) erreicht weder den Replay noch den Upstream.
- Sind für eine Kategorie beide Wege offen, gilt der Replay-Fallback. Wer für eine Kategorie den Replay-Fallback setzt, schaltet damit den schreibenden Upstream-Fallback für deren Codes ab, weil die Zeile des Replay-Misses nur `GET` und `HEAD` kennt.
- Ein `UPSTREAM_URL` mit einem Byte ab `0x80` im Host oder mit der Zone einer IPv6-Adresse gibt nie einen Fallback frei. Der Betreiber setzt die ASCII-Form, den Punycode des Hosts.
- Die Antwort des Upstreams geht mit ihrem Status und ihren Headern an den Client, auch mit Status 3xx, 4xx oder 5xx. Ist der Upstream nicht erreichbar, ist die Antwort `ODR-E4001` mit 502, läuft `UPSTREAM_TIMEOUT` ab, mit 504.

Kennzeichnung: Jede Antwort aus einem Fallback trägt den Header `X-Recorder-Fallback` mit dem Wert `replay` oder `upstream`. Eine Antwort des Mock trägt ihn nie. Absolute Links in einer Fallback-Antwort bleiben, wie der Upstream oder die Aufzeichnung sie lieferte, denn `LINK_REWRITE` steht auf `off`.

Body: Eine Anfrage mit Body, für die ein Fallback möglich ist, liest der Dienst bis `MAX_CAPTURE_BODY` vollständig, bevor der Mock antwortet. Ein Body über dieser Grenze erhält nie einen Fallback; der Client sieht die Antwort des Mock.

Herunterfahren: Eine Anfrage, die auf den Upstream wartet, ist eine laufende Anfrage. Der Dienst wartet höchstens `SHUTDOWN_TIMEOUT` auf sie; danach endet sie ohne Antwort, und eine vom Upstream angenommene Änderung kann ausgeführt sein, ohne dass der Client die Antwort sieht. Setze `SHUTDOWN_TIMEOUT` über die Antwortzeit des Upstreams.

Beim Start im Modus `hybrid` mit `HYBRID_FALLBACK=enabled` und `UPSTREAM_TLS_INSECURE_SKIP_VERIFY=true` schreibt der Dienst genau eine Warnung, dass die Prüfung des Zertifikats abgeschaltet ist.

## OData V2

Aufgabe: die Antworten eines Dienstes in OData V2 aufzeichnen, importieren und ohne diesen Dienst wiedergeben (`replay`) oder aus dem Bestand eines Workspace beantworten (`mock`).

Voraussetzung: ein Upstream in OData V2, dessen `$metadata` ein EDMX-Dokument der Version `1.0` ist und der JSON liefert.

### Version einstellen

Setze `SERVICE_ODATA_VERSION=2.0`, oder in `SERVICES_FILE` je Service `"odata_version":"2.0"` (Abschnitt `Einstellungen`). Services der Versionen `4.0` und `2.0` laufen im selben Prozess nebeneinander, jeder mit seinem Format.

Die Version liest der Dienst nicht aus einem Dokument oder einer Anfrage ab, sie ist allein die Einstellung. Passt das `$metadata` der Aufnahme nicht zu ihr, scheitert der Import mit `ODR-E6004` und legt nichts an.

### Betriebsarten

`record`, `replay` und `mock` gibt es für einen Service der Version `2.0`. Der Modus `hybrid` startet für einen Service der Version `2.0` nicht, wie das Beispiel zeigt:

Datei: [beispiele/hybrid-start-mit-version-2.txt](beispiele/hybrid-start-mit-version-2.txt)
```
$ docker run --rm -e MODE=hybrid -e SERVICE_ODATA_VERSION=2.0 odata-recorder:build /out/odata-recorder start
--- Standardausgabe
--- Fehlerausgabe
ODR-E2001 MODE: Modus hybrid für Version 2.0 nicht unterstützt
--- Ausgangswert
1
```

### Aufzeichnen und importieren

Den Weg zeigt der Abschnitt `Rundlauf: aufzeichnen, importieren, abspielen`. Für OData V2 gilt dazu:

- Fordere beim Aufzeichnen JSON an, mit dem Header `Accept: application/json` oder mit `$format=json`.
- Eine Antwort im Format Atom (`application/atom+xml`) auf einen anderen Pfad als `$metadata` erhält dein Client unverändert, der Dienst speichert ihren Body aber nicht: Auf der Fehlerausgabe steht eine Meldung mit `ODR-E2401`, die Session endet beim Beenden mit dem `status` `incomplete`, beim Abspielen ist die Antwort `ODR-E5008`, und der Import überspringt den Austausch mit dem Grund `capture`. Das Dokument `$metadata` speichert und importiert der Dienst auch unter `application/atom+xml`, wenn seine Wurzel `Edmx` ist (Schritt 3 des Rundlaufs).
- Eine Anfrage mit `$inlinecount` liest der Import nicht. Zeichne eine Collection ohne diese Option auf; für ihre Abdeckung gelten die Regeln des Abschnitts `Lesen und Abdeckung`.

### Antworten im Modus mock

Der Mock antwortet in JSON in der Hülle `d`, mit den Kopfzeilen `Content-Type: application/json;charset=utf-8` und `DataServiceVersion: 2.0`:

| Anfrage | Antwort |
|---|---|
| Collection | `{"d":{"results":[…]}}`, mit `$inlinecount=allpages` davor `"__count":"<n>"`, die Gesamtzahl ohne `$top` und `$skip` als Text |
| leeres Ergebnis | `{"d":{"results":[]}}`, mit `$inlinecount=allpages` `{"d":{"__count":"<n>","results":[]}}` |
| Entity | `{"d":{…}}` |
| `/$count` | die Zahl als `text/plain;charset=utf-8`, mit `DataServiceVersion: 2.0` |
| `$metadata` | das aufgezeichnete Dokument als `application/atom+xml`, mit `DataServiceVersion: 2.0` |

Jede Entity trägt `__metadata` mit `uri` und `type` und danach die Eigenschaften in der Reihenfolge des Dokuments. Unterstützt sind `Edm.String`, `Edm.Boolean`, `Edm.Int32`, `Edm.Int64`, `Edm.Decimal`, `Edm.Guid`, `Edm.DateTime` und `Edm.DateTimeOffset`. `Edm.Int64` und `Edm.Decimal` stehen als Text. `Edm.DateTime` steht als `\/Date(<ms>)\/`, wobei `<ms>` die Millisekunden seit dem 1. Januar 1970 sind. Der Mock liest und schreibt `Edm.DateTime` als UTC. Eigenschaften anderer Typen, etwa `Edm.Double`, liefert der Mock nicht aus.

In der URL steht ein Schlüssel aus `Edm.Guid` als `guid'…'`, aus `Edm.DateTime` als `datetime'…'` ohne Zone und aus `Edm.DateTimeOffset` als `datetimeoffset'…'` mit UTC-Zeit und `Z`. Hinter einem Schlüssel vom Typ `Edm.Int64` darf `L` stehen, hinter `Edm.Decimal` `M`, auch klein.

`__metadata.uri` nennt den Schlüssel in dieser Schreibweise der URL, bei `Edm.Int64` und `Edm.Decimal` ohne `L` und `M`. Außer ASCII-Buchstaben, ASCII-Ziffern und `-._~',=` stehen die Zeichen im Schlüssel als `%`-Folge, ein `:` etwa als `%3A`. Ein `GET` auf diese Adresse liefert die Entity. Eine Adresse über den Grenzen einer URL ist auch dann `400` mit `ODR-E6005`, etwa bei einem Schlüsselteil über 512 Bytes samt Anführungszeichen oder bei mehr als 16 Teilen.

Für eine Abfrage auf eine Collection oder `/$count` gelten die Abdeckung und `STRICT_COVERAGE` wie im Abschnitt `Lesen und Abdeckung`. `ETAG_ENABLED` hat für einen Service der Version `2.0` keine Wirkung.

Für Entities und Collections liefert der Mock auch bei `Accept: application/atom+xml` JSON. Die Kopfzeilen `DataServiceVersion`, `MaxDataServiceVersion`, `MinDataServiceVersion` und `OData-Version` der Anfrage ändern an der Antwort nichts.

### SAP-Metadaten

Die folgenden Beispiele beginnen am Service-Root.

Der V2-Mock liefert `GET /$metadata` als `application/atom+xml` mit dem aufgezeichneten Inhalt. Für eine Auswahl gibst du vor `/$metadata` die Typnamen durch Kommas getrennt an, zum Beispiel `GET /Kunde,Bestellung/$metadata`. Verwende bei mehreren gleichnamigen Typen den vollständigen Namen mit Namensraum wie `Vertrieb.Kunde`. Schreibweise und Großschreibung zählen. Unbekannte oder mehrdeutige Namen ergeben HTTP 404 mit `ODR-E6008`. Ein leeres Listenelement wie in `Kunde,,Bestellung` ergibt HTTP 400 mit `ODR-E6005`.

Der Mock übernimmt benötigte Basistypen, Verweise und Sets in der Reihenfolge des Dokuments. Er bewahrt die Schreibweise und Werte der SAP-Attribute. Dein Client prüft selbst `sap:required`, `sap:updatable` und `sap:upsertable`. Der Mock übernimmt diese Attribute als Hinweise. Für Schreibzugriffe gelten die Regeln im Abschnitt „Schreiben im V2-Mock“.

Mit `GET /Entity('Kunde')?$format=json` fragst du die Namen der Schlüssel ab. Sind etwa `Gesellschaft` und `Nummer` in dieser Reihenfolge als Schlüssel deklariert, lautet die Antwort `{"d":{"businessKeys":["Gesellschaft","Nummer"]}}`. Der Mock übernimmt die wirksamen Schlüssel aus dem EDMX-Dokument in der Reihenfolge von `Key/PropertyRef`, einschließlich geerbter Schlüssel. Technische Schlüssel und SAP-Geschäftsschlüssel können voneinander abweichen.

Ein echtes Set namens `Entity` hat Vorrang. Beim synthetischen Abruf ist `$format` Pflicht. Fehlt die Angabe, erhältst du HTTP 400 mit `ODR-E6005`. Ein gültiger Typ ohne Schlüssel liefert eine leere Liste. `HEAD` liefert die jeweiligen Kopfzeilen mit leerem Body.

### Zeitwerte mit Versatz

Der Import liest für `Edm.DateTimeOffset` SAP-Zeitwerte und ISO-8601-Zeitangaben. Fehlt bei der Eingabe eine Zone, gilt Nullversatz. Bei SAP bezeichnet die Zahl den UTC-Zeitpunkt in Millisekunden seit dem 1. Januar 1970. Der folgende Versatz gibt die Ortszeit an. Der Import behält den Zeitpunkt und den Versatz. Zwei Beobachtungen derselben Eigenschaft mit unterschiedlichen Versätzen ergeben einen Importkonflikt, auch bei gleichem UTC-Zeitpunkt.

Der Mock verwendet die Schreibform des jeweiligen Services. Mit der Vorgabe `sap` erscheint die Ortszeit `1970-01-01T02:00:00+02:00` im JSON als `"\/Date(0+0200)\/"`. Setzt du `SERVICE_DATETIME_FORMAT=iso8601` oder `"datetime_format":"iso8601"` in der Service-Datei, gibt der Mock `"1970-01-01T02:00:00+02:00"` aus. Feiner als eine Millisekunde aufgelöste Zeitwerte erscheinen auch mit `sap` in ISO 8601, etwa `"1970-01-01T02:00:00.0001+02:00"`. Die Einstellung betrifft die Mock-Ausgabe von `Edm.DateTimeOffset`. Record und Replay behalten die aufgezeichneten Bytes. Der Import speichert die lokale Zeit mit explizitem Versatz.

Schlüssel, Vergleiche und Sortierung verwenden den UTC-Zeitpunkt. In `$filter` sind `datetimeoffset'1970-01-01T02:00:00%2B02:00'` und `1970-01-01T00:00:00Z` gleichwertig. Schreibe ein positives Vorzeichen in der Query als `%2B`, damit es zu jeder Einstellung von `SERVICE_QUERY_PLUS` passt. Die ausgegebene Eigenschaft behält ihren Versatz.

In einem Workspace aus einer Baseline mit übersprungenen Zeitwerten gelten die betroffenen `Edm.DateTimeOffset`-Eigenschaften als unbeobachtet. Um die Werte zu übernehmen, importiere die Aufnahme mit einer neuen `import_id` und lege einen Workspace aus der daraus entstandenen Baseline an.

### Pluszeichen in der Abfrage

Der Mock liest ein `+` im Wert einer Option der Abfrage eines Service der Version `2.0` als Leerzeichen, so wie die Beispiele des Herstellers die Abfrage schreiben: `$filter=Name+eq+'Bolt'` gleicht `$filter=Name%20eq%20'Bolt'`, `$orderby=Id+desc` gleicht `$orderby=Id%20desc`. Das gilt für die Optionen der Tabelle im Abschnitt `Umfang im Modus mock` und für Parameter ohne `$`. Mit `SERVICE_QUERY_PLUS=literal`, oder in `SERVICES_FILE` je Service `"query_plus":"literal"`, bleibt ein `+` ein `+`, und `$orderby=Id+desc` ist `400` mit `ODR-E6005`; `space` ist die Vorgabe. Services nebeneinander lesen je nach ihrer eigenen Einstellung.

In beiden Lesarten bleiben gleich: `%2B` und `%2b`, die immer `+` sind, ein `+` im Pfad und im Schlüssel (`/Products('a+b')`), der Name einer Option und die Modi `record` und `replay`: Aufzeichnen, Schwärzen und der Schlüssel, mit dem das Abspielen einen Austausch sucht, lesen die Abfrage nicht über den Leser des Mock, und die Einstellung wirkt dort nicht. Ein Service der Version `4.0` liest ein `+` immer als `+`.

Folge im Betrieb: Ein vorhandener Aufbau mit einem Service der Version `2.0` ohne diese Einstellung liest im Modus `mock` ein `+` im Wert einer Option als Leerzeichen. Ein Client, der `+` wörtlich meint, schreibt `%2B`, oder der Service setzt `literal`. Das trifft auch ein Vorzeichen und einen Exponenten in `$filter`: Mit der Vorgabe ist `Id eq +5` die Zahl `5`, und `1e+3` ist `400` mit `ODR-E6005`; mit `%2B` an der Stelle des `+` antwortet der Mock wie mit `literal`.

### Eigene Abfrageparameter im V2-Mock

Der V2-Mock verarbeitet `asOfDate`, `fromDate`, `toDate`, `paging`, `customPageSize` und `$skiptoken`. Er unterscheidet Groß- und Kleinschreibung. Gültige Namen mit dem Präfix `sap-` wie `sap-client` und Parameter-Aliase wie `@p` lässt er ohne Wirkung.

Andere gültige Namen ohne `$` wie `recordStatus`, `versionId`, `filterParentDate` oder `fromdate` führen auch bei leerem Wert zu HTTP 501 (`ODR-E6006`). Entferne den Parameter oder verwende die dokumentierte Schreibweise. Ein ungültiger Name oder ein ungültiger Wert einer verarbeiteten Option hat Vorrang. Der Mock der Version `4.0` ignoriert diese Fremdnamen weiterhin. Aufnahme und Wiedergabe behalten die Abfrage im Abgleich der Anfrage bei.

### Umfang im Modus mock

| Gegenstand | Unterstützt | Außerhalb, `ODR-E6006` (HTTP 501) |
|---|---|---|
| Methoden | `GET`, `HEAD`, `POST`, `PUT`, `PATCH`, `MERGE`, `DELETE` | andere Methoden und ungültige Methodentunnel |
| Ressourcen | `$metadata` vollständig oder gefiltert, `Entity('Typ')?$format=json`, Collection, Entity, `/$count` | das Service-Dokument, Navigation und Eigenschaft im Pfad, `$value`, `$links`, `$batch` |
| Optionen der Abfrage | `$filter`, `$orderby`, `$top`, `$skip`, `$select`, `$inlinecount` (`allpages`, `none`), `$format` mit `json` oder `application/json`, dieses auch mit Zusätzen hinter `;`, für Collection-Folgen `paging=offset`, `paging=cursor`, `customPageSize` und `$skiptoken` | `$expand`, `$callback`, `paging=snapshot` an einer Collection, Optionen von OData V4 wie `$count`, `$format` mit einem anderen Wert, etwa `atom` oder `xml` |
| `$filter` | `eq`, `ne`, `gt`, `ge`, `lt`, `le`, `and`, `or`, `not`, Klammern, Eigenschaften, Literale, die Funktionen `substringof`, `startswith`, `endswith`, `tolower`, `toupper` und `trim` und `in` mit einer Liste von Literalen | Rechen-Operatoren, jede andere Funktion wie `length`, `concat` oder `year`, Pfade und Literale außerhalb, etwa `1.5f` oder `X'AA'` |

Die Antworten auf einige Anfragen tragen einen anderen Code (HTTP 501, `ODR-E6001`): `$filter` an einer einzelnen Entity; `$filter`, `$orderby` und `$select` mit einer Eigenschaft eines nicht unterstützten Typs oder mit dem Namen einer Navigation; `gt`, `ge`, `lt`, `le` und `$orderby` auf `Edm.Guid`. Ein Name im Pfad, den das Dokument weder als Entity-Set noch als Funktionsimport führt, ist `ODR-E6008` (404).

Der Mock führt keinen Funktionsimport aus. `GET` und `HEAD` auf `/<Name>`, `/<Name>(1)` und `/<Name>/$count` mit dem Namen eines Funktionsimports, auch mit Parametern in der Query, sind HTTP 501 mit `ODR-E6001`. Was schon an der URL abgewiesen wird, behält seinen Code: `/<Name>()` und `/<Name>(1.5f)` sind `ODR-E6006`, `/<Name>(abc)` ist `ODR-E6005` (HTTP 400). Die Schreibweise des Namens zählt, und führt das Dokument ein Entity-Set desselben Namens, antwortet der Mock mit dem Entity-Set.

### Zeitscheiben

Der Mock der Version `2.0` erkennt eine zeitliche Staffelung an den beiden Properties `startDate` und `endDate`. Beide müssen einen Datumstyp haben (`Edm.DateTime` oder `Edm.Date`). Die Tage der gespeicherten Zeitpunkte zählen in UTC, beide Grenzen einschließlich. Ein beobachtetes `null` öffnet die jeweilige Grenze. Auch zwei Änderungen am selben Tag sind zwei Treffer. Mit `$orderby=startDate,seqNumber` kannst du sie ordnen, wenn das Set `seqNumber` führt.

Ohne Zeitangabe erhältst du aus einer Collection allein die heute gültigen Sätze. Für *heute* gilt der Ort des Prozesses beim Start. Ohne `TZ`, bei leerem Wert oder bei einer unbekannten Zone gilt UTC. In einer abweichenden Zone kann der heutige Tag bereits vom UTC-Tag abweichen. Setze für wiederholbare Abfragen einen festen Tag.

| Abfrage | Auswahl |
|---|---|
| `/Employment?asOfDate=2026-03-01` | Gültig am 1. März |
| `/Employment?fromDate=2026-03-01` | Gültig am 1. März |
| `/Employment?fromDate=2026-03-01&toDate=2026-03-31` | Mindestens einen Tag im März gültig |
| `/Employment?toDate=9999-12-31` | Alle Zeitscheiben mit Beginn bis einschließlich 31. Dezember 9999, auch bereits beendete |

Die Auswahl gilt vor `$filter`, Sortierung und Seitenschnitt. `/$count` und `$inlinecount=allpages` zählen das gefilterte Zeitfenster. Offset und Cursor ermitteln den Tag bei jeder Seite neu. Eine Snapshot-Folge behält den Stand der ersten Seite. Ein direkter Schlüsselzugriff ohne Zeitoption liefert auch eine vergangene Zeitscheibe.

Verwende das Format `YYYY-MM-DD` und nenne jeden Namen höchstens einmal. Kombiniere `asOfDate` mit keiner weiteren Zeitoption. Der Anfang darf das Ende nicht überschreiten. Fehler in diesen Angaben ergeben HTTP 400. Zeitoptionen an einer Einzel-Entity, an einem Set ohne Staffelung oder zusammen mit `$expand` ergeben HTTP 501. Beim Aufzeichnen müssen beide Zeitgrenzen für jeden lebenden Satz beobachtet sein. Eine fehlende oder geschwärzte Grenze ergibt beim Lesen HTTP 422 mit `ODR-E6003`, auch wenn ein Filter den Satz aussortiert.

### Schreiben im V2-Mock

| Anfrage | Wirkung im Workspace | Erfolg |
|---|---|---|
| `POST` an die Collection | Legt die Entity mit dem Schlüssel aus dem Body an. | `201` mit V2-Entity und `Location` |
| `PATCH`, `MERGE` oder `POST` mit `X-HTTP-Method: MERGE` an die Entity | Ändert nur die angegebenen Eigenschaften. | `200` ohne Body |
| `PUT` an die Entity | Ersetzt die Entity. Fehlende nullbare Eigenschaften werden `null`. | `204` ohne Body |
| `DELETE` an die Entity | Löscht die Entity. Der Mock ignoriert den Body. | `200` ohne Body |

Sende für Einfügen, Teiländerung und Ersetzen ein JSON-Objekt mit `Content-Type: application/json`, etwa `{"Name":"Bolt"}` für eine Teiländerung. Auch `{"d":{"Name":"Bolt"}}` gilt, sofern der Typ keine Eigenschaft oder Navigation namens `d` hat. Die URL bestimmt das Ziel. Der Mock prüft `__metadata.type`, ignoriert `__metadata.uri` und lässt Verknüpfungen mit `{"__deferred":{}}` unverändert. Eingebettete Entities und Änderungen an Verknüpfungen ergeben `501` mit `ODR-E6002`. Ein ungültiger Body oder ein Widerspruch zum Schlüssel der URL ergibt `400` mit `ODR-E6007`, ein bereits vergebener Schlüssel beim Einfügen `409` mit `ODR-E6009`.

Für den Tunnel ist genau eine Zeile `X-HTTP-Method: MERGE` an `POST` zulässig. Groß- und Kleinschreibung spielen beim Headernamen und bei seinem Wert keine Rolle. Andere Werte, mehrere Zeilen und die Header `X-HTTP-Method-Override` und `X-Method-Override` ergeben `501` mit `ODR-E6006`. Beim Ändern, Ersetzen und Löschen kannst du `If-Match: *` einmal senden oder weglassen. Andere Vorbedingungen mit `If-Match` oder `If-None-Match` ergeben `501` mit `ODR-E6006`. Der Mock liefert keinen ETag und ignoriert `Prefer`. Eine falsche Zielressource oder `$filter` beim Schreiben ergibt `501` mit `ODR-E6002`.

Eine Teiländerung an einer unvollständigen Entity scheitert mit `422` und `ODR-E6003`. Nach einer erfolgreichen Änderung siehst du das Ergebnis beim nächsten Lesen im selben Workspace. `reset` stellt die Baseline wieder her. Geschriebene Kennwörter stehen unverändert im Entity-State und in Snapshots. Verwende Testdaten.

Der Mock prüft weder SAP-Geschäftsregeln noch Schreibbeschränkungen aus `sap:`-Annotationen. Er fordert und erzeugt kein CSRF-Token. Ein fremder Dienst kann die Änderung ablehnen oder weitere Felder berechnen.

### Funktionen in `$filter`

Der Mock liest sechs Funktionen über Text: `substringof`, `startswith`, `endswith`, `tolower`, `toupper` und `trim`. Sie stehen an jeder Stelle des Ausdrucks, auch verschachtelt und mit `and`, `or` und `not`, etwa `$filter=substringof('a',tolower(Name))` oder `$filter=not startswith(Name,'An')`.

- Die Folge der Argumente ist die von OData V2: `substringof('nv',Name)` fragt, ob `nv` in `Name` vorkommt, der Suchtext steht zuerst; `startswith(Name,'An')` und `endswith(Name,'lt')` nennen die Eigenschaft zuerst. `contains` gibt es in OData V2 nicht, es ist außerhalb des Umfangs.
- Der Name gilt ohne Beachtung der Groß- und Kleinschreibung der ASCII-Buchstaben: `SubstringOf(` und `STARTSWITH(` sind lesbar, auch wo ein strenger Dienst sie abweist. Zwischen dem Namen und `(` darf kein Leerzeichen stehen, vor und hinter `(`, `,` und `)` darf eines stehen. Ein `+` zwischen Name und `(` ist mit der Vorgabe ein Leerzeichen und damit `400` mit `ODR-E6005`; mit `SERVICE_QUERY_PLUS=literal` gehört es zum Namen, und die Anfrage ist `ODR-E6006`.
- Ein Argument ist ein beliebiger Ausdruck, auch ein Aufruf; ob er Text ist, prüft der Mock erst beim Auswerten: `tolower(Id) eq 'a'` auf einer Zahl ist `400` mit `ODR-E6005`. Die falsche Zahl der Argumente und eine fehlende `)` sind ebenfalls `400` mit `ODR-E6005`.
- Jede andere Funktion ist `ODR-E6006` (HTTP 501), auch ein Tippfehler im Namen wie `substringf(` oder ein Name mit Pfad wie `x.tolower(`; der Mock liest ihre Argumente nicht. Folge: ein Ausdruck mit einer solchen Funktion und einem Syntaxfehler dahinter ist `501`, nicht `400`.
- Ist ein Wert `null`, ist das Ergebnis unbekannt: Eine Entity, deren `Name` `null` ist, besteht weder `startswith(Name,'a')` noch `not startswith(Name,'a')`; `startswith(Name,'a') ne true` lässt sie durch.
- `substringof`, `startswith` und `endswith` vergleichen Byte für Byte, die Schreibweise zählt: `substringof('a',Name)` findet `Anvil` nicht. `tolower` und `toupper` bilden jedes Zeichen einzeln mit der einfachen Fallabbildung von Unicode ab, ohne Locale und ohne Sonderfälle (`ß` bleibt `ß`); `trim` entfernt am Rand jedes Zeichen mit der Unicode-Eigenschaft Leerraum, darunter Tabulator, Zeilenumbruch und das geschützte Leerzeichen U+00A0, im Inneren nichts.

Drei Annahmen über deinen Dienst sind an keiner Instanz gemessen, der Mock hat sie aus der Beschreibung des Herstellers gelesen: ob dein Dienst bei `substringof` die Schreibweise beachtet, welchen Leerraum `trim` am Rand entfernt und welche Tabelle der Fallabbildung er führt (Locale, Sonderfälle wie `ß` zu `SS`). Ein Dienst, der ohne Beachtung der Schreibweise vergleicht, liefert mehr Treffer als der Mock; bei Werten mit Zeichen jenseits von ASCII, mit anderem Leerraum am Rand oder mit abweichender Schreibweise kann der Mock eine andere Menge liefern als dein Dienst. Wer unabhängig von der Schreibweise fragen will, schreibt `substringof('a',tolower(Name))`.

### Operator `in` in `$filter`

Der Mock liest `in` mit einer Liste von Literalen in zwei Formen, mit und ohne Klammer: `$filter=Name in ('Anvil','Bolt')` und `$filter=status in 't','f','T','F'`. Beide Formen ergeben dieselbe Abfrage. `IN` und `In` sind lesbar, auch wo ein strenger Dienst sie abweist. Innerhalb des dekodierten Filters sind vor und hinter `(`, `,` und `)` Leerzeichen zulässig. Am Ende des dekodierten Filters ergibt ein Leerzeichen `ODR-E6005` (HTTP 400). `in` steht neben `eq`, `and`, `or` und `not`: `$filter=Name in 'Anvil','Bolt' and Id eq 2`, `$filter=not (Name in 'Anvil')`. Die Liste ohne Klammer endet etwa vor `and`, `or` oder `)` oder am Textende. Ein Komma kündigt den nächsten Wert an, außer im Argument einer Funktion.

- Links steht eine Eigenschaft. Jeder andere Operand (ein Literal, `null`, ein Aufruf, `not Name`, ein Vergleich, ein zweites `in`) ist `ODR-E6006` (HTTP 501).
- Die Werte sind Literale wie bei `eq`; jeder muss zum Typ der Eigenschaft passen, sonst ist es `400` mit `ODR-E6005`, auch eine Zahl außerhalb des Bereichs von `Edm.Int32` oder `Edm.Int64`. `null`, eine Eigenschaft und ein Aufruf in der Liste sind `ODR-E6006`; für `null` schreibst du `Name eq null`. Die Liste hat mindestens einen Wert; eine leere Liste, ein `,` am Anfang, am Ende oder doppelt, eine fehlende `)` und ein unerwarteter Rest hinter der geklammerten Liste sind `400` mit `ODR-E6005`.
- Die Liste hat höchstens 1000 Werte, ein Duplikat zählt mit; der 1001. Wert ist `400` mit `ODR-E6005`. Die Query eines V2-Dienstes darf vor dem Dekodieren höchstens 32768 Bytes und 64 nichtleere Segmente umfassen. Für das letzte Token-Segment des Folge-Links gilt das zusätzliche Budget des Abschnitts `Blättern in Collections`. Passt ein Block zu 1000 Werten wegen langer oder prozentkodierter Werte nicht hinein, teile ihn in kleinere Blöcke.
- Der Mock liefert jede Entity einmal, deren Wert einem der Werte gleich ist, so wie `eq` ihn vergleichen würde; ohne Treffer ist die Liste leer, kein Fehler. `/$count` zählt die Treffer; an einer einzelnen Entity ist `$filter` wie sonst `ODR-E6001`.
- Eine Entity, deren Eigenschaft `null` ist, trifft nie. Sie besteht `not (Name in 'Anvil')`, ebenso `Name in 'Anvil' ne true`: Der Mock behandelt `in` als Kurzform von `eq` mit `or` und kennt kein unbekannt wie `NOT IN` in SQL. Ein Dienst mit SQL-Verhalten liefert für `not (Name in 'a')` weniger Entities.
- Im Argument einer Funktion beendet ein `,` die Liste ohne Klammer: `startswith(Name in 'a','b')` ist der Aufruf mit `Name in 'a'` und `'b'`. Wer dort mehrere Werte meint, schreibt die Klammer.
- Eine Eigenschaft, deren Wert die Aufnahme geschwärzt hat, ist nicht beobachtet: `in` über sie ist `ODR-E6003` (HTTP 422), und der Wert steht nie in der Antwort.
- Die Laufzeit wächst mit der Zahl der Werte mal der Zahl der Entities der Collection; der Mock liest ohnehin jede Entity des Sets.

Folge im Betrieb: Wer `Name in 'a'` ohne Klammer schreibt, wird gelesen, wo ein strenger Dienst die Anfrage abwiese. Im Modus `mock` weist ein Dienst der Version `4.0` `in` mit `ODR-E6001` ab.

### Blättern in Collections

Der V2-Mock liefert auf jeder erfolgreichen Collection-Antwort (`GET` und `HEAD`, auch bei leerem Ergebnis) den Header `X-SF-Paging` mit dem Modus `offset`, `cursor` oder `snapshot`. Ohne `paging` gilt `offset`. Die Seitengröße je Dienst setzt `SERVICE_PAGE_SIZE`, bei mehreren Diensten das Feld `page_size` in `SERVICES_FILE` (etwa `"250"`). Ohne Einstellung gilt `1000`. Die Option `customPageSize` mit einer Zahl von `1` bis `1000` ersetzt die Dienstgröße für diese Anfrage, auch wenn sie größer als der Dienstwert ist. Beide Einstellungen verwenden ASCII-Ziffern ohne führende Null.

Im Modus `offset` wird die Collection gefiltert und nach `$orderby` oder nach dem Schlüssel geordnet. Bei gleichen `$orderby`-Werten entscheidet der Schlüssel. `$skip` und `$top` bestimmen das Fenster für die ganze Folge. Jede Seite enthält höchstens die Seitengröße an Entities aus diesem Fenster. `$select` gilt für jede Seite und `$inlinecount=allpages` liefert in `__count` die Zahl der Filtertreffer vor `$skip` und `$top`, auf jeder Seite.

Der JSON-Body enthält `__next`, solange im Fenster eine weitere Seite vorhanden ist. Der Link ist eine absolute URL aus `PUBLIC_BASE_URL` und dem Service-Root. Folge ihm unverändert und sende weiterhin `X-Recorder-Workspace`. Der Wert von `$skiptoken` ist undurchsichtig. Ein Token aus einer anderen Query, einem anderen Service oder einem anderen Modus, ein unlesbares Token oder ein Token mit ungültiger Form, Position oder Prüfsumme ergibt `400` mit `ODR-E6005`. Der Mock prüft die kanonische Tokenform, die Bindungsdaten und die Prüfsumme. Die Tokenprüfung für `offset` und `cursor` ist zustandslos und verwendet eine schlüssellose Prüfsumme. Sie verlangt keinen Ausgabenachweis und bietet keinen Authentizitätsnachweis. Bei `snapshot` muss zusätzlich die gebundene Folge gehalten sein. Die rohen übrigen Query-Segmente bleiben in der Folge-URL erhalten. Der letzte, vom Mock in unkodierter Tokenform ausgegebene `$skiptoken` hat ein eigenes Budget von bis zu 16384 Bytes im Wert. Die übrige Query behält ihre Grenze von 32768 Bytes und 64 nichtleeren Segmenten.

Der Modus `offset` liest den Bestand bei jeder Seite neu. Bei unverändertem Bestand erscheint jede Entity entlang der Folge genau einmal. Ein Schreiben, ein Reset oder ein Restore zwischen zwei Seiten kann eine Entity doppelt oder gar nicht liefern. Beginne mit der ursprünglichen Anfrage ohne `$skiptoken`, wenn du nach einem Reset oder Restore den neuen Bestand vollständig durchlaufen willst.

`paging=cursor` setzt jede Folgeseite strikt hinter dem typisierten Schlüssel der letzten ausgegebenen Entity fort und liest den Bestand jeweils neu. Bei unverändertem Bestand erscheint jede Entity entlang der Folge genau einmal. Neu hinzugekommene Treffer hinter der Position erscheinen, Treffer davor oder an der Position entfallen. Auch nach Löschen der Positions-Entity kannst du den Folgelink aufrufen. `__count` zählt auf jeder Seite alle aktuellen Filtertreffer. `$select` kann die Schlüssel-Properties ausblenden. Bei `paging=cursor` ergeben `$orderby`, `$skip` und `$top` einen Kompatibilitätsfehler `ODR-E6006`.

Benötigt eine Cursor-Seite ein Folgetoken mit mehr als 16384 Bytes, liefert sie vor der Ausgabe `501` mit `ODR-E6006`. Eine letzte oder leere Seite ohne Folgetoken bleibt auch mit langen Schlüsseln nutzbar. Die Grenze gilt auch für `HEAD`.

`paging=snapshot` hält die gefilterten, nach `$orderby` oder Schlüssel geordneten und projizierten Entities samt Coverage für die gesamte Folge im Speicher. `$inlinecount=allpages` liefert in `__count` die gehaltene Trefferzahl. `$top` und `$skip` sind mit diesem Modus unverträglich. Jede Erstseite mit benötigtem Folgelink begründet nach erfolgreicher Darstellung eine eigene Folge, auch bei `HEAD`. Folgeseiten, einschließlich der letzten, bleiben wiederholbar; Bestandsänderungen wirken sich auf diese Folge nicht aus. Sende bei jeder Seite denselben Workspace-Header und folge dem Link unverändert.

Je V2-Dienst werden höchstens acht Folgen gemeinsam für alle Workspaces und Entity-Sets gehalten. Die neunte Veröffentlichung verdrängt die älteste noch gehaltene Folge. Jede Folge umfasst höchstens 300000 Entities nach Filter, Ordnung und Projektion. Bei mehr Treffern ergibt die erste Anfrage `501` mit `ODR-E6006`. Der Speicherbedarf hängt von den Daten ab: bei beispielsweise 1 KB je Entity belegen acht maximale Folgen etwa 2,4 GB Nutzdaten vor Verwaltung, gleichzeitig im Aufbau befindliche Anfragen und bereits angenommene Ausgaben benötigen zusätzlichen Speicher. Wähle die Container-Speichergrenze (`--memory`) für die tatsächliche Last.

Ein erfolgreicher Reset oder Restore verwirft alle Folgen des betreffenden Dienstes. Das Löschen eines Workspace verwirft dessen Folgen, auch wenn dieselbe Workspace-Kennung erneut angelegt wird. Beim Ende des Prozesses verfallen alle Folgen. Ein Token einer verfallenen oder anderweitig unpassend gebundenen Folge ergibt `400` mit `ODR-E6005`, bei fehlendem Workspace gilt zuerst `ODR-E7001`. Beginne in diesen Fällen mit der ursprünglichen Anfrage ohne `$skiptoken`. Zeitablauf und letzte Seite allein beenden eine gehaltene Folge nicht.

Eine einzelne Entity weist jede der drei Blätteroptionen mit `501` und `ODR-E6006` ab. `/$count` zählt die Filtertreffer, ignoriert `paging` und `customPageSize` und weist `$skiptoken` mit demselben Fehler ab. `$metadata` ignoriert diese Optionen nach erfolgreichem URL-Lesen. Diese Ressourcen sowie Fehlerantworten tragen keinen `X-SF-Paging`-Header und keinen Folge-Link. Die Einstellungen wirken im Modus `mock` für Version `2.0`. Record und Replay behalten ihre Aufzeichnungs- und Match-Key-Regeln.

### Fehlerantworten

Im Modus `mock` trägt eine Fehlerantwort unter dem Root eines Service der Version `2.0` die Fehlerform von OData V2, etwa `{"error":{"code":"ODR-E6008","message":{"lang":"de","value":"Entity or entity set not found"}}}`, mit `Content-Type: application/json;charset=utf-8` und der Kopfzeile `DataServiceVersion: 2.0`. Das gilt für jede Fehlerantwort unter diesem Root, auch für `503` beim Herunterfahren und für die Abweisung einer Anfrage mit `#`, wenn der Teil vor dem ersten `?` mit dem Root und `/` beginnt oder gleich dem Root ist: `/v2/Products#f` und `/v2?x=1#f` erhalten die Fehlerform von OData V2, `/v2#f` und eine Anfrage in absoluter Form wie `http://host/v2/Products` das Objekt mit `target`. Status, Code und die Kopfzeile `X-Correlation-Id` trägt die Antwort wie in der Form der anderen Modi; das Feld `target` gibt es in dieser Form nicht. `code` ist immer ein Code des Recorders, `lang` immer `de`, `value` der feste Text des Codes und `DataServiceVersion` immer `2.0`: Ein Client, der die Codes, die Sprachkennung oder die Version des aufgezeichneten Dienstes auswertet, findet sie hier nicht.

In den Modi `record` und `replay` und für einen Pfad ohne Service trägt eine Fehlerantwort das Objekt mit `code`, `message` und `target` als `application/json` ohne Kopfzeile `DataServiceVersion`, auch bei einem Service der Version `2.0`.

## Admin-Schnittstelle

Aufgabe: Sessions, Imports, Workspaces und Snapshots verwalten und den Zustand des Dienstes lesen.

Voraussetzung: Zugriff auf die Token-Datei und auf die Adresse von `ADMIN_LISTEN`; auf Loopback heißt das Zugriff auf denselben Rechner (oder Container) wie der Dienst. Die Schnittstelle läuft in jedem Modus neben dem Dienst, an der Adresse von `ADMIN_LISTEN`: ohne `ADMIN_TLS_CERT` und `ADMIN_TLS_KEY` über HTTP, mit beiden über HTTPS. Auf einem Host außerhalb von Loopback, auch `0.0.0.0`, `[::]` oder `127.0.0.2`, verlangt sie dieses Zertifikatspaar oder `ADMIN_ALLOW_PLAINTEXT=true` (Kapitel `TLS`); sonst endet der Start mit `ODR-E2001` am Schlüssel `ADMIN_LISTEN`. `LISTEN` und `ADMIN_LISTEN` brauchen verschiedene Adressen. Derselbe Port an derselben Adresse beendet den Start mit `ODR-E2001 ADMIN_LISTEN: Adresse nicht bindbar`, ebenso derselbe Port, wenn `LISTEN` den Host `0.0.0.0` oder `[::]` trägt. `localhost` zählt dabei als die Adresse, zu der der Rechner den Namen auflöst. Derselbe Port an zwei verschiedenen einzelnen Adressen (etwa `127.0.0.2` für `LISTEN` und `127.0.0.1` für `ADMIN_LISTEN`) startet beide. Ein anderer Port für `ADMIN_LISTEN` vermeidet den Konflikt. Jede Variable, deren Name mit `ADMIN_` beginnt, die keiner der Schlüssel der Tabelle `Einstellungen` ist und die einen Wert trägt, beendet den Start mit `ODR-E2001`; eine leere oder nur aus Leerraum bestehende Variable bleibt ohne Wirkung.

Token: Der Dienst liest beim Start die Datei von `ADMIN_TOKEN_FILE`, bevor er eine Adresse öffnet. Fehlt sie, legt er sie mit einem zufälligen Token von 64 Zeichen und den Rechten `0600` an; ein Verzeichnis legt er dafür nicht an. Eine eigene Datei trägt eine Zeile mit mindestens 32 Zeichen, ohne Rechte für Gruppe und andere (`0400` oder `0600`). Wählst du das Token selbst, nimm einen zufälligen Wert: der Dienst begrenzt die Zahl der Versuche nicht und prüft beim Start nur die Länge, nicht den Zufall. Ein selbst gesetztes Token ab 32 Zeichen ist nur dann gegen Raten geschützt, wenn es ein Zufallswert ist; das Token, das der Dienst selbst erzeugt, hat 256 Bit. Ein Neustart auf derselben Datei nutzt dasselbe Token. Ein Verstoß beendet den Start mit `ODR-E2001 ADMIN_TOKEN_FILE:` und einem der folgenden Gründe, nie mit dem Pfad oder dem Inhalt:

| Grund | Bedeutung |
|---|---|
| `Datei nicht lesbar` | Der Pfad führt über eine Datei, hat eine Schleife von Verweisen oder ist nicht lesbar. |
| `ist ein Verzeichnis` | An der Stelle liegt ein Verzeichnis. |
| `keine reguläre Datei` | An der Stelle liegt etwas anderes als eine Datei oder ein Verweis ohne Ziel. |
| `Gruppen- oder Weltrechte` | Die Datei hat Rechte für Gruppe oder andere. |
| `mehr als eine Zeile` | Die Datei hat mehr als eine Zeile. |
| `weniger als 32 Zeichen` | Das Token ist kürzer als 32 Zeichen. |
| `Datei nicht anlegbar` | Die Datei fehlt, und der Dienst kann sie nicht anlegen. |
| `Datei, die der Dienst selbst schreibt` | Der Pfad nennt in `DATA_DIR` die Datei `audit.jsonl` oder eine Datei der Datenbank `odata-recorder.db`. |

Vorgehen:

1. Lies das Token aus der Datei.
2. Sende jede Anfrage mit dem Header `Authorization: Bearer <Token>`. Allein `GET /healthz` verlangt kein Token.

| Methode und Pfad | Aufgabe |
|---|---|
| `GET /healthz` | Bereitschaft des Dienstes, ohne Token: `{"status":"ok"}`. |
| `GET /__admin/sessions` | Sessions auflisten. |
| `POST /__admin/sessions` | Aufnahme-Session anlegen, Body `{"service_id":"…","id":"…"}`, `id` optional. |
| `POST /__admin/sessions/{id}/close` | Session beenden; der Dienst wartet auf laufende Austausche. |
| `GET /__admin/sessions/{id}/exchanges` | Austausche einer Session seitenweise lesen (`limit`, `after`). |
| `DELETE /__admin/sessions/{id}` | Session mit ihren Austauschen löschen. |
| `GET /__admin/coverage` | Abdeckung einer Baseline lesen (`baseline_id`). |
| `POST /__admin/imports` | Session in eine Baseline importieren; nur im Modus `record`. |
| `GET /__admin/imports/{id}` | Bericht eines Imports lesen; nur im Modus `record`. |
| `GET /__admin/workspaces` | Workspaces auflisten. |
| `POST /__admin/workspaces` | Workspace aus einer Baseline anlegen, Body `{"baseline_snapshot_id":"…","id":"…"}`, `id` optional. |
| `GET /__admin/workspaces/{id}` | Workspace lesen. |
| `DELETE /__admin/workspaces/{id}` | Workspace entfernen. |
| `POST /__admin/workspaces/{id}/reset` | Workspace auf die Baseline zurücksetzen. |
| `GET /__admin/workspaces/{id}/snapshots` | Snapshots auflisten. |
| `POST /__admin/workspaces/{id}/snapshots` | Snapshot anlegen, Body `{"name":"…"}`. |
| `POST /__admin/workspaces/{id}/restore` | Snapshot wiederherstellen, Body `{"snapshot_id":"…"}`. |
| `GET /__admin/diagnostics` | Modus, Einstellungen ohne Geheimnisse und Zähler je Fehlercode lesen. |

Beim Anlegen und beim Reset übernimmt der Workspace die gerichteten Verknüpfungen aus seiner Baseline. Ein Snapshot sichert die Verknüpfungen zusammen mit den Entities. Beim Wiederherstellen gilt der Stand des Snapshots. Ein vollständig belegter leerer Zielbestand bleibt dabei von einem teilweise erfassten oder unbekannten Bestand unterscheidbar.

Bei älteren Workspaces und Snapshots ohne gespeicherte Verknüpfungen ist der Linkzustand unbekannt. Um die in einer Baseline belegten Verknüpfungen zu übernehmen, lege einen neuen Workspace an oder setze den vorhandenen zurück. Beim Reset gehen die Änderungen im Workspace verloren.

Wird ein Workspace während eines Resets, einer Wiederherstellung oder einer Sicherung gelöscht und unter derselben Kennung neu angelegt, schützt der Dienst den neuen Workspace. Erkennt er beim Schreiben den Wechsel, bricht er den laufenden Aufruf mit `ODR-E7001` ab. Prüfe vor einem erneuten Aufruf, ob die neue Instanz die gewünschte Baseline hat.

Ergebnis: Jede Antwort trägt den Header `X-Correlation-Id`, ein Fehler dazu ein Objekt mit `code`, `message` und `target`. Eine Anfrage ohne gültiges Token ist `401` mit `ODR-E2101`. In die Datei `audit.jsonl` in `DATA_DIR` schreibt der Dienst dazu höchstens 20 Zeilen `admin_abgewiesen` je 60 Sekunden, gerechnet ab der ersten dieser Zeilen; jede weitere Anfrage in dieser Zeit erhält dieselbe Antwort ohne Zeile. Der Zähler von `ODR-E2101` (`GET /__admin/diagnostics`) zählt jede abgewiesene Anfrage, auch die ohne Zeile. Ein unbekannter Pfad, eine falsche Methode oder ein ungültiger Wert ist `ODR-E2102`. In den Modi `replay`, `mock` und `hybrid` gibt es die beiden Pfade des Imports nicht, und eine dort angelegte Session nimmt keinen Austausch an; sie bleibt `open`, bis sie jemand beendet, und der nächste Start setzt sie `incomplete`. Beim Beenden nimmt die Schnittstelle keine Verbindung mehr an, und eine Anfrage auf einer offenen Verbindung ist `503` mit `ODR-E5010`.

## TLS

Aufgabe: den Dienst Anfragen über HTTPS annehmen lassen.

Voraussetzung: eine PEM-Datei mit dem Zertifikat des Dienstes (zuerst das Zertifikat des Dienstes, danach die Zwischenzertifikate) und eine PEM-Datei mit dem privaten Schlüssel, den der Dienst lesen darf. Beide Inhalte dürfen in derselben Datei stehen; dann zeigen beide Schlüssel auf diese Datei. Ein verschlüsselter Schlüssel ist ungültig, der Dienst kennt keine Passphrase.

Vorgehen:

1. Setze `LISTEN_TLS_CERT` auf den Pfad der Zertifikatsdatei und `LISTEN_TLS_KEY` auf den Pfad der Schlüsseldatei. Setze beide oder keinen; ein Pfad ist absolut oder relativ zum Arbeitsverzeichnis.
2. Starte den Dienst mit `start`.
3. Setze in den Modi `mock` und `hybrid` die Schlüssel `LISTEN` und `PUBLIC_BASE_URL` so, dass die Links die Adresse tragen, die der Client erreicht.

Ergebnis: Der Dienst nimmt unter `LISTEN` Anfragen über HTTPS an, in jedem Modus. Ohne beide Schlüssel nimmt er Anfragen über HTTP an. Er bedient TLS 1.2 und TLS 1.3 und spricht HTTP/1.1; ein Client, der allein HTTP/2 anbietet, kommt über den Handshake nicht hinaus. Die Dateien liest der Dienst einmal beim Start: ein neues Zertifikat oder ein neuer Schlüssel gilt ab dem nächsten Start. Läuft das Zertifikat im Betrieb ab, bedient der Dienst es weiter und meldet nichts; der Client lehnt es ab.

Prüfung beim Start: Der Dienst prüft, dass beide Dateien lesbar sind, dass die Zertifikatsdatei ein PEM-Zertifikat und die Schlüsseldatei einen PEM-Schlüssel enthält, dass der Schlüssel zum Zertifikat passt und dass das Zertifikat des Dienstes zur Zeit des Starts gilt. Bei einem Verstoß endet der Start mit der Meldung `ODR-E2001`, bevor der Dienst das Datenverzeichnis anlegt und bevor er eine Adresse öffnet. Der Dienst prüft nicht, ob die Zwischenzertifikate gelten, ob die Kette zu einer Wurzel führt, ob der Name im Zertifikat zum Host passt und ob das Zertifikat widerrufen ist; einen solchen Fehler zeigt der Client.

Die Meldung nennt den Schlüssel und einen der folgenden Gründe, nie den Pfad, den Inhalt der Dateien oder eine Eigenschaft des Zertifikats:

| Grund | Bedeutung |
|---|---|
| `erforderlich, wenn LISTEN_TLS_CERT gesetzt ist` | `LISTEN_TLS_KEY` fehlt, `LISTEN_TLS_CERT` ist gesetzt. |
| `erforderlich, wenn LISTEN_TLS_KEY gesetzt ist` | `LISTEN_TLS_CERT` fehlt, `LISTEN_TLS_KEY` ist gesetzt. |
| `Datei nicht lesbar` | Die Datei fehlt, ist ein Verzeichnis oder nicht lesbar. |
| `Datei enthält kein PEM-Zertifikat` | Die Datei enthält kein PEM-Zertifikat, das der Dienst lesen kann. |
| `Datei enthält keinen PEM-Schlüssel` | Die Datei enthält keinen PEM-Block `PRIVATE KEY` und keinen Block, dessen Typ auf ` PRIVATE KEY` endet. |
| `Zertifikat außerhalb seiner Gültigkeit` | Das Zertifikat ist abgelaufen, oder seine Gültigkeit beginnt nach dem Start. |
| `Schlüssel ungültig oder passt nicht zum Zertifikat` | Der Schlüssel ist ungültig oder gehört nicht zum ersten Zertifikat der Datei. |

Ein Zertifikatspfad ohne Schlüssel beendet den Start. Das Beispiel setzt allein `LISTEN_TLS_CERT`, auf eine Datei, die es nicht gibt; die Meldung nennt beide Verstöße:

Datei: [beispiele/tls-zertifikat-ohne-schluessel.txt](beispiele/tls-zertifikat-ohne-schluessel.txt)
```
$ docker run --rm -e LISTEN_TLS_CERT=zertifikat.pem odata-recorder:build /out/odata-recorder start
--- Standardausgabe
--- Fehlerausgabe
ODR-E2001 LISTEN_TLS_CERT: Datei nicht lesbar
ODR-E2001 LISTEN_TLS_KEY: erforderlich, wenn LISTEN_TLS_CERT gesetzt ist
--- Ausgangswert
1
```

Ein Client, dessen Handshake scheitert, etwa weil er das Zertifikat ablehnt, erreicht den Dienst nicht. Der Dienst schreibt dazu keine Zeile; den Fehler sieht der Betreiber am Client.

Rechte: Lege die Schlüsseldatei mit den Rechten `0400` oder `0600` an. Der Dienst prüft die Rechte nicht und startet auch mit einer Datei, die jeder lesen darf.

### TLS der Admin-Schnittstelle

Aufgabe: die Admin-Schnittstelle Anfragen über HTTPS annehmen lassen oder sie auf einem Host außerhalb von Loopback bewusst ohne TLS betreiben.

Voraussetzung: wie oben eine PEM-Datei mit dem Zertifikat und eine PEM-Datei mit dem privaten Schlüssel, hier für die Admin-Schnittstelle. `ADMIN_TLS_CERT` und `ADMIN_TLS_KEY` dürfen auf dieselben Dateien zeigen wie `LISTEN_TLS_CERT` und `LISTEN_TLS_KEY`; die Schlüssel des Dienstes und der Admin-Schnittstelle wirken unabhängig voneinander.

Vorgehen:

1. Setze `ADMIN_TLS_CERT` auf den Pfad der Zertifikatsdatei und `ADMIN_TLS_KEY` auf den Pfad der Schlüsseldatei, beide oder keinen.
2. Setze `ADMIN_LISTEN`, wenn die Schnittstelle auf einem Host außerhalb von Loopback erreichbar sein soll.
3. Nur wenn die Schnittstelle dort ohne TLS laufen soll: setze `ADMIN_ALLOW_PLAINTEXT=true` statt des Zertifikatspaars.
4. Starte den Dienst mit `start`.

Ergebnis: Mit dem Zertifikatspaar nimmt die Admin-Schnittstelle Anfragen allein über HTTPS an, in jedem Modus und auf jedem Host. Sie bedient TLS 1.2 und TLS 1.3 und spricht HTTP/1.1. Ein Fehler im Paar lässt den Start scheitern; die Schnittstelle fällt nie auf HTTP zurück. Ohne das Paar nimmt sie auf Loopback Anfragen über HTTP an. Außerhalb von Loopback verlangt sie ohne das Paar `ADMIN_ALLOW_PLAINTEXT=true`. Die Dateien liest der Dienst beim Start: ein neues Zertifikat oder ein neuer Schlüssel gilt ab dem nächsten Start. Läuft das Zertifikat im Betrieb ab, bedient die Schnittstelle es weiter und meldet nichts; der Client lehnt es ab.

Prüfung beim Start: Der Dienst prüft das Paar wie das des Dienstes. Bei einem Verstoß endet der Start mit der Meldung `ODR-E2001`, bevor der Dienst das Datenverzeichnis anlegt, bevor er die Token-Datei liest oder anlegt und bevor er eine Adresse öffnet; die Verstöße beider Zertifikatspaare stehen in derselben Meldung, nach Schlüssel sortiert. Ein anderer Wert von `ADMIN_ALLOW_PLAINTEXT` als `true` oder `false` ist der Verstoß `ODR-E2001 ADMIN_ALLOW_PLAINTEXT: Wahrheitswert muss true oder false sein`; die Prüfung des Hosts entfällt dann, und die Dateien des Paars prüft der Dienst trotzdem. Die Meldung nennt den Schlüssel und einen der folgenden Gründe, nie den Pfad, den Inhalt der Dateien, eine Eigenschaft des Zertifikats oder den Wert von `ADMIN_LISTEN`:

| Schlüssel und Grund | Bedeutung |
|---|---|
| `ADMIN_LISTEN: außerhalb von Loopback verlangt TLS: ADMIN_TLS_CERT und ADMIN_TLS_KEY` | Der Host liegt außerhalb von Loopback, beide Pfade fehlen, und `ADMIN_ALLOW_PLAINTEXT` ist nicht `true`. |
| `ADMIN_TLS_KEY: erforderlich, wenn ADMIN_TLS_CERT gesetzt ist` | `ADMIN_TLS_KEY` fehlt, `ADMIN_TLS_CERT` ist gesetzt. |
| `ADMIN_TLS_CERT: erforderlich, wenn ADMIN_TLS_KEY gesetzt ist` | `ADMIN_TLS_CERT` fehlt, `ADMIN_TLS_KEY` ist gesetzt. |
| `Datei nicht lesbar` | Die Datei fehlt, ist ein Verzeichnis oder nicht lesbar. |
| `Datei enthält kein PEM-Zertifikat` | Die Datei enthält kein PEM-Zertifikat, das der Dienst lesen kann. |
| `Datei enthält keinen PEM-Schlüssel` | Die Datei enthält keinen PEM-Block `PRIVATE KEY` und keinen Block, dessen Typ auf ` PRIVATE KEY` endet. |
| `Zertifikat außerhalb seiner Gültigkeit` | Das Zertifikat ist abgelaufen, oder seine Gültigkeit beginnt nach dem Start. |
| `Schlüssel ungültig oder passt nicht zum Zertifikat` | Der Schlüssel ist ungültig oder gehört nicht zum ersten Zertifikat der Datei. |

Warnung ohne TLS: Läuft die Schnittstelle außerhalb von Loopback ohne Zertifikatspaar, weil `ADMIN_ALLOW_PLAINTEXT=true` gesetzt ist, schreibt der Start in jedem Modus genau eine Zeile der Stufe `WARN` auf die Fehlerausgabe, mit dem Text `start: Admin-Listener ohne TLS erreichbar` und dem Attribut `ereignis=admin_klartext`. Bei Loopback und mit Zertifikatspaar schreibt er sie nicht.

Verantwortung für den Klartext: Ohne TLS kann jeder auf dem Weg das Token und die Antworten mitlesen und mit dem Token die Schnittstelle bedienen. Wer `ADMIN_ALLOW_PLAINTEXT=true` setzt, trägt dafür die Verantwortung, etwa durch ein abgeschottetes Netz oder einen Proxy, der TLS beendet.

Ein Client, dessen Handshake scheitert, etwa weil er das Zertifikat ablehnt, erreicht die Schnittstelle nicht. Der Dienst schreibt dazu keine Zeile; den Fehler sieht der Betreiber am Client.

## Logzeilen

Aufgabe: die Zeilen lesen, die der Dienst beim Start auf die Fehlerausgabe schreibt.

So liest du die Beispiele dieses Kapitels:

- Die erste Zeile ist der Aufruf. Der Abschnitt `--- Ablauf` ist kein Teil davon und kein Befehl, den du eingibst: Er nennt das Signal, mit dem der gezeigte Lauf beendet wird. Wie du den Dienst beendest, steht im Abschnitt `Dienst starten und beenden`.
- `<ZEIT>` steht an der Stelle des Zeitstempels, der auf deinem Rechner einen eigenen Wert trägt.

Das erste Beispiel startet den Dienst im Modus `mock` ohne weitere Einstellung. Es zeigt die Zeile `start: bereit`, die leere Standardausgabe und den Ausgangswert.

Datei: [beispiele/logzeilen-start.txt](beispiele/logzeilen-start.txt)
```
$ docker run --rm -e MODE=mock odata-recorder:build /out/odata-recorder start
--- Ablauf
signal SIGTERM
--- Standardausgabe
--- Fehlerausgabe
time=<ZEIT> level=INFO msg="start: bereit" mode=mock listen=127.0.0.1:8080
--- Ausgangswert
0
```

Das zweite Beispiel startet den Dienst im Modus `hybrid` mit dem Upstream-Fallback und ohne Prüfung des Zertifikats des Upstreams (Abschnitt `Modus hybrid`). Vor `start: bereit` steht die Warnung dazu.

Datei: [beispiele/logzeilen-warnung-upstream.txt](beispiele/logzeilen-warnung-upstream.txt)
```
$ docker run --rm -e MODE=hybrid -e HYBRID_FALLBACK=enabled -e UPSTREAM_URL=https://upstream.example -e FALLBACK_ALLOW_HOSTS=upstream.example -e UPSTREAM_TLS_INSECURE_SKIP_VERIFY=true odata-recorder:build /out/odata-recorder start
--- Ablauf
signal SIGTERM
--- Standardausgabe
--- Fehlerausgabe
time=<ZEIT> level=WARN msg="start: Zertifikatsprüfung zum Upstream abgeschaltet" ereignis=tls_pruefung_aus
time=<ZEIT> level=INFO msg="start: bereit" mode=hybrid listen=127.0.0.1:8080
--- Ausgangswert
0
```

Das dritte Beispiel öffnet die Admin-Schnittstelle außerhalb von Loopback ohne TLS (Abschnitt `TLS der Admin-Schnittstelle`). Vor `start: bereit` steht die Warnung dazu.

Datei: [beispiele/logzeilen-warnung-admin.txt](beispiele/logzeilen-warnung-admin.txt)
```
$ docker run --rm -e MODE=mock -e ADMIN_LISTEN=0.0.0.0:8081 -e ADMIN_ALLOW_PLAINTEXT=true odata-recorder:build /out/odata-recorder start
--- Ablauf
signal SIGTERM
--- Standardausgabe
--- Fehlerausgabe
time=<ZEIT> level=WARN msg="start: Admin-Listener ohne TLS erreichbar" ereignis=admin_klartext
time=<ZEIT> level=INFO msg="start: bereit" mode=mock listen=127.0.0.1:8080
--- Ausgangswert
0
```

## Schutz der Daten

Um Core-Dumps, Swap, Diagnose-Dumps und Body-Logging in Middleware kümmert sich der Betreiber, der Recorder prüft nichts davon. Werte, die ein Client im Modus `mock` oder `hybrid` schreibt, speichert der Dienst unverändert. Welche Testdaten zulässig sind, verantwortet der Betreiber.

## Fehlercodes

Dieser Abschnitt führt die Fehlercodes, die das Binary dem Anwender zeigt. Ein Fehlercode beginnt mit `ODR-E` und trägt vier Ziffern.

| Code | Bedeutung |
|---|---|
| `ODR-E2001` | Die Startkonfiguration ist ungültig. |
| `ODR-E2101` | Die Anfrage an die Admin-Schnittstelle hat kein gültiges Token (HTTP 401). |
| `ODR-E2102` | Die Anfrage an die Admin-Schnittstelle ist ungültig (HTTP 400, 404 oder 405). |
| `ODR-E2401` | Die Aufnahme oder die Schwärzung eines Austauschs ist fehlgeschlagen. |
| `ODR-E3001` | Gespeicherte Daten sind beschädigt oder nicht ladbar, etwa weil die Datei fremd ist oder von einer neueren Schemaversion stammt. |
| `ODR-E4001` | Der Upstream ist nicht erreichbar. |
| `ODR-E5001` | Kein aufgezeichneter Austausch passt zur Anfrage. |
| `ODR-E5002` | Alle aufgezeichneten Austausche sind verbraucht. |
| `ODR-E5003` | Die Zuordnung zu Workspace und Replay fehlt, ist leer oder mehrdeutig. |
| `ODR-E5004` | Die Zuordnung gehört zu einem anderen Service. |
| `ODR-E5005` | Für den Pfad ist kein Service konfiguriert. |
| `ODR-E5006` | Die Kodierung der Anfrage ist ungültig, oder Pfad oder Query tragen ein unkodiertes `#`. |
| `ODR-E5007` | Der nächste erwartete Austausch hat einen anderen Match-Key. |
| `ODR-E5008` | Der gefundene Austausch lässt sich nicht abspielen. |
| `ODR-E5009` | Keine Aufnahme-Session des Services nimmt die Anfrage an. |
| `ODR-E5010` | Der Server ist angehalten und verarbeitet die Anfrage nicht. |
| `ODR-E6001` | Der Mock unterstützt die Abfrage oder den lesenden Zugriff nicht. |
| `ODR-E6002` | Der Mock unterstützt die Änderung oder den schreibenden Zugriff nicht, etwa ein `MERGE` an einer V2-Collection. |
| `ODR-E6003` | Die aufgezeichneten Daten decken die Anfrage nicht ab: eine Abfrage auf ein nicht vollständiges Entity-Set im strikten Modus, eine unbekannte Entity in einem solchen Set oder eine Eigenschaft, die der Bestand nicht kennt, oder eine Teiländerung an einer unvollständigen Entity (Abschnitt `Modus mock`). |
| `ODR-E6004` | Die Metadaten des Services fehlen oder sind ungültig. |
| `ODR-E6005` | Die OData-URL der Anfrage ist ungültig. |
| `ODR-E6006` | Der Service hat die Version `2.0`, und die Anfrage nutzt eine Eigenschaft von OData V2 außerhalb des Umfangs, etwa einen ungültigen Methodentunnel oder eine unzulässige Vorbedingung (HTTP 501). |
| `ODR-E6007` | Der Request-Body ist nicht lesbar oder verstößt gegen das Modell, etwa bei einem Widerspruch zum Schlüssel der URL. |
| `ODR-E6008` | Die Entity oder das Entity-Set ist unbekannt. Bei SAP-Metadaten fehlt der angefragte Typ oder sein Name ist mehrdeutig. |
| `ODR-E6009` | Der Schlüssel der Entity ist bereits vergeben. |
| `ODR-E6010` | Die Bedingung von `If-Match` oder `If-None-Match` trifft den ETag der Entity nicht (HTTP 412); die Änderung unterbleibt. |
| `ODR-E6101` | Der Import einer Session in eine Baseline ist ungültig oder widersprüchlich (HTTP 422). |
| `ODR-E6102` | Eine Kennung des Imports ist mit anderem Inhalt erneut benutzt (HTTP 409). |
| `ODR-E7001` | Der Workspace ist unbekannt. |
| `ODR-E7002` | Der Snapshot ist unbekannt. |
| `ODR-E7003` | Die Aufnahme-Session ist unbekannt. |
| `ODR-E7004` | Eine Baseline verweist auf die Session; sie lässt sich nicht löschen (HTTP 409). |
| `ODR-E7005` | Der Import ist unbekannt. |
| `ODR-E7006` | Der Name des Snapshots ist im Workspace vergeben (HTTP 409). |
| `ODR-E7007` | Die Kennung des Workspace ist vergeben (HTTP 409). |
| `ODR-E7008` | Die Art des Snapshots passt nicht zur Aktion (HTTP 422). |
| `ODR-E7009` | Die Session ist noch offen. |
| `ODR-E7010` | Die Kennung der Session ist vergeben (HTTP 409). |
| `ODR-E7011` | Die Session ist nicht offen (HTTP 409). |
| `ODR-E9001` | Ein interner Fehler ist aufgetreten. |

## Fehlerbehebung

### Unbekanntes Kommando

Meldung: `Unbekanntes Kommando: <Argument>`, dazu in der zweiten Zeile `Hilfe: odata-recorder help`

Lösung: Rufe `odata-recorder help` auf, um die Kurzhilfe zu lesen. Rufe das Binary sonst ohne Argument, nur mit `help`, `--help`, `-h` oder `version` oder, um den Dienst zu starten, nur mit `start` auf; hinter einem Kommando steht kein weiteres Argument.

Das erste Beispiel zeigt ein Argument, das kein Kommando ist, das zweite `version` mit einem weiteren Argument; `<Argument>` in der Meldung steht im ersten Beispiel für `foo`, im zweiten für `version`.

Datei: [beispiele/fehler-unbekanntes-kommando.txt](beispiele/fehler-unbekanntes-kommando.txt)
```
$ docker run --rm odata-recorder:build /out/odata-recorder foo
--- Standardausgabe
--- Fehlerausgabe
Unbekanntes Kommando: foo
Hilfe: odata-recorder help
--- Ausgangswert
2
```

Datei: [beispiele/fehler-version-mit-zusatz.txt](beispiele/fehler-version-mit-zusatz.txt)
```
$ docker run --rm odata-recorder:build /out/odata-recorder version x
--- Standardausgabe
--- Fehlerausgabe
Unbekanntes Kommando: version
Hilfe: odata-recorder help
--- Ausgangswert
2
```

### Fehlerbilder beim Aufzeichnen und Wiedergeben

Eine Antwort des Dienstes mit Fehlercode ist ein JSON-Objekt mit dem Mitglied `error`, darin `code`, `message` und `target`, und trägt den Header `X-Correlation-Id`; im Modus `mock` unter dem Root eines Service der Version `2.0` gilt die Fehlerform von OData V2 (Abschnitt `Fehlerantworten`). Auf eine `HEAD`-Anfrage sendet der Dienst keinen Body und damit keinen Code: Du siehst den Status und den Header `X-Correlation-Id`. Meldungen beim Start stehen auf der Fehlerausgabe. Den Kopf einer Anfrage (Anfragezeile und Header) begrenzt der Dienst auf rund 64 KiB; eine Anfrage mit 100 KiB Kopf erhält `431` ohne Fehlercode.

| Meldung | Ursache | Lösung |
|---|---|---|
| `ODR-E2001 <Schlüssel>: <Grund>` beim Start | Eine Einstellung ist ungültig oder fehlt, etwa `UPSTREAM_URL` im Modus `record`, oder eine Adresse lässt sich nicht öffnen. | Berichtige den Schlüssel, den die Meldung nennt (Abschnitt `Einstellungen`). Nennt sie `service_root` oder `odata_version`, weicht der Service vom gespeicherten ab: Nimm die Einstellungen des ersten Starts oder ein anderes Datenverzeichnis. |
| `ODR-E3001` `Stored data damaged or not loadable` (500 oder beim Start) | Die Datenbank ist beschädigt, fremd oder von einer neueren Schemaversion, oder eine Datei mit aufgezeichneten Daten ist beschädigt oder fehlt. | Stelle das Datenverzeichnis wieder her oder zeichne in ein leeres Datenverzeichnis erneut auf. |
| `ODR-E4001` `Upstream unavailable` (502 oder 504) | 502: Der Upstream ist nicht erreichbar. 504: Er antwortet nicht innerhalb von `UPSTREAM_TIMEOUT`. | Prüfe `UPSTREAM_URL` und den Upstream, oder setze `UPSTREAM_TIMEOUT` höher. |
| `ODR-E5001` `No matching recorded exchange` (404) | Kein aufgezeichneter Austausch passt: Methode, Pfad, Query, ein Header aus `MATCH_VARY_HEADERS` oder der Body weichen ab, oder der Body der Anfrage ist gepackt oder lässt sich nicht aufzeichnen. | Sende die Anfrage ungepackt, wie beim Aufzeichnen und mit denselben Einstellungen; sonst zeichne sie auf. |
| `ODR-E5002` `Recorded exchanges exhausted` (410) | Die passenden Austausche der Replay-Session sind verbraucht. | Nimm eine neue Kennung der Replay-Session oder setze den Workspace zurück. |
| `ODR-E5003` `Workspace or replay assignment missing or ambiguous` (400) | Beim Abspielen fehlt einer der drei Header, ist leer oder steht mehrfach, oder `X-Recorder-Replay-Session` trägt unerlaubte Zeichen. Beim Aufzeichnen sind mehrere Sessions des Service offen, oder `X-Recorder-Recording-Session` ist leer oder steht mehrfach. | Sende jeden Header mit genau einem Wert. Sind beim Aufzeichnen mehrere Sessions offen, nenne eine im Header `X-Recorder-Recording-Session`. |
| `ODR-E5004` `Assignment belongs to another service` (409) | Der Workspace oder die Session gehört zu einem anderen Service als der Pfad der Anfrage. | Nimm Kennungen des Service, unter dessen Pfad du anfragst. |
| `ODR-E5005` `No service configured for the path` (404) | Der Pfad liegt unter keinem Service-Root, oder die Anfrage ist in absoluter Form. | Prüfe `SERVICE_ROOT_PATH`, und sprich den Dienst als Server an, nicht als HTTP-Proxy. |
| `ODR-E5006` `Invalid request encoding` (400) | Pfad oder Query tragen ein unkodiertes `#`; eine solche Anfrage leitet der Dienst in keinem Modus weiter, zeichnet sie nicht auf und spielt nichts dafür ab. Oder bei `MATCH_INVALID_ENCODING=reject` ist eine `%`-Kodierung der Query ungültig. | Sende das Zeichen als `%23`, auch in einem Text von `$filter`. Bei der `%`-Kodierung: Kodiere die Anfrage gültig oder setze `MATCH_INVALID_ENCODING=literal`. |
| `ODR-E5007` `Next expected exchange has a different match key` (409) | Bei `REPLAY_STRATEGY=strict` ist eine andere Anfrage an der Reihe, oder die Replay-Session hängt an einem Austausch, den der Dienst nicht abspielen kann. | Sende die Anfragen in der Reihenfolge der Aufzeichnung oder beginne mit einer neuen Kennung der Replay-Session. Hängt die Session, hilft beides nicht: siehe Abschnitt `Welche Antwort beim Abspielen kommt`. |
| `ODR-E5008` `Matched exchange is not replayable` (422) | Der passende Austausch ist nicht vollständig aufgezeichnet, oder sein Antwort-Body ist geschwärzt. | Zeichne erneut auf (Abschnitt `Was unterstützt ist`); bei geschwärztem Body setze `REPLAY_REDACTED_BODIES=true`. |
| `ODR-E5009` `No recording session accepts the request` (409) | Beim Aufzeichnen ist keine Session des Service offen, oder `X-Recorder-Recording-Session` nennt eine, die nicht offen ist. | Lege eine Session an (`POST /__admin/sessions`) oder starte den Dienst erneut; nenne im Header eine offene. |
| `ODR-E5010` `Service is shutting down` (503) | Der Dienst beendet sich gerade. | Sende die Anfrage nach dem nächsten Start erneut. |
| `ODR-E6004` `Metadata invalid or unsupported` (422, beim Import) | Die Session enthält kein brauchbares `$metadata`: Es fehlt; die Anfrage war kein `GET`, schrieb `%24metadata` oder trug einen anderen Query-Parameter als `$format`; die Antwort hatte nicht den Status `200`, keinen XML-Typ als Content-Type (ohne `charset` oder mit `charset=utf-8`) oder ist nicht vollständig aufgezeichnet, etwa weil ihre Wurzel nicht `Edmx` ist; das Dokument ist ungültig oder nicht unterstützt; oder es gibt mehrere verschiedene. Ebenso passt ein genannter `metadata_hash` nicht. | Zeichne `$metadata` wie in Schritt 3 des Rundlaufs in einer Session zusammen mit den Daten auf und importiere diese. |
| `ODR-E6101` `Baseline import invalid or inconsistent` (422) | Eine aufgezeichnete Antwort passt nicht zum `$metadata`, oder zwei widersprechen sich, etwa eine Entity mit zwei Werten. | Zeichne gegen einen ruhenden Upstream erneut auf. Unterscheiden sich die Schlüssel allein in einem geschwärzten Teil einer Adresse, hilft das nicht: siehe den Absatz `Adressen in Bodies` im Abschnitt `Geschwärzte Werte`. |
| `ODR-E6102` `Import id reused with different content` (409) | Die `import_id` gehört schon zu einem Import mit anderem Inhalt. | Wähle eine andere `import_id`. |
| `ODR-E7001` `Workspace unknown` (404) | Den Workspace gibt es nicht. | Prüfe die Kennung mit `GET /__admin/workspaces`. |
| `ODR-E7003` `Recording session unknown` (404) | Die Aufnahme-Session gibt es nicht. | Prüfe die Kennung mit `GET /__admin/sessions`. |
| `ODR-E7009` `Session is still open` (409) | Du importierst oder spielst eine offene Session ab. | Beende sie mit `POST /__admin/sessions/{id}/close`. |
| `ODR-E7011` `Session is not open` (409) | Du beendest eine Session, die nicht offen ist. | Es ist nichts zu tun: Die Session ist beendet. |
| `ODR-E9001` `Internal error` (500 oder beim Start) | Im Dienst ist ein interner Fehler aufgetreten. | Wiederhole die Anfrage oder den Start und lies die Meldungen auf der Fehlerausgabe. |
| `ODR-E2401` in einer Meldung auf der Fehlerausgabe | Ein Body ließ sich nicht aufzeichnen oder nicht schwärzen. Der Client erhält die Antwort des Upstreams unverändert. | Prüfe, was unterstützt ist (Abschnitt `Was unterstützt ist`), und zeichne erneut auf. |
