package model_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/pt9912/odata-recorder/src/hexagon/model"
)

// Die Tests dieser Datei fangen die Regeln aus dem Pfad (SPEC-118 Nr. 3 `$batch` und Nr. 12, LH-FA-14). Erwartungen und Orakel entstehen hier, ohne Code der
// Redaction. Ein Name in Escape-Schreibweise steht aus Bytewerten da.

const pfadMarker = `"[REDACTED]"`

// escAt ist das Zeichen `@` in der Escape-Schreibweise eines JSON-Strings: Backslash, u, 0040.
func escAt() string { return string([]byte{0x5c, 0x75, 0x30, 0x30, 0x34, 0x30}) }

func pfadEin(pfad string, ct ...string) model.BodyEingang {
	if len(ct) == 0 {
		ct = []string{"application/json"}
	}
	return model.BodyEingang{ContentType: ct, Pfad: pfad}
}

func pfadRegeln(t *testing.T) model.BodyRegeln {
	t.Helper()
	r := bodyRegeln(t)
	r.Pfade = append(r.Pfade, pfadeAus(t, "$..canary_eigen")...)
	return r
}

func pfadLauf(t *testing.T, pfad, body string) ergebnis {
	t.Helper()
	return redigiere(t, einmal(body), pfadEin(pfad), pfadRegeln(t))
}

// pfadSoll vergleicht Ausgabe, Status und Grund; grund "" heißt: kein Fehler.
func pfadSoll(t *testing.T, was string, g ergebnis, aus string, st model.RedactionStatus, grund model.UnsicherGrund) {
	t.Helper()
	if g.aus != aus || g.status != st || grundVon(g.err) != grund || (grund == "") != (g.err == nil) {
		t.Errorf("%s: Ausgabe %q, %s, Grund %q (%v); erwartet %q, %s, %q", was, g.aus, g.status, grundVon(g.err), g.err, aus, st, grund)
	}
}

// batchSegmente sind die Schreibweisen eines Segments, die treffen, und die, die nicht treffen (SPEC-118 Nr. 3 und 14): ein Teil des bis zu zweimal
// dekodierten Segments, dessen Vergleichsform ohne Beachtung der ASCII-Schreibweise `$batch` ist.
func batchSegmente() (treffer, kein []string) {
	return []string{"$batch", "$BATCH", "$Batch", "$batcH", "%24batch", "%24BATCH", "$bat%63h", "%24%62%61%74%63%68",
			"%2524batch", "$batch()", "$batch(1)", "$batch;jsessionid=1", "$batch%2F", "x%2F$batch", "a%2F$batch", "x%252F$batch", "$batch%20",
			"$batch.", "$batch%00", `x\$batch`, "x%5C$batch", "x''%2F$batch"},
		[]string{"batch", "$batchx", "x$batch", "$batc", "$batch%zz", "$ba tch", "", "%252524batch", "%20$batch", "$batch.x", "$batch,",
			"Products('x%2F$batch')", "'%2F$batch", "F('%2F$batch%2F')"}
}

// batchStellen setzt ein Segment an jede Stelle eines Pfades.
func batchStellen(s string) []string {
	return []string{"/" + s, "/" + s + "/", "/svc/" + s, "/" + s + "/x", "/a/b/" + s, "/a/" + s + "/b", "//" + s, s, "/a//" + s + "//b"}
}

func batchTypen() []string {
	return []string{"application/json", "application/json; charset=utf-8", "application/json;odata.metadata=full", "APPLICATION/JSON", " application/json ",
		"application/x+json", "application/vnd.ms.batch+json;x=y"}
}

// TestRedigiereBodyBatchJSON (I1, I16): JSON auf einem Pfad mit einem Teil `$batch` ist `typ` ohne Ausgabe, gleich ob der Body gültig ist; andere Pfade
// lassen die JSON-Redaction, wie sie ist.
func TestRedigiereBodyBatchJSON(t *testing.T) {
	treffer, kein := batchSegmente()
	bodies := []string{`{"requests":[]}`, `{"password":"S3CR3T"}`, `{"kaputt`, `x`, " ", `1`, `{"password":1}`}
	n := 0
	for _, s := range treffer {
		for _, pfad := range batchStellen(s) {
			for _, ct := range batchTypen() {
				for _, body := range bodies {
					n++
					pfadSoll(t, pfad+" "+ct+" "+body, redigiere(t, einmal(body), pfadEin(pfad, ct), pfadRegeln(t)), "", model.RedactionUnsafe, model.GrundTyp)
				}
			}
		}
	}
	if soll := 22 * 9 * 7 * 7; n != soll {
		t.Errorf("%d Treffer-Fälle, erwartet %d", n, soll)
	}
	n = 0
	for _, s := range kein {
		for _, pfad := range batchStellen(s) {
			for _, ct := range batchTypen() {
				n++
				pfadSoll(t, pfad+" "+ct, redigiere(t, einmal(`{"b":"S","password":"S3CR3T"}`), pfadEin(pfad, ct), pfadRegeln(t)),
					`{"b":"S","password":"[REDACTED]"}`, model.RedactionApplied, "")
			}
		}
	}
	if soll := 14 * 9 * 7; n != soll {
		t.Errorf("%d Fälle ohne Treffer, erwartet %d", n, soll)
	}
	// `$batch` zusammen mit einem Geheimnis-Segment bleibt `typ`; ein leerer Pfad trägt keine Regel.
	for _, pfad := range []string{"/$batch/password", "/E/password/$batch", "/E/$batch/secret"} {
		pfadSoll(t, pfad, pfadLauf(t, pfad, `{"v":"S"}`), "", model.RedactionUnsafe, model.GrundTyp)
	}
	pfadSoll(t, "leerer Pfad", pfadLauf(t, "", `{"v":"S"}`), `{"v":"S"}`, model.RedactionNone, "")
	// Ohne Content-Type bleibt es `typ` wie bei jedem anderen Pfad.
	pfadSoll(t, "ohne Typ", redigiere(t, einmal(`{}`), model.BodyEingang{Pfad: "/$batch"}, pfadRegeln(t)), "", model.RedactionUnsafe, model.GrundTyp)
}

