package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// gather returns the gauge values keyed by name{label="value",...}.
func gather(t *testing.T, g prometheus.Gatherer) map[string]float64 {
	t.Helper()
	families, err := g.Gather()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]float64{}
	for _, f := range families {
		for _, m := range f.GetMetric() {
			labels := make([]string, 0, len(m.GetLabel()))
			for _, l := range m.GetLabel() {
				labels = append(labels, fmt.Sprintf("%s=%q", l.GetName(), l.GetValue()))
			}
			got[f.GetName()+"{"+strings.Join(labels, ",")+"}"] = m.GetGauge().GetValue()
		}
	}
	return got
}

func assertMetrics(t *testing.T, c prometheus.Collector, want map[string]float64) {
	t.Helper()
	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(c)
	got := gather(t, reg)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("metrics = %v, want %v", got, want)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeCert(t *testing.T, path string, notAfter time.Time) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test"},
		NotBefore:    notAfter.AddDate(-1, 0, 0),
		NotAfter:     notAfter,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})))
}

func TestCertFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	notAfter := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	certPath := filepath.Join(dir, "test.pem")
	writeCert(t, certPath, notAfter)

	c := NewCertFileChecker(CertFileOptions{Globs: []string{filepath.Join(dir, "*.pem")}})
	assertMetrics(t, c, map[string]float64{
		fmt.Sprintf(`certfile_expires{cn="test",file=%q}`, certPath): float64(notAfter.Unix()),
	})
}

func TestMCELog(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "mcelog")
	writeFile(t, path, strings.Repeat("x", 42))

	assertMetrics(t, NewMCELogChecker(MCELogOptions{Path: path}), map[string]float64{
		fmt.Sprintf(`mcelog_size_bytes{file=%q}`, path): 42,
	})
}

func TestMySQLBin(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "mysql-bin.index"), "mysql-bin.000001\nmysql-bin.000002\n")
	writeFile(t, filepath.Join(dir, "mysql-bin.000001"), "")
	c := NewMySQLBinChecker(MySQLBinOptions{Path: dir})

	assertMetrics(t, c, map[string]float64{"mysql_binlog_ok{}": 0})
	writeFile(t, filepath.Join(dir, "mysql-bin.000002"), "")
	assertMetrics(t, c, map[string]float64{"mysql_binlog_ok{}": 1})
}

func writeRasdaemonDB(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`create table mce_record (id integer primary key, bank integer, bank_name text, error_msg text)`,
		`create table mc_event (id integer primary key, err_type text)`,
		`insert into mce_record (bank, bank_name, error_msg) values
			(18, 'Unified Memory Controller (bank=18)', 'DRAM ECC error, no action required.'),
			(18, 'Unified Memory Controller (bank=18)', 'DRAM ECC error, no action required.'),
			(5, 'Load Store Unit (bank=5)', 'Uncorrected, software containable error.')`,
		`insert into mc_event (err_type) values ('Corrected'), ('Corrected'), ('Fatal')`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	_ = db.Close()
}

func TestRasdaemon(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "ras-mc_event.db")
	writeRasdaemonDB(t, path)

	c, err := NewRasdaemonChecker(RasDaemonOptions{Path: path})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	assertMetrics(t, c, map[string]float64{
		`rasdaemon_mc_event_total{err_type="Corrected"}`:                                                   2,
		`rasdaemon_mc_event_total{err_type="Fatal"}`:                                                       1,
		`rasdaemon_mce_record_total{action_required="no",bank="18",bank_name="Unified Memory Controller"}`: 2,
		`rasdaemon_mce_record_total{action_required="yes",bank="5",bank_name="Load Store Unit"}`:           1,
	})
}
