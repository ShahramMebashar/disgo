package main

import "testing"

func TestSameStamp(t *testing.T) {
	a := stamp{Template: "disgo_snapshot", OID: 100}
	if !sameStamp(a, a) {
		t.Fatal("identical stamp must skip the reset")
	}
	if sameStamp(a, stamp{Template: "disgo_snapshot", OID: 101}) {
		t.Fatal("a rebuilt template (new OID) must reset")
	}
	if sameStamp(a, stamp{Template: "disgo_vol_small", OID: 100}) {
		t.Fatal("another template must reset")
	}
	if sameStamp(a, stamp{Template: "disgo_snapshot", OID: 100, Native: true}) {
		t.Fatal("a mode change must reset")
	}
	if sameStamp(stamp{}, stamp{}) {
		t.Fatal("an unresolved template never skips")
	}
}