// TestRedigiereBodyBatchLeerUndMultipart (I2): die leere Eingabe auf `$batch` bleibt `none` bei jedem Typ, `multipart/mixed` bleibt `typ`.
func TestRedigiereBodyBatchLeerUndMultipart(t *testing.T) {
	typen := append(batchTypen(), "multipart/mixed; boundary=b", "text/plain", "application/xml", "")
	n := 0
	for _, pfad := range []string{"/$batch", "/svc/%24batch", "/Products"} {
		for _, ct := range typen {
			n++
			pfadSoll(t, "leer "+pfad+" "+ct, redigiere(t, einmal(""), pfadEin(pfad, ct), pfadRegeln(t)), "", model.RedactionNone, "")
		}
		pfadSoll(t, "multipart "+pfad, redigiere(t, einmal("--b\r\n"), pfadEin(pfad, "multipart/mixed; boundary=b"), pfadRegeln(t)), "", model.RedactionUnsafe, model.GrundTyp)
	}
	if soll := 3 * 11; n != soll {
		t.Errorf("%d Fälle mit leerer Eingabe, erwartet %d", n, soll)
	}
}

// Die Wirkung einer Segmentform (SPEC-118 Nr. 12 und 14).
const (
	segmentKein  = iota // kein Teil der Form trifft ein Muster
	segmentZweit        // die Form ist ein Teil und trifft ab der zweiten Stelle
	segmentImmer        // die Form trägt zwei Teile, der zweite trifft: auch an erster Stelle
)

// geheimnisSegmente sind die Segmentformen mit ihrer Wirkung (SPEC-118 Nr. 12 und 14): bis zu zweimal dekodiert (ein ungültiger Durchgang lässt den Text),
// an `/` und `\` außerhalb von Hochkommas geteilt, je Teil der Text vor dem ersten `(` oder `;` ohne Leer-, Steuerbytes und `.` am Ende, ohne Beachtung der
// ASCII-Schreibweise, mit den Ausgangswerten und dem eigenen Muster.
func geheimnisSegmente() map[string]int {
	formen := map[string]int{}
	for wirkung, liste := range [][]string{
		segmentKein: {"pass", "passwords", "xpassword", "(password)", "x(password)", "password%zz", "pass%77ord%", "$password", "%24password", "$value",
			"$count", "$metadata", "$secret", "password.x", "token", "apikey", "Users('password')", "%28password", "()", "NS.password", "%252570assword",
			"%20password", "Files('a%2Fpassword')", "Products('x%2F$batch')", "x%2Fpassword%25", "F('%2Fpassword%2F')"},
		segmentZweit: {"password", "passwd", "secret", "client_secret", "access_token", "refresh_token", "api_key", "canary_eigen", "PassWord", "SECRET",
			"pass%77ord", "%70assword", "%73ECRET", "password()", "password(1)", "password('x')", "password(Id=1)(2)", "password%28x", "p%61ssword(%FF)",
			"password(%zz)", "%2570assword", "password;v=1", "password ", "pass%2577ord", "password%20", "password.", "password%00", "password.;x",
			"%70assword(%25)"},
		segmentImmer: {"a%2Fpassword", "x%2Fpassword", "x%5Cpassword", `x\password`, "Users(1)%2Fpassword", "x%252Fpassword", "x''%2Fpassword"},
	} {
		for _, s := range liste {
			formen[s] = wirkung
		}
	}
	return formen
}

// geheimnisPfade setzt das Segment an jede Stelle; zweit sagt, ob es dort ab der zweiten nichtleeren Stelle steht.
func geheimnisPfade(s string) []struct {
	pfad  string
	zweit bool
} {
	return []struct {
		pfad  string
		zweit bool
	}{
		{"/" + s, false}, {"//" + s, false}, {"/" + s + "/", false}, {s, false}, {"/" + s + "/x", false}, {"/" + s + "/x/y", false},
		{"/E/" + s, true}, {"/E//" + s, true}, {"//E/" + s, true}, {"/E/" + s + "/", true}, {"E/" + s, true}, {"/E/x/" + s, true},
		{"/E/" + s + "/x", true}, {"/E(1)/a/b/" + s + "/c", true},
	}
}

