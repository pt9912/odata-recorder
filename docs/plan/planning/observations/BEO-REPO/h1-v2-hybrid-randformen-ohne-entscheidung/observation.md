# H1: Der Modus hybrid für einen V2-Dienst hat Randformen ohne Entscheidung

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Der Owner hat am 2026-12-03 `hybrid` mit Version `2.0` zugesagt (`LH-FA-17` Zusage a, Lastenheft 1.1.0). Bis dahin ist die Kombination ein Verstoß der Konfiguration (`SPEC-110` Nr. 17 b). Offen sind Entscheidungen, die der Architect nicht allein trifft:

- Der Methoden-Tunnel: `POST` mit `x-http-method: MERGE` (oder `PUT`, `DELETE`) ist im Modus `hybrid` eine schreibende Anfrage; ohne Freigabe geht sie nicht zum Upstream. Soll der Header beim Weiterreichen mit Freigabe erhalten bleiben (heute entfernt der Fallback ihn, `SPEC-284` Nr. 8 c)?
- Welche Anfragen eines V2-Dienstes zählen als lesend und damit als ohne Freigabe fallbackfähig: der lesende Funktionsimport (`GET`) und `$batch` lesend?
- Die Antwort, die der Mock bei einem Treffer und bei einem Fehler liefert, ist das V2-Fehlerobjekt; bei einer Antwort des Upstream gilt dessen Form unverändert.

**Empfehlung des Architects:** `x-http-method` bleibt beim Fallback mit Freigabe erhalten und wird sonst nicht weitergereicht; ein lesender Funktionsimport zählt als lesend nur, wenn die Metadaten ihn mit `GET` beschreiben; `$batch` bleibt außerhalb (`LH-FA-17` Out-of-Scope); die Fehlerform folgt dem Dienst, der antwortet.
**Adresse:** User (Owner). Träger nach der Antwort: `slice-v2-hybrid` in `welle-odata-v2-hybrid-funktionen` (Roadmap, *Nächste Wellen*).
