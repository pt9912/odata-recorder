# Lastenheft — OData Recorder

**Version:** 1.2.0  
**Status:** Accepted  
**Autor:** Projektentwurf  
**Datum:** 2026-12-03

---

## 1. Zweck und Geltungsbereich

Der OData Recorder ist ein Werkzeug für Softwareentwickler und Testautomatisierung, das die Kommunikation zwischen OData-Clients und bestehenden OData-Diensten aufzeichnet, zu einem späteren Zeitpunkt reproduzierbar wiedergibt und einen zustandsbehafteten OData-Mockdienst auf Grundlage verfügbarer Metadaten und aufgezeichneter Daten bereitstellt.
Integrationstests sollen ohne dauerhaft erreichbaren Produktiv- oder Testserver ausführbar sein.

Zum System gehören die Erfassung und Verwaltung von HTTP/OData-Austauschen, ein deterministischer Replay-Betrieb, die Bereitstellung eines lokal veränderbaren OData-Datenbestands, die Verwaltung von Testzuständen sowie eine bedienbare Schnittstelle für Konfiguration und Teststeuerung.
Das System darf nicht voraussetzen, dass eine Aufzeichnung einen vollständigen Datenbestand enthält.
Unvollständige Abdeckung muss erkennbar bleiben.

Primäres Einsatzszenario ist die lokale Entwicklung und automatisierte CI-Testausführung.
Der erste Abnahmeumfang umfasst OData V4 mit JSON und XML-Metadaten; OData V2 gehört seit Version 1.1.0 zum verbindlichen Umfang (`LH-FA-17`, Muss); die Erstabnahme zu Version 1.0.0 betraf allein V4.
Eine vollständige Simulation beliebiger Geschäftslogik wird nicht verlangt.

**Priorisierung:** Anforderungen in diesem Entwurf sind mit **Muss** (erste abnahmefähige Version), **Soll** (geplanter Ausbau) oder **Kann** (optional) gekennzeichnet.
Der Status `Draft` bedeutet, dass Umfang und Grenzwerte noch abgestimmt werden können.

## 2. Stakeholder

| Stakeholder | Rolle | Erwartung |
|---|---|---|
| Anwendungsentwickler | Hauptnutzer | OData-Integrationen lokal und offline entwickeln und prüfen |
| Testautomatisierung / QA | Hauptnutzer | Reproduzierbare, isolierte Tests mit definierter Ausgangslage |
| Plattform-/CI-Team | Betreiber | Einfach startbarer, konfigurierbarer und diagnostizierbarer Dienst |
| API-Verantwortliche | Schnittstellengeber | Protokollkonforme Kommunikation und keine unbeabsichtigten Backend-Mutationen |
| Informationssicherheit | Prüfer | Vertrauliche Zugangsdaten und sensible Nutzdaten geschützt behandeln |

## 3. Funktionale Anforderungen

### LH-FA-01 — Transparente Weiterleitung (Muss)

**Beschreibung:** Das System leitet HTTP-Anfragen an einen konfigurierten OData-Upstream weiter und gibt dessen Antworten an den Client zurück, ohne deren fachliche Bedeutung zu verändern.

**Akzeptanzkriterien:**
- **Happy Path:** Given ein erreichbarer Upstream, when ein Client `GET /Products` sendet, then erhält er Status, Nutzdaten und relevante HTTP-Header der Upstream-Antwort.
- **Boundary:** Given eine leere erfolgreiche Antwort, when sie weitergeleitet wird, then bleiben Status und leerer Body erhalten.
- **Negative:** Given ein nicht erreichbarer Upstream, when eine Anfrage weitergeleitet wird, then erhält der Client einen definierten Gateway-Fehler und das Ereignis wird diagnostizierbar protokolliert.

**Out-of-Scope:** Veränderung der Geschäftslogik des Upstreams.

---

### LH-FA-02 — Aufzeichnung von HTTP-Austauschen (Muss)

**Beschreibung:** Das System erfasst pro Austausch HTTP-Methode, Pfad, Query, relevante Header, Request- und Response-Body, Antwortstatus und Reihenfolge in einer identifizierbaren Recording-Session.

**Akzeptanzkriterien:**
- **Happy Path:** Given aktiver Record-Modus, when ein GET- und ein POST-Austausch erfolgreich stattfinden, then sind beide mit Request und Response in korrekter Reihenfolge abrufbar.
  Abrufbar heißt: über die Wiedergabe und über die Angaben zu den Austauschen, die die Verwaltungsschnittstelle liefert; ein eigener Weg, der die gespeicherten Bodies ausgibt, wird nicht verlangt.
- **Boundary:** Given ein Austausch ohne Request- oder Response-Body, when er erfasst wird, then bleibt die leere Nutzlast eindeutig von einer fehlgeschlagenen Erfassung unterscheidbar.
- **Negative:** Given ein Speicherfehler, when eine Aufzeichnung geschrieben werden soll, then wird der Fehler sichtbar gemeldet und kein vollständig gespeicherter Austausch vorgetäuscht.

**Out-of-Scope:** Rekonstruktion nicht beobachteter Backend-Aufrufe.

---

### LH-FA-03 — Persistenz und Wiederverwendung (Muss)

**Beschreibung:** Aufzeichnungen bleiben über Prozessneustarts erhalten und können für spätere Replay- und Mock-Läufe ausgewählt werden.

**Akzeptanzkriterien:**
- **Happy Path:** Given eine gespeicherte Session, when der Dienst neu gestartet wird, then sind ihre Austausche weiterhin vollständig lesbar.
- **Boundary:** Given eine leere Session, when sie geöffnet wird, then wird sie als leer angezeigt, ohne erfundene Austausche.
- **Negative:** Given beschädigte gespeicherte Daten, when sie gelesen werden, then wird ein nachvollziehbarer Integritätsfehler ausgegeben.

**Out-of-Scope:** Replikation über mehrere Recorder-Instanzen.

---

### LH-FA-04 — Deterministisches Replay (Muss)

**Beschreibung:** Das System beantwortet Anfragen aus einer ausdrücklich zugeordneten Recording-Session und einem isolierten Workspace, ohne den Upstream zu kontaktieren.
Wiederholte identische Requests werden nach einer dokumentierten, konfigurierbaren Sequenzregel behandelt.

**Akzeptanzkriterien:**
- **Happy Path:** Given ein aufgezeichneter Request mit Response, when derselbe Request im Replay-Modus eingeht, then wird die passende gespeicherte Response mit Status und Nutzdaten geliefert.
- **Boundary:** Given zwei identische aufgezeichnete Requests mit unterschiedlichen Responses und expliziter Workspace-/Session-Zuordnung, when sie im Sequenzmodus zweimal angefragt werden, then werden die Responses in aufgezeichneter Reihenfolge geliefert.
- **Negative:** Given kein passender Austausch oder eine fehlende/mehrdeutige Workspace-/Session-Zuordnung, when Replay angefragt wird, then wird ein eindeutiger Fehler gemeldet und kein Upstream kontaktiert.

**Zusätzliche verbindliche Abnahmeregel:** Given zwei parallele Replay-Sessions desselben Workspaces, when beide dieselbe Recording-Session abspielen, then bleiben ihre Cursor unabhängig;
ein Workspace-Reset setzt alle zugehörigen Replay-Cursor auf ihren Anfangszustand.

**Out-of-Scope:** Automatisches Erfinden fehlender Antworten.

---

### LH-FA-05 — Konfigurierbares Request-Matching (Muss)

**Beschreibung:** Das System bietet ein dokumentiertes HTTP-Matching, das semantisch irrelevante Unterschiede in der Reihenfolge von Query-Parametern und deren äquivalenter URL-Kodierung toleriert.
Relevante Unterschiede dürfen nicht unbemerkt zusammenfallen.

**Akzeptanzkriterien:**
- **Happy Path:** Given zwei Requests mit gleicher Methode, gleichem Pfad und gleichen Query-Parametern in anderer Reihenfolge, when sie verglichen werden, then gelten sie als passend.
- **Boundary:** Given zwei Requests mit demselben Pfad, aber unterschiedlichen `$filter`-Werten, when sie verglichen werden, then bleiben sie unterscheidbar.
- **Negative:** Given ein syntaktisch ungültiger Request für eine aktivierte Normalisierungsregel, when Matching erfolgt, then wird ein definierter Fehler oder ein dokumentierter konservativer Fallback verwendet, aber keine falsche Gleichheit behauptet.

**Out-of-Scope:** Vollständige semantische Äquivalenz beliebiger OData-Ausdrücke in der ersten Version.

---

### LH-FA-06 — OData-Metadaten bereitstellen (Muss)

**Beschreibung:** Der Recorder kann die Metadaten eines unterstützten OData-V4-Dienstes erfassen und im Mock-Modus bereitstellen.
Der Mock nutzt daraus mindestens EntitySets, Schlüssel und Eigenschaftstypen.

