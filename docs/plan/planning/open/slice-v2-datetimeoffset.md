# Slice slice-v2-datetimeoffset: `Edm.DateTimeOffset` im V2-Umfang

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Punkt 1 des Auftrags.

**Bezug:** `LH-FA-17`, `LH-QA-02`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-170` Nr. 2 bis 4 · `SPEC-171` Nr. 5, 8 · `SPEC-172` Nr. 4 bis 6 und *Ungeprüft* · `SPEC-173` Nr. 3, 5 · `SPEC-174` · `SPEC-165`, `SPEC-166` (nur gelesen) · `SPEC-110`, `SPEC-175` Nr. 1 (Schreibform je Dienst) · `LH-FA-17.a` · `ARC-001`, `ARC-011`.
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie.

**Verantwortlich:** —

**Autor:** pt9912. **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Eine V2-Property vom Typ `Edm.DateTimeOffset` ist unterstützt: der Import übernimmt den Zeitpunkt, der Mock gibt ihn in der V2-Form aus, und das Literal `datetimeoffset'…'` wirkt im Schlüssel und in `$filter`. Heute ist der Typ außerhalb des Umfangs (`SPEC-170` Nr. 3).

**Übernimmt** (Geber [`slice-v2-adresse-schluessel`](../done/slice-v2-adresse-schluessel.md), `AGENTS.md` §3.13): die Adresse in `__metadata.uri` und `Adresse` für einen Schlüsselteil des neuen Typs trägt das Literal dieses Typs, unterschieden vom `datetime'…'` einer Property aus `Edm.DateTime` (W1, §6); die Form entscheidet der Architect an `SPEC-172` Nr. 6 h.

**Übernimmt** (Geber [`slice-v2-schreib-eingabe`](../done/slice-v2-schreib-eingabe.md), `AGENTS.md` §3.13; Architect, 2026-12-02): der Leser der Client-Bodies liest die Werte allein nach `SPEC-172` Nr. 4 (`SPEC-172` Nr. 8 g). Liegt jener Slice beim Start in `done/`, gilt jede Änderung an Nr. 4 und an der Menge der Typen (`SPEC-170` Nr. 3, 4) auch für ihn: der Fänger der Werte führt diese Aufrufstelle mit, und eine Property aus V2-`Edm.DateTimeOffset` im Body ist danach kein `property_typ` mehr. Beide ändern `jsoncodecv2` und laufen nicht zugleich.

**Übernimmt** (Geber [`slice-v2-schreib-eingabe`](../done/slice-v2-schreib-eingabe.md), Review F-5, `AGENTS.md` §3.13; Planner, 2026-12-02): die Regel „`Edm.Date` gehört in V2 nicht zu den sieben Typen“ steht im Paket `jsoncodecv2` an drei Stellen (`entity.go`, `schreiber_bau.go` und `eingabeUnterstuetzt` in `eingabe_deuten.go`), und `TestEingabeWerteWieAntwort` vergleicht nur Typen der sieben, sodass eine Abweichung der Menge zwischen Leser der Antworten, Schreiber und Leser der Client-Bodies nur die eigene Tabelle der jeweiligen Stelle fängt. Wer die Menge der Typen ändert, zieht alle drei Stellen nach; der Fänger führt jede Stelle (ein Fall je Stelle) oder die Stellen sind eine. Die Aufteilung entscheidet der Architect vor dem Code; `Edm.Date` bleibt in V2 `property_typ`.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die übrigen Typen außerhalb (`Edm.Time`, `Edm.Double` und die anderen der Menge) — nicht im Auftrag.
- Delta-Verhalten um `lastModifiedDateTime` und Stichtagsparameter — SAP-Erweiterung, Out-of-Scope der Welle (§6 dort); eine solche Property ist hier eine gewöhnliche Property.
- Funktionen in `$filter` — [`slice-v2-filter-funktionen-modell`](../done/slice-v2-filter-funktionen-modell.md), [`slice-v2-filter-funktionen`](../in-progress/slice-v2-filter-funktionen.md).
- Dienste der Version `4.0` — ihre Zeitpunkte sind geliefert und bleiben.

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

- [ ] Werte (`LH-FA-17`, `LH-RB-01`): die Metadaten führen den Typ als unterstützt, der Leser der Antworten liest jede entschiedene Form, der Schreiber schreibt die Form nach der Einstellung je Dienst (Schlüssel und Feld nach dem Vertrag, Vorgabe die Form des Handbuchs von SAP; ein anderer Wert und die Einstellung an einem Dienst der Version `4.0` `ODR-E2001`) mit Rundlauf, `Edm.DateTime` bleibt unverändert; die Menge der Typen gilt an allen drei Stellen des Pakets gleich, je Stelle ein Fänger, oder die Stellen sind eine (Sendung von [`slice-v2-schreib-eingabe`](../done/slice-v2-schreib-eingabe.md), §1).
- [ ] URL: `datetimeoffset'…'` im Schlüssel und in `$filter` mit Vergleich und Ordnung nach dem Zeitpunkt (`LH-QA-02`); jede Fehlform nach dem Vertrag.
- [ ] Am Binary belegt (Rundlauf V2: importieren, filtern, ausgeben) und Kapitel zu V2 im Handbuch nachgezogen (Typen, Literale, Folge im Betrieb).
- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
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
| `src/adapters/driven/odata/csdlv2` | update | Typ unterstützt; der Name `Edm.DateTimeOffset(V2)` entfällt oder ändert seine Bedeutung |
| `src/adapters/driven/odata/jsoncodecv2` | update | Wert lesen und schreiben (`LH-FA-17` Happy Path) |
| `src/adapters/driven/odata/urlparserv2` | update | Literal im Schlüssel und im Ausdruck (`LH-FA-17` Negative für die Fehlformen) |
| `src/hexagon/model` | update | Unterscheidung der zwei V2-Typen für den Schreiber, falls W1 sie ins Modell legt |
| `src/bootstrap` (Konfiguration, Prüfung je Version, Weitergabe je Dienst) | update | Schlüssel der Schreibform (Vorschlag des Architect `SERVICE_DATETIME_FORMAT`, `datetime_format`); Mechanismus nach §5 der [Welle](../welle-odata-v2-iam.md) |
| `tests/`, Rundlauf V2 und Referenzdienst V2 | update | Beleg am Binary |
| `docs/user/benutzerhandbuch.md`, Kataloge der Spezifikation | update | Kapitel zu V2, Tabelle der Konfiguration |

**Leser des geänderten Verhaltens** (gesucht am Stand der Anlage nach `DateTimeOffset(V2)` und `datetimeoffset`; der Planner sucht beim Start neu): `src/adapters/driven/odata/csdlv2/namen.go`; unter `src/hexagon/ports/outbound/outboundtest` die Dateien `metadata_codec_v2_aufloesen.go`, `metadata_codec_v2_funde.go`, `odata_codec_v2_vertrag.go`, `odata_codec_v2_zeit.go`; `jsoncodecv2/schreiber_entity_test.go`, `jsoncodecv2/schreiber_helfer_test.go`; `urlparserv2/helfer_test.go` (führt das Literal als `literal_typ`); für den Schlüssel (am 2026-12-01 nach `odata_version` gesucht) `src/bootstrap/konfig_version.go`, `lebenszyklus.go`, die Tests `konfig_version_test.go`, `version_anlage_test.go`, `wurzel_test.go` und `make katalog-check`. Die Vertragssätze in `SPEC-170` Nr. 3 und `SPEC-171` Nr. 5 ändert der Architect.

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): der Trigger der [Welle](../welle-odata-v2-iam.md) ist eingetreten (§2 dort: [welle-odata-v2](../done/welle-odata-v2.md) und [`slice-metadata-xml-typen`](../done/slice-metadata-xml-typen.md) in `done/`), W1 und W3 (§6, auch der Verbleib des Versatzes) sind beantwortet, und der Vertrag samt Randformen liegt auf `main`.

**Marke und Schnitt:** Die Größenmarke setzt der Planner beim Start (`SPEC-128` Nr. 1); der Block nennt auch die Pfade des Schlüssels unter `src/bootstrap` (den Mechanismus der Einstellung je Dienst legte [`slice-v2-query-plus`](../done/slice-v2-query-plus.md) an, [Welle](../welle-odata-v2-iam.md) §5; dieser Slice nutzt ihn und legt keinen an). Vorab benannter Teil (`AGENTS.md` §3.14): die URL (Liefer-Punkt 2, allein `urlparserv2`), zuletzt in eigenem Commit; er teilt mit Leser und Schreiber keinen Code.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): die Marke ist überschritten, bevor der benannte Teil geschrieben ist.
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, die der Architect nicht im laufenden Slice entscheiden kann.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **W3, Form des Typs** (vor dem Code): (a) welche JSON-Form gelesen und welche geschrieben wird (`/Date(ms)/`, `/Date(ms+0060)/` mit Versatz in Minuten, ISO 8601); (b) ob der Mock den Versatz der Quelle behält oder wie bei Version `4.0` in UTC normiert; (c) ob `datetimeoffset'…'` gegen eine Property aus `Edm.DateTime` und `datetime'…'` gegen eine aus `Edm.DateTimeOffset` verglichen oder abgewiesen wird — **Ausgang:** teils beantwortet, User 2026-12-01 (Toleranz, [Welle](../welle-odata-v2-iam.md) §5): (a) gelesen wird jede Form, die sich nicht widerspricht (`/Date(ms)/`, `/Date(ms±hhmm)/`, ISO 8601); geschrieben wird nach einer Einstellung je Dienst, Vorgabe die Form des Handbuchs von SAP; (c) verglichen, nicht abgewiesen. Vorschlag des Architect für den Vertrag: Einzelschlüssel `SERVICE_DATETIME_FORMAT`, Feld `datetime_format` der `SERVICES_FILE`; Werte, Vorgabe und Wirkung auf `Edm.DateTime` legt der Vertrag fest; ein anderer Wert und die Einstellung an einem Dienst der Version `4.0` sind `ODR-E2001` (kein neuer Code). Offen bleiben (b) und der Vertrag — **Ausgang:** offen; Architect, vor dem ersten Code-Commit. Die Marke mit dem Schlüssel hat der Planner am 2026-12-01 geprüft: sie ist noch nicht gesetzt; der Schlüssel steht jetzt in §3 und Liefer-Punkt 1, sein Mechanismus in §5 der [Welle](../welle-odata-v2-iam.md) (*Einstellung je Dienst*), und der Block beim Start nennt die Pfade unter `src/bootstrap`.
- **W3, Formen aus dem Handbuch** (`2026-12-01-sap-handbuch-odata-v2-abgleich`; gelesen, nicht gemessen): (a) der Versatz in `/Date(ms±hhmm)/` ist dort widersprüchlich (Minuten gegen Beispiele `+0800` und `-0480`), er braucht eine Aufzeichnung, bevor gelesen oder gerechnet wird; (b) in der URL `datetimeoffset'…Z'` oder ein Versatz ohne Doppelpunkt, ohne Zone UTC; (c) der Dienst vergleicht Werte dieses Typs auch mit `datetime'…'`, ein Abweisen träfe Beispiele des Herstellers; (d) Server mit UTC-Umstellung erwarten das Literal ohne Präfix, das heute am Typ scheitert; (e) `Edm.DateTime` meint dort die Zeit des Servers, `SPEC-170` Nr. 4 liest UTC — **Ausgang:** beantwortet, User 2026-12-01: keine Beobachtung an einem Mandanten nötig; (a) der Zeitpunkt steht in `ms`, der Versatz wird als `±hhmm` gelesen; (b) und (d) beide Formen des Literals, mit und ohne Präfix, werden gelesen; (c) siehe oben. (e) bleibt beim Vertrag (Architect).
- **W1, Modell:** das Modell trägt für `Edm.DateTime` heute den Namen `Edm.DateTimeOffset` (`SPEC-170` Nr. 4); der Schreiber muss die zwei V2-Typen unterscheiden. Die Frage zur Annahme von [ADR-0011](../../adr/README.md) steht in [`slice-v2-filter-funktionen-modell`](../done/slice-v2-filter-funktionen-modell.md) §6 und ist mit [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) entschieden (`Accepted`, User 2026-12-01); offen bleibt die Prüfung des Elements gegen deren Bedingungen (a) bis (d) vor dem Code — **Ausgang:** offen; Architect.
- Der Versatz an `Edm.DateTime` ist heute `wert` (`SPEC-172` *Ungeprüft* a); die Entscheidung zum neuen Typ ändert das nicht still — **Ausgang:** offen.
- Eine Folge im Betrieb steht im Vertrag und fehlt im Handbuch (`BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch`) — **Ausgang:** offen.
- Randformen (`AGENTS.md` §3.12, §3.16): das Raster *Operation × Argumentart* samt Zusatztabelle schreibt der Architect vor dem ersten Code-Commit; Operationen: Metadaten lesen, Antwort lesen, schreiben, URL-Literal lesen, vergleichen; Argumentarten: `null`, redigiert, fehlend, Grenzen des Bereichs, Versatz fehlend oder ungültig, falscher JSON-Typ, Wiederholung und Abbruch — **Ausgang:** offen; Architect.
- **Lastenheft 1.1.0 (Owner, 2026-12-03, `LH-FA-17` Zusage f und Happy Path f, Boundary f, Negative f):** der Versatz von `Edm.DateTimeOffset` bleibt erhalten (Aufzeichnen, Importieren, Lesen, Schreiben, Filtern). Das ersetzt die offene Frage nach dem Verbleib des Versatzes (W3) durch die Zusage; offen ist der Vertrag, wie das Modell den Versatz neben dem Zeitpunkt trägt (Empfehlung in W3 von [welle-odata-v2-iam](../welle-odata-v2-iam.md) §5) und was der Vergleich zweier Werte mit gleichem Zeitpunkt und verschiedenem Versatz ist — **Ausgang:** offen; Architect, bei Änderung des Modells nach [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md) mit User.

- **Reihenfolge nach Bedarf (Architect, 2026-12-03):** der Verbraucher open-iam nutzt weder `Edm.DateTimeOffset` noch `datetime`-Literale; Datumswerte sind `/Date(ms)/` (Edm.DateTime, geliefert) und Kalendertage in `fromDate`/`toDate`. Der Slice bleibt Zusage f, folgt aber erst nach Schritt 7 der Reihenfolge (nach `slice-v2-bedarf-rundlauf`); **W3 verliert Dringlichkeit** (die Frage zum Speicher des Versatzes bleibt offen, ohne Frist) — **Ausgang:** weiter offen, zurückgestellt.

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

**Vorgelagert — offene Beobachtungen sichten:** Register am Tag der Anlage gesichtet (2026-12-01); der Planner zieht Treffer und Zähler beim Start nach. `BEO-REPO/folge-im-betrieb-steht-im-vertrag-nicht-im-handbuch` (7×) für das Kapitel; `BEO-REPO/regel-in-zwei-adaptern-ohne-sensor` (1×) für die Zeitform in V2 und `4.0`; `BEO-REPO/fehlertext-nennt-ort-und-wert-ohne-faenger` (2×) für die Fehlformen der Literale. Kein offener Eintrag verlangt vor diesem Slice einen eigenen Slice.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
