package store

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/miekg/dns"
)

type Record struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Value string `json:"value"`
	TTL   uint32 `json:"ttl"`
}

type Store struct {
	byKey map[string][]Record
}

type fileFormat struct {
	Records []Record `json:"records"`
}

const defaultTTL uint32 = 300

func Load(path string) (*Store, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read records: %w", err)
	}

	var raw fileFormat
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse records: %w", err)
	}

	s := &Store{byKey: make(map[string][]Record)}
	for i, r := range raw.Records {
		if err := validate(r); err != nil {
			return nil, fmt.Errorf("record #%d (%s/%s): %w", i, r.Name, r.Type, err)
		}
		rec := Record{
			Name:  strings.ToLower(dns.Fqdn(r.Name)),
			Type:  strings.ToUpper(r.Type),
			Value: r.Value,
			TTL:   r.TTL,
		}
		if rec.TTL == 0 {
			rec.TTL = defaultTTL
		}
		if rec.Type == "CNAME" {
			rec.Value = strings.ToLower(dns.Fqdn(rec.Value))
		}
		key := rec.Name + "|" + rec.Type
		s.byKey[key] = append(s.byKey[key], rec)
	}
	return s, nil
}

func validate(r Record) error {
	if r.Name == "" {
		return fmt.Errorf("empty name")
	}
	if r.Value == "" {
		return fmt.Errorf("empty value")
	}
	switch strings.ToUpper(r.Type) {
	case "A":
		ip := net.ParseIP(r.Value)
		if ip == nil || ip.To4() == nil {
			return fmt.Errorf("invalid IPv4: %q", r.Value)
		}
	case "AAAA":
		ip := net.ParseIP(r.Value)
		if ip == nil || ip.To4() != nil {
			return fmt.Errorf("invalid IPv6: %q", r.Value)
		}
	case "CNAME":
		// any non-empty hostname accepted
	default:
		return fmt.Errorf("unsupported type %q (want A, AAAA, CNAME)", r.Type)
	}
	return nil
}

// Lookup returns records matching the queried name and type. For A/AAAA
// queries, a CNAME at the same name is followed within the local zone and
// the chained answers are appended.
func (s *Store) Lookup(name string, qtype uint16) []Record {
	name = strings.ToLower(dns.Fqdn(name))
	typeStr, ok := dns.TypeToString[qtype]
	if !ok {
		return nil
	}

	if direct := s.byKey[name+"|"+typeStr]; len(direct) > 0 {
		return direct
	}

	if qtype == dns.TypeA || qtype == dns.TypeAAAA {
		if cnames := s.byKey[name+"|CNAME"]; len(cnames) > 0 {
			out := append([]Record(nil), cnames...)
			for _, c := range cnames {
				out = append(out, s.Lookup(c.Value, qtype)...)
			}
			return out
		}
	}
	return nil
}