**Akzeptanzkriterien:**
- **Happy Path:** Given gültige OData-V4-Metadaten, when der Mock gestartet und `$metadata` abgefragt wird, then wird ein konsistentes Metadatendokument geliefert und das enthaltene EntitySet ist abfragbar.
- **Boundary:** Given ein EntitySet ohne aufgezeichnete Instanzen, when Metadaten geladen werden, then bleibt das EntitySet im Modell vorhanden.
- **Negative:** Given ungültige oder nicht unterstützte Metadaten, when sie geladen werden, then wird ein expliziter Validierungsfehler ausgegeben.

**Out-of-Scope:** Vollständige Interpretation herstellerspezifischer Metadaten-Erweiterungen.

---

### LH-FA-07 — Zustandsbehaftete CRUD-Operationen (Muss)

**Beschreibung:** Der Mockserver ermöglicht das Lesen, Erstellen, Aktualisieren und Löschen von Entitäten in einem lokalen, pro Testlauf isolierten Datenbestand.
Er respektiert definierte Schlüssel und grundlegende Typ-/Pflichtfeldregeln.

**Akzeptanzkriterien:**
- **Happy Path:** Given ein gültiges EntitySet, when eine Entität per POST angelegt, per GET gelesen, per PATCH verändert und per DELETE gelöscht wird, then sind die Zustandsübergänge in nachfolgenden GET-Anfragen sichtbar.
- **Boundary:** Given ein nachweislich vollständig erfasstes, leeres EntitySet, when die Collection abgefragt wird, then liefert der Mock eine gültige leere Collection.
- **Negative:** Given ein ungültiger Schlüssel oder ein Verstoß gegen eine erforderliche Eigenschaft, when eine Mutation versucht wird, then wird eine passende OData-Fehlerantwort geliefert und der Zustand bleibt unverändert.

**Out-of-Scope:** Frei programmierbare serverseitige Geschäftsregeln.

---

### LH-FA-08 — OData-Abfrageoptionen (Muss)

**Beschreibung:** Der Mock unterstützt für den vereinbarten OData-V4-Teilumfang `$filter` (Vergleichsoperatoren und logische Verknüpfungen), `$select`, `$orderby`, `$top`, `$skip` und `$count` mit dokumentierter Semantik.

**Akzeptanzkriterien:**
- **Happy Path:** Given ein EntitySet mit mindestens fünf Datensätzen, when eine kombinierte Filter-, Sortier- und Paging-Abfrage erfolgt, then entspricht die Antwort dem erwarteten Teilbestand und der Sortierreihenfolge.
- **Boundary:** Given `$top=0`, when eine Collection abgefragt wird, then werden keine Elemente ausgegeben; ein angeforderter Count bezieht sich auf die gefilterte Menge vor Paging.
- **Negative:** Given ein nicht unterstützter Operator, when die Abfrage ausgeführt wird, then folgt ein expliziter Fehler statt einer ungefilterten Antwort.

**Out-of-Scope:** `$expand`, `$apply`, Delta-Abfragen und vollständige OData-Funktionsbibliothek in der ersten Version.

---

### LH-FA-09 — Isolierte Workspaces und Reset (Muss)

**Beschreibung:** Testläufe können aus derselben Ausgangslage unabhängige Zustände erhalten.
Ein Reset stellt den Baseline-Entity-State und sämtliche Replay-Sequenzpositionen des Workspaces auf ihre initialen Werte zurück.
Ein Snapshot-Restore stellt ausschließlich den Entity-State wieder her und lässt Replay-Cursor unverändert.

**Akzeptanzkriterien:**
- **Happy Path:** Given zwei aus derselben Baseline erstellte Workspaces, when Workspace A eine Entität verändert, then bleibt Workspace B unverändert.
- **Boundary:** Given ein Workspace ohne Änderungen, when Reset ausgelöst wird, then bleiben Entity-State und Replay-Cursor identisch zur Baseline.
- **Negative:** Given eine unbekannte Workspace-ID, when ein Reset verlangt wird, then erfolgt eine definierte Fehlermeldung und kein anderer Workspace wird verändert.

**Out-of-Scope:** Gemeinsamer schreibbarer Zustand mehrerer voneinander unabhängiger Recorder-Instanzen.

---

### LH-FA-10 — Snapshot-Verwaltung (Muss)

**Beschreibung:** Nutzer können benannte konsistente Zustands-Snapshots erstellen, auswählen und wiederherstellen.

**Akzeptanzkriterien:**
- **Happy Path:** Given ein veränderter Workspace, when ein Snapshot erstellt, weitere Änderungen vorgenommen und der Snapshot wiederhergestellt wird, then entspricht der Entity-State dem Zeitpunkt der Snapshot-Erstellung;
  Replay-Cursor bleiben auf ihrer aktuellen Position.
- **Boundary:** Given ein leerer Workspace und ein fortgeschrittener Replay-Cursor, when ein Snapshot erstellt und wiederhergestellt wird, then bleibt der Entity-State leer und der Replay-Cursor unverändert.
- **Negative:** Given eine ungültige Snapshot-ID, when Wiederherstellung angefordert wird, then wird kein Teilzustand übernommen.

**Out-of-Scope:** Versionskontrolle mit Merge von Snapshot-Zweigen.

---

### LH-FA-11 — Erkennbarkeit unvollständiger Daten (Muss)

**Beschreibung:** Das System unterscheidet zwischen nachweislich vollständig, teilweise und unbekannt erfassten Datenbeständen.
Es darf unvollständige Daten nicht stillschweigend als vollständiges Ergebnis ausgeben, wenn der strikte Abdeckungsmodus aktiviert ist.

**Akzeptanzkriterien:**
- **Happy Path:** Given ein ausdrücklich als vollständig validierter EntitySet-Bestand, when eine unterstützte Collection-Abfrage erfolgt, then wird sie aus dem Bestand beantwortet.
- **Boundary:** Given eine Aufzeichnung mit `$top=10` ohne Vollständigkeitsnachweis, when sie importiert wird, then lautet die Abdeckung `partial` oder `unknown`, nicht `complete`.
- **Negative:** Given ein unvollständiger oder unbekannter Bestand im strikten Modus, when eine nicht sicher beantwortbare Collection-Abfrage erfolgt, then wird vor Query-Ausführung eine eindeutige Coverage-Fehlermeldung geliefert;
  null beobachtete Entitäten gelten nicht als Nachweis einer leeren Collection.

**Out-of-Scope:** Automatischer Vollständigkeitsbeweis aus beliebigen partiellen Antworten.

---

### LH-FA-12 — Sichere Betriebsarten und Fallback (Muss)

**Beschreibung:** Nutzer können Record, Replay und Mock ausdrücklich auswählen.
Ein kombinierter Betrieb darf nur nach expliziten Regeln auf den Upstream zugreifen; schreibende Requests dürfen niemals implizit weitergereicht werden.

**Akzeptanzkriterien:**
- **Happy Path:** Given Replay- oder Mock-Modus ohne Upstream-Fallback, when Requests eingehen, then entstehen keine Upstream-Verbindungen.
- **Boundary:** Given ein erlaubter Fallback für GET, when ein lokaler Treffer fehlt, then wird nur der explizit freigegebene Upstream-Zugriff ausgeführt.
- **Negative:** Given ein POST ohne ausdrückliche Freigabe für schreibenden Fallback, when der lokale Modus keine Antwort liefern kann, then wird die Anfrage nicht an den Upstream gesendet.

**Out-of-Scope:** Automatischer produktiver Datenabgleich zwischen Mock und Upstream.

---

### LH-FA-13 — Management und Diagnose (Muss)

**Beschreibung:** Das System bietet eine von den OData-Routen getrennte Verwaltung für Sessions, Workspaces, Snapshots, Coverage und Fehlerdiagnose.
Der Betriebsmodus wird beim Prozessstart gewählt; eine Laufzeit-Modusumschaltung gehört nicht zum ersten Abnahmeumfang.

**Akzeptanzkriterien:**
- **Happy Path:** Given ein gestarteter Recorder, when ein Nutzer Sessions und Workspaces über die Verwaltungsschnittstelle abfragt, then erhält er deren Kennungen und Status.
- **Boundary:** Given keine Sessions, when die Übersicht abgefragt wird, then wird eine leere Ergebnisliste ausgegeben.
- **Negative:** Given eine unberechtigte oder fehlerhafte Management-Anfrage, when sie eingeht, then wird sie abgewiesen, ohne Recorder-Zustand zu verändern.

**Out-of-Scope:** Grafische Web-Oberfläche in der ersten Version.

---

### LH-FA-14 — Schutz sensibler Aufzeichnungsdaten (Muss)

