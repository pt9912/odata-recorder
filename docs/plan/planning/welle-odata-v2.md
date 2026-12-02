# Welle welle-odata-v2: OData V2 als Kompatibilitätsumfang (Kann)

**Lifecycle:** Diese Datei entsteht bei der **Eröffnung** der Welle und liegt
flach unter `docs/plan/planning/`; bei Closure wandert sie per `git mv` nach
`done/` (neben ihre `welle-<Kennung>-results.md`). Der Zustand ist die
Verzeichnis-Position — kein Status-Feld. Diese Welle ist vor ihrem Start angelegt
(Entscheidung des Users vom 2026-10-30); seit dem Start ihrer ersten Slices (Ausnahme je Slice, §2) steht sie in der
Roadmap unter *Offene Wellen*. Der Zustand eines Slice ist das Verzeichnis, in
dem seine Datei liegt; die Links der Slice-Liste (§4) nennen es.

**Zielmeilenstein:** kein Meilenstein-Bezug (Kann-Umfang, nicht Teil der Erstabnahme nach dem Lastenheft).

**Verantwortlich:** pt9912. **Datum:** 2026-10-30.

---

## 1. Welle-Ziel

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht.

Ein als V2 deklarierter Dienst wird über einen versionierten Adapter verarbeitet: Metadaten und Standardabfrage nach dem dokumentierten V2-Umfang, ein leeres Ergebnis bleibt im V2-Antwortformat konsistent, eine nicht unterstützte V2-Eigenschaft ergibt einen expliziten Kompatibilitätsfehler (`LH-FA-17`). Das V4-Domainmodell bleibt unberührt, und es gibt keine Vermischung von V2 und V4 in einem Service-Modell (`LH-FA-17.a`, Erweiterungspunkt „OData V2“ der Architektur).
Kann-Umfang: nicht Teil der Erstabnahme, und die Aufzeichnung (`record`) ist von der Version unabhängig. Eine Welle, weil der Closure-Trigger den Rundlauf Import, Workspace und Abfrage für einen V2-Dienst beobachtet, nicht die Parser einzeln.

## 2. Trigger (Welle startet)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Regeln — ein Trigger ist **beobachtbar** dann, wenn ein *anderer*
Mensch ohne Rückfrage sagen kann, ob er eingetreten ist; ein Datum darf erwähnt
werden, aber nie Trigger sein. Und der **Start**-Trigger ist **kein Ergebnis
dieser Welle**: Steht er in der Slice-Liste unten, ist er falsch platziert.

- `welle-mock` liegt in `done/`: der V2-Adapter ersetzt Payload-Schreiber und Query-Parser hinter den Ports, die der Mock-Kern nutzt; Query und Rundlauf setzen den Mock-Kern voraus.
- Eine ADR des Architect zum versionierten Adapter (Aufteilung der Ports je Version, Ort von `odata_version`) ist `Accepted`: erfüllt durch [ADR-0011](../adr/README.md) (2026-11-01).
- Die Reihenfolge nach den Muss-Wellen ist Priorisierung, keine Abhängigkeit; sie steht deshalb nicht im Trigger.

