package planningcodec

import (
	"reflect"
	"strings"
	"testing"
)

// P01/P02 of the approved S01 plan. Golden hashes were computed independently
// from the literal ordered JSON contract, not by the implementation under test.
func TestS01CanonicalPlanVectors(t *testing.T) {
	out, execution := "sha256:"+strings.Repeat("1", 64), "sha256:"+strings.Repeat("2", 64)
	one := Changeset{ID: "one", Author: "a", Path: "db.xml", SQLHash: strings.Repeat("3", 64), Checksum: "sum"}
	for _, v := range []struct {
		changes []Changeset
		want    string
	}{
		{nil, "sha256:bc2504236cf99ede6fd987cde397e691867f1dc9eaffe61d6bb5b9cd317bc3e3"},
		{[]Changeset{one}, "sha256:f71feba1885bd952bcca9b37b7f688a79e120b5bbd9bbd3f81e61913a897c16c"},
	} {
		got, e := PlanDigest(PlanRevision, out, execution, v.changes)
		if e != nil || got != v.want {
			t.Fatal("canonical vector changed", got, e)
		}
	}
	two := one
	two.ID = "two"
	a, e := PlanDigest(PlanRevision, out, execution, []Changeset{one, two})
	if e != nil {
		t.Fatal(e)
	}
	b, e := PlanDigest(PlanRevision, out, execution, []Changeset{two, one})
	if e != nil || a == b {
		t.Fatal("changeset ordering lost", e)
	}
	for _, field := range []string{"revision", "output", "execution", "sql", "sql-character", "id", "author", "path", "checksum"} {
		t.Run(field, func(t *testing.T) {
			r, o, x, c := PlanRevision, out, execution, one
			switch field {
			case "revision":
				r = "future"
			case "output":
				o = "bad"
			case "execution":
				x = "bad"
			case "sql":
				c.SQLHash = "BAD"
			case "sql-character":
				c.SQLHash = strings.Repeat("g", 64)
			case "id":
				c.ID = "\xff"
			case "author":
				c.Author = "\xff"
			case "path":
				c.Path = "\xff"
			case "checksum":
				c.Checksum = "\xff"
			}
			if got, e := PlanDigest(r, o, x, []Changeset{c}); e == nil || got != "" {
				t.Fatal("invalid metadata granted plan", e)
			}
		})
	}
}

func TestS01CanonicalDecisionVectors(t *testing.T) {
	d := Decision{Decision: "hit", ReasonCode: "exact", Signature: "sig", MatchedStateID: "state", ResolvedImageID: "image", LiquibaseImageDigest: "digest"}
	want := `{"decision":"hit","reason_code":"exact","signature":"sig","matched_state_id":"state","resolved_image_id":"image","liquibase_image_digest":"digest"}`
	raw, h, e := CanonicalDecision(d)
	if e != nil || raw != want || h != "sha256:1d678a9ecf1dc0e49c6dc7f2dbbf606cdc04ba348af53f4b094052eefff0b2dd" {
		t.Fatal("canonical decision changed", e)
	}
	got, e := DecodeDecision(raw, h)
	if e != nil || got != d {
		t.Fatal("decision roundtrip changed", e)
	}
	miss := Decision{Decision: "miss", ReasonCode: "absent", Signature: "sig"}
	mr, mh, e := CanonicalDecision(miss)
	if e != nil || mr != `{"decision":"miss","reason_code":"absent","signature":"sig"}` {
		t.Fatal("miss vector changed", e)
	}
	if got, e := DecodeDecision(mr, mh); e != nil || got != miss {
		t.Fatal(e)
	}
	for _, v := range []struct{ raw, digest string }{{"{", h}, {" " + raw, h}, {raw, "foreign"}, {`{"decision":"miss","reason_code":"absent","signature":"sig","matched_state_id":"state"}`, h}, {`{}`, h}} {
		if got, e := DecodeDecision(v.raw, v.digest); e == nil || !reflect.DeepEqual(got, Decision{}) {
			t.Fatal("invalid saved decision granted evidence", e)
		}
	}
	for _, name := range []string{"decision", "reason", "signature", "missing-hit-state", "contradictory-miss", "utf-decision", "utf-reason", "utf-signature", "utf-state", "utf-image", "utf-liquibase"} {
		t.Run(name, func(t *testing.T) {
			c := d
			switch name {
			case "decision":
				c.Decision = "other"
			case "reason":
				c.ReasonCode = " "
			case "signature":
				c.Signature = ""
			case "missing-hit-state":
				c.MatchedStateID = ""
			case "contradictory-miss":
				c.Decision = "miss"
			case "utf-decision":
				c.Decision = "\xff"
			case "utf-reason":
				c.ReasonCode = "\xff"
			case "utf-signature":
				c.Signature = "\xff"
			case "utf-state":
				c.MatchedStateID = "\xff"
			case "utf-image":
				c.ResolvedImageID = "\xff"
			case "utf-liquibase":
				c.LiquibaseImageDigest = "\xff"
			}
			if raw, h, e := CanonicalDecision(c); e == nil || raw != "" || h != "" {
				t.Fatal("invalid decision granted evidence", e)
			}
		})
	}
}
