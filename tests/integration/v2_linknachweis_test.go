package integration_test

import (
	"context"
	"encoding/json"
	"io"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/adapters/driven/blobs"
	"github.com/pt9912/odata-recorder/src/adapters/driven/sqlite"
)

const v2Linkmetadaten = `<?xml version="1.0" encoding="utf-8"?>
<edmx:Edmx Version="1.0" xmlns:edmx="http://schemas.microsoft.com/ado/2007/06/edmx">
<edmx:DataServices m:DataServiceVersion="2.0" xmlns:m="http://schemas.microsoft.com/ado/2007/08/dataservices/metadata">
<Schema Namespace="Ref" xmlns="http://schemas.microsoft.com/ado/2008/09/edm">
  <EntityType Name="Source">
    <Key><PropertyRef Name="Id"/></Key>
    <Property Name="Id" Type="Edm.Int32" Nullable="false"/>
    <Property Name="Name" Type="Edm.String"/>
    <NavigationProperty Name="Legacy" Relationship="Ref.RefLegacy" FromRole="F" ToRole="G"/>
    <NavigationProperty Name="Offsets" Relationship="Ref.RefOffset" FromRole="F" ToRole="G"/>
  </EntityType>
  <EntityType Name="Legacy">
    <Key><PropertyRef Name="Id"/></Key>
    <Property Name="Id" Type="Edm.DateTime" Nullable="false"/>
  </EntityType>
  <EntityType Name="Offset">
    <Key><PropertyRef Name="Id"/></Key>
    <Property Name="Id" Type="Edm.DateTimeOffset" Nullable="false"/>
  </EntityType>
  <Association Name="RefLegacy"><End Type="Ref.Source" Role="F" Multiplicity="*"/><End Type="Ref.Legacy" Role="G" Multiplicity="0..1"/></Association>
  <Association Name="RefOffset"><End Type="Ref.Source" Role="F" Multiplicity="*"/><End Type="Ref.Offset" Role="G" Multiplicity="*"/></Association>
  <EntityContainer Name="Container">
    <EntitySet Name="Sources" EntityType="Ref.Source"/>
    <EntitySet Name="Legacies" EntityType="Ref.Legacy"/>
    <EntitySet Name="Offsets" EntityType="Ref.Offset"/>
    <AssociationSet Name="ASL" Association="Ref.RefLegacy"><End Role="F" EntitySet="Sources"/><End Role="G" EntitySet="Legacies"/></AssociationSet>
    <AssociationSet Name="ASO" Association="Ref.RefOffset"><End Role="F" EntitySet="Sources"/><End Role="G" EntitySet="Offsets"/></AssociationSet>
  </EntityContainer>
</Schema></edmx:DataServices></edmx:Edmx>`