**Beschreibung:** Geheimnisse in Headern und konfigurierbaren Body-Feldern werden vor persistenter Speicherung und vor Diagnoseausgaben gemäß definierten Regeln entfernt oder ersetzt.
Live-HTTP-Transparenz und Vollständigkeit des gespeicherten Recordings sind getrennte Zusagen: Ein Capture-Fehler nach Beginn des Response-Streamings ändert die bereits gesendete HTTP-Antwort nicht nachträglich;
der Austausch wird als unvollständig markiert.
Redigierte Bodies sind nicht zwingend byteidentisch replayfähig.

**Akzeptanzkriterien:**
- **Happy Path:** Given ein Request mit `Authorization` und `Cookie`, when er aufgezeichnet wird, then sind diese Werte weder in der Recording-Datei noch im regulären Log im Klartext vorhanden.
- **Boundary:** Given ein Body ohne sensible Felder, when er erfasst wird, then bleibt seine für Replay benötigte fachliche Nutzlast erhalten.
- **Negative:** Given eine fehlgeschlagene erforderliche Redaktionsregel oder einen Speicherfehler nach Beginn der Client-Antwort, when persistiert werden soll, then werden keine ungeschützten Bytes abgelegt, der Austausch als unvollständig markiert und der Fehler diagnostiziert, ohne den bereits gesendeten Status rückwirkend zu ändern.
  Konnte der Austausch nicht angehängt werden, gilt `incomplete` an der Session als Markierung.

**Out-of-Scope:** Automatische zuverlässige Erkennung sämtlicher personenbezogener Daten ohne Konfiguration.
Ebenfalls nicht verlangt ist, ein Geheimnis an den folgenden Stellen zu entfernen oder zu ersetzen; dort darf es im Klartext gespeichert und aus dem Gespeicherten wieder ausgegeben werden, auch wenn dasselbe Geheimnis an anderer Stelle ersetzt wird:

- im Pfad einer Adresse einschließlich der Schlüssel von Entitäten;
- in Werten der Abfrageoptionen `$filter`, `$search` und `$apply`;
- unter Aliasnamen, die erst eine Abfrage vergibt (Parameter-Alias oder `$compute`), in der Anfrage wie in der Antwort;
- in Freitext;
- unter Namen, die keine Redaktionsregel nennt;
- in Änderungslisten im Format JSON Patch und in Name-Wert-Paaren, bei denen der Name des Geheimnisses selbst als Wert angegeben ist;
- in Inhalten, die als Text in einem Body-Feld verpackt sind, etwa JSON oder Formulardaten in einer Zeichenkette;
- im Metadatendokument des Dienstes;
- im reinen Wert (`$value`), wenn unmittelbar davor der Schlüssel einer Entität als eigener Pfadteil steht;
- in einer Adresse, die kodiert (Prozent- oder HTML-Kodierung) in einer anderen Adresse steht;
- in einer Adresse, die als Name eines Body-Felds dient;
- in der Benutzerangabe einer Adresse, wenn diese Angabe `/`, `?` oder `#` unkodiert enthält oder länger als 4096 Bytes ist;
- in den Inhalten von Anfrage und Antwort unter einer Adresse, die ein Feld mit vorangestelltem Namensraum nennt (etwa `/Users(1)/NS.password`);
- in der Antwort einer zeitversetzt abgeholten Batch-Anfrage (asynchroner `$batch`), deren Abrufadresse nicht mehr als Batch erkennbar ist, einschließlich der Anmelde-Kopfzeilen und Sitzungs-Cookies ihrer Teile (etwa `Authorization`, `Cookie`, `Set-Cookie`);
- in den Inhalten von Anfrage und Antwort unter einer Adresse in einer Schreibweise, die erst der Zieldienst als `$batch` oder als Namen eines Geheimnisses (etwa `password`) deutet, etwa bei dreifacher Kodierung; bei einer Batch-Anfrage in solcher Schreibweise einschließlich der Anmelde-Kopfzeilen und Sitzungs-Cookies ihrer Teile;
- in einem Body-Feld, dessen Wert `null` oder ein Wahrheitswert (`true`, `false`) ist, auch unter einem Namen, den eine Redaktionsregel nennt;
- im Fragment einer Adresse (nach `#`), soweit der Wert dort nicht hinter einem Namen mit `=` steht;
- in einer Adresse in Kopfzeilen oder Body-Inhalten unter einem selbst eingestellten Namen eines Abfrageparameters, der `?`, `"`, `<` oder `>` enthält;
- unter einem Namen, der sich von einem genannten allein in der Groß- und Kleinschreibung von Zeichen außerhalb von ASCII unterscheidet (etwa `ä` und `Ä`);
- in einer Adresse, deren Trennzeichen selbst kodiert sind (Prozent- oder HTML-Kodierung, etwa `%3Ftoken%3D`), auch wenn sie nicht in einer anderen Adresse steht, etwa allein als Wert eines Body-Felds oder einer Kopfzeile;
- in den Kopfzeilen `Link` und `Refresh` und in Adressen in Body-Inhalten im Rest eines Werts ab einem unkodierten Leerzeichen, Steuerzeichen, `"`, `<` oder `>`, ebenso in einer Benutzerangabe, die eines dieser Zeichen enthält;
- in der Benutzerangabe einer Adresse, die statt hinter `//` hinter `\\` oder hinter nur einem `/` steht (etwa `https:\\name:geheim@host` oder `https:/name:geheim@host`);
- in der Abfrage einer Anfrage unter einem genannten Namen, der unmittelbar hinter `??` steht (etwa `??password=…`);
- in einer Adresse, die unkodiert als Wert eines nicht genannten Abfrageparameters in der Abfrage einer Anfrage steht (etwa `?redirect_uri=https://host/cb?token=…` oder `?next=//name:geheim@host`), auch dann, wenn ein Client diese Adresse einem Link aus einer Antwort entnimmt, in dem dasselbe Geheimnis beim Speichern ersetzt wurde, und sie dem Dienst selbst wieder sendet, etwa beim Weiterblättern;
- in einer Adresse in einer Kopfzeile unter einem Namen eines Abfrageparameters, in dem Leerraum steht, unkodiert (etwa `?password =…` oder `? password=…`) oder kodiert als `%20` oder `+` (etwa `access_token%20=…` oder `+token=…`), auch wenn der unkodierte Leerraum durch eine auf mehrere Zeilen umgebrochene (gefaltete) Kopfzeile entsteht;
- in einer Kopfzeile, der der Doppelpunkt hinter dem Namen fehlt (etwa `Location https://host/?secret=…`);
- in einer Adresse in Body-Inhalten, auch im reinen Wert (`$value`), unter einem Namen eines Abfrageparameters, in dem Leerraum steht, unkodiert als Leerzeichen, Tabulator oder Zeilenumbruch (etwa `?password =…`, `& token=…` oder eine umgebrochene Adresse) oder kodiert als `%20` oder `+` (etwa `access_token%20=…`);
- in der Abfrage einer Anfrage unter einem genannten Namen, in dem `%20` oder `+` steht (etwa `access_token%20=…` oder `+token=…`);
- im Fragment einer Adresse unter einem genannten Namen, der nicht unmittelbar hinter `#`, `#!`, `#/`, `#!/`, `?`, `&` oder `;` steht (etwa `#!/seite/password=…`, `#seite/password=…`, `#//password=…`, `#!//password=…`, `#!!password=…`, `#/!password=…`, `#/pfad/password=…` oder `#%2Fpassword=…`; `password` steht hier für jeden genannten Namen);
- in Inhalten von Anfrage und Antwort, die gepackt (komprimiert) sind oder die Chunk-Rahmen der Übertragung tragen, ohne dass eine passende Kopfzeile (`Content-Encoding`, `Transfer-Encoding`) es sagt: Sie fehlt, trägt einen anderen Namen oder ist als Fortsetzung an die Zeile davor angehängt;
- in Adressen im reinen Wert (`$value`), dessen Text in UTF-16 oder UTF-32 ohne BOM oder in UTF-7 vorliegt, ohne dass eine Angabe zum Zeichensatz es zutreffend sagt (sie fehlt oder ist falsch); das gilt für Werte von Abfrageparametern wie für die Benutzerangabe.

---

### LH-FA-15 — Konkurrierende Änderungen und ETags (Soll)

**Beschreibung:** Der Mock kann Versionskennzeichen bereitstellen und bedingte Änderungen anhand von `If-Match` prüfen.

**Akzeptanzkriterien:**
- **Happy Path:** Given eine Entität mit ETag, when PATCH mit aktuellem `If-Match` erfolgt, then wird die Änderung übernommen und ein neuer Versionsstand sichtbar.
- **Boundary:** Given eine unveränderte Entität, when sie mehrfach gelesen wird, then bleibt ihr ETag stabil.
- **Negative:** Given ein veraltetes ETag, when PATCH erfolgt, then wird die Änderung mit passender Precondition-Fehlermeldung abgewiesen.

**Out-of-Scope:** Verteilte Versionskoordination über mehrere Instanzen.

---

### LH-FA-16 — Erweiterte OData-Funktionen (Soll)

