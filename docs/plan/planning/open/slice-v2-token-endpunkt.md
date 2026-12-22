# Slice slice-v2-token-endpunkt: `POST /oauth/token` und Bearer-Prüfung an einem V2-Dienst im Modus `mock`

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese Datei liegt (`open/`, `next/`, `in-progress/`, `done/`); er wechselt nur durch `git mv`, siehe Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.

**Welle:** `welle-odata-v2-protokoll` (geplant, Roadmap *Nächste Wellen*), Bedarf-Schritt 6.

**Bezug:** [LH-FA-17](../../../../spec/lastenheft.md#lh-fa-17--weitere-odata-versionen-kann) Zusage k, `LH-QA-04`, `LH-QA-05`, [ADR-0014](../../adr/0014-versionsneutrale-erweiterung-des-modells-fuer-odata-v2.md)

**Berührte Spec-Stellen:** `SPEC-110` (Konfiguration je Dienst, Defaults) · `SPEC-174` (Fehler) · Redaction und Logs (`LH-QA-04`: Token und Assertion) · HTTP-Adapter des Mock · `SPEC-201` (Kataloge) · `LH-FA-17.a`.

**Verantwortlich:** —

**Autor:** pt9912 (Architect-Lauf, Bedarf von open-iam). **Datum:** 2026-12-03.

---

## 1. Ziel und Abgrenzung

**Ziel:** Ein V2-Dienst im Modus `mock` kann `POST /oauth/token` nachbilden; mit ausgegebenem Token als Bearer antwortet der Dienst, ohne oder mit ungültigem Token `401`, ohne Recht auf eine Entität `403`.

**Bedarf** (Beleg, `/Development/open-iam/spec/specification.md`): SPEC-505 Nr. 2 a) (`POST /oauth/token` mit `company_id`, `client_id`, `grant_type=urn:ietf:params:oauth:grant-type:saml2-bearer`, `assertion`; „Jeder Aufruf trägt ein Zugriffstoken als Bearer“), Nr. 7 (`401` einmal erneuern, `403`), Nr. 8 („angenommen: `401`, `403`“), SPEC-508 („Sie prüft das Token (Signatur der Assertion gegen das Fixture-Zertifikat, `companyId`, `clientId`)“), SF-E2E-005 („Aufruf ohne gültiges Token“).

**Entscheidungen des Architect:** Je Dienst einschaltbar mit `oauth` in der `SERVICES_FILE` (`company_id`, `client_id`, Lebensdauer des Tokens, Vorgabe 3600 s, Entitäten ohne Recht); Vorgabe aus (ein Dienst ohne die Einstellung verlangt kein Token, Bestand unverändert). `/oauth/token` ist ein Pfad am Listener des Mock; höchstens ein Dienst schaltet ihn ein (sonst `ODR-E2001`). Der Aufruf prüft: Methode `POST`, Parameter vollständig (Form-Kodierung), `grant_type` gleich dem SAML-Bearer-Wert, `company_id` und `client_id` gleich der Einstellung, `assertion` nicht leer und gültiges base64; Antwort `200` mit `access_token`, `token_type` `Bearer`, `expires_in` (Format RFC 6749), Fehler im Format von RFC 6749 (`400 invalid_request` / `unsupported_grant_type`, `401 invalid_client`). Das Token ist zufällig, nur im Speicher, nie in Log, Journal, Audit oder Telemetrie im Klartext (`LH-QA-04`). Ein Aufruf des Dienstes ohne `Authorization: Bearer <token>`, mit unbekanntem oder abgelaufenem Token ist `401` im V2-Fehlerobjekt; eine Entität ohne Recht ist `403`. Die Uhr ist die des Mock (Fake-Uhr der Tests).

**Signatur der Assertion:** Formprüfung nach §1. Die Entscheidung zur Signatur steht in §6 F2 und im Lastenheft (`LH-FA-17` Out-of-Scope).

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Signaturprüfung der SAML-Assertion — `LH-FA-17` Out-of-Scope, Entscheidung F2 in §6.
- Token-Abruf des Recorders bei einem fremden Dienst (Record, Hybrid) — Out-of-Scope in `LH-FA-17`.
- Fehlerinjektion `401`/`403`/`429` — [`slice-v2-fehlerinjektion`](slice-v2-fehlerinjektion.md).
- Rechte je Benutzer oder Rolle — der Bedarf kennt allein „Recht auf Entität“.

## 2. Definition of Done

- [ ] Konfiguration je Dienst, Endpunkt und Bearer-Prüfung nach dem Vertrag; Token nie im Klartext in Log, Audit, Telemetrie (Canary-Fänger der Sicherheitsprüfung erweitert).
- [ ] Am Binary belegt (Token holen, nutzen, ablaufen lassen, fremde Parameter); Handbuch (Kapitel zu V2) und Kataloge.
- [ ] `make gates` grün; Review, Closure-Notiz, Register, Ausgänge in §6.

