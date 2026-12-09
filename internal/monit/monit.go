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

// FetchMonitStatus sends an HTTP GET request to the Monit endpoint and returns the response body.
func FetchMonitStatus(cfg *config.Config) ([]byte, error) {
	logrus.Debugf("FetchMonitStatus: IgnoreSSL=%t", cfg.IgnoreSSL)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", cfg.MonitScrapeURI, nil)
	if err != nil {
		err = redactRequestURL(err)
		logrus.Errorf("FetchMonitStatus: failed to create HTTP request: %v", err)
		return nil, fmt.Errorf("unable to create request: %w", err)
	}
	req.SetBasicAuth(cfg.MonitUser, cfg.MonitPassword)

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: cfg.IgnoreSSL},
	}
	client := &http.Client{Transport: tr}

	logrus.Debug("FetchMonitStatus: sending request to Monit")
	resp, err := client.Do(req)
	if err != nil {
		err = redactRequestURL(err)
		logrus.Errorf("FetchMonitStatus: HTTP request failed: %v", err)
		return nil, fmt.Errorf("unable to fetch Monit status: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			logrus.Warnf("FetchMonitStatus: failed to close response body: %v", cerr)
		}
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		logrus.Errorf("FetchMonitStatus: non-2xx status code: %d", resp.StatusCode)
		return nil, fmt.Errorf("monit returned non-2xx status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		logrus.Errorf("FetchMonitStatus: failed to read response body: %v", err)
		return nil, fmt.Errorf("unable to read Monit status: %w", err)
	}
	logrus.Debugf("FetchMonitStatus: successfully received response (%d bytes)", len(data))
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