**Beschreibung:** Das System soll Navigationen mit `$expand` und OData-`$batch` einschließlich atomarer Changesets in einem definierten unterstützten Umfang verarbeiten können.

**Akzeptanzkriterien:**
- **Happy Path:** Given eine gültige Navigation und einen gültigen Batch, when die jeweilige Funktion ausgeführt wird, then sind die verknüpften Daten beziehungsweise Einzelergebnisse korrekt sichtbar.
- **Boundary:** Given ein leerer Batch oder eine leere Navigation, when verarbeitet, then entsteht eine gültige leere Antwort gemäß unterstützter OData-Version.
- **Negative:** Given ein fehlerhaftes Changeset, when es ausgeführt wird, then werden keine Teiländerungen daraus übernommen.

**Out-of-Scope:** Alle herstellerspezifischen Batch- und Navigations-Erweiterungen.

---

<a id="lh-fa-17--weitere-odata-versionen-kann"></a>

### LH-FA-17 — Weitere OData-Versionen (Muss)

**Beschreibung:** Das System unterstützt OData V2 (JSON, Metadaten als EDMX) als eigenen, verbindlich dokumentierten Umfang neben OData V4.
Die Version wird je Dienst deklariert; ein Dienst hat genau eine, und sie wird nicht aus dem Verkehr erraten.
Ein als V2 deklarierter Dienst steht in allen Betriebsarten (Record, Replay, Mock, Hybrid) zur Verfügung, mit Metadaten, Entitäten, Collections und Anzahl, mit `$filter` (einschließlich der dokumentierten Funktionen und des Operators `in`), `$orderby`, `$top`, `$skip`, `$select` und `$inlinecount`; seine aufgezeichneten Antworten lassen sich nach `LH-FA-18` importieren.
Dienste der Version V4 verhalten sich unverändert.
Ausdrücklich zugesagt sind (Entscheidung des Owners, 2026-12-03):
- **a Hybrid:** Die Betriebsart Hybrid arbeitet mit einem V2-Dienst nach den Regeln von `LH-FA-12` (zuerst lokal, Fallback nur nach ausdrücklicher Freigabe, schreibende Anfragen nie implizit); die Besonderheiten von V2, der Methoden-Tunnel über den Header `x-http-method` und das V2-Fehlerobjekt, ändern diese Regeln nicht.
- **b Funktionsimporte:** Der Aufruf eines Funktionsimports (lesend wie schreibend, darunter der Upsert) wird aufgezeichnet, abgespielt und im Mock ausgeführt; welche Funktionsimporte der Mock ausführt und mit welcher Wirkung, legt die Spezifikation fest.
- **c SAP-Erweiterungen:** Annotationen der Metadaten mit dem Präfix `sap:` werden gelesen und bei der Bereitstellung der Metadaten erhalten; welche der Mock zusätzlich durchsetzt, legt die Spezifikation fest. Der Mock liefert `$metadata` eines V2-Dienstes als `application/atom+xml`, auch für eine Teilmenge der Entitäten (`/<E1>,<E2>/$metadata`), und `Entity('<Name>')?$format=JSON` mit den Geschäftsschlüsseln der Entität.
- **d Blättern:** Serverseitiges Blättern (`__next`, `$skiptoken`) und die Modi `paging=cursor` und `paging=snapshot` werden angenommen und bedient, nicht abgewiesen; die Seitengröße ist je Dienst einstellbar (Vorgabe 1000) und je Anfrage mit der Option `customPageSize` bis höchstens 1000 wählbar. Die erste Antwort nennt den angewandten Modus im Antwort-Kopf `X-SF-Paging` (`snapshot`, `cursor`, ohne `paging` `offset`); `snapshot` bedient jede Folgeseite aus dem Stand der ersten. Die Form der Folgeverweise legt die Spezifikation fest.
- **e Optionen ohne `$`:** Optionen ohne `$`, die der dokumentierte Umfang nennt (die Stichtags-Parameter `asOfDate`, `fromDate`, `toDate`, dazu `paging` und `customPageSize`), werden verarbeitet und nicht still ignoriert. Eine zeitlich gestaffelte Entität (Metadaten mit den Properties `startDate` und `endDate`) liefert ohne Angabe allein den heute geltenden Stand, mit `fromDate` und `toDate` (Kalendertage, auch `toDate=9999-12-31`) jede Zeitscheibe, die den Zeitraum schneidet, mit `asOfDate` den Stand des Tages; die Reihenfolge der Zeitscheiben bestimmt `$orderby` (etwa `startDate`, `seqNumber`).
- **f Datumswerte mit Versatz:** `Edm.DateTimeOffset` behält Zeitpunkt und Versatz beim Aufzeichnen, Importieren, Lesen, Schreiben und Filtern.
- **g `$expand`:** `$expand` über Navigationen der Metadaten liefert die verknüpften Daten im Mock; aufgezeichnete Antworten mit `$expand` lassen sich importieren, und ihre Vollständigkeit bleibt nach `LH-FA-11` ausgewiesen.
- **h Schreiben im Mock:** `POST`, `PUT`, `PATCH`, `MERGE` und `DELETE`, der Upsert und das Setzen von Verknüpfungen (Navigation im Body und `$links`) wirken im Workspace; die Statuscodes und die Regeln zu Teilfehlern und zeitlich gültigen Datensätzen legt die Spezifikation fest. Der Upsert (`POST /odata/v2/upsert`) antwortet immer mit HTTP 200 und weist je Satz Ergebnis (`status`) und Statuscode (`httpCode`) aus; `MERGE` ist als `POST` auf die Entität mit dem Header `X-HTTP-METHOD: MERGE` aufrufbar (wie mit `x-http-method`). Ein Schreibvorgang ist im nächsten Lesezugriff sichtbar; je Dienst lässt sich eine Verzögerung der Sichtbarkeit (Sichtbarkeitsfenster) einstellen, Vorgabe ist keine.
- **i Operator `in`:** `$filter` eines V2-Dienstes kennt den Operator `in` mit einer Werteliste (`Name in ('a','b')`, Erweiterung von SAP SuccessFactors), allein und verknüpft mit `eq` und `and`; die Liste hat höchstens 1000 Werte.
- **j Aufruf-Journal:** Der Mock führt je Workspace ein Journal aller Aufrufe an seine Dienste (Reihenfolge, Methode, Pfad, Optionen, Statuscode, bei schreibenden Aufrufen der Body), das die Verwaltung liest; Geheimnisse (Token, Assertion, Anmeldedaten) stehen nie im Klartext darin (`LH-QA-04`).
- **k Token-Endpunkt und Bearer-Prüfung:** Ein V2-Dienst im Modus Mock kann `POST /oauth/token` nachbilden (je Dienst einschaltbar): mit `company_id`, `client_id`, `grant_type=urn:ietf:params:oauth:grant-type:saml2-bearer` und `assertion` gibt er ein befristetes Zugriffstoken aus; ist der Endpunkt eingeschaltet, verlangt jeder Aufruf des Dienstes ein gültiges Token als Bearer (ohne, unbekannt oder abgelaufen: `401`; ohne Recht auf die Entität: `403`).
- **l Fehlerinjektion:** Je Dienst lassen sich Fehler und Verzögerungen einstellen, die der Mock bei passenden Aufrufen erzeugt: die Statuscodes `401`, `403`, `429` (mit `Retry-After`) und `5xx`, eine Verzögerung bis zum Zeitablauf des Aufrufers, eine fehlende, eine doppelte und eine auf einen fremden Host zeigende Folgeseite, der Kopf `X-SF-Paging` mit `offset` oder ohne, ein unbekanntes Feld in der Antwort und die Überschreitung einer einstellbaren Satzgrenze (Vorgabe 300000); welche Aufrufe passen und wie lange eine Regel gilt, legt die Spezifikation fest.

**Akzeptanzkriterien:**
- **Happy Path:** Given ein als V2 unterstützt deklarierter Dienst, when seine Metadaten und eine Standardabfrage verarbeitet werden, then erfolgt die Verarbeitung gemäß dokumentiertem V2-Umfang.
- **Boundary:** Given ein V2-Dienst mit leeren Ergebnissen, when er abgefragt wird, then bleibt das V2-Antwortformat konsistent.
- **Negative:** Given eine nicht unterstützte V2-Eigenschaft, when sie verwendet wird, then erfolgt ein expliziter Kompatibilitätsfehler.

