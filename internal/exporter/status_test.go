package exporter

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/ririnto/monit-exporter/internal/config"
)

func TestExporter_ScrapeStatusMetrics(t *testing.T) {
	t.Parallel()
	var response atomic.Pointer[[]byte]
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(*response.Load()) }))
	defer target.Close()
	exp, err := NewExporter(&config.Config{MonitScrapeURI: target.URL})
	if err != nil {
		t.Fatal(err)
	}
	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(exp)
	server := httptest.NewServer(promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	defer server.Close()
	for fixture := range slices.Values([]string{"monit-6.1.0-status", "monit-6.1.0-status-next", "monit-6.1.0-status2", "monit-5.0.3-status", "monit-5.9-status", "monit-5.29.0-status"}) {
		t.Run(fixture, func(t *testing.T) {
			xml, err := os.ReadFile("testdata/" + fixture + ".xml")
			if err != nil {
				t.Fatal(err)
			}
			response.Store(&xml)
			expected, err := os.ReadFile("testdata/" + fixture + ".prom")
			if err != nil {
				t.Fatal(err)
			}
			problems, err := testutil.GatherAndLint(registry)
			if err != nil {
				t.Fatal(err)
			}
			for problem := range slices.Values(problems) {
				t.Errorf("%s: %s", problem.Metric, problem.Text)
			}
			if err := testutil.ScrapeAndCompare(server.URL+"/metrics", bytes.NewReader(expected)); err != nil {
				t.Fatal(err)
			}
		})
	}
}
