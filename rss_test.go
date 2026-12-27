package main

import (
	"context"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"testing"
)

func TestPublicAddressBoundary(t *testing.T) {
	for _, raw := range []string{"127.0.0.1", "10.0.0.1", "172.16.1.1", "192.168.1.1", "169.254.169.254", "100.64.0.1", "::1", "::ffff:127.0.0.1", "fd00::1", "fe80::1", "64:ff9b::7f00:1"} {
		if publicIP(netip.MustParseAddr(raw)) {
			t.Errorf("accepted restricted address %s", raw)
		}
	}
	for _, raw := range []string{"1.1.1.1", "2606:4700:4700::1111"} {
		if !publicIP(netip.MustParseAddr(raw)) {
			t.Errorf("rejected public address %s", raw)
		}
	}
}
func TestURLBoundary(t *testing.T) {
	for _, raw := range []string{"file:///etc/passwd", "http://user@example.com", "https://example.com:5432", "//example.com", "ftp://example.com"} {
		u, err := url.Parse(raw)
		if err == nil && safeURL(u) == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}
func TestFeedDecoder(t *testing.T) {
	feed, err := decodeFeed(strings.NewReader(`<rss><channel><title>test &amp;amp; data</title><item><title>sample</title><description>text</description><link>https://example.com/a</link></item></channel></rss>`))
	if err != nil || feed.Channel.Title != "test & data" || len(feed.Channel.Item) != 1 {
		t.Fatal("feed not decoded")
	}
}
func TestRejectOversizeAndInvalidXML(t *testing.T) {
	for _, raw := range []string{strings.Repeat("a", maxFeed+1), "<wrong/>", "<rss><broken>"} {
		if _, err := decodeFeed(strings.NewReader(raw)); err == nil {
			t.Fatal("accepted invalid input")
		}
	}
}

type recordingTransport struct{ used *bool }

func (r recordingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	*r.used = true
	return nil, context.Canceled
}
func TestProxyScope(t *testing.T) {
	var direct, trusted bool
	rt := feedTransport{direct: recordingTransport{&direct}, trusted: recordingTransport{&trusted}}
	req, _ := http.NewRequest("GET", "https://www.wagslane.dev/index.xml", nil)
	_, _ = rt.RoundTrip(req)
	if !trusted || direct {
		t.Fatal("course origin did not use configured transport")
	}
	direct, trusted = false, false
	req, _ = http.NewRequest("GET", "https://www.wagslane.dev.evil.example/index.xml", nil)
	_, _ = rt.RoundTrip(req)
	if !direct || trusted {
		t.Fatal("arbitrary host reached configured proxy")
	}
}

func TestPublishedTimeFormats(t *testing.T) {
	for _, raw := range []string{"2025-01-02T15:04:05Z", "Thu, 02 Jan 2025 15:04:05 GMT", "Thu, 02 Jan 2025 15:04:05 +0000"} {
		value := publishedTime(raw)
		if !value.Valid || value.Time.Unix() != 1735830245 {
			t.Errorf("failed date parse: %s", raw)
		}
	}
	if publishedTime("invalid").Valid {
		t.Fatal("invented a date")
	}
}
func TestBoundedTextUnicode(t *testing.T) {
	if boundedText("Aé🚀Z", 3) != "Aé🚀" {
		t.Fatal("bad unicode truncation")
	}
}