// TestRedigiereBodyGeheimnisPfad (I3, I16): Segmentform × Stelle, beide Seiten der Position. Ein String unter einem Namen, den kein Muster nennt, wird genau
// auf einem Geheimnis-Pfad ersetzt.
func TestRedigiereBodyGeheimnisPfad(t *testing.T) {
	formen := geheimnisSegmente()
	n, treffer := 0, 0
	for s, wirkung := range formen {
		for _, p := range geheimnisPfade(s) {
			n++
			g := pfadLauf(t, p.pfad, `{"v":"S3CR3T"}`)
			if wirkung == segmentImmer || wirkung == segmentZweit && p.zweit {
				treffer++
				pfadSoll(t, p.pfad, g, `{"v":"[REDACTED]"}`, model.RedactionApplied, "")
				continue
			}
			pfadSoll(t, p.pfad, g, `{"v":"S3CR3T"}`, model.RedactionNone, "")
		}
	}
	if n != 62*14 || treffer != 29*8+7*14 {
		t.Errorf("%d Fälle mit %d Treffern, erwartet %d und %d", n, treffer, 62*14, 29*8+7*14)
	}
	// Ob ein Teil leer ist, entscheidet der Teil, nicht seine Vergleichsform; jedes Segment beginnt außerhalb der Hochkommas.
	pfadSoll(t, "/./password", pfadLauf(t, "/./password", `"S"`), pfadMarker, model.RedactionApplied, "")
	pfadSoll(t, "/;/password", pfadLauf(t, "/;/password", `"S"`), pfadMarker, model.RedactionApplied, "")
	pfadSoll(t, "/%2F/password", pfadLauf(t, "/%2F/password", `"S"`), `"S"`, model.RedactionNone, "")
	pfadSoll(t, "/it's/x%2Fpassword", pfadLauf(t, "/it's/x%2Fpassword", `"S"`), pfadMarker, model.RedactionApplied, "")
	pfadSoll(t, "/E/%2570assword", pfadLauf(t, "/E/%2570assword", `"S"`), pfadMarker, model.RedactionApplied, "")
	// Das erste Segment zählt auch dann nicht, wenn ein späteres dasselbe ist; ein späteres trifft.
	pfadSoll(t, "/secret/secret", pfadLauf(t, "/secret/secret", `"S"`), pfadMarker, model.RedactionApplied, "")
	pfadSoll(t, "/password(1)/Name", pfadLauf(t, "/password(1)/Name", `"S"`), `"S"`, model.RedactionNone, "")
	// Ein leerer Pfad und eine leere Mustermenge: keine Regel.
	pfadSoll(t, "leerer Pfad", pfadLauf(t, "", `"S"`), `"S"`, model.RedactionNone, "")
	pfadSoll(t, "Pfad /", pfadLauf(t, "/", `"S"`), `"S"`, model.RedactionNone, "")
	ohne := pfadRegeln(t)
	ohne.Pfade = nil
	pfadSoll(t, "keine Muster", redigiere(t, einmal(`{"password":"S"}`), pfadEin("/E/password"), ohne), `{"password":"S"}`, model.RedactionNone, "")
	// Die Muster der Konfiguration zählen wie die Ausgangswerte.
	nur := pfadRegeln(t)
	nur.Pfade = pfadeAus(t, "$..Eigen-Name")
	pfadSoll(t, "eigenes Muster", redigiere(t, einmal(`"S"`), pfadEin("/E/eigen-name"), nur), pfadMarker, model.RedactionApplied, "")
	pfadSoll(t, "Ausgangswert fehlt", redigiere(t, einmal(`"S"`), pfadEin("/E/password"), nur), `"S"`, model.RedactionNone, "")
}

