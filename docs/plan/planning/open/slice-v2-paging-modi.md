# Slice slice-v2-paging-modi: `paging=snapshot` und `paging=cursor` mit Kopf `X-SF-Paging`

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** [welle-odata-v2-iam](../welle-odata-v2-iam.md), Bedarf-Schritt 2 (nach [`slice-v2-paging`](slice-v2-paging.md)).

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage d, `LH-QA-02`, `LH-QA-05`, `LH-RB-01`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-168` (Folge-Link) · `SPEC-170` Nr. 2, 3 · `SPEC-173` Nr. 4 (Optionen) · `SPEC-174` · `SPEC-195`, `SPEC-196` (Collection im Mock) · `SPEC-110` und Defaults · `SPEC-201` (Kataloge) · `LH-FA-17.a`.

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein V2-Dienst im Modus `mock` nimmt `paging=snapshot` und `paging=cursor` an und bedient sie; jede Collection-Antwort nennt den Modus im Kopf `X-SF-Paging`; wer `__next` unverändert folgt, erhält jede Entität genau einmal.

**Bedarf** (Beleg, `/Development/open-iam/spec/specification.md`): SPEC-505 Nr. 5 (`paging=snapshot`, bei `User` `paging=cursor`; `__next` unverändert folgen; „außer bei `User` muss jede erste Antwort `X-SF-Paging: snapshot` tragen; fehlt der Kopf oder nennt er `offset`, gilt die Entität als nicht lesbar“; fehlende, doppelte, fremde Folgeseite verwirft das Ergebnis), SF-E2E-003 und SF-E2E-004.

**Entscheidungen des Architect** (der Bedarf entscheidet die Form, kein Owner-Entscheid): **W7 entschieden:** `paging` kennt `snapshot`, `cursor` und `offset` (Vorgabe, Verhalten von `slice-v2-paging`); jeder andere Wert ist ein Fehler. `__next` ist absolut (öffentliche Basis-URL, wie der Bedarf es verlangt: „unverändert gefolgt“, Fremdhost verworfen) und trägt `paging`, `customPageSize` und alle übrigen Optionen sowie ein undurchsichtiges `$skiptoken`. Kopf `X-SF-Paging`: Wert des angewandten Modus, bei jeder Collection-Antwort einer Version `2.0` (ohne Parameter `offset`); Einzel-Entity und `/$count` tragen ihn nicht. `snapshot`: die erste Seite hält die Ergebnisfolge im Speicher; Folgeseiten kommen aus ihr, auch wenn der Workspace sich ändert; sie verfällt mit dem Ende der Folge, mit `reset` und `restore` und nach einer Obergrenze offener Folgen je Dienst (Vorgabe 8, die älteste verfällt); ein verfallenes Token ist ein Fehler. `cursor`: die Position ist der Schlüssel der letzten Entität; Änderungen hinter der Position erscheinen auf Folgeseiten. `snapshot` mit `$top` oder `$skip` und `cursor` mit `$orderby`, `$top` oder `$skip` sind Kompatibilitätsfehler (der Bedarf nennt keine dieser Optionen).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Seitengröße, `customPageSize`, Leser `$skiptoken` — [`slice-v2-paging-bausteine`](slice-v2-paging-bausteine.md) und [`slice-v2-paging`](slice-v2-paging.md) (Voraussetzung).
- Fehlende, doppelte, fremde Folgeseite, Kopf `offset` ohne Anlass — [`slice-v2-fehlerinjektion`](slice-v2-fehlerinjektion.md) (der Mock erzeugt sie nur auf Regel).
- Blättern in eingebetteten Collections — Out-of-Scope von [welle-odata-v2-iam](../welle-odata-v2-iam.md).
- Dienste der Version `4.0` — unverändert.

## 2. Definition of Done

- [ ] Mock: `paging=snapshot` und `paging=cursor` mit Kopf, Token und Verfall nach dem Vertrag; vollständig, ohne Doppel, wiederholbar (`LH-QA-02`), am Binary belegt.
- [ ] Obergrenze offener Folgen je Dienst als Schlüssel (`ODR-E2001` bei ungültigem Wert) und Kapitel zu V2 im Handbuch nachgezogen.
- [ ] `make gates` grün; Review, Closure-Notiz, Register, Ausgänge in §6.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services/mock` | update | Modi, Folgen im Speicher, Token |
| `src/adapters/driven/odata/urlparserv2`, `jsoncodecv2`, HTTP-Adapter | update | Option `paging`, `__next` mit Optionen, Kopf |
| `src/bootstrap` | update | Obergrenze je Dienst |
| Referenzdienst V2, Handbuch, Kataloge | update | Beleg, Kapitel, Schlüssel |

