package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// TestIntegration starts the exporter with the shipped config.json, the file based
// collectors enabled on test data. Only one test may call run: it registers
// on the global registry and mux and serves until the test binary exits.
func TestIntegration(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	shipped, err := os.ReadFile("config.json")
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(shipped))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&Config{}); err != nil {
		t.Fatalf("shipped config.json does not match Config: %v", err)
	}

	var cfg map[string]any
	if err := json.Unmarshal(shipped, &cfg); err != nil {
		t.Fatal(err)
	}
	enable := func(section string, opts map[string]any) {
		s, _ := cfg[section].(map[string]any)
		if s == nil {
			t.Fatalf("section %q missing in config.json", section)
		}
		s["enable"] = true
		for k, v := range opts {
			s[k] = v
		}
	}

	certPath := filepath.Join(dir, "certs", "test.pem")
	notAfter := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	writeCert(t, certPath, notAfter)
	mcelogPath := filepath.Join(dir, "mcelog")
	writeFile(t, mcelogPath, strings.Repeat("x", 42))
	binlogDir := filepath.Join(dir, "mysql")
	writeFile(t, filepath.Join(binlogDir, "mysql-bin.index"), "mysql-bin.000001\n")
	writeFile(t, filepath.Join(binlogDir, "mysql-bin.000001"), "")
	rasPath := filepath.Join(dir, "ras-mc_event.db")
	writeRasdaemonDB(t, rasPath)
	marker := filepath.Join(dir, "ran")

	enable("certfile", map[string]any{"globs": []string{filepath.Join(dir, "certs", "*.pem")}})
	enable("mcelog", map[string]any{"path": mcelogPath})
	enable("binlog", map[string]any{"path": binlogDir})
	enable("rasdaemon", map[string]any{"path": rasPath})
	enable("exec", map[string]any{"scripts": map[string]any{
		"touch": map[string]any{"command": []string{"touch", marker}},
	}})

	// run takes the port from the config, so reserve a free one first
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	cfg["listen"] = addr

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(dir, "config.json")
	writeFile(t, cfgPath, string(data))

	errc := make(chan error, 1)
	go func() { errc <- run(cfgPath) }()

	base := "http://" + addr
	deadline := time.Now().Add(5 * time.Second)
	for get(t, base+"/metrics", errc, deadline) != http.StatusOK {
		time.Sleep(10 * time.Millisecond)
	}

	got := gather(t, prometheus.DefaultGatherer)
	for series, value := range map[string]float64{
		fmt.Sprintf(`certfile_expires{cn="test",file=%q}`, certPath): float64(notAfter.Unix()),
		fmt.Sprintf(`mcelog_size_bytes{file=%q}`, mcelogPath):        42,
		`mysql_binlog_ok{}`: 1,
		`rasdaemon_mc_event_total{err_type="Corrected"}`: 2,
	} {
		if v, ok := got[series]; !ok || v != value {
			t.Errorf("%s = %v (present %v), want %v", series, v, ok, value)
		}
	}

	if code := get(t, base+"/exec/touch", errc, deadline); code != http.StatusOK {
		t.Errorf("/exec/touch: status %d, want %d", code, http.StatusOK)
	}
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("exec script did not run")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// get returns the status code, or 0 while the server is not up yet; it fails
// the test if run returned or the deadline passed.
func get(t *testing.T, url string, errc <-chan error, deadline time.Time) int {
	t.Helper()
	select {
	case err := <-errc:
		t.Fatalf("run returned: %v", err)
	default:
	}
	if time.Now().After(deadline) {
		t.Fatalf("%s: no answer in time", url)
	}
	resp, err := http.Get(url) //nolint:gosec,noctx // test server on localhost
	if err != nil {
		return 0
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}
