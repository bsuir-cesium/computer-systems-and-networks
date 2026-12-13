package resolver

import (
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/miekg/dns"

	"lab4/internal/store"
)

type fakeWriter struct {
	msg *dns.Msg
}

func (f *fakeWriter) LocalAddr() net.Addr         { return &net.UDPAddr{} }
func (f *fakeWriter) RemoteAddr() net.Addr        { return &net.UDPAddr{} }
func (f *fakeWriter) WriteMsg(m *dns.Msg) error   { f.msg = m; return nil }
func (f *fakeWriter) Write(b []byte) (int, error) { return len(b), nil }
func (f *fakeWriter) Close() error                { return nil }
func (f *fakeWriter) TsigStatus() error           { return nil }
func (f *fakeWriter) TsigTimersOnly(bool)         {}
func (f *fakeWriter) Hijack()                     {}

func loadFixture(t *testing.T) *store.Store {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "records.json")
	body := `{"records":[
		{"name":"router.local","type":"A","value":"192.168.1.1","ttl":60},
		{"name":"ipv6.local","type":"AAAA","value":"fe80::1","ttl":60},
		{"name":"www.local","type":"CNAME","value":"router.local."}
	]}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := store.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestServeDNSLocalA(t *testing.T) {
	r := New(loadFixture(t), "127.0.0.1:0", "udp")
	w := &fakeWriter{}
	req := new(dns.Msg)
	req.SetQuestion("router.local.", dns.TypeA)

	r.ServeDNS(w, req)

	if w.msg == nil {
		t.Fatal("no response written")
	}
	if !w.msg.Authoritative {
		t.Errorf("expected authoritative answer for local hit")
	}
	if len(w.msg.Answer) != 1 {
		t.Fatalf("expected 1 answer, got %d", len(w.msg.Answer))
	}
	a, ok := w.msg.Answer[0].(*dns.A)
	if !ok {
		t.Fatalf("expected *dns.A, got %T", w.msg.Answer[0])
	}
	if a.A.String() != "192.168.1.1" {
		t.Errorf("wrong IP: %s", a.A)
	}
	if a.Hdr.Ttl != 60 {
		t.Errorf("wrong TTL: %d", a.Hdr.Ttl)
	}
}

func TestServeDNSLocalCNAMEChain(t *testing.T) {
	r := New(loadFixture(t), "127.0.0.1:0", "udp")
	w := &fakeWriter{}
	req := new(dns.Msg)
	req.SetQuestion("www.local.", dns.TypeA)

	r.ServeDNS(w, req)

	if len(w.msg.Answer) != 2 {
		t.Fatalf("expected CNAME + A, got %d answers: %+v", len(w.msg.Answer), w.msg.Answer)
	}
	if _, ok := w.msg.Answer[0].(*dns.CNAME); !ok {
		t.Errorf("first answer should be CNAME, got %T", w.msg.Answer[0])
	}
	if _, ok := w.msg.Answer[1].(*dns.A); !ok {
		t.Errorf("second answer should be A, got %T", w.msg.Answer[1])
	}
}

func TestServeDNSLocalAAAA(t *testing.T) {
	r := New(loadFixture(t), "127.0.0.1:0", "udp")
	w := &fakeWriter{}
	req := new(dns.Msg)
	req.SetQuestion("ipv6.local.", dns.TypeAAAA)

	r.ServeDNS(w, req)

	if len(w.msg.Answer) != 1 {
		t.Fatalf("expected 1 answer, got %d", len(w.msg.Answer))
	}
	if _, ok := w.msg.Answer[0].(*dns.AAAA); !ok {
		t.Errorf("expected *dns.AAAA, got %T", w.msg.Answer[0])
	}
}