// TestRedigiereBodyGeheimnisPfadStrings (I4): jeder Wert-String jeder Tiefe wird zum Marker; Namen, `null`, Wahrheitswerte und das Layout bleiben.
func TestRedigiereBodyGeheimnisPfadStrings(t *testing.T) {
	faelle := []struct{ name, ein, aus string }{
		{"Wurzel-String", `"S"`, `"[REDACTED]"`},
		{"leerer Wurzel-String", `""`, `"[REDACTED]"`},
		{"Mitglied der Wurzel", `{"value":"S"}`, `{"value":"[REDACTED]"}`},
		{"verschachtelt", `{"a":{"b":{"c":"S"}}}`, `{"a":{"b":{"c":"[REDACTED]"}}}`},
		{"Element", `["S","T"]`, `["[REDACTED]","[REDACTED]"]`},
		{"Element im Element", `[[["S"]]]`, `[[["[REDACTED]"]]]`},
		{"Element in value", `{"value":["S",["T"]]}`, `{"value":["[REDACTED]",["[REDACTED]"]]}`},
		{"Huelle d", `{"d":{"results":[{"Name":"S"}]}}`, `{"d":{"results":[{"Name":"[REDACTED]"}]}}`},
		{"Fehler-Body", `{"error":{"code":"c","message":{"lang":"de","value":"S"},"innererror":{"message":"T"}}}`,
			`{"error":{"code":"[REDACTED]","message":{"lang":"[REDACTED]","value":"[REDACTED]"},"innererror":{"message":"[REDACTED]"}}}`},
		{"komplexe Eigenschaft", `{"user":"u","alt":{"pw":"p"}}`, `{"user":"[REDACTED]","alt":{"pw":"[REDACTED]"}}`},
		{"Literale bleiben", `{"a":null,"b":true,"c":false,"d":[null,true,false]}`, `{"a":null,"b":true,"c":false,"d":[null,true,false]}`},
		{"Layout", " { \"a\" :\t[ \"S\" ,\r\n \"T\" ] } ", " { \"a\" :\t[ \"[REDACTED]\" ,\r\n \"[REDACTED]\" ] } "},
		{"Escapes im Wert", `{"a":"x\"y\\z\/"}`, `{"a":"[REDACTED]"}`},
		{"Mehrbyte im Wert", "{\"a\":\"\xC3\xA9\"}", `{"a":"[REDACTED]"}`},
	}
	for _, f := range faelle {
		st := model.RedactionApplied
		if f.ein == f.aus {
			st = model.RedactionNone
		}
		pfadSoll(t, f.name, pfadLauf(t, "/Users(1)/password", f.ein), f.aus, st, "")
		// Derselbe Body ohne Geheimnis-Pfad bleibt, wie er ist.
		pfadSoll(t, f.name+" ohne Geheimnis-Pfad", pfadLauf(t, "/Users(1)/Name", f.ein), f.ein, model.RedactionNone, "")
		for _, z := range zerlegungen(f.ein) {
			pfadSoll(t, f.name+" "+z.name, redigiere(t, z.leser(), pfadEin("/Users(1)/password"), pfadRegeln(t)), f.aus, st, "")
		}
	}
	// Ein ungültiger String im ersetzten Wert bleibt ein Verstoß.
	pfadSoll(t, "Syntax im ersetzten Wert", pfadLauf(t, "/E/secret", `["\x"]`), `[`, model.RedactionUnsafe, model.GrundSyntax)
	pfadSoll(t, "UTF-8 im ersetzten Wert", pfadLauf(t, "/E/secret", "[\"\xff\"]"), `[`, model.RedactionUnsafe, model.GrundUTF8)
}

// TestRedigiereBodyGeheimnisPfadZahl (I5): jede Zahl an jeder Stelle und Tiefe ist `nichtstring` am ersten Byte; die Namensregel gilt daneben.
func TestRedigiereBodyGeheimnisPfadZahl(t *testing.T) {
	zahlen := []string{"0", "1", "9", "-1", "-0", "1.5", "1e3", "01", "1.", "-"}
	stellen := []struct{ vor, nach string }{
		{"", ""}, {`{"value":`, "}"}, {`[`, "]"}, {`["s",`, "]"}, {`{"a":{"b":[`, "]}}"}, {`{"d":{"Id":`, "}}"},
		{`{"a":null,"b":`, `,"c":"s"}`}, {`{"password":null,"x":`, "}"},
	}
	n := 0
	for _, z := range zahlen {
		for _, s := range stellen {
			n++
			g := pfadLauf(t, "/E/password", s.vor+z+s.nach)
			if g.status != model.RedactionUnsafe || grundVon(g.err) != model.GrundNichtstring || g.aus != strings.ReplaceAll(s.vor, `"s"`, pfadMarker) {
				t.Errorf("%s%s%s: %q %s %v", s.vor, z, s.nach, g.aus, g.status, g.err)
			}
		}
	}
	if n != 10*8 {
		t.Errorf("%d Fälle, erwartet %d", n, 10*8)
	}
	// Die Namensregel bleibt neben der Pfadregel: Objekt, Array und Zahl unter einem gelisteten Namen sind nichtstring.
	for _, wert := range []string{`{"x":"y"}`, `["y"]`, `{}`, `[]`, `7`, `-7`} {
		pfadSoll(t, "gelisteter Name mit "+wert, pfadLauf(t, "/E/secret", `{"password":`+wert+`}`), `{"password":`, model.RedactionUnsafe, model.GrundNichtstring)
	}
	pfadSoll(t, "gelisteter Name mit Literal", pfadLauf(t, "/E/secret", `{"password":null,"secret":true}`), `{"password":null,"secret":true}`, model.RedactionNone, "")
	// Ohne Geheimnis-Pfad bleibt jede Zahl.
	pfadSoll(t, "ohne Geheimnis-Pfad", pfadLauf(t, "/password/E", `{"a":1,"b":[2]}`), `{"a":1,"b":[2]}`, model.RedactionNone, "")
}

