package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ProbeResult struct {
	Seq       int     `json:"seq"`
	Success   bool    `json:"success"`
	LatencyMs float64 `json:"latency_ms"`
	Status    string  `json:"status,omitempty"`
	Error     string  `json:"error,omitempty"`
}

type Stats struct {
	Target     string  `json:"target"`
	Sent       int     `json:"sent"`
	Received   int     `json:"received"`
	LossPct    float64 `json:"loss_pct"`
	MinMs      float64 `json:"min_ms"`
	AvgMs      float64 `json:"avg_ms"`
	MaxMs      float64 `json:"max_ms"`
	JitterMs   float64 `json:"jitter_ms"`
}

type PortResult struct {
	Port      int     `json:"port"`
	Open      bool    `json:"open"`
	LatencyMs float64 `json:"latency_ms"`
}

func ProbeTCP(address string, timeout time.Duration) ProbeResult {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", address, timeout)
	elapsed := float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		return ProbeResult{Success: false, LatencyMs: round2(elapsed), Error: err.Error()}
	}
	_ = conn.Close()
	return ProbeResult{Success: true, LatencyMs: round2(elapsed), Status: "OPEN"}
}

func ProbeHTTP(url string, timeout time.Duration) ProbeResult {
	client := &http.Client{Timeout: timeout}
	start := time.Now()
	resp, err := client.Get(url)
	elapsed := float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		return ProbeResult{Success: false, LatencyMs: round2(elapsed), Error: err.Error()}
	}
	_ = resp.Body.Close()
	return ProbeResult{Success: true, LatencyMs: round2(elapsed), Status: resp.Status}
}

func ScanPorts(host string, ports []int, timeout time.Duration) []PortResult {
	var wg sync.WaitGroup
	results := make([]PortResult, len(ports))
	for i, p := range ports {
		wg.Add(1)
		go func(idx, port int) {
			defer wg.Done()
			addr := net.JoinHostPort(host, strconv.Itoa(port))
			r := ProbeTCP(addr, timeout)
			results[idx] = PortResult{Port: port, Open: r.Success, LatencyMs: r.LatencyMs}
		}(i, p)
	}
	wg.Wait()
	sort.Slice(results, func(i, j int) bool { return results[i].Port < results[j].Port })
	return results
}

func ComputeStats(target string, results []ProbeResult) Stats {
	s := Stats{Target: target, Sent: len(results)}
	var vals []float64
	for _, r := range results {
		if r.Success {
			s.Received++
			vals = append(vals, r.LatencyMs)
		}
	}
	if s.Sent > 0 {
		s.LossPct = round2(float64(s.Sent-s.Received) / float64(s.Sent) * 100.0)
	}
	if len(vals) == 0 {
		return s
	}
	minV, maxV, sum := vals[0], vals[0], 0.0
	for _, v := range vals {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
		sum += v
	}
	s.MinMs = round2(minV)
	s.MaxMs = round2(maxV)
	s.AvgMs = round2(sum / float64(len(vals)))
	if len(vals) > 1 {
		var diffSum float64
		for i := 1; i < len(vals); i++ {
			diffSum += math.Abs(vals[i] - vals[i-1])
		}
		s.JitterMs = round2(diffSum / float64(len(vals)-1))
	}
	return s
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func parsePorts(spec string) []int {
	var out []int
	for _, part := range strings.Split(spec, ",") {
		p, err := strconv.Atoi(strings.TrimSpace(part))
		if err == nil && p > 0 && p <= 65535 {
			out = append(out, p)
		}
	}
	return out
}

func main() {
	host := flag.String("host", "1.1.1.1", "Target host or IP for TCP probe / port scan")
	port := flag.Int("port", 443, "Target TCP port")
	httpURL := flag.String("http", "", "HTTP/HTTPS URL to probe instead of raw TCP")
	scanSpec := flag.String("scan", "", "Comma-separated ports to scan concurrently (e.g. 80,443,22,8080)")
	count := flag.Int("count", 5, "Number of probes")
	timeout := flag.Duration("timeout", 2*time.Second, "Timeout per probe")
	asJSON := flag.Bool("json", false, "Output results as JSON")
	flag.Parse()

	if *scanSpec != "" {
		ports := parsePorts(*scanSpec)
		if len(ports) == 0 {
			fmt.Fprintln(os.Stderr, "No valid ports provided to -scan")
			os.Exit(1)
		}
		res := ScanPorts(*host, ports, *timeout)
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(res)
			return
		}
		fmt.Printf("\n  NetPulse · Concurrent Port Scan (%s)\n  ----------------------------------------\n", *host)
		for _, r := range res {
			state := "CLOSED"
			if r.Open {
				state = "OPEN  "
			}
			fmt.Printf("  :%-5d  %s  (%.2f ms)\n", r.Port, state, r.LatencyMs)
		}
		fmt.Println()
		return
	}

	target := net.JoinHostPort(*host, strconv.Itoa(*port))
	if *httpURL != "" {
		target = *httpURL
	}

	results := make([]ProbeResult, 0, *count)
	if !*asJSON {
		fmt.Printf("\n  NetPulse · Probing %s (%d requests)\n  ------------------------------------------------\n", target, *count)
	}

	for i := 1; i <= *count; i++ {
		var r ProbeResult
		if *httpURL != "" {
			r = ProbeHTTP(*httpURL, *timeout)
		} else {
			r = ProbeTCP(target, *timeout)
		}
		r.Seq = i
		results = append(results, r)
		if !*asJSON {
			if r.Success {
				fmt.Printf("  #%02d  OK    %-12s  %.2f ms\n", r.Seq, r.Status, r.LatencyMs)
			} else {
				fmt.Printf("  #%02d  FAIL  %s\n", r.Seq, r.Error)
			}
		}
		if i < *count {
			time.Sleep(350 * time.Millisecond)
		}
	}

	stats := ComputeStats(target, results)
	if *asJSON {
		out := map[string]any{"stats": stats, "probes": results}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
		return
	}
	fmt.Printf("  ------------------------------------------------\n")
	fmt.Printf("  Sent: %d | Recv: %d | Loss: %.1f%% | Min/Avg/Max: %.2f / %.2f / %.2f ms | Jitter: %.2f ms\n\n",
		stats.Sent, stats.Received, stats.LossPct, stats.MinMs, stats.AvgMs, stats.MaxMs, stats.JitterMs)
}
