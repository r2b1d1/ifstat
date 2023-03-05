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

func TestSplitNames(t *testing.T) {
	got := splitNames([]string{"a,b", "c", ",,d\\,e,"})
	want := []string{"a", "b", "c", "d,e"}
	if len(got) != len(want) {
		t.Fatalf("splitNames = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("splitNames = %q, want %q", got, want)
		}
	}
}

func TestParseDelay(t *testing.T) {
	d, f, err := parseDelay("0.5/2")
	if err != nil || d != 0.5 || f != 2 {
		t.Fatalf("parseDelay(0.5/2) = %v %v %v", d, f, err)
	}
	if d, f, err = parseDelay("1"); err != nil || d != 1 || f != 1 {
		t.Fatalf("parseDelay(1) = %v %v %v", d, f, err)
	}
	for _, bad := range []string{"0.05", "x", "1/0", "-1", ""} {
		if _, _, err := parseDelay(bad); err == nil {
			t.Errorf("parseDelay(%q) accepted", bad)
		}
	}
}

func TestCenter(t *testing.T) {
	if got := center("lo", 20); got != "         lo         " {
		t.Fatalf("center = %q", got)
	}
	if got := center("averyveryverylonginterfacename", 19); len(got) != 19 {
		t.Fatalf("center did not truncate: %q", got)
	}
}
