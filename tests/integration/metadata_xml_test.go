package integration_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
	"github.com/pt9912/odata-recorder/src/hexagon/ports/inbound"
)

// TestMetadataXMLTypRundlauf (X13, LH-FA-06, LH-FA-17, LH-FA-18, SPEC-118 Nr. 3, SPEC-127 Nr. 7 a, SPEC-175 Nr. 4 b, SPEC-198
// Nr. 4): ein Dienst der Version 4.0 liefert `$metadata` als text/xml, einer der Version 2.0 als application/atom+xml; beide
// werden aufgezeichnet (Session complete), importiert und im Modus mock byte-gleich mit dem Medientyp ihrer Version ausgeliefert. Der Upstream ist beim Mock beendet.
func TestMetadataXMLTypRundlauf(t *testing.T) {
	for _, f := range []struct {
		name, typ, soll, dok string
		extra                []string
	}{
		{"4.0 als text/xml", "text/xml", "application/xml", linkCSDL, nil},
		{"2.0 als application/atom+xml", "application/atom+xml;charset=utf-8", "application/atom+xml", v2Metadaten, []string{v2Version, "PUBLIC_BASE_URL=" + v2Basis}},
	} {
		t.Run(f.name, func(t *testing.T) { metaXMLRundlauf(t, f.typ, f.soll, f.dok, f.extra) })
	}
}

func metaXMLRundlauf(t *testing.T, typ, soll, dok string, extra []string) {
	ctx := context.Background()
	upstream := rohUpstream(t, func(string) string { return rohAntwort(typ, dok) })
	dir := t.TempDir()
	rec := hochgefahren(ctx, t, konfig(t, "record", dir, upstream+"/odata", extra...))
	w := neuerClient(t, rec.Adresse()).hole(anfrage{"/odata/$metadata", acceptXML}, nil)
	if w.status != 200 || string(w.body) != dok || w.header.Get("Content-Type") != typ {
		t.Fatalf("Aufnahme: %d %q", w.status, w.header.Get("Content-Type"))
	}
	sitzung := ersteSitzung(ctx, t, rec)
	if beendet, err := rec.Sessions().Beenden(ctx, sitzung); err != nil || beendet.Status != model.SessionComplete {
		t.Fatalf("Beenden: %+v, %v", beendet, err)
	}
	hash := sha256.Sum256([]byte(dok))
	erg, err := rec.Import().Import(ctx, inbound.ImportAnfrage{
		ImportID: "meta-xml", ServiceID: serviceID, SourceSessionIDs: []string{sitzung}, MetadataHash: "sha256:" + hex.EncodeToString(hash[:]),
	})
	if err != nil || !erg.Neu {
		t.Fatalf("Import: %+v, %v", erg, err)
	}
	ws, err := rec.Workspaces().Create(ctx, erg.Import.BaselineSnapshotID, "")
	if err != nil {
		t.Fatalf("Workspace: %v", err)
	}
	if err := rec.Herunterfahren(ctx); err != nil {
		t.Fatalf("Herunterfahren(record): %v", err)
	}
	mock := hochgefahren(ctx, t, konfig(t, "mock", dir, "", extra...))
	m := neuerClient(t, mock.Adresse()).hole(anfrage{"/odata/$metadata", acceptXML}, map[string]string{"X-Recorder-Workspace": ws.ID})
	if m.status != 200 || string(m.body) != dok || m.header.Get("Content-Type") != soll {
		t.Errorf("Mock: %d %q, Body gleich %v", m.status, m.header.Get("Content-Type"), string(m.body) == dok)
	}
}
