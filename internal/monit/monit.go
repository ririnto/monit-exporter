// Package monit fetches and parses Monit status reports.
package monit

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ririnto/monit-exporter/internal/config"
	"github.com/sirupsen/logrus"
	"golang.org/x/net/html/charset"
)

// Client fetches status from one configured Monit endpoint.
type Client struct {
	cfg  config.Config
	http http.Client
}

// NewClient creates a connection pool scoped to this target and its TLS settings.
func NewClient(cfg config.Config) *Client {
	return &Client{cfg: cfg, http: http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: cfg.IgnoreSSL},
			IdleConnTimeout: 90 * time.Second,
		},
	}}
}

// FetchStatus requests a fresh XML report, reusing an idle connection if possible.
func (c *Client) FetchStatus() ([]byte, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, c.cfg.MonitScrapeURI, nil)
	if err != nil {
		err = redactRequestURL(err)
		logrus.Errorf("FetchStatus: failed to create HTTP request: %v", err)
		return nil, fmt.Errorf("unable to create request: %w", err)
	}
	req.SetBasicAuth(c.cfg.MonitUser, c.cfg.MonitPassword)

	resp, err := c.http.Do(req)
	if err != nil {
		err = redactRequestURL(err)
		logrus.Errorf("FetchStatus: HTTP request failed: %v", err)
		return nil, fmt.Errorf("unable to fetch Monit status: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			logrus.Warnf("FetchStatus: failed to close response body: %v", cerr)
		}
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		logrus.Errorf("FetchStatus: non-2xx status code: %d", resp.StatusCode)
		return nil, fmt.Errorf("monit returned non-2xx status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		logrus.Errorf("FetchStatus: failed to read response body: %v", err)
		return nil, fmt.Errorf("unable to read Monit status: %w", err)
	}
	logrus.Debugf("FetchStatus: successfully received response (%d bytes)", len(data))
	return data, nil
}

func redactRequestURL(err error) error {
	if urlErr, ok := err.(*url.Error); ok {
		redacted := *urlErr
		redacted.URL = "[redacted]"
		const locationParseErrorPrefix = "failed to parse Location header "
		if strings.HasPrefix(redacted.Err.Error(), locationParseErrorPrefix) {
			redacted.Err = errors.New(locationParseErrorPrefix + "[redacted]")
		}
		return &redacted
	}
	return err
}

// ParseMonitStatus parses the XML data and returns a Monit struct.
func ParseMonitStatus(data []byte) (Monit, error) {
	logrus.Debug("ParseMonitStatus: starting XML parsing")
	var report struct {
		Monit
		Version     string `xml:"version,attr"`
		Incarnation string `xml:"incarnation,attr"`
		Services2   []struct {
			Service
			NameAttr    string      `xml:"name,attr"`
			TypeElement ServiceType `xml:"type"`
		} `xml:"services>service"`
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charset.NewReaderLabel

	if err := decoder.Decode(&report); err != nil {
		logrus.Errorf("ParseMonitStatus: XML parsing failed: %v", err)
		return Monit{}, fmt.Errorf("failed to parse Monit XML: %w", err)
	}
	if report.Version != "" {
		report.Server.Version = report.Version
		report.Server.Incarnation = report.Incarnation
	}
	for i := range report.Services2 {
		s := &report.Services2[i]
		s.Type, s.Name = s.TypeElement, s.NameAttr
		report.Services = append(report.Services, s.Service)
	}
	return report.Monit, nil
}
