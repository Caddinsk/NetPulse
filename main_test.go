package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestProbeTCPAndScan(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer ln.Close()

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()

	r := ProbeTCP(ln.Addr().String(), time.Second)
	if !r.Success {
		t.Fatalf("expected TCP probe success, got error: %s", r.Error)
	}

	_, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	scanned := ScanPorts("127.0.0.1", []int{port}, time.Second)
	if len(scanned) != 1 || !scanned[0].Open {
		t.Fatalf("expected port %d to be open", port)
	}
}

func TestProbeHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	r := ProbeHTTP(srv.URL, time.Second)
	if !r.Success {
		t.Fatalf("expected HTTP probe success, got: %s", r.Error)
	}
}

func TestComputeStats(t *testing.T) {
	probes := []ProbeResult{
		{Seq: 1, Success: true, LatencyMs: 10},
		{Seq: 2, Success: true, LatencyMs: 20},
		{Seq: 3, Success: false, LatencyMs: 0},
		{Seq: 4, Success: true, LatencyMs: 30},
	}
	s := ComputeStats("test", probes)
	if s.Sent != 4 || s.Received != 3 || s.LossPct != 25 {
		t.Fatalf("unexpected counts/loss: %+v", s)
	}
	if s.MinMs != 10 || s.AvgMs != 20 || s.MaxMs != 30 || s.JitterMs != 10 {
		t.Fatalf("unexpected latency stats: %+v", s)
	}
}