**Trigger je Slice (Code-Abhängigkeit, Zusatz zum Trigger):** [`slice-v2-import-codecs`](done/slice-v2-import-codecs.md), [`slice-v2-metadaten`](done/slice-v2-metadaten.md), [`slice-v2-payload-lesen`](done/slice-v2-payload-lesen.md) und [`slice-v2-query`](done/slice-v2-query.md) (der Parser) brauchen nur die ADR (`Accepted`, erfüllt) und die Spezifikation (`SPEC-170` bis `SPEC-177`), nicht `welle-mock`: der Parser kennt das Modell nicht, der Test über beide Seiten wandert in den Rundlauf von [`slice-v2-rundlauf`](done/slice-v2-rundlauf.md). [`slice-v2-query-filter`](done/slice-v2-query-filter.md) braucht zusätzlich [`slice-v2-query`](done/slice-v2-query.md) in `done/` (Literal-Funktion, `KompatFehler`, Einhängestelle `WithFilter`), sonst nur die ADR und die Spezifikation. [`slice-v2-payload-schreiben`](done/slice-v2-payload-schreiben.md) braucht [`slice-odata-json-schreiben`](done/welle-mock/slice-odata-json-schreiben.md) (Teil 1 von `welle-mock`) und den Vertrag der Schreib-Schnittstelle in der Spezifikation. [`slice-v2-bootstrap`](done/slice-v2-bootstrap.md) (Teil A) braucht alle davor, `welle-mock` ganz, [`slice-bootstrap-m3`](done/welle-mock/slice-bootstrap-m3.md) und [`slice-handbuch-meldungskatalog`](done/slice-handbuch-meldungskatalog.md). [`slice-v2-rundlauf`](done/slice-v2-rundlauf.md) (Teil B) braucht [`slice-v2-bootstrap`](done/slice-v2-bootstrap.md) in `done/` und dieselben Trigger des Gebers. [`slice-v2-faenger`](done/slice-v2-faenger.md) braucht [`slice-v2-payload-lesen`](done/slice-v2-payload-lesen.md), [`slice-v2-query`](done/slice-v2-query.md) und [`slice-v2-query-filter`](done/slice-v2-query-filter.md) in `done/`, nicht den Rundlauf. [`slice-v2-adresse-schluessel`](done/slice-v2-adresse-schluessel.md) braucht [`slice-v2-rundlauf`](done/slice-v2-rundlauf.md) in `done/` und gemergt. [`slice-v2-funktionsimport`](done/slice-v2-funktionsimport.md) braucht dasselbe; er läuft parallel zu [`slice-v2-adresse-schluessel`](done/slice-v2-adresse-schluessel.md). [`slice-v2-fehlerobjekt`](in-progress/slice-v2-fehlerobjekt.md) braucht dasselbe; er läuft nach [`slice-v2-adresse-schluessel`](done/slice-v2-adresse-schluessel.md) und parallel zu [`slice-v2-funktionsimport`](done/slice-v2-funktionsimport.md) (§4 des Plans). Der Trigger der Welle bleibt formal.

## 3. Closure-Trigger (Welle schließt)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht — der Trigger muss das *Mehr* gegenüber den
einzelnen Slice-DoDs benennen; kann er das nicht, liegt keine Welle vor.

- Alle Slices der Welle liegen in `done/`.
- `make gates` ist grün; `make gegenproben` ist grün.
- Ein Test zeichnet einen Referenzdienst mit V2-Antworten auf, importiert die Session, legt einen Workspace an und beantwortet im Modus `mock` die Metadaten und eine Standardabfrage nach dem dokumentierten V2-Umfang; ein leeres Ergebnis bleibt im V2-Format, eine nicht unterstützte V2-Eigenschaft ergibt einen expliziten Kompatibilitätsfehler (Träger: [slice-v2-rundlauf](done/slice-v2-rundlauf.md)).
- Ein Dienst der Version V4 verhält sich nach dem Slice-Satz wie vorher: die Tests von `welle-mock` laufen unverändert grün.
- Das Handbuch deckt alles ab, was das Binary dieser Welle kann (V2-Umfang, Kompatibilitätsfehler); das Kataloge-Gate aus [`slice-handbuch-meldungskatalog`](done/slice-handbuch-meldungskatalog.md) ist grün.
- Die Closure-Notiz liegt als `welle-odata-v2-results.md` im Ruheort `done/`.

## 4. Slices in dieser Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Lifecycle als State Machine — der Zustand eines Slice ist sein
Lifecycle-Verzeichnis und wird hier **nicht** gespiegelt.

