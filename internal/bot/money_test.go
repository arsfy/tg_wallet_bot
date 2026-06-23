package bot

import "testing"

func TestParseAmountExpr(t *testing.T) {
	cases := []struct {
		in   string
		want int64
		err  bool
	}{
		{"3", 300, false},
		{"1+2", 300, false},
		{"2*3", 600, false},
		{"1+2*3", 700, false},
		{"(1+2)*3", 900, false},
		{"10/3", 333, false},
		{"1.5+2", 350, false},
		{"-5+10", 500, false},
		{"1+2a", 0, true},
		{"1/0", 0, true},
	}
	for _, c := range cases {
		got, err := parseAmount(c.in)
		if c.err {
			if err == nil {
				t.Fatalf("%q: want error", c.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%q: %v", c.in, err)
		}
		if got != c.want {
			t.Fatalf("%q: got %d want %d", c.in, got, c.want)
		}
	}
}