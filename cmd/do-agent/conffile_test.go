package main

import (
	"crypto/md5"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/require"
)

func TestConffileCollectorEmitsMatchAndMismatch(t *testing.T) {
	dir := t.TempDir()
	unit := filepath.Join(dir, "do-agent.service")
	md5sums := filepath.Join(dir, "do-agent.md5sums")

	packaged := "[Unit]\nDescription=packaged\n"
	require.NoError(t, os.WriteFile(unit, []byte(packaged), 0o644))
	sum := md5.Sum([]byte(packaged))
	line := hex.EncodeToString(sum[:]) + "  " + strings.TrimPrefix(unit, "/") + "\n"
	require.NoError(t, os.WriteFile(md5sums, []byte(line), 0o644))

	c := &conffileCollector{
		desc: prometheus.NewDesc(
			conffileModifiedMetricName,
			"test",
			[]string{"path"},
			nil,
		),
		unitPath:    unit,
		md5sumsPath: md5sums,
	}

	// The emitted values are part of the documented contract (README, metric
	// help): 0 = match, 1 = modified. Assert literals so a change to the
	// Status enum cannot silently change that contract.
	require.Equal(t, float64(0), collectGauge(t, c))

	require.NoError(t, os.WriteFile(unit, []byte(packaged+"ExecStartPre=/bin/evil\n"), 0o644))
	require.Equal(t, float64(1), collectGauge(t, c))
}

func TestConffileCollectorOmitsUnsupported(t *testing.T) {
	dir := t.TempDir()
	c := &conffileCollector{
		desc: prometheus.NewDesc(
			conffileModifiedMetricName,
			"test",
			[]string{"path"},
			nil,
		),
		unitPath:    filepath.Join(dir, "missing.service"),
		md5sumsPath: filepath.Join(dir, "missing.md5sums"),
	}

	ch := make(chan prometheus.Metric, 1)
	c.Collect(ch)
	close(ch)
	require.Equal(t, 0, len(collectAll(ch)))
}

func TestConffileCollectorOmitsNoEntry(t *testing.T) {
	dir := t.TempDir()
	unit := filepath.Join(dir, "do-agent.service")
	md5sums := filepath.Join(dir, "do-agent.md5sums")
	require.NoError(t, os.WriteFile(unit, []byte("[Unit]\nDescription=test\n"), 0o644))
	// The dpkg checksum database exists but does not record the unit.
	require.NoError(t, os.WriteFile(md5sums, []byte(strings.Repeat("0", 32)+"  opt/digitalocean/bin/do-agent\n"), 0o644))

	c := &conffileCollector{
		desc: prometheus.NewDesc(
			conffileModifiedMetricName,
			"test",
			[]string{"path"},
			nil,
		),
		unitPath:    unit,
		md5sumsPath: md5sums,
	}

	ch := make(chan prometheus.Metric, 1)
	c.Collect(ch)
	close(ch)
	require.Equal(t, 0, len(collectAll(ch)))
}

func collectGauge(t *testing.T, c prometheus.Collector) float64 {
	t.Helper()
	ch := make(chan prometheus.Metric, 1)
	c.Collect(ch)
	close(ch)
	metrics := collectAll(ch)
	require.Len(t, metrics, 1)

	var m dto.Metric
	require.NoError(t, metrics[0].Write(&m))
	require.NotNil(t, m.Gauge)
	return m.GetGauge().GetValue()
}

func collectAll(ch <-chan prometheus.Metric) []prometheus.Metric {
	var out []prometheus.Metric
	for m := range ch {
		out = append(out, m)
	}
	return out
}