| Slice | Titel | Bezug |
|---|---|---|
| [slice-v2-metadaten](done/slice-v2-metadaten.md) | Metadaten-Leser für V2 (EDMX/CSDL V2) mit Validierungsbericht und Version je Service | `LH-FA-17`, `LH-RB-01`; `LH-FA-17.a`, `SPEC-002` |
| [slice-v2-import-codecs](done/slice-v2-import-codecs.md) | Der Import nimmt den Satz der Codecs je Dienst entgegen (`baselineimport.Dienst.Codecs`) | `LH-FA-17`, `LH-FA-18`; `SPEC-127` Nr. 1, `SPEC-175` |
| [slice-v2-payload-lesen](done/slice-v2-payload-lesen.md) | Leser für V2-Antworten (JSON mit der Hülle `d`) für den Import | `LH-FA-17`; `LH-FA-17.a`, `SPEC-172` Nr. 1 bis 5 |
| [slice-v2-payload-schreiben](done/slice-v2-payload-schreiben.md) | Schreiber für V2-Antworten für den Mock, leeres Ergebnis, Fehlerobjekt | `LH-FA-17`, `LH-QA-05`; `SPEC-172` Nr. 6 und 7 |
| [slice-v2-query](done/slice-v2-query.md) | Pfad, Optionen und expliziter Kompatibilitätsfehler `ODR-E6006` des V2-Umfangs, Einhängestelle `WithFilter` | `LH-FA-17`, `LH-QA-05`; `LH-FA-17.a`, `SPEC-173`, `SPEC-174` |
| [slice-v2-query-filter](done/slice-v2-query-filter.md) | Leser von `$filter` des V2-Umfangs (Grammatik, Kompatibilitätsfehler im Ausdruck), nach [`slice-v2-query`](done/slice-v2-query.md) | `LH-FA-17`, `LH-QA-05`; `LH-FA-17.a`, `SPEC-173` Nr. 5, `SPEC-174` |
| [slice-v2-bootstrap](done/slice-v2-bootstrap.md) | Wahl des Satzes je Service-Version im Composition Root: Konfiguration, Anlage, Wahl und Zeilen der Kataloge (Teil A der Schlussverdrahtung) | `LH-FA-17`, `LH-FA-12`; `LH-FA-17.a`, `SPEC-054`, `SPEC-175` |
| [slice-v2-rundlauf](done/slice-v2-rundlauf.md) | Rundlauf gegen einen Referenzdienst V2, Referenzdienst als Test-Server und Kapitel zu V2 im Handbuch (Teil B); braucht [slice-v2-bootstrap](done/slice-v2-bootstrap.md) in `done/` | `LH-FA-17`, `LH-FA-12`; `LH-FA-17.a`, `SPEC-170` bis `SPEC-175` |
| [slice-v2-faenger](done/slice-v2-faenger.md) | Nachzug der Fänger der V2-Leser, die schmaler als ihre Zusage sind (Kreis in `BaseType`, Schlüsselliteral-Paar, Elementzahl, Filter-Leser); nur Tests | `LH-FA-17`, `LH-QA-05`; `SPEC-172` Nr. 3, `SPEC-173`, `SPEC-162` Nr. 6 und 7, `SPEC-164` |
| [slice-v2-adresse-schluessel](done/slice-v2-adresse-schluessel.md) | Fix: Adresse in `__metadata.uri` mit Schlüsseln vom Typ `Edm.Guid` und `Edm.DateTime` in der Literalform der V2-URL; braucht [slice-v2-rundlauf](done/slice-v2-rundlauf.md) in `done/` und gemergt | `LH-FA-17`; `LH-FA-17.a`, `SPEC-172` Nr. 6, `SPEC-173` Nr. 3 |
| [slice-v2-funktionsimport](done/slice-v2-funktionsimport.md) | Fix: `GET` und `HEAD` auf einen Funktionsimport eines V2-Service ergeben im Mock den expliziten Kompatibilitätsfehler; braucht [slice-v2-rundlauf](done/slice-v2-rundlauf.md) in `done/` und gemergt, läuft neben [slice-v2-adresse-schluessel](done/slice-v2-adresse-schluessel.md) | `LH-FA-17`, `LH-QA-05`, `LH-RB-01`; `LH-FA-17.a`, `SPEC-171`, `SPEC-174` |
| [slice-v2-fehlerobjekt](in-progress/slice-v2-fehlerobjekt.md) | Fehlerantworten eines Service der Version `2.0` im Modus `mock` in der Form von OData V2; braucht [slice-v2-rundlauf](done/slice-v2-rundlauf.md) in `done/` und gemergt, nach [slice-v2-adresse-schluessel](done/slice-v2-adresse-schluessel.md), läuft neben [slice-v2-funktionsimport](done/slice-v2-funktionsimport.md) | `LH-FA-17`, `LH-QA-05`; `LH-FA-17.a`, `SPEC-006`, `SPEC-172` Nr. 6 |