// TestRedigiereBodyGeheimnisPfadAnnotation (I6): ein Mitglied, dessen dekodierter Name mit `@` beginnt, ist samt Teilbaum ausgenommen; vor und nach ihm gilt
// die Pfadregel, in ihm die Namensregel.
func TestRedigiereBodyGeheimnisPfadAnnotation(t *testing.T) {
	// Die Formen eines ausgenommenen Werts mit Zahl und String; keine darf sich ändern oder verwerfen.
	werte := []string{`"s"`, `7`, `null`, `{}`, `[]`, `{"a":"s","b":7}`, `["s",7]`, `[[{"a":[7,"s"]}]]`, `{"@x":{"y":7},"z":"s"}`}
	namen := []string{`"@a"`, `"@"`, `"@odata.context"`, `"@odata.nextLink.sehr.lang.und.laenger.als.jedes.muster"`, `"` + escAt() + `a"`}
	n := 0
	for _, name := range namen {
		for _, w := range werte {
			n++
			// Vor dem Teilbaum und nach ihm gilt die Pfadregel: ein String wird ersetzt, eine Zahl verwirft.
			ein := `{"vor":"s",` + name + `:` + w + `,"nach":"s"}`
			aus := `{"vor":` + pfadMarker + `,` + name + `:` + w + `,"nach":` + pfadMarker + `}`
			pfadSoll(t, ein, pfadLauf(t, "/E/password", ein), aus, model.RedactionApplied, "")
			pfadSoll(t, ein+" Zahl danach", pfadLauf(t, "/E/password", `{`+name+`:`+w+`,"nach":7}`),
				`{`+name+`:`+w+`,"nach":`, model.RedactionUnsafe, model.GrundNichtstring)
			pfadSoll(t, ein+" Zahl davor", pfadLauf(t, "/E/password", `{"vor":7,`+name+`:`+w+`}`), `{"vor":`, model.RedactionUnsafe, model.GrundNichtstring)
			// Im Array: das nächste Element des äußeren Arrays steht wieder unter der Pfadregel.
			pfadSoll(t, ein+" im Array", pfadLauf(t, "/E/password", `[{`+name+`:`+w+`},"s"]`), `[{`+name+`:`+w+`},`+pfadMarker+`]`, model.RedactionApplied, "")
		}
	}
	if n != 5*9 {
		t.Errorf("%d Fälle, erwartet %d", n, 5*9)
	}
	// Nur der Anfang zählt, und er gilt je Name neu: auch ein leerer Name nach einem `@`-Namen ist nicht ausgenommen.
	for _, name := range []string{`"a@"`, `"a@b"`, `" @a"`, `""`} {
		pfadSoll(t, "keine Ausnahme "+name, pfadLauf(t, "/E/password", `{`+name+`:"s"}`), `{`+name+`:`+pfadMarker+`}`, model.RedactionApplied, "")
		pfadSoll(t, "keine Ausnahme nach @ "+name, pfadLauf(t, "/E/password", `{"@a":"s",`+name+`:"s"}`), `{"@a":"s",`+name+`:`+pfadMarker+`}`, model.RedactionApplied, "")
	}
	// Die Namensregel gilt im ausgenommenen Teilbaum.
	pfadSoll(t, "Namensregel im Teilbaum", pfadLauf(t, "/E/password", `{"@a":{"password":"p","b":"s"},"c":"s"}`),
		`{"@a":{"password":`+pfadMarker+`,"b":"s"},"c":`+pfadMarker+`}`, model.RedactionApplied, "")
	pfadSoll(t, "Namensregel verwirft im Teilbaum", pfadLauf(t, "/E/password", `{"@a":{"password":1}}`), `{"@a":{"password":`, model.RedactionUnsafe, model.GrundNichtstring)
	// Ein zweites `@`-Mitglied nach dem ersten ist ebenfalls ausgenommen.
	pfadSoll(t, "zwei Annotationen", pfadLauf(t, "/E/password", `{"@a":{"x":1},"m":"s","@b":2,"n":"s"}`),
		`{"@a":{"x":1},"m":`+pfadMarker+`,"@b":2,"n":`+pfadMarker+`}`, model.RedactionApplied, "")
	// In jeder Zerlegung des Stroms, auch mit dem `@` als Escape über Read-Grenzen.
	ein := `{"` + escAt() + `a":{"b":1},"c":"s"}`
	for _, z := range zerlegungen(ein) {
		pfadSoll(t, z.name, redigiere(t, z.leser(), pfadEin("/E/password"), pfadRegeln(t)), `{"`+escAt()+`a":{"b":1},"c":`+pfadMarker+`}`, model.RedactionApplied, "")
	}
	// Ohne Muster-Länge: das längste Muster ist ein Zeichen, der Name beginnt mit `@` und ist länger.
	kurz := pfadRegeln(t)
	kurz.Pfade = pfadeAus(t, "$..s")
	pfadSoll(t, "kurzes Muster", redigiere(t, einmal(`{"@lang":1,"b":"x"}`), pfadEin("/E/s"), kurz), `{"@lang":1,"b":`+pfadMarker+`}`, model.RedactionApplied, "")
}

// knoten ist ein Wert des Generators: art ist s (String), n (Zahl), l (Literal), o (Objekt) oder a (Array).
type knoten struct {
	art, text string
	namen     []knotenName
	kinder    []knoten
}

// knotenName ist ein Mitgliedsname: roh in der Eingabe, dekodiert für das Orakel.
type knotenName struct{ roh, dekodiert string }