// P9/I10: der echte V2-Leser bildet beide Zeit-Schlüsselfamilien in gewöhnlichen
// Antworten und Linkseiten ab. Nur die gewöhnlichen Payloads materialisieren im Workspace.
func TestV2LinknachweisRundlauf(t *testing.T) {
	const datum = "2020-01-02T03:04:05Z"
	const versatz = "2024-01-02T01:04:05.123456789123Z"
	const sources = `{"d":{"results":[{"Id":1,"Name":"Normal"},{"Id":2,"Name":"Zwei"},{"Id":3,"Name":"Drei"}]}}`
	const legacy = `{"d":{"results":[{"Id":"/Date(1577934245000)/"}]}}`
	const offsets = `{"d":{"results":[{"Id":"2024-01-02T03:04:05.123456789123+02:00"}]}}`
	const expand = `{"d":{"results":[{"Id":1,"Name":"eingebettet","Legacy":{"Id":"/Date(1577934245000)/"},"Offsets":{"results":[{"Id":"2024-01-01T22:04:05.123456789123-03:00"}]}},{"Id":2,"Legacy":null,"Offsets":{"results":[]}},{"Id":3,"Offsets":{"results":[{"Id":"2024-01-01T22:04:04.123456789123-03:00"}]}}]}}`
	aufnahmen := []v2Austausch{
		{"Metadaten", "/odata/$metadata", "application/xml", v2TypXML, v2Linkmetadaten},
		{"Quellen", "/odata/Sources", acceptJSON, v2TypJSON, sources},
		{"Zeit", "/odata/Legacies", acceptJSON, v2TypJSON, legacy},
		{"Versatz", "/odata/Offsets", acceptJSON, v2TypJSON, offsets},
		{"Linkspur", "/odata/Sources?$expand=Legacy,Offsets", acceptJSON, v2TypJSON, expand},
	}
	ref := neuerV2DienstMit(t, func(pfad, query string, _ bool) (string, string, bool) {
		if query != "" {
			pfad += "?" + query
		}
		for _, a := range aufnahmen {
			if pfad == a.pfad {
				return a.typ, a.body, true
			}
		}
		return "", "", false
	})
	w := v2AufbauVon(t, ref, aufnahmen, v2HashVon(v2Linkmetadaten))
	ctx := context.Background()
	for i, a := range aufnahmen {
		if w.aufgenommen[i].status != 200 || string(w.aufgenommen[i].body) != a.body {
			t.Errorf("Aufnahme %s: %d %s", a.nr, w.aufgenommen[i].status, w.aufgenommen[i].body)
		}
	}
	if ref.requests.Load() != int64(len(aufnahmen)) {
		t.Errorf("Upstream-Anfragen: %d", ref.requests.Load())
	}
	db, err := sqlite.Open(ctx, filepath.Join(w.dir, "odata-recorder.db"), sqlite.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	snap, err := db.Snapshots().Get(ctx, w.ws.BaselineSnapshotID)
	if err != nil {
		t.Fatal(err)
	}
	store, err := blobs.New(filepath.Join(w.dir, "blobs"))
	if err != nil {
		t.Fatal(err)
	}
	strom, err := store.Open(ctx, snap.StateBlob)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(strom)
	_ = strom.Close()
	if err != nil || v2HashVon(string(raw)) != snap.StateHash || snap.StateHash != snap.StateBlob {
		t.Fatalf("publizierter Blob: %v, %v", snap, err)
	}
	exs, err := db.Recording().ListBySession(ctx, w.sessionID)
	if err != nil || len(exs) != len(aufnahmen) {
		t.Fatalf("Exchanges: %v %v", exs, err)
	}
	seite := exs[4]
	beleg := []map[string]any{{"session_id": w.sessionID, "exchange_id": seite.ID, "sequence_no": seite.SequenceNo}}
	soll := func(src, nav, set, status string, keys ...string) map[string]any {
		return map[string]any{"navigation": nav, "source_entity_set": "Sources", "source_typed_key": src, "target_entity_set": set,
			"status": status, "target_typed_keys": append([]string{}, keys...), "provenance": beleg}
	}
	want, err := json.Marshal([]map[string]any{
		soll("1", "Legacy", "Legacies", "complete", datum),
		soll("1", "Offsets", "Offsets", "complete", versatz),
		soll("2", "Legacy", "Legacies", "complete"),
		soll("2", "Offsets", "Offsets", "complete"),
		soll("3", "Offsets", "Offsets", "partial"),
	})
	var m map[string]json.RawMessage
	if err != nil || json.Unmarshal(raw, &m) != nil || string(m["link_evidence"]) != string(want) {
		t.Errorf("Linknachweis: %s, erwartet %s (%v)", m["link_evidence"], want, err)
	}
	es, err := db.Entities().List(ctx, w.ws.ID)
	if err != nil || len(es) != 5 {
		t.Fatalf("Workspace-Entities: %v %v", es, err)
	}
	for _, e := range es {
		if strings.Contains(e.Payload, "eingebettet") || strings.Contains(e.Payload, `"Offsets"`) || strings.Contains(e.Payload, `"Legacy"`) {
			t.Errorf("eingebettete Daten im Workspace: %s", e.Payload)
		}
		if e.EntitySet == "Sources" && e.EntityKey == "1" && !strings.Contains(e.Payload, `"Name":"Normal"`) {
			t.Errorf("gewöhnlicher Payload fehlt: %s", e.Payload)
		}
	}
	r := w.liesReport()
	coverage := map[string]string{}
	for _, c := range r.Coverage {
		coverage[c.EntitySet] = c.Status
	}
	if !reflect.DeepEqual(coverage, map[string]string{"Sources": "complete", "Legacies": "complete", "Offsets": "complete"}) ||
		r.Report.Exchanges.Read != 4 || len(r.Report.Exchanges.Skipped) != 1 || r.Report.Exchanges.Skipped[0].Reason != "query" || r.Report.Exchanges.Skipped[0].Count != 1 {
		t.Errorf("gewöhnlicher Report: %s", w.report)
	}
}