Der Zustand eines Slice ist das Verzeichnis, in dem seine Datei liegt; die Links der Tabelle nennen es. Die Pläne tragen ihre Start-Trigger mit Abhängigkeiten, und `plan-welle` gleicht sie beim Start gegen den Ist-Stand ab. Marken und Betriebsregeln setzt der Planner beim Start (`SPEC-128`).

**Pflicht Handbuch:** Jeder Slice, dessen Ergebnis ein Anwender am Binary sieht (neues Kommando, Konfigurationsschlüssel, Fehlercode, HTTP-Schnittstelle, Betriebsart), trägt in seiner DoD den Punkt „Handbuch-Kapitel im selben Slice nachgezogen (Ist-Zustand, belegt durch ein Beispiel als Datei gegen das gebaute Binary); das Kataloge-Gate ist grün“. In dieser Welle betrifft er [`slice-v2-bootstrap`](done/slice-v2-bootstrap.md) (Schlüssel `SERVICE_ODATA_VERSION` und Fehlercode `ODR-E6006`: die Zeilen der Tabellen) und [`slice-v2-rundlauf`](done/slice-v2-rundlauf.md) (das Kapitel zu V2, dessen Aussagen der Rundlauf belegt), [`slice-v2-adresse-schluessel`](done/slice-v2-adresse-schluessel.md) (der Absatz zu `__metadata.uri`), [`slice-v2-funktionsimport`](done/slice-v2-funktionsimport.md) (der Satz zum Funktionsimport), [`slice-v2-fehlerobjekt`](in-progress/slice-v2-fehlerobjekt.md) (der Satz zur Fehlerantwort) und die übrigen Slices nur, soweit sie einen Fehlercode einführen.

## 5. Abhängigkeiten

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte.

