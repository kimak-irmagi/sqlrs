package effectiveconfig

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

type s01PropertiesReader struct{}

func (s01PropertiesReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

// E01: exact admitted grammar and independent expected values, including
// continuation/escape handling and refusal without a partial property map.
func TestS01PropertiesGrammar(t *testing.T) {
	raw := " # comment\n!comment\nlabelFilter=one\\\n \t two\ncontexts=\\u0061\\t\\r\\n\\f\\\\\\:\\=\\ " + "\nflag\n"
	got, e := ParseProperties(strings.NewReader(raw))
	if e != nil {
		t.Fatal(e)
	}
	want := map[string]string{"labelFilter": "onetwo", "contexts": "a\t\r\n\f\\:= ", "flag": ""}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("grammar changed", got, want)
	}
	for _, raw := range []string{"name\\=suffix=value\n", "contexts=\\u123\n", "contexts=\\uZZZZ\n", "contexts=\\uD800\n", "contexts=\\q\n", "contexts=unfinished\\", "\xff=x\n", "=empty-key\n"} {
		if values, e := ParseProperties(strings.NewReader(raw)); e == nil || values != nil {
			t.Fatal("malformed grammar granted partial properties", raw, e)
		}
	}
	if values, e := ParseProperties(s01PropertiesReader{}); !errors.Is(e, io.ErrUnexpectedEOF) || values != nil {
		t.Fatal("reader failure lost", e)
	}
	if _, e := unescapeProperty("trailing\\"); e == nil {
		t.Fatal("trailing escape accepted")
	}
	if invalidPropertiesKey("") == false || invalidPropertiesKey("has space") == false {
		t.Fatal("unsupported keys admitted")
	}
	if got := escapePropertiesValue(" leading\tline\nnext\r\\"); got != "\\ leading\\tline\\nnext\\r\\\\" {
		t.Fatal("protected escaping changed", got)
	}
}

// E02: invalid creation/reopen never supplies a settings handle or credential.
func TestS01ProtectedAdmissionEdges(t *testing.T) {
	for _, options := range []ProtectedOptions{{}, {Root: t.TempDir(), URL: "url"}, {Root: t.TempDir(), URL: "url", Username: "owner", Properties: map[string]string{"": "x"}}} {
		if h, e := CreateProtected(options); e == nil || h != nil {
			t.Fatal("invalid protected settings admitted", e)
		}
	}
	if h, e := CreatePlannedProtected(ProtectedOptions{Root: t.TempDir(), URL: "url", Username: "owner"}, "../bad"); e == nil || h != nil {
		t.Fatal("invalid saved ref admitted", e)
	}
	if h, e := OpenPlannedProtected("relative", "bad"); e == nil || h != nil {
		t.Fatal("relative saved root admitted", e)
	}
	if e := (*ProtectedConfig)(nil).Close(); e != nil {
		t.Fatal(e)
	}
}