func (k knoten) eingabe(b *strings.Builder) {
	switch k.art {
	case "a", "o":
		auf, zu := "[", "]"
		if k.art == "o" {
			auf, zu = "{", "}"
		}
		b.WriteString(auf)
		for i, c := range k.kinder {
			if i > 0 {
				b.WriteString(",")
			}
			if k.art == "o" {
				b.WriteString(k.namen[i].roh + ":")
			}
			c.eingabe(b)
		}
		b.WriteString(zu)
	default:
		b.WriteString(k.text)
	}
}

// erwarte ist das Orakel nach dem Wortlaut von SPEC-118 Nr. 5 und 12 a: es schreibt die erwartete Ausgabe bis zum Verstoß. trifft: der Wert steht unter einem
// gelisteten Namen; pfad: die Pfadregel gilt (Geheimnis-Pfad und kein `@`-Mitglied darüber). false ist nichtstring.
func (k knoten) erwarte(b *strings.Builder, trifft, pfad bool, geaendert *bool) bool {
	if trifft && (k.art == "n" || k.art == "o" || k.art == "a") || pfad && k.art == "n" {
		return false
	}
	switch k.art {
	case "s":
		if !trifft && !pfad {
			b.WriteString(k.text)
			return true
		}
		b.WriteString(`"[REDACTED]"`)
		*geaendert = *geaendert || k.text != `"[REDACTED]"`
	case "a", "o":
		auf, zu := "[", "]"
		if k.art == "o" {
			auf, zu = "{", "}"
		}
		b.WriteString(auf)
		for i, c := range k.kinder {
			if i > 0 {
				b.WriteString(",")
			}
			kindTrifft, kindPfad := false, pfad
			if k.art == "o" {
				b.WriteString(k.namen[i].roh + ":")
				kindTrifft, kindPfad = k.namen[i].dekodiert == "password", pfad && !strings.HasPrefix(k.namen[i].dekodiert, "@")
			}
			if !c.erwarte(b, kindTrifft, kindPfad, geaendert) {
				return false
			}
		}
		b.WriteString(zu)
	default:
		b.WriteString(k.text)
	}
	return true
}

func blattMenge() []knoten {
	return []knoten{{art: "s", text: `"x"`}, {art: "s", text: `""`}, {art: "s", text: `"[REDACTED]"`}, {art: "n", text: `1`}, {art: "n", text: `-2.5e3`},
		{art: "n", text: `0`}, {art: "l", text: `null`}, {art: "l", text: `true`}, {art: "l", text: `false`}}
}

func namenMenge() []knotenName {
	return []knotenName{{`"a"`, "a"}, {`"@a"`, "@a"}, {`"` + escAt() + `a"`, "@a"}, {`"a@"`, "a@"}, {`"password"`, "password"}, {`"@password"`, "@password"}, {`""`, ""}}
}

func objektVon(namen []knotenName, kinder ...knoten) knoten {
	return knoten{art: "o", namen: namen, kinder: kinder}
}

// behaelter sind die Container der Tiefe 1: leer, ein Mitglied (Name × Blatt), ein oder zwei Elemente.
func behaelter() []knoten {
	aus := []knoten{{art: "o"}, {art: "a"}}
	blaetter := blattMenge()
	for _, n := range namenMenge() {
		for _, b := range blaetter {
			aus = append(aus, objektVon([]knotenName{n}, b))
		}
	}
	for _, b := range blaetter {
		aus = append(aus, knoten{art: "a", kinder: []knoten{b}})
		for _, c := range []knoten{blaetter[0], blaetter[3], blaetter[6]} {
			aus = append(aus, knoten{art: "a", kinder: []knoten{b, c}})
		}
	}
	return aus
}

// TestRedigiereBodyGeheimnisPfadBaum (I4 bis I6) fährt jeden erzeugten Baum auf einem Geheimnis-Pfad und auf einem Pfad ohne Geheimnis gegen das Orakel:
// Wurzel Blatt oder Container, Objekt aus zwei Mitgliedern (Name × Wert × Name × Blatt) und Array aus Wert und Blatt.
func TestRedigiereBodyGeheimnisPfadBaum(t *testing.T) {
	blaetter, innen := blattMenge(), behaelter()
	werte := slices.Concat(blaetter, innen)
	baeume := slices.Clone(werte)
	for i, v := range werte {
		for _, n1 := range namenMenge() {
			for j, n2 := range namenMenge() {
				baeume = append(baeume, objektVon([]knotenName{n1, n2}, v, blaetter[(i+j)%len(blaetter)]))
			}
		}
		for _, b := range blaetter {
			baeume = append(baeume, knoten{art: "a", kinder: []knoten{v, b}}, objektVon([]knotenName{{`"@a"`, "@a"}, {`"b"`, "b"}}, v, b))
		}
	}
	if len(werte) != 9+2+7*9+9*4 || len(baeume) != 110+110*(7*7+2*9) {
		t.Fatalf("%d Werte und %d Bäume", len(werte), len(baeume))
	}
	regeln := pfadRegeln(t)
	verworfen, geaendert := 0, 0
	for _, k := range baeume {
		var ein strings.Builder
		k.eingabe(&ein)
		for _, p := range []struct {
			pfad   string
			geheim bool
		}{{"/E/password", true}, {"/password/E", false}} {
			var soll strings.Builder
			aendert := false
			ok := k.erwarte(&soll, false, p.geheim, &aendert)
			g := redigiere(t, einmal(ein.String()), pfadEin(p.pfad), regeln)
			var st model.RedactionStatus
			var grund model.UnsicherGrund
			switch {
			case !ok:
				verworfen++
				st, grund = model.RedactionUnsafe, model.GrundNichtstring
			case aendert:
				geaendert++
				st = model.RedactionApplied
			default:
				st = model.RedactionNone
			}
			if g.aus != soll.String() || g.status != st || grundVon(g.err) != grund {
				t.Fatalf("%s auf %s: %q %s %v; erwartet %q %s %q", ein.String(), p.pfad, g.aus, g.status, g.err, soll.String(), st, grund)
			}
		}
	}
	if verworfen < 1000 || geaendert < 1000 {
		t.Errorf("der Generator trägt %d verworfene und %d geänderte Fälle", verworfen, geaendert)
	}
}

