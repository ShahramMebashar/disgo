package forums

import "testing"

func TestClusterParam(t *testing.T) {
	str := func(s string) *string { return &s }
	cases := []struct {
		raw     string
		value   *string
		present bool
	}{
		{"", nil, false},
		{"cluster", nil, false},
		{"cluster=", str(""), true},
		{"cluster=a&cluster=b", str("b"), true},
		{"cluster=a&cluster", nil, false},
		{"cluster[]=a", nil, true},
		{"cluster=a&cluster[x]=b", nil, true},
		{"cluster=%zz", nil, false},
		{"%zz=1&cluster=a", str("a"), true},
		{"other=1", nil, false},
	}
	for _, c := range cases {
		v, p := clusterParam(c.raw)
		if p != c.present || (v == nil) != (c.value == nil) || (v != nil && *v != *c.value) {
			t.Errorf("%q: got %v,%v want %v,%v", c.raw, v, p, c.value, c.present)
		}
	}
}