- Blockiert: [welle-odata-v2-iam](welle-odata-v2-iam.md) und [welle-odata-v2-schreiben](welle-odata-v2-schreiben.md) (ihr Trigger: diese Welle in `done/`; sie erweitern den dokumentierten V2-Umfang, die Punkte in §6 hier bleiben für diese Welle ausgeschlossen).
- Wird blockiert von: `welle-mock` (die Ports und der Kern, hinter denen der V2-Adapter steht; [`slice-v2-metadaten`](done/slice-v2-metadaten.md) und der Lese-Teil von `slice-v2-payload` ausgenommen, §2) und einer ADR des Architect zum versionierten Adapter.
- **Import je Version, entschieden** (`SPEC-175` Nr. 4): derselbe Importer mit dem Satz der Codecs je Dienst ([`slice-v2-import-codecs`](done/slice-v2-import-codecs.md)), verdrahtet in [`slice-v2-bootstrap`](done/slice-v2-bootstrap.md).
- Unabhängig: `welle-hybrid`, `welle-betrieb`, `welle-admin-api`, `welle-etag`, `welle-expand-batch`.
- Abhängigkeiten der Slices (Pfeil heißt: braucht; die frühere Kette metadaten → payload → query → bootstrap gilt nicht mehr): [`slice-v2-import-codecs`](done/slice-v2-import-codecs.md), [`slice-v2-metadaten`](done/slice-v2-metadaten.md), [`slice-v2-payload-lesen`](done/slice-v2-payload-lesen.md) und [`slice-v2-query`](done/slice-v2-query.md) brauchen nur [ADR-0011](../adr/README.md) `Accepted` und die Spezifikation; [`slice-v2-query-filter`](done/slice-v2-query-filter.md) → [`slice-v2-query`](done/slice-v2-query.md) (Reihenfolge [`slice-v2-query`](done/slice-v2-query.md), dann [`slice-v2-query-filter`](done/slice-v2-query-filter.md), dann [`slice-v2-bootstrap`](done/slice-v2-bootstrap.md), dann [`slice-v2-rundlauf`](done/slice-v2-rundlauf.md); [`slice-v2-faenger`](done/slice-v2-faenger.md) braucht allein die drei Geber seiner Sendungen und steht in keiner Reihenfolge zum Rundlauf; der Schnitt von [`slice-v2-query`](done/slice-v2-query.md) am Teil ohne geteilten Mechanismus, die Grammatik von `$filter`); [`slice-v2-payload-schreiben`](done/slice-v2-payload-schreiben.md) → [`slice-odata-json-schreiben`](done/welle-mock/slice-odata-json-schreiben.md) (`welle-mock`) und den Vertrag der Schreib-Schnittstelle; [`slice-v2-bootstrap`](done/slice-v2-bootstrap.md) → alle davor, `welle-mock`, [`slice-bootstrap-m3`](done/welle-mock/slice-bootstrap-m3.md), [`slice-handbuch-meldungskatalog`](done/slice-handbuch-meldungskatalog.md); [`slice-v2-rundlauf`](done/slice-v2-rundlauf.md) → [`slice-v2-bootstrap`](done/slice-v2-bootstrap.md) in `done/` und dieselben Trigger des Gebers; [`slice-v2-adresse-schluessel`](done/slice-v2-adresse-schluessel.md) → [`slice-v2-rundlauf`](done/slice-v2-rundlauf.md) in `done/` und gemergt; [`slice-v2-funktionsimport`](done/slice-v2-funktionsimport.md) → dasselbe, parallel zu [`slice-v2-adresse-schluessel`](done/slice-v2-adresse-schluessel.md) (Produktcode disjunkt, die gemeinsamen Dateien an verschiedenen Stellen; §4 des Plans); [`slice-v2-fehlerobjekt`](in-progress/slice-v2-fehlerobjekt.md) → dasselbe und [`slice-v2-adresse-schluessel`](done/slice-v2-adresse-schluessel.md), parallel zu [`slice-v2-funktionsimport`](done/slice-v2-funktionsimport.md) (Produktcode disjunkt, die gemeinsamen Dateien an verschiedenen Stellen; die Aufrufstelle des Funktionsimports gehört zu seiner Menge, der zweite Zweig nimmt den ersten vor dem Handoff auf; §4 des Plans).
- **Entscheidung zum Funktionsimport** (Nr. 51 der [offenen Entscheidungen](offene-entscheidungen.md), 2026-12-01): beheben, nicht als Grenze führen. Träger: [`slice-v2-funktionsimport`](done/slice-v2-funktionsimport.md). §6 *Funktionsimport gegen `LH-FA-17` Negative* des [Rundlaufs](done/slice-v2-rundlauf.md) führt die Frage mit Ausgang *eingetreten* und diesem Slice.
- **Antwort zur Form des Fehlerobjekts** (Nr. 43 der offenen Entscheidungen; User, 2026-12-01, wörtlich „deine Empfehlungen“): **nachliefern**, die Empfehlung des Orchestrators, nicht die des Architect in der Zeile. Träger: [`slice-v2-fehlerobjekt`](in-progress/slice-v2-fehlerobjekt.md). Die Zeile steht in den [offenen Entscheidungen](offene-entscheidungen.md) unter *Beantwortet*; §6 *Fehlerform* des [Rundlaufs](done/slice-v2-rundlauf.md) führt Ausgang *eingetreten* und den Slice.
- **Stand nach dem Rundlauf** (Closure von [`slice-v2-rundlauf`](done/slice-v2-rundlauf.md), 2026-12-01): sein Closure-Kriterium der Welle (§3, Rundlauf) ist belegt, außer dem Funktionsimport. Offen sind die drei Fix-Slices. [`slice-v2-adresse-schluessel`](done/slice-v2-adresse-schluessel.md) und [`slice-v2-funktionsimport`](done/slice-v2-funktionsimport.md) sind in Arbeit; bei [`slice-v2-fehlerobjekt`](in-progress/slice-v2-fehlerobjekt.md) darf die Arbeit des Architect davor laufen, sein Code folgt beiden.
- **Stand nach dem Fix der Adresse** (Closure von [`slice-v2-adresse-schluessel`](done/slice-v2-adresse-schluessel.md), 2026-12-01): `__metadata.uri` ist je Schlüsseltyp lesbar (`LH-FA-17` Happy Path); die Fix-Runde zur Verifikation hat keine Prüfrunde gesehen (dort §7). Offen sind [`slice-v2-funktionsimport`](done/slice-v2-funktionsimport.md) und [`slice-v2-fehlerobjekt`](in-progress/slice-v2-fehlerobjekt.md), beide in Arbeit in eigenen Zweigen; der Merge nach `main` gehört dem Integrationsschritt. Das Fehlerobjekt startet unter der Annahme „beim Vertrag bleiben“ zu Nr. 55 der [offenen Entscheidungen](offene-entscheidungen.md) (Form des Herstellers; §6 des Plans).
- **Stand nach dem Funktionsimport** (Closure von [`slice-v2-funktionsimport`](done/slice-v2-funktionsimport.md), 2026-12-01): `GET` und `HEAD` auf einen Funktionsimport eines V2-Service sind im Mock `501` `ODR-E6001` (`LH-FA-17` Negative); damit ist das Closure-Kriterium *Rundlauf* (§3) auch für den Funktionsimport belegt, sobald der Zweig gemergt ist. Die Fix-Runde zur Verifikation hat keine Prüfrunde gesehen (dort §7). **Der Merge nach `main` wartet auf die Entscheidung des Users zu `Accepted`**, weil der Slice den Lesepfad des Mock ändert, den der Lasttest `abnahme` gemessen hat. Offen bleibt [`slice-v2-fehlerobjekt`](in-progress/slice-v2-fehlerobjekt.md).
- **Stand nach dem Fehlerobjekt** (Closure von [`slice-v2-fehlerobjekt`](in-progress/slice-v2-fehlerobjekt.md), 2026-12-02): jede Fehlerantwort unter dem Root eines V2-Service im Modus `mock` trägt die Form von V2 mit Kennzeichen (`LH-FA-17`, `LH-QA-05`), Review und Verifikation ohne offenes HIGH oder MEDIUM (dort §7). Damit liegen alle Slices der Welle in `done/`, sobald der Zweig gemergt ist; die übrigen Kriterien von §3 prüft die Closure der Welle. Nr. 55 der [offenen Entscheidungen](offene-entscheidungen.md) bleibt beim User, nicht blockierend.
- **Zustand:** Der Zustand eines Slice ist das Verzeichnis, in dem seine Datei liegt; die Links der Tabelle (§4) nennen es.
- **Fänger, die schmaler als ihre Zusage sind** (aus [`slice-v2-payload-lesen`](done/slice-v2-payload-lesen.md), [`slice-v2-query`](done/slice-v2-query.md) und [`slice-v2-query-filter`](done/slice-v2-query-filter.md)): geliefert von [`slice-v2-faenger`](done/slice-v2-faenger.md) (§7 dort), mit den Prüfgrenzen in dessen §3.
- **Rückgabe an den Architect** (Geber [`slice-v2-query`](done/slice-v2-query.md)): entschieden; `SPEC-162` Nr. 7 nennt die Elementzahl vor der Prüfung der Elemente auch für `$orderby` ([`slice-v2-faenger`](done/slice-v2-faenger.md) §6).
- **Schnitt der Schlussverdrahtung und Umadressierung der Sendungen** (`AGENTS.md` §3.13): [`slice-v2-bootstrap`](done/slice-v2-bootstrap.md) trägt Konfiguration, Anlage, Wahl des Satzes und die Zeilen der Kataloge (Teil A, Zeilen A01 bis A22), [`slice-v2-rundlauf`](done/slice-v2-rundlauf.md) den Rundlauf, den Referenzdienst V2, das Kapitel zu V2 mit dem gebundenen Beispiel und den Fänger der Versions-Kopfzeilen (Teil B, Zeilen B01 bis B20). Die Pläne in `done/` nennen als Nehmer `slice-v2-bootstrap` und bleiben als Zeitdokumente stehen; die Sendung geht je nach Gegenstand an Teil A (Verdrahtung `CodecSatz{URL: …}` mit `WithFilter`, Version in der Konfiguration, Wahl des Satzes, Zeile `ODR-E6006`, Start-Liste) oder an Teil B (Fänger „Versions-Kopfzeilen ändern nichts“, Schlüsselliteral-Paar, Test über beide Seiten, Wirkung von `NurLesend` und Darstellungskopf, Kapitel zu V2). Jede Sendung steht mit der Kennung des Gebers in §1 des Nehmers.
- **Register-Sichtung (Eröffnung Schritt 2):** `observations/` gesichtet, Stand dieses Plans. Treffer, beim Start in den Slice-Plänen (§8) mit dem dann aktuellen Zähler als Risiko zu führen: `BEO-REPO/hilfe-ersetzt-argument-verdeckt-eigenschaften` (2×) für Fakes der Codec-Ports; `BEO-REPO/betriebsregel-fuer-repo-dateien-verletzt` (1×); die Slices [`slice-v2-metadaten`](done/slice-v2-metadaten.md), `slice-v2-payload` (Lesen) und [`slice-v2-query`](done/slice-v2-query.md) sind Leser fremder Bytes; die Formel nach `SPEC-128` kennt dafür keinen Zuschlag mehr, die Produktcode-Erwartung des Architect ist ein fester Anteil der Schätzung. Kein offener Eintrag erreicht mit dieser Welle 3×.