**Zusage · Fänger** (`AGENTS.md` §3.15):

| Zusage | Fänger |
|---|---|
| Jede Entität genau einmal in der Folge, je Modus (ohne Parameter, `snapshot`, `cursor`) | Schleife über die drei Modi am Binary; Mutation „Seitengrenze doppelt“ |
| `snapshot`: Änderung zwischen zwei Seiten ändert die Folge nicht | Test: Insert zwischen Seite 1 und 2, Folge bleibt |
| `cursor`: Insert hinter der Position erscheint, davor nicht | Test beide Seiten der Position |
| Kopf `X-SF-Paging` je Modus, nicht bei Einzel-Entity und `/$count` | Test je Antwortart und Modus |
| `__next` absolut, trägt alle Optionen | Test: Folge mit `$filter` und `customPageSize` bleibt stabil |
| Token fremder Abfrage, verfallen (Ende, `reset`, `restore`, Obergrenze), erfunden | Test je Ursache; Mutation „Verfall nicht geprüft“ |
| Unbekannter Wert von `paging` | Test; Mutation „unbekannt als `offset`“ |
| Genau eine volle Seite und leere Collection tragen keinen Folgeverweis (Boundary d) | Test beide |

## 4. Trigger

**Start:** [`slice-v2-paging`](slice-v2-paging.md) liegt in `done/` und der Vertrag liegt auf `main`. **Marke:** setzt der Planner vor dem ersten Code-Commit nach `SPEC-128` Nr. 1. Rückführung `in-progress` → `open`: eine Randform ohne Ort.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

**Raster Operation × Argumentart** (`AGENTS.md` §3.16). Ort: der Architect schreibt den Vertragstext vor dem Start in `SPEC-168` und `SPEC-173`; die Entscheidungen stehen in §1.

| Operation × Argumentart | Entscheidung | Fänger |
|---|---|---|
| Collection lesen × `paging` fehlend / `snapshot` / `cursor` / `offset` / leer / unbekannt / andere Schreibweise (`Snapshot`) | Vorgabe `offset` / angenommen / angenommen / angenommen / Fehler / Fehler / Fehler (Name und Wert kleingeschrieben) | Test je Wert |
| Folgeseite lesen × Token fehlend / fremd / verfallen / abgeschnitten | Fehler, keine Seite (Negative d) | Test je Form |
| Folgeseite × Seitengröße geändert in der URL | Token gewinnt nicht: abweichende Option ist ein Fehler | Test |
| `/$count`, Einzel-Entity × `paging` | `paging` ohne Wirkung auf die Zahl; auf Einzel-Entity Kompatibilitätsfehler | Test |
| `snapshot` × `$top`/`$skip`; `cursor` × `$orderby`/`$top`/`$skip` | Kompatibilitätsfehler | Test je Paar |
| Leeres Ergebnis × jeder Modus | gültig leer, Kopf trägt den Modus | Test |
| Abbruch des Clients mitten in der Folge | Snapshot bleibt bis Verfall; kein Zustand im Workspace | Test: zweiter Abruf der Folge |
| Wiederholung der ersten Seite | `snapshot` erzeugt eine neue Folge; die alte verfällt nach Obergrenze | Test |
| Record, Replay, Hybrid | Aufzeichnung unverändert (Match-Key trägt die Query); Hybrid mit V2 liegt hinter `welle-odata-v2-hybrid-funktionen` ([Roadmap](../in-progress/roadmap.md)) | vorhandene Tests |

- Speicher einer großen Folge (300 000 Sätze) — akzeptiertes Negativ nur mit Grund und Maß im Vertrag; **Ausgang:** offen (Architect beim Vertrag).
- Folge im Betrieb im Handbuch — **Ausgang:** offen.

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** der Planner beim Start. Alle berührten Sub-Areas GF.
