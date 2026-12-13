package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/miekg/dns"
)

const fixture = `{
  "records": [
    { "name": "Router.Local", "type": "A",     "value": "192.168.1.1",   "ttl": 60 },
    { "name": "nas.local",    "type": "A",     "value": "192.168.1.10" },
    { "name": "ipv6.local",   "type": "AAAA",  "value": "fe80::1" },
    { "name": "www.local",    "type": "CNAME", "value": "router.local" }
  ]
}`

func writeFixture(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "records.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}

func TestLoadAndLookup(t *testing.T) {
	s, err := Load(writeFixture(t, fixture))
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	cases := []struct {
		name  string
		query string
		qtype uint16
		want  int
	}{
		{"A hit, case-insensitive", "ROUTER.local", dns.TypeA, 1},
		{"A hit, default TTL applied", "nas.local", dns.TypeA, 1},
		{"AAAA hit", "ipv6.local", dns.TypeAAAA, 1},
		{"CNAME hit follows chain", "www.local", dns.TypeA, 2},
		{"miss", "unknown.local", dns.TypeA, 0},
		{"wrong type", "ipv6.local", dns.TypeA, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := s.Lookup(tc.query, tc.qtype)
			if len(got) != tc.want {
				t.Fatalf("lookup %s/%d: got %d records, want %d (%+v)",
					tc.query, tc.qtype, len(got), tc.want, got)
			}
		})
	}
}

func TestLoadDefaultTTL(t *testing.T) {
	s, err := Load(writeFixture(t, fixture))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	rs := s.Lookup("nas.local", dns.TypeA)
	if len(rs) != 1 || rs[0].TTL != defaultTTL {
		t.Fatalf("expected default TTL %d, got %+v", defaultTTL, rs)
	}
}

func TestLoadRejectsBadIP(t *testing.T) {
	bad := `{"records":[{"name":"x.local","type":"A","value":"not-an-ip"}]}`
	if _, err := Load(writeFixture(t, bad)); err == nil {
		t.Fatal("expected error for invalid IPv4")
	}
}

func TestLoadRejectsUnknownType(t *testing.T) {
	bad := `{"records":[{"name":"x.local","type":"MX","value":"mail.x.local"}]}`
	if _, err := Load(writeFixture(t, bad)); err == nil {
		t.Fatal("expected error for unsupported type")
	}
}
