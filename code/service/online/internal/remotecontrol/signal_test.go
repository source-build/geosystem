package remotecontrol

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSignalDirections(t *testing.T) {
	tests := []struct {
		name   string
		signal Signal
		device bool
		valid  bool
	}{
		{"controller offer", Signal{Type: "offer", SDP: "v=0\r\n"}, false, true},
		{"device cannot offer", Signal{Type: "offer", SDP: "v=0\r\n"}, true, false},
		{"controller cannot answer", Signal{Type: "answer", SDP: "v=0\r\n"}, false, false},
		{"device answer", Signal{Type: "answer", SDP: "v=0\r\n"}, true, true},
		{"controller cannot announce device readiness", Signal{Type: "accepted"}, false, false},
		{"unknown action", Signal{Type: "execute"}, true, false},
		{"oversized SDP", Signal{Type: "offer", SDP: "v=0" + strings.Repeat("x", 65536)}, false, false},
		{"ICE complete", Signal{Type: "ice", Candidate: json.RawMessage("null")}, false, true},
		{"invalid ICE", Signal{Type: "ice", Candidate: json.RawMessage(`{"candidate":123}`)}, false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := validateSignal(test.signal, test.device) == nil; got != test.valid {
				t.Fatalf("valid=%v, want %v", got, test.valid)
			}
		})
	}
}

func TestTicketIdentifiers(t *testing.T) {
	first, err := randomID()
	if err != nil {
		t.Fatal(err)
	}
	second, err := randomID()
	if err != nil {
		t.Fatal(err)
	}
	if !ValidID(first) || first == second {
		t.Fatal("session identifiers must be random and valid")
	}
	if ValidID("../session") || ValidID(strings.Repeat("z", 64)) {
		t.Fatal("invalid identifiers accepted")
	}
	if ticketHash(first) == first || len(ticketHash(first)) != 64 {
		t.Fatal("ticket must be stored as digest")
	}
}

func TestTicketOriginBinding(t *testing.T) {
	registered := "https://console.example.test"
	for _, origin := range []string{"", "null", "https://console.example.test.evil.test", "https://console.example.test/path", "https://console.example.test@evil.test", "http://console.example.test", "https://console.example.test:8443"} {
		if matchesOrigin(registered, origin) {
			t.Fatalf("accepted mismatching ticket origin %q", origin)
		}
	}
	if !matchesOrigin(registered, registered) {
		t.Fatal("rejected ticket's own origin")
	}
	if !matchesOrigin("http://localhost:5555", "http://localhost:5555") {
		t.Fatal("local origin must work without configuration")
	}
}
