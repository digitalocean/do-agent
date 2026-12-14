package main

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/digitalocean/do-agent/internal/conffile"
	"github.com/digitalocean/do-agent/internal/log"
)

const conffileModifiedMetricName = "sonar_conffile_modified"

// conffileCollector reports whether the installed do-agent.service unit matches
// the checksum recorded in the dpkg md5sums database. The check is cheap (two
// small world-readable files) and runs on each metrics gather.
//
// On non-dpkg installs (rpm, source) the metric is omitted — see
// internal/conffile for the rationale.
type conffileCollector struct {
	desc        *prometheus.Desc
	unitPath    string
	md5sumsPath string

	warnOnce sync.Once
}

func newConffileCollector() *conffileCollector {
	return &conffileCollector{
		desc: prometheus.NewDesc(
			conffileModifiedMetricName,
			"Whether the installed do-agent systemd unit differs from the packaged checksum (1=modified, 0=match). Omitted on non-dpkg installs.",
			[]string{"path"},
			nil,
		),
		unitPath:    conffile.DefaultUnitPath,
		md5sumsPath: conffile.DefaultMD5SumsPath,
	}
}

func (c *conffileCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.desc
}

func (c *conffileCollector) Collect(ch chan<- prometheus.Metric) {
	res := conffile.CheckUnit(c.unitPath, c.md5sumsPath)
	switch res.Status {
	case conffile.StatusUnsupported:
		if res.Err != nil {
			log.Debug("conffile checksum check skipped: %v", res.Err)
		} else {
			log.Debug("conffile checksum check skipped (non-dpkg install)")
		}
		return
	case conffile.StatusNoEntry:
		// The dpkg checksum database exists, so the host was installed from a
		// package, but it does not record the unit. That normally means
		// packaging stopped recording the conffile, which would leave the
		// metric permanently absent. Log once so the check cannot disappear
		// silently; the metric is still omitted.
		c.warnOnce.Do(func() {
			log.Error("conffile checksum check unavailable: %s not listed in %s", res.Path, c.md5sumsPath)
		})
		return
	case conffile.StatusMismatch:
		c.warnOnce.Do(func() {
			log.Error("unit does not match the packaged checksum: %s", res.Path)
		})
	}

	ch <- prometheus.MustNewConstMetric(c.desc, prometheus.GaugeValue, float64(res.Status), res.Path)
}