**Zusätzliche verbindliche Abnahmeregeln** (je Zusage a bis l ein Fall je Art; Maßstab ist der dokumentierte V2-Umfang):
- **Happy Path a:** Given Hybrid mit V2-Dienst und ein lokal fehlender, für den Fallback freigegebener `GET`, when er eingeht, then antwortet der Upstream im V2-Format und der Austausch wird nach `LH-FA-12` behandelt.
- **Happy Path b:** Given ein in den Metadaten beschriebener Funktionsimport, when er in Record, Replay und Mock aufgerufen wird, then wird der Austausch aufgezeichnet, ohne Upstream abgespielt und im Mock ausgeführt, und die Wirkung ist im nächsten Lesezugriff sichtbar.
- **Happy Path c:** Given Metadaten mit `sap:`-Annotationen, when sie importiert und im Mock bereitgestellt werden, then enthält das gelieferte Dokument jede Annotation unverändert, als `application/atom+xml`, und `Entity('<Name>')?$format=JSON` nennt die Geschäftsschlüssel der Entität.
- **Happy Path d:** Given eine Collection über mehr als eine Seite, when sie ohne Modus, mit `paging=cursor` und mit `paging=snapshot` gelesen und jedem Folgeverweis bis zum Ende gefolgt wird, then erscheint jede Entität genau einmal in der Reihenfolge der Abfrage.
- **Happy Path e:** Given ein Dienst mit zeitlich gültigen Daten, when die Abfrage `asOfDate` trägt, then entspricht das Ergebnis der dokumentierten Wirkung und unterscheidet sich vom Ergebnis ohne die Option; given eine zeitlich gestaffelte Entität mit einer vergangenen, einer heutigen und einer künftigen Zeitscheibe, then liefert die Abfrage ohne Option die heutige, mit `fromDate` (heute) und `toDate=9999-12-31` die heutige und die künftige.
- **Happy Path f:** Given ein Wert vom Typ `Edm.DateTimeOffset` mit Versatz `+02:00`, when er aufgezeichnet, importiert und im Mock gelesen wird, then liefert der Mock Zeitpunkt und Versatz unverändert.
- **Happy Path g:** Given eine Navigation der Metadaten, when `$expand` auf ihr abgefragt wird, then sind die verknüpften Entitäten eingebettet; given eine importierte Aufzeichnung mit `$expand`, then liefert der Mock dieselben Daten.
- **Happy Path h:** Given ein Workspace, when eine Entität angelegt, per `MERGE` und `PATCH` geändert, per `PUT` ersetzt und gelöscht, ein Upsert ausgeführt und eine Verknüpfung per Body und per `$links` gesetzt wird, then sind die Wirkungen im nächsten Lesezugriff sichtbar (bei eingestelltem Sichtbarkeitsfenster erst nach seinem Ablauf) und `reset` stellt die Baseline her; given ein `POST` auf `User('<id>')` mit `X-HTTP-METHOD: MERGE`, then ändert er nur die genannten Properties.
- **Happy Path i:** Given eine Collection mit fünf Entitäten, when `$filter=Status in ('a','b') and Typ eq 'x'` abgefragt wird, then liefert der Mock genau die passenden.
- **Happy Path j:** Given mehrere Aufrufe an einen Dienst, when die Verwaltung das Journal liest, then enthält es jeden Aufruf in der Reihenfolge des Eingangs mit Methode, Pfad, Optionen und Statuscode, und kein Token und keine Assertion im Klartext.
- **Happy Path k:** Given ein eingeschalteter Endpunkt, when `POST /oauth/token` mit den vier Parametern aufgerufen und das Token als Bearer genutzt wird, then antwortet der Dienst; given dasselbe Token nach Ablauf, then `401`.
- **Happy Path l:** Given eine Regel `429` mit `Retry-After: 2` für den zweiten Aufruf einer Collection, when sie dreimal abgefragt wird, then antwortet nur der zweite Aufruf mit `429`; given je eine Regel für fehlende, doppelte und fremde Folgeseite und für den Kopf `offset`, then zeigt jede im Verhalten der Folgeseite beziehungsweise des Kopfes ihre Wirkung.
- **Boundary a:** Given Hybrid mit V2-Dienst und ein `POST` mit `x-http-method: MERGE`, when der lokale Modus ihn nicht beantworten kann und der schreibende Fallback nicht freigegeben ist, then wird er als schreibend behandelt und nicht an den Upstream gesendet.
- **Boundary b:** Given ein lesender Funktionsimport ohne Ergebnis, when er aufgerufen wird, then bleibt die Antwort im V2-Format gültig und leer.
- **Boundary c:** Given ein Typ oder eine Property ohne `sap:`-Annotation, when die Metadaten bereitgestellt werden, then erscheint keine hinzugefügte Annotation.
- **Boundary d:** Given eine Collection, die genau eine Seite füllt, und eine leere Collection, when sie gelesen werden, then trägt die letzte Seite keinen Folgeverweis; given `paging=snapshot` und `customPageSize=1000`, then trägt die erste Antwort `X-SF-Paging: snapshot`, und mit `customPageSize=1001` erfolgt ein expliziter Fehler.
- **Boundary e:** Given eine Option ohne `$` mit leerem Wert oder abweichender Schreibweise des Namens, when sie angegeben wird, then wird sie wie dokumentiert verarbeitet oder mit einem Kompatibilitätsfehler abgewiesen, nie still ignoriert.
- **Boundary f:** Given zwei Werte mit demselben Zeitpunkt und verschiedenem Versatz, when nach ihnen gefiltert und sortiert wird, then werden sie als derselbe Zeitpunkt verglichen und jeder behält seinen Versatz.
- **Boundary g:** Given eine Navigation ohne verknüpfte Entität, when `$expand` auf ihr abgefragt wird, then ist die Antwort gültig und die Navigation leer.
- **Boundary h:** Given eine Collection mit einer Entität, when sie gelöscht wird, then ist die Collection gültig leer; given ein Upsert mit mehreren Sätzen, then antwortet der Upsert mit HTTP 200 und weist je Satz `status` und `httpCode` aus.
- **Boundary i:** Given eine Werteliste mit genau 1000 Werten und eine mit einem Wert, when sie abgefragt werden, then liefert der Mock jeweils das Ergebnis; given ein Wert ohne Treffer, then ist die Antwort gültig leer.
- **Boundary j:** Given ein Workspace ohne Aufruf und ein `reset`, when das Journal gelesen wird, then ist es leer und gültig.
- **Boundary k:** Given ein Token genau zur Frist seiner Gültigkeit und eine Entität ohne vergebenes Recht, when sie aufgerufen werden, then gilt das Token bis zur Frist, und die Entität ergibt `403`.
- **Boundary l:** Given eine Regel, die allein den n-ten Aufruf trifft, und eine Satzgrenze, die die Collection genau erreicht, when abgefragt wird, then trifft die Regel nur diesen Aufruf, und die Grenze wirkt für den Fall „erreicht“ wie die Spezifikation es festlegt.
- **Negative a:** Given ein `POST` ohne ausdrückliche Freigabe für schreibenden Fallback, when der lokale Modus keine Antwort liefern kann, then wird er nicht an den Upstream gesendet und mit dem Fehlerobjekt von V2 beantwortet.
- **Negative b:** Given ein Funktionsimport, den die Metadaten nicht beschreiben oder den der Mock nicht ausführt, when er aufgerufen wird, then erfolgt ein expliziter Kompatibilitätsfehler und der Zustand bleibt unverändert.
- **Negative c:** Given eine `sap:`-Annotation, die der Mock nicht durchsetzt, when eine Anfrage sie verletzt, then nennt die Spezifikation sie als nicht durchgesetzt, und der Mock führt sie nicht als durchgesetzt aus.
- **Negative d:** Given ein unbekannter oder nicht mehr gültiger Folgeverweis oder ein unbekannter Wert von `paging`, when er verwendet wird, then erfolgt ein expliziter Fehler und keine Seite.
- **Negative e:** Given eine Option ohne `$`, die der dokumentierte Umfang nicht nennt, when sie die Antwort ändern würde, then erfolgt ein expliziter Kompatibilitätsfehler statt einer ungefilterten Antwort.
- **Negative f:** Given ein ungültiger Wert oder Versatz von `Edm.DateTimeOffset`, when er geschrieben oder abgefragt wird, then erfolgt ein expliziter Fehler und der Zustand bleibt unverändert.
- **Negative g:** Given `$expand` auf einer unbekannten oder nicht unterstützten Navigation, when es abgefragt wird, then erfolgt ein expliziter Fehler beziehungsweise Kompatibilitätsfehler.
- **Negative h:** Given ein Schreibvorgang mit ungültigem Schlüssel, fehlender Pflicht-Property oder fehlerhaftem Satz eines Upsert, when er ausgeführt wird, then wird er im V2-Fehlerobjekt abgewiesen und der Zustand ändert sich nur so, wie die dokumentierte Regel zu Teilfehlern es sagt.

