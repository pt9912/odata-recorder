# `SPEC-118` Nr. 3 sagt „ohne Ausgabe“, der Code liest vorher einmal

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Die Zelle `Metadata=false` und fremde Wurzel der Zusatztabelle in §6 von [slice-metadata-xml-typen](../../../done/slice-metadata-xml-typen.md) nennt „`src` ungelesen (Nr. 3)“; `SPEC-118` Nr. 3 sagt für das Ergebnis `typ` allein „ohne Ausgabe“, und Nr. 2 (leere Eingabe vor dem Typ) verlangt einen Read vor dem Urteil über den Typ. Der Code liest genau einen Read und schreibt nichts, `TestEdmxTypen` (Zeile X2 des Plans) prüft „ohne Ausgabe, höchstens ein Read“ (Review `2026-12-02-slice-metadata-xml-typen-review` F-6, INFO; Verifikation ebenda: kein Verhalten hängt daran). Der Slice nennt die Lücke in §7 als benannte Spec-Lücke (`LH-QA-04`, `AGENTS.md` §3.16). Früher Nr. 59 der Liste offener Entscheidungen.
