// Package exporter collects Monit service status and exposes it as Prometheus metrics.
package exporter

import (
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/ririnto/monit-exporter/internal/config"
	"github.com/ririnto/monit-exporter/internal/monit"
	"github.com/sirupsen/logrus"
)

// ErrNilConfig is returned when a nil config is provided to NewExporter.
var ErrNilConfig = errors.New("config is nil")

type metric struct {
	desc *prometheus.Desc
	kind prometheus.ValueType
}

var descriptors []*prometheus.Desc

func newMetric(kind prometheus.ValueType, name, help string, labels []string) metric {
	desc := prometheus.NewDesc("monit_"+name, help, labels, nil)
	descriptors = append(descriptors, desc)
	return metric{desc, kind}
}

func gauge(name, help string, labels ...string) metric {
	return newMetric(prometheus.GaugeValue, name, help, labels)
}
func counter(name, help string, labels ...string) metric {
	return newMetric(prometheus.CounterValue, name, help, labels)
}

type samples chan<- prometheus.Metric

func (ch samples) set(m metric, value float64, labels ...string) {
	ch <- prometheus.MustNewConstMetric(m.desc, m.kind, value, labels...)
}

func (ch samples) scaled(m metric, raw string, scale float64, labels ...string) {
	if raw == "" {
		return
	}
	if value, err := strconv.ParseFloat(strings.TrimSpace(raw), 64); err == nil && value >= 0 && !math.IsInf(value*scale, 1) {
		ch.set(m, value*scale, labels...)
	}
}

func (ch samples) number(m metric, raw string, labels ...string) { ch.scaled(m, raw, 1, labels...) }

// Exporter collects each scrape from a single Monit report.
type Exporter struct{ client *monit.Client }

// NewExporter creates a new Exporter using the given Config.
func NewExporter(cfg *config.Config) (*Exporter, error) {
	if cfg == nil {
		return nil, ErrNilConfig
	}
	return &Exporter{client: monit.NewClient(*cfg)}, nil
}

// Describe reports the fixed schema without contacting Monit.
func (e *Exporter) Describe(ch chan<- *prometheus.Desc) {
	for desc := range slices.Values(descriptors) {
		ch <- desc
	}
}

// Collect emits a snapshot. A failed scrape has no samples from previous reports.
func (e *Exporter) Collect(ch chan<- prometheus.Metric) {
	out := samples(ch)
	data, err := e.client.FetchStatus()
	if err != nil {
		logrus.Errorf("Exporter.Collect: %v", err)
		out.set(up, 0)
		return
	}
	report, err := monit.ParseMonitStatus(data)
	if err != nil {
		logrus.Errorf("Exporter.Collect: %v", err)
		out.set(up, 0)
		return
	}
	out.set(up, 1)
	out.daemon(&report)
	for i := range report.Services {
		s := &report.Services[i]
		if s.Name == "" {
			continue
		}
		out.legacy(s)
		out.service(s)
	}
}