- **Negative i:** Given `in` mit leerer Liste, mit mehr als 1000 Werten, mit einem Wert falschen Typs oder an einem V4-Dienst, when es abgefragt wird, then erfolgt ein expliziter Fehler beziehungsweise Kompatibilitätsfehler.
- **Negative j:** Given Aufrufe mit Token, Assertion oder Anmeldedaten in Header, Query oder Body, when das Journal gelesen wird, then steht keiner dieser Werte darin; given ein Aufruf der Verwaltung ohne Token, then liefert sie das Journal nicht.
- **Negative k:** Given `POST /oauth/token` mit fehlendem Parameter, falscher `company_id` oder `client_id` oder anderem `grant_type`, when er aufgerufen wird, then erfolgt ein expliziter Fehler und es wird kein Token ausgegeben; given ein Aufruf ohne Bearer oder mit unbekanntem Token, then `401`.
- **Negative l:** Given eine Regel mit unbekannter Wirkung, ungültigem Statuscode oder einer Satzgrenze kleiner als 1, when sie gesetzt wird, then wird sie abgewiesen und keine Regel ändert sich; given `reset`, then gelten die Regeln nicht mehr.

**Out-of-Scope:** Zusicherung vollständiger Kompatibilität zu allen SAP-spezifischen Erweiterungen; zugesagt ist allein, was a bis l nennen; die Prüfung der Signatur der SAML-Assertion beim Token-Abruf gehört nicht dazu (Zusage k prüft Vorhandensein und Parameter).
Nicht zugesagt, weil der Owner es nicht entschieden hat (offen, keine Zusage bis zu seiner Entscheidung): Atom/XML als Format von Anfragen und Antworten eines V2-Dienstes (ausgenommen das Metadaten-Dokument nach Zusage c); `$batch` und bedingte Änderungen mit `If-Match` für V2 (sie folgen `LH-FA-16` und `LH-FA-15`, beide Soll); Anmeldung und Token-Abruf des Recorders bei einem fremden Dienst (Record, Hybrid).

### LH-FA-18 — Recording-Daten in Mock-Baseline importieren (Muss)

**Beschreibung:** Der Nutzer kann geeignete aufgezeichnete OData-V4-Entity- und Collection-Antworten ausdrücklich in eine neue, unveränderliche Mock-Baseline importieren; für einen als V2 deklarierten Dienst gilt dasselbe mit den V2-Antworten (`LH-FA-17`).
Die Übernahme ist anhand der zugehörigen Metadaten typisiert, nachvollziehbar und atomar; Konflikte und unvollständige Daten werden ausgewiesen.
Ein Import geschieht nicht stillschweigend während des Recordings.

**Akzeptanzkriterien:**
- **Happy Path:** Given gültige Metadaten und eine aufgezeichnete Collection mit zwei eindeutig geschlüsselten Entitäten, when der Import für diese Session gestartet wird, then enthält die neue Baseline beide Entitäten mit Herkunftsnachweis und ein daraus erzeugter Workspace kann sie lesen.
- **Boundary:** Given eine paginierte oder durch `$top` begrenzte Antwort ohne Vollständigkeitsnachweis, when sie importiert wird, then werden die beobachteten Entitäten übernommen, die Coverage bleibt `partial` oder `unknown` und ein leerer Import gilt nicht als Beweis für eine leere Collection.
- **Negative:** Given ein ungültiger Key, widersprüchliche Payloads für denselben Key oder nicht passende Metadaten, when der Import gestartet wird, then scheitert er nachvollziehbar und die bisherige Baseline bleibt unverändert.

**Zusätzliche verbindliche Abnahmeregeln:**
- **Baseline-gebundene Coverage:** Given zwei unterschiedliche Baselines desselben Dienstes, von denen nur eine nachweislich vollständig ist, when beide abgefragt werden, then kann die vollständige Coverage nicht auf die andere Baseline übertragen werden.
- **Teilprojektion:** Given eine importierte Entity mit `$select`-Teilprojektion, when eine nicht nachweislich vorhandene Property gelesen oder die Entity verändert werden soll, then wird der Vorgang entweder nach expliziter, verlustfreier Regel behandelt oder mit Coverage-Fehler abgewiesen;
  fehlend und `null` bleiben unterscheidbar.
- **Import-Autorisierung:** Given ein nicht autorisierter Admin-Client, when er einen Import anfordert, then wird der Import ohne Änderung abgewiesen.
  Nicht autorisiert ist ein Admin-Client ohne gültiges Token; Rollen oder Berechtigungsstufen werden nicht verlangt.

**Out-of-Scope:** Automatisches Crawling aller nicht beobachteten Backend-Daten und stillschweigende Bereinigung fachlicher Datenkonflikte.

---

## 4. Nichtfunktionale Anforderungen und Randbedingungen

<a id="lh-qa-01--replay-performance"></a>

### LH-QA-01 — Replay-Performance (Muss)

- **Anforderung:** Bei lokalem Speicher, 2 vCPU, 4 GiB RAM, 10.000 aufgezeichneten Austauschen, Antwort-Bodies bis 64 KiB und 20 Requests/s beträgt die zusätzliche Verarbeitungszeit des Replay-Dienstes p95 höchstens 100 ms.
  Der Wert gilt für Antworten, die der Dienst allein aus lokalem Speicher bildet (Replay und Mockserver);
  im Record- und im Pass-through-Betrieb bestimmt der Upstream die Antwortzeit, dort wird keine Latenz zugesagt.
  Der Abnahmezielwert p95 ≤ 100 ms ist vom fachlichen Owner bestätigt.
  Auch der Messaufbau (die Randbedingungen dieser Anforderung und die Messmethode) ist vom fachlichen Owner bestätigt.
- **Messmethode:** Reproduzierbarer Lasttest mit 10 Minuten Messdauer nach Warm-up; Messung zwischen Request-Eingang und Beginn der Response-Ausgabe.

<a id="lh-qa-02--determinismus"></a>

### LH-QA-02 — Determinismus (Muss)

- **Anforderung:** Gleiche Recording-Session, Matching-Konfiguration und initialer Workspace-Zustand liefern bei identischer sequenzieller Request-Folge dieselben Statuscodes, fachlichen Bodies und relevanten Header.
  Volatile Header sind explizit zu definieren.
- **Messmethode:** 100 identische Testläufe nach Reset; Vergleich normalisierter Antworten.
  Die Zahl von 100 Testläufen ist vom fachlichen Owner bestätigt.

<a id="lh-qa-03--isolation-und-konsistenz"></a>

### LH-QA-03 — Isolation und Konsistenz (Muss)

- **Anforderung:** Parallele Tests dürfen keine Zustandsänderungen oder Replay-Cursor anderer Workspaces beobachten; abgeschlossene Mutationen und Snapshots bleiben nach regulärem Neustart konsistent.
- **Messmethode:** Paralleltest mit mindestens 20 Workspaces sowie Neustart- und Fehler-Injektionstests.
  Die Zahl von mindestens 20 Workspaces ist vom fachlichen Owner bestätigt.

<a id="lh-qa-04--datensicherheit"></a>

### LH-QA-04 — Datensicherheit (Muss)

- **Anforderung:** Konfigurierte Geheimnisse dürfen nicht in persistenten Recordings oder regulären Logs erscheinen; Verwaltungsschnittstellen sind standardmäßig nicht extern ungeschützt erreichbar.
  Für persistente Recordings sind die unter Out-of-Scope von `LH-FA-14` aufgezählten Stellen ausgenommen.
- **Messmethode:** Canary-Secrets in Headern und Body, anschließend Prüfung aller Speicher- und Log-Artefakte; Netzwerkzugriffstest auf Management-Endpunkte.

<a id="lh-qa-05--bedienbarkeit-und-fehlerdiagnose"></a>

### LH-QA-05 — Bedienbarkeit und Fehlerdiagnose (Muss)

- **Anforderung:** Fehlende Replay-Treffer, ungültige Metadaten, nicht unterstützte Query-Optionen und unvollständige Datenabdeckung müssen anhand stabiler Fehlerklassen unterscheidbar sein.
- **Messmethode:** Automatisierte Negativtests prüfen Fehlerklasse, Status und diagnostischen Kontext ohne Geheimnisoffenlegung.

<a id="lh-qa-06--portabilität-und-reproduzierbarkeit"></a>

### LH-QA-06 — Portabilität und Reproduzierbarkeit (Muss)

- **Anforderung:** Der Dienst läuft auf Linux als Container und kann ohne verpflichtende externe Infrastruktur gestartet werden;
  gleiche Konfiguration und gleiche Eingabedaten führen zu gleichem Testverhalten.
- **Messmethode:** Containerbasierter CI-Test mit frischem Datenverzeichnis und anschließendem Persistenz-/Neustarttest.

<a id="lh-qa-07--protokolltreue"></a>

### LH-QA-07 — Protokolltreue (Muss)

- **Anforderung:** Der Record-Modus darf gültige unterstützte OData-Austausche nicht fachlich verändern;
  unbekannte OData-Erweiterungen dürfen die reine HTTP-Aufzeichnung nicht grundsätzlich verhindern.
- **Messmethode:** Vergleich von Direktzugriff und Proxy-Zugriff anhand eines Referenzdienstes, einschließlich Status, Body und relevanter Header.

<a id="lh-rb-01--odata-kompatibilität"></a>

