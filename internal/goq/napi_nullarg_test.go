package main

import "testing"

func TestBridgeCallFunctionRefusesNullArgument(t *testing.T) {
	b := &Bridge{}
	if _, err := b.callFunction(123, 456, []NapiValue{0}); err == nil {
		t.Fatal("null argv entry must be rejected before hitting V8")
	}
	if _, err := b.callFunction(0, 456, nil); err == nil {
		t.Fatal("null receiver must be rejected")
	}
	if _, err := b.callFunctionStr(123, 0, "3655176217"); err == nil {
		t.Fatal("null function must be rejected")
	}
}
