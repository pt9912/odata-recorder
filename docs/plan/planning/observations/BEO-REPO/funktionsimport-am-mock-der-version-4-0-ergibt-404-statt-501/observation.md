# Ein Funktionsimport am Mock der Version `4.0` mit Parametern oder ohne Klammer ergibt `404` statt `501`

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

An Spezifikation und Code gelesen, nicht gemessen: `/Name()` ist schon `501` (`ODR-E6001`, `SPEC-161` Nr. 4); ein Funktionsimport, der mit Parametern in der Klammer oder ohne Klammer aufgerufen wird, ergibt `404` `ODR-E6008`, obwohl `LH-RB-01.a` für alles außerhalb des Umfangs `501` sagt (`LH-QA-05`). [slice-v2-funktionsimport](../../../done/slice-v2-funktionsimport.md) lässt `4.0`, wie es ist (dort §3 N1, §6). Früher Nr. 54 der Liste offener Entscheidungen.