### LH-RB-01 — OData-Kompatibilität (Muss)

- **Art:** Technisch
- **Vorgabe:** Der erste Abnahmeumfang orientiert sich an OData V4.0; für Dienste der Version V2 gilt der Umfang von `LH-FA-17`, mit derselben Pflicht zur Dokumentation.
  Der konkret unterstützte Teilumfang ist verbindlich zu dokumentieren; nicht unterstützte Funktionen dürfen nicht stillschweigend als unterstützt erscheinen.
- **Nachweis:** Konformitätsorientierte Tests mit Referenzanfragen und Negativfällen.

<a id="lh-rb-02--http-schnittstelle"></a>

### LH-RB-02 — HTTP-Schnittstelle (Muss)

- **Art:** Technisch
- **Vorgabe:** Der Recorder kommuniziert mit Clients und Upstream über HTTP(S); Transportverschlüsselung und Zertifikatsprüfung dürfen nicht ohne ausdrückliche Konfiguration abgeschaltet werden.
- **Nachweis:** Integrationstests für HTTP und HTTPS sowie Zertifikatsfehler.

<a id="lh-rb-03--lokale-entwicklungsumgebung"></a>

### LH-RB-03 — Lokale Entwicklungsumgebung (Muss)

- **Art:** Technisch
- **Vorgabe:** Entwicklung und Ausführung müssen unter Linux und in Docker-basierten CI-Umgebungen möglich sein.
- **Nachweis:** Reproduzierbarer Container-Build und automatisierter End-to-End-Test auf Linux.
  Reproduzierbar heißt: Zwei Bauten desselben Standes ergeben ein byte-gleiches Programm; die Kennung des Image darf abweichen.

<a id="lh-rb-04--schutz-von-daten-und-zugangsdaten"></a>

### LH-RB-04 — Schutz von Daten und Zugangsdaten (Muss)

- **Art:** Rechtlich / organisatorisch
- **Vorgabe:** Der Einsatz mit personenbezogenen oder vertraulichen Daten muss durch geeignete Zugriffskontrolle, Redaktionsregeln und Aufbewahrungsvorgaben abgesichert werden;
  die Verantwortung für zulässige Testdaten verbleibt beim Betreiber.
- **Nachweis:** Dokumentierte Schutzmaßnahmen, Konfigurationsprüfung und Test auf Geheimnisoffenlegung.

**Erstabnahme:** Muss-Anforderungen sind abnahmebindend; Soll- und Kann-Anforderungen sind dokumentierter Ausbau und nicht Teil der Erstabnahme.
`LH-FA-17` ist seit Version 1.1.0 eine Muss-Anforderung und damit abnahmebindend; die Erstabnahme zu Version 1.0.0 hat sie nicht erfasst, ihre Abnahme steht aus und folgt einem eigenen Beleg-Stand.
Die QA-Grenzwerte müssen vor Freigabe des Lastenhefts bestätigt werden.

## 5. Globale Out-of-Scope-Punkte

- Kein vollwertiger Ersatz für einen beliebigen produktiven OData-Server.
- Keine Garantie auf fachlich vollständige Antworten aus unvollständigen Aufzeichnungen.
- Keine automatische Ausführung unbekannter Geschäftslogik, Actions oder Functions im ersten Abnahmeumfang; ausgenommen sind die Funktionsimporte, die `LH-FA-17` Zusage b nennt.
- Keine vollständige OData-V2-Unterstützung; zugesagt ist allein der Umfang von `LH-FA-17` (Zusagen a bis l), was dort unter Out-of-Scope steht, bleibt außerhalb.
- Keine verteilte Hochverfügbarkeits- oder Multi-Node-Architektur.
- Keine grafische Administrationsoberfläche im ersten Abnahmeumfang.
- Kein impliziter schreibender Fallback auf reale Backend-Systeme.
- Kein verpflichtender Cloud-Dienst oder externes Datenbanksystem.
- Kein transparentes Mitschneiden verschlüsselten Verkehrs ohne explizite Proxy-Konfiguration des Clients.

## 6. Glossar

| Begriff | Bedeutung im Lastenheft |
|---|---|
| OData | Standardisiertes Protokoll für datenorientierte HTTP-Schnittstellen |
| Upstream | Echter OData-Dienst, an den Requests im Record-Modus weitergeleitet werden |
| Recording | Persistierte Folge beobachteter HTTP-Request-/Response-Austausche |
| Session | Identifizierbare Gruppe zusammengehöriger Recordings |
| Replay | Auslieferung zuvor aufgezeichneter Antworten ohne echten Backend-Aufruf |
| Mockserver | Lokal antwortender Dienst, der OData-Abfragen auf eigenem Datenzustand ausführt |
| EntitySet | Über den OData-Service adressierbare Menge von Entitäten eines Typs |
| Metadata | Maschinenlesbare Beschreibung von Entitäten, Schlüsseln, Typen und Beziehungen |
| Workspace | Isolierter Testkontext mit eigenem veränderbarem Zustand und Replay-Position |
| Snapshot | Wiederherstellbarer konsistenter Stand eines Workspace |
| Matching | Zuordnung einer eingehenden Anfrage zu einem aufgezeichneten Austausch |
| Replay-Miss | Kein passender aufgezeichneter Austausch vorhanden |
| Coverage | Aussage darüber, ob ein lokaler Datenbestand vollständig, teilweise oder unbekannt erfasst ist |
| Strict Coverage | Betriebsweise, die nicht sicher beantwortbare Abfragen auf unvollständigem Datenbestand abweist |
| ETag | Versionskennzeichen für bedingte HTTP-Zugriffe |
| Changeset | Gruppe zusammengehöriger Änderungen innerhalb eines OData-Batchs |

## 7. Historie

Ab Status `Accepted` sind inhaltliche Änderungen nur über einen dokumentierten Change Request zulässig.
Der Versionssprung und der externe Änderungsverweis werden dann hier eingetragen.
Vor `Accepted` sind Änderungen am Entwurf ohne Change Request möglich.
Tatsachenberichtigungen ohne Anforderungsänderung sind ausdrücklich als solche zu kennzeichnen.

