package resolver

import (
	"fmt"
	"log"
	"net"
	"time"

	"github.com/miekg/dns"

	"lab4/internal/store"
)

type Resolver struct {
	Store    *store.Store
	Upstream string
	Client   *dns.Client
}

func New(s *store.Store, upstream, net string) *Resolver {
	return &Resolver{
		Store:    s,
		Upstream: upstream,
		Client:   &dns.Client{Net: net, Timeout: 5 * time.Second},
	}
}

func (r *Resolver) ServeDNS(w dns.ResponseWriter, req *dns.Msg) {
	resp := new(dns.Msg)
	resp.SetReply(req)
	resp.RecursionAvailable = true

	if len(req.Question) == 0 {
		_ = w.WriteMsg(resp)
		return
	}

	var localAnswers []dns.RR
	for _, q := range req.Question {
		rrs := r.lookupLocal(q)
		localAnswers = append(localAnswers, rrs...)
	}

	if len(localAnswers) > 0 {
		resp.Answer = localAnswers
		resp.Authoritative = true
		log.Printf("LOCAL  %s", formatQuestions(req.Question))
		_ = w.WriteMsg(resp)
		return
	}

	upstream, err := r.forward(req)
	if err != nil {
		log.Printf("UPSTREAM_ERR %s: %v", formatQuestions(req.Question), err)
		resp.Rcode = dns.RcodeServerFailure
		_ = w.WriteMsg(resp)
		return
	}

	upstream.Id = req.Id
	log.Printf("UPSTREAM %s -> %s (%d answers)",
		formatQuestions(req.Question), dns.RcodeToString[upstream.Rcode], len(upstream.Answer))
	_ = w.WriteMsg(upstream)
}

func (r *Resolver) lookupLocal(q dns.Question) []dns.RR {
	records := r.Store.Lookup(q.Name, q.Qtype)
	if len(records) == 0 {
		return nil
	}
	out := make([]dns.RR, 0, len(records))
	for _, rec := range records {
		rr, err := buildRR(rec)
		if err != nil {
			log.Printf("build RR %s/%s: %v", rec.Name, rec.Type, err)
			continue
		}
		out = append(out, rr)
	}
	return out
}

func (r *Resolver) forward(req *dns.Msg) (*dns.Msg, error) {
	resp, _, err := r.Client.Exchange(req, r.Upstream)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func buildRR(rec store.Record) (dns.RR, error) {
	hdr := dns.RR_Header{Name: rec.Name, Class: dns.ClassINET, Ttl: rec.TTL}
	switch rec.Type {
	case "A":
		ip := net.ParseIP(rec.Value).To4()
		if ip == nil {
			return nil, fmt.Errorf("bad A value %q", rec.Value)
		}
		hdr.Rrtype = dns.TypeA
		return &dns.A{Hdr: hdr, A: ip}, nil
	case "AAAA":
		ip := net.ParseIP(rec.Value)
		if ip == nil {
			return nil, fmt.Errorf("bad AAAA value %q", rec.Value)
		}
		hdr.Rrtype = dns.TypeAAAA
		return &dns.AAAA{Hdr: hdr, AAAA: ip}, nil
	case "CNAME":
		hdr.Rrtype = dns.TypeCNAME
		return &dns.CNAME{Hdr: hdr, Target: rec.Value}, nil
	}
	return nil, fmt.Errorf("unsupported type %q", rec.Type)
}

func formatQuestions(qs []dns.Question) string {
	if len(qs) == 0 {
		return "(no question)"
	}
	q := qs[0]
	return fmt.Sprintf("%s %s", q.Name, dns.TypeToString[q.Qtype])
}