// TestRedigiereBodyGeheimnisPfadText (I7): der Text eines `$value` auf einem Geheimnis-Pfad wird ganz ersetzt, gleich welches Segment vor `$value` steht;
// Zählung, EDMX und ein unbekannter Typ bleiben.
func TestRedigiereBodyGeheimnisPfadText(t *testing.T) {
	lauf := func(pfad, body string) ergebnis {
		t.Helper()
		zaehlung, wert, name := model.TextZiel(pfad)
		ein := model.BodyEingang{ContentType: []string{"text/plain"}, Zaehlung: zaehlung, Wert: wert, Name: name, Pfad: pfad}
		return redigiere(t, einmal(body), ein, pfadRegeln(t))
	}
	for _, pfad := range []string{"/Users(1)/secret/pw/$value", "/Users(1)/password/$value", "/Users/secret/$value", "/Users(1)/password(1)/pw/$value",
		"/E/canary_eigen/x/$value", "/E/%73ecret/pw/$value"} {
		for _, body := range []string{"S3CR3T", "42", "zeile\nzwei", "[REDACTED] "} {
			pfadSoll(t, pfad+" "+body, lauf(pfad, body), "[REDACTED]", model.RedactionApplied, "")
		}
		pfadSoll(t, pfad+" schon Marker", lauf(pfad, "[REDACTED]"), "[REDACTED]", model.RedactionNone, "")
	}
	for _, pfad := range []string{"/secret/pw/$value", "/Users(1)/Name/$value", "/password/Name/$value"} {
		pfadSoll(t, pfad, lauf(pfad, "S3CR3T"), "S3CR3T", model.RedactionNone, "")
	}
	pfadSoll(t, "Zählung", lauf("/Users(1)/password/$count", "42"), "42", model.RedactionNone, "")
	pfadSoll(t, "Zählung mit Text", lauf("/Users(1)/password/$count", "4x"), "4", model.RedactionUnsafe, model.GrundSyntax)
	edmx := model.BodyEingang{ContentType: []string{"application/xml"}, Metadata: true, Pfad: "/E/password/$metadata"}
	pfadSoll(t, "EDMX", redigiere(t, einmal(`<edmx:Edmx>S</edmx:Edmx>`), edmx, pfadRegeln(t)), `<edmx:Edmx>S</edmx:Edmx>`, model.RedactionNone, "")
	unbekannt := model.BodyEingang{ContentType: []string{"text/plain"}, Pfad: "/E/password"}
	pfadSoll(t, "Text ohne Ziel", redigiere(t, einmal("S"), unbekannt, pfadRegeln(t)), "", model.RedactionUnsafe, model.GrundTyp)
}

// TestRedigiereBodyGeheimnisPfadWiederholung (I8): `applied` nur bei Änderung; die zweite Anwendung ändert nichts und meldet `none`.
func TestRedigiereBodyGeheimnisPfadWiederholung(t *testing.T) {
	for _, ein := range []string{`"S"`, `{"value":"S","alt":["T",""]}`, `{"@a":{"b":"s"},"c":"S"}`, `{"password":"S","x":null}`} {
		erst := pfadLauf(t, "/E/secret", ein)
		if erst.status != model.RedactionApplied || erst.err != nil {
			t.Fatalf("%s: %s %v", ein, erst.status, erst.err)
		}
		pfadSoll(t, "zweite Anwendung auf "+ein, pfadLauf(t, "/E/secret", erst.aus), erst.aus, model.RedactionNone, "")
	}
	pfadSoll(t, "schon Marker", pfadLauf(t, "/E/secret", `{"a":"[REDACTED]","b":["[REDACTED]"]}`), `{"a":"[REDACTED]","b":["[REDACTED]"]}`, model.RedactionNone, "")
	pfadSoll(t, "ohne String", pfadLauf(t, "/E/secret", `{"a":null,"b":[]}`), `{"a":null,"b":[]}`, model.RedactionNone, "")
}

// pfadSymbol ist ein Baustein des Erzeugers: roh in der Eingabe, zeichen nach der Dekodierung; trennt ist das rohe `/`, das ein neues Segment beginnt.
type pfadSymbol struct {
	roh, zeichen string
	trennt       bool
}

