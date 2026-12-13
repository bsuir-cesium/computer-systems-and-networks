package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/miekg/dns"

	"lab4/internal/resolver"
	"lab4/internal/store"
)

func main() {
	addr := flag.String("addr", ":53", "address to listen on (e.g. :53 or :5353)")
	upstream := flag.String("upstream", "1.1.1.1:853", "upstream DNS server (host:port)")
	upstreamNet := flag.String("upstream-net", "tcp-tls", "upstream transport: udp, tcp, or tcp-tls (DoT)")
	records := flag.String("records", "records.json", "path to JSON records file")
	flag.Parse()

	s, err := store.Load(*records)
	if err != nil {
		log.Fatalf("load records: %v", err)
	}
	log.Printf("loaded zone from %s", *records)

	r := resolver.New(s, *upstream, *upstreamNet)
	mux := dns.NewServeMux()
	mux.Handle(".", r)

	udp := &dns.Server{Addr: *addr, Net: "udp", Handler: mux}
	tcp := &dns.Server{Addr: *addr, Net: "tcp", Handler: mux}

	var wg sync.WaitGroup
	wg.Add(2)
	go run(&wg, udp)
	go run(&wg, tcp)
	log.Printf("DNS server listening on %s (udp+tcp), upstream=%s", *addr, *upstream)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	log.Printf("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = udp.ShutdownContext(shutdownCtx)
	_ = tcp.ShutdownContext(shutdownCtx)
	wg.Wait()
}

func run(wg *sync.WaitGroup, srv *dns.Server) {
	defer wg.Done()
	if err := srv.ListenAndServe(); err != nil {
		log.Printf("%s server stopped: %v", srv.Net, err)
		os.Exit(1)
	}
}