## 6. Out-of-Scope für diese Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Eröffnung Schritt 1 — Out-of-Scope gehört zur
Zielsetzung: Was nicht ausdrücklich ausgeschlossen ist, dehnt die Welle, bis
der Closure-Trigger unerreichbar wird.

- Vollständige Kompatibilität zu herstellerspezifischen (SAP-)Erweiterungen — Out-of-Scope von `LH-FA-17`.
- Vermischung von V2 und V4 in einem Service-Modell — `LH-FA-17.a`.
- Änderungen am V4-Pfad (Mock, Replay, Record) über die Ports hinaus, hinter denen der Adapter steht. [`slice-v2-funktionsimport`](done/slice-v2-funktionsimport.md) ändert den gemeinsamen Mock-Dienst; das Verhalten eines Service der Version `4.0` bleibt dabei, auch an dessen Funktionsimporten.
- Funktionsimporte ausführen: außerhalb des Umfangs, sie ergeben einen Kompatibilitätsfehler ([`slice-v2-funktionsimport`](done/slice-v2-funktionsimport.md)); `upsert` führt [welle-odata-v2-schreiben](welle-odata-v2-schreiben.md).
- V2-Mutationen (POST, MERGE, PUT, DELETE): außerhalb des Umfangs, ergeben `ODR-E6006` mit der Ursache `methode` (`SPEC-170` Nr. 2, `SPEC-174` Nr. 3).

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-traceability.md`
§Herkunfts-Anker für Steering-Loop-Regeln — dort die **Ruheort-Regel**: Die
beiden Zeiger unten sind so zu schreiben, wie sie vom Ruheort `done/` auflösen,
nicht vom Schreibort.

Ergebnis: `welle-odata-v2-results.md` (Geschwister im Ruheort `done/`).
Zähler: das Beobachtungs-Register eine Ebene über dem Ruheort (das Verzeichnis observations/).