| Version | Datum | Änderung | Verweis |
|---|---|---|---|
| 0.1.0 | 2026-10-17 | Initialer Entwurf auf Basis der Kursvorlage | — |
| 0.2.0 | 2026-10-17 | Mock-Import, Coverage und Replay präzisiert | — |
| 0.3.0 | 2026-10-17 | Session-Isolation, partielle Entities und sichere Capture-Pfade | — |
| 0.4.0 | 2026-10-17 | Neutrales d-migrate-Schema eingeführt | — |
| 0.5.0 | 2026-10-17 | Integritätsanforderungen an die Persistenz, Freigabekriterien | — |
| 0.6.0 | 2026-10-18 | Entwurf vor Accepted: Tatsachenberichtigung der Historie (technische Lösungsdetails gehören in die Spezifikation); keine Änderung des Anforderungsumfangs | — |
| 0.7.0 | 2026-10-18 | Entwurf vor Accepted: `LH-QA-01` auf Antworten aus lokalem Speicher begrenzt, Upstream-abhängige Betriebsarten ausgenommen; Zielwert und Freigabe durch den Owner unverändert offen | — |
| 0.8.0 | 2026-11-27 | Entwurf vor Accepted: Zielwert p95 ≤ 100 ms von `LH-QA-01` durch den fachlichen Owner bestätigt; Wert und Messmethode unverändert, Status bleibt `Draft` | — |
| 0.9.0 | 2026-11-27 | Entwurf vor Accepted: Messmethode von `LH-QA-06`: ohne CI gilt ein Lauf über `make` als Ersatz für den CI-Test (Entscheidung des fachlichen Owners); Anforderung und übrige Messmethode unverändert, Status bleibt `Draft` | — |
| 0.10.0 | 2026-11-27 | Entwurf vor Accepted, Entscheidungen des fachlichen Owners, Status bleibt `Draft`: `LH-FA-14` (Negative): bei nicht angehängtem Austausch ist `incomplete` an der Session die Markierung; `LH-FA-02` (Happy Path): „abrufbar“ ist über Wiedergabe und Angaben der Verwaltungsschnittstelle erfüllt; `LH-RB-03` (Nachweis): reproduzierbar heißt byte-gleiches Programm aus zwei Bauten, die Image-Kennung darf abweichen; Messaufbau von `LH-QA-01`, 100 Testläufe (`LH-QA-02`) und 20 Workspaces (`LH-QA-03`) als bestätigt geführt, Werte unverändert; `LH-QA-01` bis `LH-QA-07` und `LH-RB-01` bis `LH-RB-04` als **Muss** gekennzeichnet | — |
| 0.11.0 | 2026-11-29 | Entwurf vor Accepted, Entscheidung des fachlichen Owners: Messmethode von `LH-QA-06`: der Satz, der einen Lauf über `make` als Ersatz für den CI-Test anerkennt, ist gestrichen, da die CI besteht; die Anforderung ist damit verschärft, die übrige Messmethode unverändert, Status bleibt `Draft` | — |
| 0.12.0 | 2026-11-30 | Entwurf vor Accepted, Entscheidung des fachlichen Owners: `LH-FA-14` (Out-of-Scope) zählt die Stellen auf, an denen ein Geheimnis im Klartext bleiben darf (Pfad und Schlüssel, `$filter`, Freitext, nicht genannte Namen, kodierte Adresse in einer Adresse, Adresse als Name eines Body-Felds, ungewöhnlich geformte oder überlange Benutzerangabe); `LH-QA-04` nimmt diese Stellen für persistente Recordings aus, die Zusagen zu regulären Logs und zum Zugriffsschutz der Verwaltungsschnittstellen bleiben; beide Anforderungen sind damit enger als zuvor, Status bleibt `Draft` | — |
| 0.13.0 | 2026-11-30 | Entwurf vor Accepted, weitere Entscheidung des fachlichen Owners: die Aufzählung unter Out-of-Scope von `LH-FA-14` nennt zusätzlich `$search` und `$apply`, Aliasnamen aus Abfragen, JSON Patch und Name-Wert-Paare, als Text verpackte Inhalte, das Metadatendokument und `$value` hinter einem Schlüssel als Pfadteil; die Anforderungen `LH-FA-14` und `LH-QA-04` sind damit enger als zuvor, Status bleibt `Draft` | — |
| 0.14.0 | 2026-11-30 | Entwurf vor Accepted, weitere Entscheidung des fachlichen Owners: die Aufzählung unter Out-of-Scope von `LH-FA-14` nennt zusätzlich die Inhalte unter einem Feldnamen mit vorangestelltem Namensraum in der Adresse, die Antwort eines zeitversetzt abgeholten `$batch` und Schreibweisen einer Adresse, die erst der Zieldienst als `$batch` oder als Namen eines Geheimnisses deutet; in den beiden Batch-Fällen einschließlich der Anmelde-Kopfzeilen und Sitzungs-Cookies der Teile; die Anforderungen `LH-FA-14` und `LH-QA-04` sind damit enger als zuvor, der Wortlaut von `LH-QA-04` ist unverändert, Status bleibt `Draft` | — |
| 0.15.0 | 2026-11-30 | Entwurf vor Accepted, weitere Entscheidung des fachlichen Owners: die Aufzählung unter Out-of-Scope von `LH-FA-14` nennt zusätzlich `null` und Wahrheitswerte unter einem genannten Namen, das Fragment einer Adresse ohne Name mit `=`, selbst eingestellte Parameternamen mit `?`, `"`, `<` oder `>`, Namen, die sich allein in der Groß- und Kleinschreibung außerhalb von ASCII unterscheiden, und Adressen mit kodierten Trennzeichen; die Anforderungen `LH-FA-14` und `LH-QA-04` sind damit enger als zuvor, der Wortlaut von `LH-QA-04` ist unverändert, Status bleibt `Draft` | — |
| 0.16.0 | 2026-11-30 | Entwurf vor Accepted, weitere Entscheidung des fachlichen Owners: die Aufzählung unter Out-of-Scope von `LH-FA-14` nennt zusätzlich den Rest eines Werts hinter unkodierten Leerzeichen und Sonderzeichen in `Link`, `Refresh` und Adressen in Body-Inhalten, Benutzerangaben hinter `\\` oder nur einem `/`, Namen hinter `??` in der Abfrage, unkodierte Adressen in nicht genannten Abfrageparametern einschließlich der vom Client selbst zurückgesendeten, Leerraum im Namen eines Parameters in Kopfzeilen und Kopfzeilen ohne Doppelpunkt; die Anforderungen `LH-FA-14` und `LH-QA-04` sind damit enger als zuvor, der Wortlaut von `LH-QA-04` ist unverändert, Status bleibt `Draft` | — |
| 0.17.0 | 2026-11-30 | Entwurf vor Accepted, weitere Entscheidungen des fachlichen Owners: die Aufzählung unter Out-of-Scope von `LH-FA-14` nennt zusätzlich Leerraum, auch kodiert, im Namen eines Abfrageparameters einer Adresse in Body-Inhalten und im reinen Wert, `%20` oder `+` in einem Namen in der Abfrage einer Anfrage und weitere Formen des Fragments mit zusätzlichem `/`, `!` oder Pfad vor dem Namen; die Anforderungen `LH-FA-14` und `LH-QA-04` sind damit enger als zuvor, der Wortlaut von `LH-QA-04` ist unverändert. `LH-FA-18` (Import-Autorisierung) sagt, dass „nicht autorisiert“ „ohne gültiges Token“ heißt und Rollen nicht verlangt werden. Status bleibt `Draft` | — |
| 0.18.0 | 2026-12-01 | Entwurf vor Accepted, weitere Entscheidung des fachlichen Owners: die Aufzählung unter Out-of-Scope von `LH-FA-14` nennt zusätzlich `%20` oder `+` im Namen eines Abfrageparameters in einer Adresse in Kopfzeilen, gepackte Inhalte und Chunk-Rahmen ohne passende Kopfzeile und Adressen im reinen Wert (`$value`) in UTF-16, UTF-32 oder UTF-7 ohne zutreffende Angabe; die Formen des Fragments sind statt einzeln als Klasse genannt (genannter Name nicht unmittelbar hinter den aufgezählten Zeichen). Die Anforderungen `LH-FA-14` und `LH-QA-04` sind damit enger als zuvor, der Wortlaut von `LH-QA-04` ist unverändert, Status bleibt `Draft` | — |
| 1.0.0 | 2026-12-02 | Status `Accepted`, Entscheidung des fachlichen Owners am Beleg-Stand zur Erstabnahme (je abnahmebindender Anforderung Beleg und Grenze; Lasttest `abnahme` nach `LH-QA-01.a` auf `951b1798` bestanden; `make gates` in der CI grün). Anforderungen unverändert gegenüber 0.18.0; ab hier gilt die Change-Request-Regel dieses Abschnitts | Entscheidung des fachlichen Owners, 2026-12-02 |
| 1.1.0 | 2026-12-03 | Change Request nach `Accepted`, Entscheidung des fachlichen Owners: `LH-FA-17` (OData V2) wird von Kann zu **Muss**, der Wortlaut „optional“ entfällt; der Umfang ist mit den Zusagen a bis h (Hybrid, Funktionsimporte, SAP-Erweiterungen, Blättern, Optionen ohne `$`, Datumswerte mit Versatz, `$expand`, Schreiben im Mock) und je einem Akzeptanzkriterium zu Happy Path, Boundary und Negative bestimmt; `LH-FA-18` und `LH-RB-01` nennen V2, die Einleitung, die Erstabnahme-Regel und die globalen Out-of-Scope-Punkte sind angepasst. Der Anforderungsumfang ist damit größer als zuvor; Status bleibt `Accepted`; die Abnahme von `LH-FA-17` steht aus | Entscheidung des Owners (User), 2026-12-03: „§OData V2 ‚soll optional als …‘ jetzt nicht mehr optional -- jetzt ein Muss“; zum Umfang: „hybrid mit V2, Ausführung von Funktionsimporten, SAP-Erweiterungen, paging=cursor/snapshot (W7), Optionen ohne $ (W5), Datumsversatz (W3), $expand-Aufnahme (W8) und der volle Umfang beim Schreiben. ja, sonst können wir damit nicht viel anfangen“ |
| 1.2.0 | 2026-12-03 | Change Request nach `Accepted`, Entscheidung des fachlichen Owners: `LH-FA-17` wird um die Zusagen i bis l ergänzt (Operator `in`, Aufruf-Journal, Token-Endpunkt mit Bearer-Prüfung, Fehlerinjektion) und an den Bedarf des ersten Verbrauchers (open-iam, SAP SuccessFactors als Quelle und Ziel) angepasst: Zusage c nennt `$metadata` als `application/atom+xml` samt Teilmenge und `Entity('<Name>')`, d den Kopf `X-SF-Paging` und `customPageSize`, e Zeitscheiben mit `fromDate` und `toDate`, h die Antwort des Upsert je Satz, `X-HTTP-METHOD: MERGE` und das Sichtbarkeitsfenster. Die Zusagen a bis h bleiben; der Anforderungsumfang ist größer als zuvor; Status bleibt `Accepted`; die Abnahme von `LH-FA-17` steht aus. Die Version 1.2.0 trägt diesen Change Request; der Change Request zu `LH-FA-19` (noch ohne Freigabe) folgt als 1.3.0 | Entscheidung des Owners (User), 2026-12-03, mit der Bestätigung der Zusagen a bis h („alles ... sonst können wir damit nicht viel anfangen“); der Bedarf stammt aus den Anforderungen SPEC-505 bis SPEC-508 und dem Beschluss 0066 des Repos open-iam |
