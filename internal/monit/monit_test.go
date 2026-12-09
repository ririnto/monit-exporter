package monit

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/ririnto/monit-exporter/internal/config"
)

func TestRedactRequestURL_MalformedRedirect(t *testing.T) {
	const location = "https://redirect.example.invalid:location-marker"
	requestURL := url.URL{Scheme: "https", Host: "monit.example.invalid", Path: "/request-marker"}
	_, parseErr := requestURL.Parse(location)
	if parseErr == nil {
		t.Fatal("Expected the synthetic Location to be malformed")
	}
	err := redactRequestURL(&url.Error{
		Op:  "Get",
		URL: requestURL.String(),
		Err: fmt.Errorf("failed to parse Location header %q: %v", location, parseErr),
	})
	message := err.Error()
	if strings.Contains(message, "request-marker") {
		t.Error("The request URL still appears in the error")
	}
	if strings.Contains(message, "location-marker") {
		t.Error("The malformed Location still appears in the error")
	}
	if !strings.Contains(message, "Get") || !strings.Contains(message, "failed to parse Location header") {
		t.Errorf("Expected the HTTP operation and redirect parse diagnosis, got %q", message)
	}
}

func TestRedactRequestURL_PreservesOtherCause(t *testing.T) {
	err := redactRequestURL(&url.Error{
		Op:  "Get",
		URL: "https://monit.example.invalid/request-marker",
		Err: context.DeadlineExceeded,
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Expected the timeout cause to remain available, got %v", err)
	}
}

func TestClient_FetchStatusReusesConnection(t *testing.T) {
	t.Parallel()
	peers := make(chan string, 2)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peers <- r.RemoteAddr
		_, _ = fmt.Fprint(w, `<monit><server><version>6.1.0</version></server></monit>`)
	}))
	defer server.Close()

	client := NewClient(config.Config{MonitScrapeURI: server.URL, IgnoreSSL: true})
	for range 2 {
		data, err := client.FetchStatus()
		if err != nil || !strings.Contains(string(data), "<version>6.1.0</version>") {
			t.Fatalf("FetchStatus returned %q, %v", data, err)
		}
	}
	if len(peers) != 2 {
		t.Fatalf("received %d requests, want 2", len(peers))
	}
	if first, second := <-peers, <-peers; first != second {
		t.Errorf("consecutive requests used different connections: %s, %s", first, second)
	}
}

func TestClient_FetchStatusNon2xx(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name        string
		status      int
		contentType string
		body        string
	}{
		{name: "bad request", status: http.StatusBadRequest, contentType: "text/plain", body: "Bad Request"},
		{
			name:        "Monit authentication error",
			status:      http.StatusUnauthorized,
			contentType: "text/html",
			body:        "<html><head><title>401 Unauthorized</title></head><body bgcolor=#FFFFFF><h2>Unauthorized</h2></body></html>",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", test.contentType)
				w.WriteHeader(test.status)
				_, _ = fmt.Fprint(w, test.body)
			}))
			defer server.Close()

			data, err := NewClient(config.Config{MonitScrapeURI: server.URL}).FetchStatus()
			if err == nil || !strings.Contains(err.Error(), strconv.Itoa(test.status)) {
				t.Errorf("expected the error to identify HTTP status %d, got %v", test.status, err)
			}
			if len(data) != 0 {
				t.Errorf("expected no status data, got %d bytes", len(data))
			}
		})
	}
}

// TestParseMonitStatus_Success verifies parsing a valid Monit XML.
func TestParseMonitStatus_Success(t *testing.T) {
	t.Log("Testing ParseMonitStatus with a valid XML string")

	mockXML := `<?xml version="1.0"?><monit><server><version>5.26.0</version></server><platform/><service type="0"><name>rootfs</name></service></monit>`
	monitData, err := ParseMonitStatus([]byte(mockXML))
	if err != nil {
		t.Fatalf("ParseMonitStatus failed: %v", err)
	}

	if len(monitData.Services) != 1 {
		t.Errorf("Expected 1 service, got %d", len(monitData.Services))
	}
	if monitData.Services[0].Name != "rootfs" {
		t.Errorf("Expected service name 'rootfs', got '%s'", monitData.Services[0].Name)
	}
}

func TestParseMonitStatus_Format2(t *testing.T) {
	report, err := ParseMonitStatus([]byte(`<monit version="6.1.0" incarnation="120"><server/><services><service name="worker"><type>3</type></service></services><servicegroups><servicegroup name="group"><service>worker</service></servicegroup></servicegroups></monit>`))
	if err != nil {
		t.Fatal(err)
	}
	if report.Server.Version != "6.1.0" || report.Server.Incarnation != "120" || len(report.Services) != 1 || report.Services[0].Name != "worker" || report.Services[0].Type != Process {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestParseMonitStatus_Error(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name         string
		body         string
		matchesCause func(error) bool
	}{
		{
			name: "truncated XML",
			body: "<monit><server>missing closing tags",
			matchesCause: func(err error) bool {
				var syntaxErr *xml.SyntaxError
				return errors.As(err, &syntaxErr)
			},
		},
		{
			name: "plain-text status",
			body: "Monit 5.25.3 uptime: 1m\n\nSystem 'status-probe'\n",
			matchesCause: func(err error) bool {
				return errors.Is(err, io.EOF)
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := ParseMonitStatus([]byte(test.body))
			if err == nil {
				t.Fatal("expected a parse error")
			}
			if !test.matchesCause(err) {
				t.Errorf("unexpected parse error cause: %v", err)
			}
			message := strings.ToLower(err.Error())
			if !strings.Contains(message, "monit") || !strings.Contains(message, "xml") {
				t.Errorf("expected Monit XML context in the error, got %v", err)
			}
		})
	}
}