// pfadSymbole sind die Symbole des Erzeugers mit dem Wort der Regel.
func pfadSymbole(wort string) []pfadSymbol {
	return []pfadSymbol{{wort, wort, false}, {"a", "a", false}, {"/", "", true}, {"%2F", "/", false}, {"%252F", "/", false}, {`\`, `\`, false},
		{"'", "'", false}, {"(", "(", false}, {")", ")", false}, {";", ";", false}, {".", ".", false}, {"%20", " ", false}}
}

// pfadOrakel liefert die Vergleichsformen der nichtleeren Teile nach dem Wortlaut von SPEC-118 Nr. 14, Zeichen für Zeichen über die dekodierten Symbole.
func pfadOrakel(folge []pfadSymbol) []string {
	var formen []string
	var form strings.Builder
	leer, ab, innen := true, false, false
	ende := func() {
		if !leer {
			formen = append(formen, strings.TrimRight(form.String(), " ."))
		}
		form.Reset()
		leer, ab = true, false
	}
	for _, s := range folge {
		if s.trennt {
			ende()
			innen = false
			continue
		}
		for _, c := range s.zeichen {
			if (c == '/' || c == '\\') && !innen {
				ende()
				continue
			}
			if c == '\'' {
				innen = !innen
			}
			leer = false
			ab = ab || c == '(' || c == ';'
			if !ab {
				form.WriteRune(c)
			}
		}
	}
	ende()
	return formen
}

// TestRedigiereBodyPfadErzeuger (I16) fährt jede Folge aus bis zu fünf Symbolen als Rest eines Pfads, an erster und an späterer Stelle, gegen das Orakel,
// je für die Geheimnis-Regel und die `$batch`-Regel. Prüfgrenze: fünf Symbole.
func TestRedigiereBodyPfadErzeuger(t *testing.T) {
	pfade := pfadRegeln(t).Pfade
	vorspann := [][]pfadSymbol{{{"/", "", true}}, {{"/", "", true}, {"E", "E", false}, {"/", "", true}}}
	for _, wort := range []string{"password", "$batch"} {
		symbole := pfadSymbole(wort)
		n, treffer := 0, 0
		var fahre func(folge []pfadSymbol)
		fahre = func(folge []pfadSymbol) {
			for _, vor := range vorspann {
				ganz := slices.Concat(vor, folge)
				var roh strings.Builder
				for _, s := range ganz {
					roh.WriteString(s.roh)
				}
				formen := pfadOrakel(ganz)
				var soll, ist bool
				if wort == "$batch" {
					soll, ist = slices.Contains(formen, wort), model.BatchPfad(roh.String())
				} else {
					soll, ist = len(formen) > 1 && slices.Contains(formen[1:], wort), model.GeheimnisPfad(roh.String(), pfade)
				}
				n++
				if soll {
					treffer++
				}
				if soll != ist {
					t.Fatalf("%s %q: %v, erwartet %v (Teile %q)", wort, roh.String(), ist, soll, formen)
				}
			}
			if len(folge) < 5 {
				for _, s := range symbole {
					fahre(append(slices.Clip(folge), s))
				}
			}
		}
		fahre(nil)
		if soll := 2 * (1 + 12 + 144 + 1728 + 20736 + 248832); n != soll || treffer < 10000 || treffer > n-10000 {
			t.Errorf("%s: %d Pfade mit %d Treffern, erwartet %d", wort, n, treffer, soll)
		}
	}
}

// TestRedigiereBodyPfadBytes (I16) hängt jedes Byte `%XX`-kodiert hinter und vor das Wort, einfach, zweifach und dreifach kodiert: hinten trifft es bei
// einem Leer- oder Steuerbyte, `.`, `/`, `\`, `(` und `;`, vorn allein bei `/` und `\`; dreifach kodiert trifft keines.
func TestRedigiereBodyPfadBytes(t *testing.T) {
	pfade := pfadRegeln(t).Pfade
	regeln := map[string]func(string) bool{
		"password": func(p string) bool { return model.GeheimnisPfad(p, pfade) },
		"$batch":   model.BatchPfad,
	}
	n := 0
	for b := range 256 {
		hex := fmt.Sprintf("%02X", b)
		hinten := b <= 0x20 || strings.IndexByte("./\\(;", byte(b)) >= 0
		vorn := b == '/' || b == '\\'
		for wort, trifft := range regeln {
			for _, kod := range []string{"%" + hex, "%25" + hex} {
				for _, f := range []struct {
					pfad string
					soll bool
				}{{"/E/" + wort + kod, hinten}, {"/E/" + kod + wort, vorn}} {
					n++
					if got := trifft(f.pfad); got != f.soll {
						t.Errorf("%q: %v, erwartet %v", f.pfad, got, f.soll)
					}
				}
			}
			n++
			if pfad := "/E/" + wort + "%2525" + hex; trifft(pfad) {
				t.Errorf("%q trifft dreifach kodiert", pfad)
			}
		}
	}
	if n != 256*2*5 {
		t.Errorf("%d Fälle, erwartet %d", n, 256*2*5)
	}
}
