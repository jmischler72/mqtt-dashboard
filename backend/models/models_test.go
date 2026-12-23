package models

import "testing"

func TestNormalizeProtocolVersion(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"", ProtocolAuto, true},
		{"auto", ProtocolAuto, true},
		{"5.0", ProtocolV5, true},
		{"5", ProtocolV5, true},
		{"3.1.1", ProtocolV311, true},
		{"3.1", ProtocolV311, true},
		{"3", ProtocolV311, true},
		{"4.0", "", false},
		{"invalid", "", false},
	}
	for _, tc := range cases {
		got, ok := NormalizeProtocolVersion(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("NormalizeProtocolVersion(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestMessageProperties_IsEmpty(t *testing.T) {
	var nilProps *MessageProperties
	if !nilProps.IsEmpty() {
		t.Error("expected nil MessageProperties to be empty")
	}
	if !(&MessageProperties{}).IsEmpty() {
		t.Error("expected zero MessageProperties to be empty")
	}
	if (&MessageProperties{ContentType: "application/json"}).IsEmpty() {
		t.Error("expected ContentType to make MessageProperties non-empty")
	}
	pf := byte(1)
	if (&MessageProperties{PayloadFormat: &pf}).IsEmpty() {
		t.Error("expected PayloadFormat to make MessageProperties non-empty")
	}
	ttl := uint32(10)
	if (&MessageProperties{MessageExpiry: &ttl}).IsEmpty() {
		t.Error("expected MessageExpiry to make MessageProperties non-empty")
	}
	if (&MessageProperties{UserProperties: []UserProperty{{Key: "k", Value: "v"}}}).IsEmpty() {
		t.Error("expected UserProperties to make MessageProperties non-empty")
	}
}
