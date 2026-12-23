# Verifikation slice-expand-bausteine — gezielte Nachprüfung V-1/V-2, 2026-12-23

**Review-Art:** Verifikation, gezielte Nachprüfung der DoD-Befunde V-1/V-2.

**Rolle:** Verifier (derselbe unabhängige Kontext wie im Erstbericht) · **Empfänger:** Planner.

**Gegenstand:** `slice-expand-bausteine`, Fixstand `7bef7d386833392a7ea948635fb0727423e2c7ce`, Tree `97ceefa698ca15c2a7380b0306d1f38df1c19ae8`, kanonischer Hash `217c2631e1a3447f30b7dfb562b8dfb21dfaff8fedf6b2c3e33680e1526adaf4`. Basis und zwölf Messpfade wie im ursprünglichen Bericht.

**Prüfregel:** `v6.18.1` · `regelwerk/modul-11-verification.md` §Bewusstes Brechen für DoD-Testbehauptungen, `AGENTS.md` §3.15, §3.17. **Modell:** GPT-6 (Codex) · **Datum:** 2026-12-23.

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext**

- Eingefrorene unabhängige Verifikation `2026-12-23-slice-expand-bausteine-verifikation.md` vom Stand `b8a57c5d`, insbesondere V-1 und V-2; SHA256 `62f2b046888a549f9800d9dbfc1b83fc90446952ee473a88e2ce15261f457439`. Eingefrorener vorheriger Code-Review SHA256 `422627057c6aa4626d30c33f21f58319531656017ec9f0b94801abcd442918d4`. Beide im Gegenstand bytegleich gegengelesen.
- SPEC-264 Nr. 3 b–d und Nr. 4, `LH-FA-16`, `LH-RB-01`, `LH-QA-06`; Slice `slice-expand-bausteine` §3 und §6, neue Fänger, Implementer-Fix `3a03c3f0` und sein Nachweis in `7bef7d38`.
- [ADR-0001](../plan/adr/0001-implementierungssprache-go.md), [ADR-0014](../plan/adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md), [ADR-0007](../plan/adr/0007-race-detektor-im-gate.md), SPEC-122 Nr. 5 und 11, SPEC-128 Nr. 12.
- Die eigene Erstverifikation trägt den Gesamtbefund; dieser Bericht bestätigt allein die beiden verbliebenen Klassen samt Fixgrenzen.

---

## Nachprüfung der DoD-Befunde

| Befund | Normative Klasse und Prüfung am Fixstand | Urteil |
|---|---|---|
| V-1, A11 | SPEC-264 Nr. 3 b/c und Nr. 4. Bei genau zwei Elementen führen `TestBeziehungenVerschiedenePaarlisten` und `bezVerschiedenePaarlisten` alle 32 × 31 ungleichen geordneten Paarlängen je Singular/Singular, Singular/Collection, Collection/Singular, insgesamt 2976/2976. Der Quelltyp enthält die bei der Collection maßgebliche Anzahl Schlüssel, jede Singularnavigation einen eigenen Zieltyp mit eigener Schlüsselliste. Unterschiedliche Zielnamen, Property-Namen, Paarlisten und bewusst verschiedene Bedingungsreihenfolgen bilden unabhängige Erwartungswerte in `bezPaarlistenForm`. Collection/Collection mit ungleicher Paaranzahl ist bei gemeinsamen Quellschlüsseln ungültig. Bei größeren Knoten 3–33 führen zwei Längenordnungen 2/3 und 3/2 je drei Kardinalitätsformen jede Einzelabweichungsposition, 6 × Summe 3–33 = 3348 Aufrufe. Zusätzliche 18 fachliche Fehlerpositionen und 72 Kombinationen mit Programmfehler kontrollieren Rang und vollständiges Rückgabeverhalten; die beiden Mutationen unten zeigen die kausale Abhängigkeit von der eigenen Paarlistengröße. | PASS, geschlossen |
| V-2, A9 | SPEC-264 Nr. 3 b–d. `TestBeziehungenWiederholteNichtschluessel` führt beide Navigationsarten und für jede Länge 2–32 alle Positionspaare i<j, je Richtung Summe C(n,2) = 5456. Die maßgeblichen Schlüssel bleiben verschieden; bei Singular wird die zweite Zielschlüssel-Property auf den EDM-Typ der ersten wiederholten Quelle gesetzt und die erwartete Quelle ersetzt; bei Collection die zweite Quellschlüssel-Property entsprechend und das erwartete Ziel. Die Bedingungsfolge ist umgekehrt zur Schlüsselreihenfolge, die Typgleichheit isoliert. 10.912 unabhängige Gutfälle insgesamt. Der frühere Fall n=2 wird weiter geführt. V9 und die zusätzliche Grenzmutation unten sind aus dem behaupteten Grund rot. | PASS, geschlossen |