## 3. Plan (vor Code)

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/services` (neuer Dienst für Token) und Port für die Uhr | add/update | Ausgabe, Ablauf |
| HTTP-Adapter des Mock | update | Pfad `/oauth/token`, Prüfung je Aufruf vor dem Dienst |
| `src/bootstrap` | update | Einstellung je Dienst, Prüfung je Version |
| Sicherheitsprüfung (Canary), Handbuch, Kataloge | update | Beleg |

**Zusage · Fänger** (`AGENTS.md` §3.15):

| Zusage | Fänger |
|---|---|
| Token mit allen vier Parametern gültig; jeder Parameter einzeln fehlend, leer, falsch (Menge: vier Parameter × drei Formen) | Schleife über Parameter und Form; Mutation „`client_id` nicht geprüft“ |
| Ablauf: gültig bis zur Frist, danach `401` (beide Seiten) | Test mit Fake-Uhr |
| Ohne Bearer, falsches Schema (`Basic`), unbekanntes Token: `401` | Test je Form; Schleife über alle Pfade des Dienstes (Collection, Entität, `$metadata`, `$count`, Schreiben) |
| `403` für Entität ohne Recht, nicht für andere | Test beide |
| Token nie im Klartext in Log, Audit, Telemetrie, Journal | Canary-Test über alle Senken |
| Aus: Bestand unverändert | vorhandene Tests |
| Zwei Dienste mit `oauth` / Version `4.0` mit `oauth`: `ODR-E2001` | Test |

## 4. Trigger

**Start:** [`slice-v2-paging`](../in-progress/slice-v2-paging.md) und [`slice-v2-upsert`](slice-v2-upsert.md) in `done/` (Bedarf-Reihenfolge; technisch unabhängig), Vertrag auf `main`. **Marke:** setzt der Planner nach `SPEC-128` Nr. 1.

## 5. Closure-Trigger

DoD vollständig, Review und Verifikation ohne offenes HIGH oder MEDIUM, `make gates` grün, Closure-Notiz mit Lerneintrag in §7.

## 6. Risiken und offene Punkte

- **F2 (Owner):** Soll der Endpunkt die Signatur der Assertion gegen ein konfiguriertes Zertifikat prüfen? Der Bedarf nennt es für die eigene Emulation von open-iam (SPEC-508), verlangt es aber nicht vom Recorder. **Empfehlung:** nein im ersten Schritt (vorhanden, nicht leer, base64), `LH-FA-17` schließt es aus; open-iam prüft die Signatur weiter in seiner eigenen Testumgebung. Ein Ja ist ein eigener Slice (XML-DSig, Zertifikatskonfiguration, Fänger). **Ausgang:** entschieden (Entscheidung des Owners, 2026-12-03, „Deine Empfehlungen“): die Signatur der SAML-Assertion beim Token-Abruf wird **nicht** geprüft; der Endpunkt prüft Vorhandensein, base64 und die vier Parameter; eine Signaturprüfung wäre ein eigener Slice mit XML-DSig und Zertifikatskonfiguration.
- Die Assertion trägt Personenbezug: sie steht nie im Klartext in Journal, Log, Audit — **Ausgang:** entschieden (Zusage j, `LH-QA-04`), Fänger oben.

**Raster Operation × Argumentart** (`AGENTS.md` §3.16; Ort: der Architect schreibt den Vertragstext vor dem Start; Entscheidungen in §1):

| Operation × Argumentart | Entscheidung | Fänger |
|---|---|---|
| Token holen × Parameter fehlend / leer / falsch / doppelt / unbekannter Zusatzparameter | `400` / `400` / `400` bzw. `401` / `400` / ignoriert | Test je Form |
| Token holen × `GET`, andere Methode, anderer Content-Type | `405`, `400` | Test |
| Token holen × Dienst ohne Einstellung | `404` | Test |
| Aufruf × Bearer fehlend / unbekannt / abgelaufen / mit Leerraum oder Kleinschreibung `bearer` | `401` / `401` / `401` / Schema ohne Beachtung der Schreibweise gültig, Leerraum ungültig | Test je Form |
| Abbruch, Wiederholung | Token bleibt gültig, jede Wiederholung gibt ein neues aus | Test |
| Herunterfahren | Tokens sind weg (nur Speicher) | Test |
| Record, Replay, Hybrid | nicht eingeschaltet (`oauth` an einem anderen Modus: `ODR-E2001`) | Test |

## 7. Closure-Notiz

*Wird bei der Closure gefüllt.*

## 8. Sub-Area-Prüfungen und Modus-Begründung

**Vorgelagert — Sub-Area-Wahl prüfen:** Berührt ist allein der Default `*`. **Vorgelagert — offene Beobachtungen sichten:** der Planner beim Start. Alle berührten Sub-Areas GF.
