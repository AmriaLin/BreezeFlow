package main

import "testing"

func TestParseLoginListWrappedCapitalKey(t *testing.T) {
	raw := []byte(`{"LocalLoginInfoList":[{"uin":"3655176217","isQuickLogin":true}]}`)
	got := parseLoginList(raw)
	if len(got) != 1 {
		t.Fatalf("got %d entries, want 1: %s", len(got), raw)
	}
}

func TestParseLoginListBareArray(t *testing.T) {
	got := parseLoginList([]byte(`[{"uin":"1410605214"}]`))
	if len(got) != 1 {
		t.Fatalf("got %d entries, want 1", len(got))
	}
}

func TestParseLoginListEmpty(t *testing.T) {
	if got := parseLoginList(nil); len(got) != 0 {
		t.Fatalf("nil raw got %d entries", len(got))
	}
	if got := parseLoginList([]byte(`{}`)); len(got) != 0 {
		t.Fatalf("empty object got %d entries", len(got))
	}
}