**Prüfgrenzen und Eigentum.** Die in §6 neu benannten Grenzen entsprechen dem vollständigen Raster aus dem Erstbericht. Bei größeren Knoten n=3–33 sind 6n Folgen der verschiedenen Paaranzahl-/Kardinalitätsformen geführt. Die übrigen Möglichkeiten (reine Singularfolgen 32^n−32 plus die gemischten Folgen, berechnet aus der Menge der Collection-Stellen und den gemeinsamen Schlüsseln, abzüglich 6n) sowie weitere unbeschränkte direkte Modellgrößen, Ordnungen und Werte sind als Negativ mit Grund und betrieblicher Folge benannt. Für V-2 bleiben die übrigen Gleichheitsaufteilungen der Nichtschlüsselwerte je Länge n (B(n)−1−C(n,2)) und ihre Ordnungs-/EDM-Kreuzungen in §6 bemessen. Diese kombinatorischen Grenzen schränken keine der im Erstbericht beanstandeten 2976 Paarlängenkombinationen und 2 × 5456 Einzelpositionspaare ein. Die vorhandenen Eigentumsfänger des Erstberichts und der Review-Fixes sind im Diff erhalten; die zusätzliche Paarlängen- und Fehlerzusage wird mit unabhängig konstruierten vollständigen Ergebniswerten geprüft.

## Plan-vs-Code-Diff und Gate-Beleg

- `6906ac03` nimmt den eingefrorenen Erstbericht und die beiden Adressen in den Plan auf. `3a03c3f0` ändert die eine Testdatei `src/hexagon/model/beziehung_test.go` und den Plan, `7bef7d38` ergänzt dessen kausalen Nachweis. Die Produktdateien und alle Fänger aus dem ursprünglichen Verifikationsstand sind erhalten. Die zwölf konkreten Messpfade ergeben über dieselbe Basis 2266 Einfügungen und 9 Löschungen, 2275 Zeilen gegenüber Marke 1900 mit begründeter Überschreitung in §4 nach SPEC-128 Nr. 12. Der Race-Laufzeit-Folgeplan übernimmt in §1 zusätzlich die beiden neuen Testfunktionen bei unveränderter Fangweite.
- Selbst gegengelesener kanonischer Arbeitsbaum-Hash und beide Gate-Stempel auf exaktem HEAD/Tree, `make -k -j1 gates` Exit 0 um 05:33:06; Log `/tmp/expand-verifikationsfix/gates-7bef7d38.log`, SHA256 `6a0b03c03c20c14b6a96027772ba28c994e8a0da772450c6ccfc40e1a36ed5e2`. Frische Unit-Stufe 549,2 s (pruefung test: ok), frische Race-Stufe 1092,8 s abgeschlossen (pruefung race: ok bei 1092,7 s). Paketzeile Modell 549,626 s; die harte Paketgrenze von 600 s gilt, der Befund über 450 s bleibt beim Planner nach SPEC-122 Nr. 5. Der bestehende Slice `slice-race-laufzeit-beziehungen` nimmt Abhilfe und erweiterte Fangweite an. Die Zeitwerte sind einzelne Messungen mit Last im Log; die Gate- und ADR-Grenzen gelten weiter.
- Der Implementer-Beleg `/tmp/expand-verifikationsfix/preflight-3a03c3f0.log` SHA256 `92ebf3918be7fd54ae6f5d75b663de66609cddb062b497a9bfa32092fb174809` enthält sieben namentliche kausale 1/1-Rotbelege, darunter beide Originalvarianten, zusätzliche Listen-/Teilresultat- und Wiederholungspositionen. Die Nachprüfung ergänzt je Klasse eine weitere repräsentative Form. Die Testdatei ist zwischen diesem Stand und dem exakten Gate bytegleich.

## Eigene gezielte Gegenproben

Messender Verifier, 2026-12-23. Archiv aus exaktem HEAD per `git archive`, SHA256 `a881599caa5003424fff9717a947634bfe0948f9f47ea5ad3c032793bdfaabe6`. Der einzige Scope `expand-a-verifier-nachpruefung-7bef.scope` mit CPUQuota 400 %, MemoryMax 4 GiB, MemorySwapMax 0 und gemeinsamer Rechner-Sperre `/tmp/odata-recorder-heavy.lock` lief nach der Snapshot-Nachprüfung. Container 4 CPUs, 4 GiB, ohne Netz und ohne Mounts, Archiv und belegte Varianten mittels `docker cp`. Unit-Image `sha256:a62af782d92db0cb85d9bb958a3b6ca2a46a3910477084d887a0e10d11af29f8`. Manifest-SHA256 `9057de77bd945e41580f8caec1075f97bb23f1b96b2aa4725690b2fc8211c18d`; Host-/Container-Runner `d3a1f1da2930678d66112e22c9acb8d11b96c024683ecf8836a64ddcb43c87a9` / `9b931ad3f66e9a77161c997e128a27af3047f1a814bc05ad265ad215a0430a5d`, Erzeuger `395d5a01fa6ffb082c38066596cfdd4f1d8e8850c9abeb7b4b59cdd0f5cf9c79`; ursprünglicher unabhängiger Zeuge SHA256 `de0bcbe553a04bed964fa31b7bc96b1b8896e20cfa691c76b4712b0e3afa8a7a`. Die Original-Mutanten V8/V9 und ihre ursprüngliche Quelldatei sind bytegleich mit den Varianten des Erstberichts. Der Quelllisten-Hash aller Dateien unter src und tests vor und nach den vier Mutationen ist `860978b603a3e7c35be6b7dbb28569055271d6d2e62e960d58123967f2420015`. Vollständige Prüfsummenliste vor und nach jeder Variante, Datei-Restore, abschließender exakter HEAD/Tree und sauberer Arbeitsbaum sind geprüft.

