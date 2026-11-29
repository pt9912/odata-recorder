# Eine Suche im Quelltext erkennt einen Bezug allein am üblichen Importnamen

**Sub-Area:** `*` (gesamtes Repo, Kürzel `REPO`)

Ein Test liest Quellen und sucht eine Form wie `testing.Short` am Namen des Pakets, nicht am Importpfad. Ein anderer Importname oder ein Punkt-Import bringt dieselbe Wirkung in die Datei, und der Test bleibt grün. Der Vertrag nennt die Formen des Imports nicht, deshalb entscheidet sie niemand vor dem Code.
