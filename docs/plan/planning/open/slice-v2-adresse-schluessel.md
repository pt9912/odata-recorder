# Slice slice-v2-adresse-schluessel: Adresse in `__metadata.uri` mit Schlüsseln vom Typ `Edm.Guid` und `Edm.DateTime` in der Literalform der V2-URL (Fix eines Produktfehlers)

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [welle-odata-v2](../welle-odata-v2.md).

**Bezug:** `LH-FA-17`, [ADR-0001](../../adr/0001-implementierungssprache-go.md), [ADR-0011](../../adr/0011-versionierter-adapter-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-172` Nr. 5 (Literalform von `Entity.Schluessel`, unverändert), Nr. 6 a und h (Adresse), Nr. 7 und *Ungeprüft* · `SPEC-173` Nr. 3 (Literale der URL, unverändert) · `SPEC-168` (Fehler der Schreib-Schnittstelle) · `LH-FA-17.a` (keine Vermischung von V2 und V4).
Der Verweis zeigt **aufwärts**: Die Spec nennt diesen Slice nie
(Baseline-Regelwerk `grundlagen-referenz-richtung.md`
§Referenz-Richtung (SDP), `grundlagen-source-precedence.md` §ID-Schema als Klammer).

**Verantwortlich:** — (bis zur Priorisierung).

**Autor:** pt9912 (Planner; Schnitt nach der Entscheidung des Architect in [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md) §6). **Datum:** 2026-12-01.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein V2-Client, der `__metadata.uri` einer Entity mit Schlüssel vom Typ `Edm.Guid` oder `Edm.DateTime` folgt, erhält diese Entity (`LH-FA-17` Happy Path).

**Befund** (gemessen vom Implementer von [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md), vom Architect als Produktfehler entschieden, dort §6): der Mock schreibt die Adresse ohne Präfix (`KGuid(0a1b…)`, `KDateTime(2020-01-02T03%3A04%3A05Z)`), und ein `GET` darauf ist `400` mit `ODR-E6005`, weil die URL von V2 `guid'…'` und `datetime'…'` verlangt (`SPEC-173` Nr. 3). Für `Edm.String` und `Edm.Int64` ist die Adresse lesbar. Der Vertrag (`SPEC-172` Nr. 6 a und h, dort mit *Stand* nicht geliefert) ist auf dem Zweig von `slice-v2-rundlauf` berichtigt und kommt mit dessen Merge nach `main`.

**Übernimmt** (Geber [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md), `AGENTS.md` §3.13; sein §1 *Ausdrücklich NICHT* und sein §6 nennen die Umsetzung als Fix-Slice dieser Welle):

1. **Schreiber** (`src/adapters/driven/odata/jsoncodecv2/`): `__metadata.uri` und `Adresse` schreiben den Schlüssel in der Literalform der V2-URL nach `SPEC-172` Nr. 6 h, mit der Zerlegung eines zusammengesetzten Schlüssels (auch mit `,` in Zeichenketten) und `ErrUngueltig` dort; Tests je Typ und für zusammengesetzte Schlüssel.
2. **Fall im Rundlauf umkehren** (`tests/integration/v2_rundlauf_test.go`): der Fänger für den Handbuch-Satz, den `slice-v2-rundlauf` anlegt (Adresse ohne Präfix, `GET` darauf `400` mit `ODR-E6005`; sein §6, *Fänger für den Handbuch-Satz*), erwartet die Form mit Präfix; je Schlüsseltyp folgt ein Fall der Adresse (`200`, dieselbe Entity).
3. **Handbuch** (`docs/user/benutzerhandbuch.md`): der Absatz zu `__metadata.uri` im Kapitel zu V2 nennt das neue Verhalten.
4. ***Stand* in `SPEC-172` Nr. 6 h** entfällt.
5. **Akzeptiertes Negativ:** `Edm.Int64` und `Edm.Decimal` bleiben in der Adresse ohne Suffix `L` oder `M`. Grund: `SPEC-173` Nr. 3 liest sie so; Folge: ein Client, der das Suffix verlangt, ist nicht belegt.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- `Entity.Schluessel`, Speicher, Zuordnung, Mock-Kern und URL-Leser (`urlparserv2`) — bleiben unverändert (`SPEC-172` Nr. 6 h; Umfang nach `slice-v2-rundlauf` §6: kein anderes Paket).
- Formen ohne Präfix in der URL annehmen — vom Architect verworfen (`SPEC-172` Nr. 6 h, *Entscheidung*: keine Literalformen von V2).
- Der Pfad der Version `4.0` (`jsoncodec`) — anderes Paket, das Paket von V2 teilt keinen Code mit ihm (`LH-FA-17.a`).
- `Edm.DateTimeOffset` der Version 2 mit `datetimeoffset'…'` — der Typ ist heute außerhalb des Umfangs; er kommt mit [slice-v2-datetimeoffset](slice-v2-datetimeoffset.md), der die Adresse seines Schlüssels annimmt (dessen §1).
- Die Fehlerform von OData V2 — [slice-v2-fehlerobjekt](slice-v2-fehlerobjekt.md) (Antwort des Users vom 2026-12-01 zu Nr. 43 der offenen Entscheidungen), kein Teil dieses Fehlers.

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

- [ ] Schreiber (`LH-FA-17`): `__metadata.uri` (Entity und Element einer Collection) und `Adresse` tragen dieselbe Zeichenfolge in der Literalform der V2-URL nach `SPEC-172` Nr. 6 h, je Schlüsseltyp, für zusammengesetzte Schlüssel und mit jedem `ErrUngueltig` des Vertrags; je Zusage eine rote Mutation (`AGENTS.md` §3.10, §3.15, §3.17).
- [ ] Am Binary (`LH-FA-17` Happy Path): in `tests/integration/v2_rundlauf_test.go` folgt je Schlüsseltyp ein Fall der Adresse aus `__metadata.uri` und erhält `200` mit derselben Entity (Schleife über die sieben Typen mit Zählprüfung); der Fall, der heute `400` mit `ODR-E6005` erwartet, ist umgekehrt.
- [ ] Doku: der Handbuch-Absatz zu `__metadata.uri` nennt das gelieferte Verhalten (kein Rat mehr, die URL selbst zu bilden; ohne Kennung der Planung), *Stand* in `SPEC-172` Nr. 6 h entfällt; `make handbuch-check` und `make katalog-check` grün.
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
| `src/adapters/driven/odata/jsoncodecv2/schreiber_adresse.go`, `schreiber.go`, `schreiber_bau.go` | update | Literalform in der Adresse, Zerlegung des zusammengesetzten Schlüssels (`LH-FA-17`) |
| `src/adapters/driven/odata/jsoncodecv2/`, Testdateien des Schreibers | update oder neu | Happy, Boundary, Negative je Schlüsseltyp und für zusammengesetzte Schlüssel (`LH-FA-17`) |
| `tests/integration/v2_rundlauf_test.go` | update | Adresse folgen je Schlüsseltyp, Umkehr des Falls mit `400` (`LH-FA-17` Happy Path) |
| `docs/user/benutzerhandbuch.md` | update | Absatz zu `__metadata.uri`; zählt nicht in die Größenmarke (`SPEC-128` Nr. 3 m) |
| `spec/spezifikation.md` | update | *Stand* in `SPEC-172` Nr. 6 h entfällt; keine Änderung an einer Zusage |

**Leser des geänderten Verhaltens** (gesucht am 2026-12-01 auf dem Zweig von `slice-v2-rundlauf`, Stand `da441d2f`, nach `__metadata`, `Adresse`, `KGuid`, `KDateTime` unter `src/`, `tests/` und `harness/vertraege/`; der Planner sucht beim Start neu):

- in `jsoncodecv2`: `schreiber_adresse_test.go` (Kodierung, Gleichheit von `Adresse` und `__metadata.uri`), `schreiber_helfer_test.go` (Modell mit je einem Schlüssel der sieben Typen) und `schreiber_rundlauf_test.go` (Rundlauf über dieses Modell; der Leser liest `uri` nicht, `SPEC-172` Nr. 3);
- unter `tests/integration/`: `v2_rundlauf_test.go` und `v2_referenzdienst_test.go` (Sets `KGuid` und `KDateTime`);
- unter `harness/vertraege/` und `tests/e2e/`: kein Treffer. Die `Location` des Mock entsteht aus `Adresse` allein bei Mutationen, die ein V2-Dienst nicht ausführt (`SPEC-175` Nr. 3, `NurLesend`).

Die Tabelle *Zusage · Fänger* (`AGENTS.md` §3.15) steht hier vor dem ersten Code-Commit (§4).

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`open` → `next` → `in-progress`): [slice-v2-rundlauf](../in-progress/slice-v2-rundlauf.md) liegt in `done/` und ist nach `main` gemergt (damit liegen `SPEC-172` Nr. 6 h in der berichtigten Fassung, der Rundlauf und das Kapitel zu V2 auf `main`).

**Vor dem ersten Code-Commit:** die Tabelle *Zusage · Fänger* in §3 und das Raster *Operation × Argumentart* in §6 (`AGENTS.md` §3.12, §3.16; Architect), dann die Größenmarke samt Block (Planner, `SPEC-128` Nr. 1). Die Marke fehlt bis dahin mit Absicht.

**Rückführungen — vorab benennen, nicht erst im Nachhinein begründen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): nur vor dem Code und nur über der Schnittgrenze (`SPEC-128` Nr. 1).
- `in-progress` → `open` (blockiert): eine Randform ohne Ort, die der Architect nicht im laufenden Slice entscheiden kann, oder der Fehler verlangt eine Änderung an `urlparserv2`, am Mock oder an `Entity.Schluessel`, die §1 ausschließt.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Die DoD ist vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` ist grün, und die Closure-Notiz mit Lerneintrag liegt in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- **Zusammengesetzte Schlüssel am Binary:** der Referenzdienst V2 führt keinen; die Tests des Schreibers prüfen die Zeichenfolge, nicht, dass der URL-Leser sie liest. Die Testdateien des Rundlaufs dürfen die Pakete von V2 nicht importieren (Zeile B19 in `slice-v2-rundlauf`); ein Fänger über beide Seiten braucht einen Ort außerhalb davon, eine Ergänzung der Fixture oder ein benanntes Negativ — **Ausgang:** offen; Adresse: Architect, vor dem Code (Tabelle in §3).
- **Zeichenketten mit `,`, `=` und `'` in zusammengesetzten Schlüsseln:** die Zerlegung ist eine unbeschränkte Klasse; der Fänger läuft über das Alphabet der Grammatik bis zur Prüfgrenze (`AGENTS.md` §3.17) — **Ausgang:** offen.
- **`ErrUngueltig` im Betrieb:** ein Schlüssel mit Guid- oder Zeitpunkt-Teil, der nicht die Form von `SPEC-172` Nr. 5 hat, lässt die ganze Ausgabe scheitern; ob ein Bestand ihn tragen kann und was der Client dann sieht, ist am Binary nicht gemessen — **Ausgang:** offen; Adresse: Architect (Raster vor dem Code).
- **Schreiber und Leser nicht als Paar geprüft** (`BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft`): so ist dieser Fehler stehen geblieben (`SPEC-172` *Ungeprüft*: Gleichheit von Adresse und Pfad des URL-Lesers); die Aussage unter *Ungeprüft* zieht der Slice nach dem, was seine Fänger prüfen (`AGENTS.md` §3.9, §3.11) — **Ausgang:** offen.
- **Handbuch und Vertrag nach der Berichtigung** (`BEO-REPO/berichtigung-erreicht-nicht-jede-stelle`): jede Stelle, die das alte Verhalten oder den *Stand* trägt (Handbuch, Spezifikation, Kommentare an Code und Test), zieht im selben Commit nach; der Plan von `slice-v2-rundlauf` in `done/` bleibt als Zeitdokument stehen — **Ausgang:** offen.
- **Gleichzeitig laufende Slices an `jsoncodecv2` oder `v2_rundlauf_test.go`:** [slice-v2-datetimeoffset](slice-v2-datetimeoffset.md) und die übrigen Slices der Folgewellen ändern `jsoncodecv2`; ihre Wellen warten auf `welle-odata-v2` in `done/` (Ausnahmen je Slice in deren §2). In derselben Welle ändern [slice-v2-funktionsimport](slice-v2-funktionsimport.md) und [slice-v2-fehlerobjekt](slice-v2-fehlerobjekt.md) den Rundlauf und das Kapitel zu V2; beide folgen diesem Slice (deren §4) — **Ausgang:** offen; Adresse: Planner beim Start.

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

**Vorgelagert — offene Beobachtungen sichten:** Register bei der Anlage gesichtet (2026-12-01; Zähler: die Dateien unter `evidence/`; der Planner sichtet beim Start neu). Einschlägig: `BEO-REPO/schreiber-und-leser-nicht-als-paar-geprueft` (4×, verkörpert) für Adresse und URL-Leser; `BEO-REPO/vertrag-sagt-mehr-zu-als-ein-gate-prueft` (99×, verkörpert) und `BEO-REPO/universalaussage-im-vertrag-ungeprueft` (20×) für „je Schlüsseltyp“; `BEO-REPO/berichtigung-erreicht-nicht-jede-stelle` (69×) für *Stand* und Handbuch; `BEO-REPO/ausgabeformat-wechsel-zieht-tests-ausserhalb-des-blocks-mit` (5×, verkörpert) für die Leser in §3; `BEO-REPO/fixture-gleicht-dem-wert-der-mutation` (18×, verkörpert) für die Erwartungen am Binary.

**Modus-Begründungsblock — Umfang.** Pflicht, sobald mindestens eine berührte
Sub-Area BF oder Hybrid ist — einer pro Sub-Area. Bei reinem GF genügt der
Hinweis *"alle berührten Sub-Areas GF"*; bei reinem Refactor ohne neue
Sub-Area-Berührung entfällt **er** — nicht der Abschnitt.

Alle berührten Sub-Areas GF.