| Befund | Eigene Mutation | Kausaler roter Test | Rate |
|---|---|---|---|
| V-1 | V8: spätere längere Paarliste auf erste Paaranzahl kürzen, originale Mutation. | `TestBeziehungenVerschiedenePaarlisten`: S/S [1,2], das zweite Paar fehlt in N1. | 1/1 |
| V-1 | NV1: kürzere spätere Collection-Paarliste mit fremden Paaren des unmittelbar vorangehenden Ergebnisses auffüllen. | Derselbe Fänger; S/C [2,1], N1 trägt ein fremdes zusätzliches Paar. | 1/1 |
| V-2 | V9: nichtbenachbart wiederholtes Property der Bedingung abweisen, originale Mutation. | `TestBeziehungenWiederholteNichtschluessel`: E6001 statt gültigem dreiteiligem Singularergebnis mit verschiedenen Schlüsseln. | 1/1 |
| V-2 | NV2: ausschließlich bei Collection mit 32 Paaren und wiederholter Nichtschlüssel-Property zwischen erstem und letztem Paar abweisen. | Derselbe Fänger; bei 32 verschiedenen Quellschlüsseln erhält die gültige Collection E6001. | 1/1 |

Vier Nullprozesse vor und nach den Mutationen (je beide neuen Fänger und beide ursprünglichen unabhängigen Zeugen) Exit 0. Die vier Mutanten sind jeweils bei einem einzelnen Unit-Prozess aus dem dokumentierten Vertragsgrund rot, keine Aufbaudiagnose. Hostlast vor `9.48 10.54 13.83 10/3827 2939298`, nach `10.03 10.59 13.77 5/3841 2959610`; Extremwerte der 1/5/15-min-Werte an den Prozessgrenzen `9.32–10.03/10.48–10.59/13.77–13.83`. Messende `2026-12-23T05:37:23+01:00`, Runner Exit 0. Log `/tmp/verifier-expand-a-nachpruefung-7bef/run.log`, SHA256 `8b9c7da971c966e1edb3c7e0290a5999e56a104c5dc779339c8cabcde60df8a8`. Der Log enthält vollständige Fehlermeldungen, Original-/Mutant-/Restorehashes und Last je Prozess. Der Rohbyte-Gegenleser erfasst diesen Bericht, `evidence/witness.go` und alle vier Mutanten. Der Doku-Sensor liest den archivierten Gegenstand mit diesem Bericht unter `docs/reviews/`, schreibgeschützt, ohne Netz und mit CPU-/Speicherlimit; das Prüfprotokoll und der SHA des Berichts liegen neben dem eingefrorenen Artefakt.

## Findings

Keine verbleibenden Befunde im geprüften V-1/V-2-Fixumfang.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| V-1, unterschiedliche Paarlängen | vollständige ursprüngliche Klasse, dokumentierte weitere Kombinationen, beide unabhängigen Mutanten rot; kein verbleibender Befund. |
| V-2, zulässige Wiederholung | beide Richtungen und alle genannten Einzelpositionspaare; originale und zusätzliche Grenzmutation rot; kein verbleibender Befund. |
| Fix-Diff, Stempel und empfangender Plan | geprüft, bytegleicher Produktstand, Gate Exit 0, Paketlaufzeitbefund adressiert. |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Nachlaufs:** keine zusätzlichen. V-1 und V-2 des ursprünglichen Verifikationsberichts sind bestätigt entfallen.

## Verdikt

**Merge-blockierend:** nein. Die gezielte Nachprüfung hat beide ursprünglichen DoD-Befunde geschlossen. Die unabhängige Gesamtverifikation auf dem früheren Produktstand bleibt gültig und die Erweiterung der beiden Fänger ist auf dem exakten neuen Stand belegt. Der Planner kann die in §6 verzeichneten Befundausgänge endgültig schließen und die Closure anhand der vollständigen Nachweiskette durchführen. Der Paketlaufzeitbefund bleibt mit konkreter Empfängerannahme in `slice-race-laufzeit-beziehungen` offen.
