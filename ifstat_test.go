package main

import "testing"

func TestParse(t *testing.T) {
	line := "  eth0: 1000 10 0 0 0 0 0 0 2000 20 0 0 0 0 0 0"
	got, ok := parse(line)
	if !ok || got.Name != "eth0" || got.Bytes.Received != 1000 || got.Bytes.Transmitted != 2000 {
		t.Fatalf("parse(%q) = %+v, %v", line, got, ok)
	}
	for _, bad := range []string{"", "no colon here", "eth0: 1 2 3", "eth0: x 0 0 0 0 0 0 0 1"} {
		if _, ok := parse(bad); ok {
			t.Errorf("parse(%q) accepted malformed line", bad)
		}
	}
}

func TestDelta(t *testing.T) {
	if delta(10, 4) != 6 || delta(4, 10) != 0 {
		t.Fatal("delta wrong")
	}
}
