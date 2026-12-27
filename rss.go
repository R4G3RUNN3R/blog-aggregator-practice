package main

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
	"unicode"
)

type RSSFeed struct {
	XMLName xml.Name `xml:"rss"`
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}
type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

const maxFeed = 4 << 20

func safeURL(u *url.URL) error {
	if u == nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.Opaque != "" || (u.Port() != "" && u.Port() != "443" && u.Port() != "80") {
		return errors.New("invalid feed URL")
	}
	return nil
}
func publicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLoopback() || ip.IsUnspecified() {
		return false
	}
	for _, network := range []string{"100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "2001:db8::/32", "64:ff9b::/96", "64:ff9b:1::/48", "2002::/16", "2001::/32"} {
		if netip.MustParsePrefix(network).Contains(ip) {
			return false
		}
	}
	return true
}
func publicDial(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(ips) == 0 {
		return nil, errors.New("feed DNS lookup failed")
	}
	for _, ip := range ips {
		if !publicIP(ip) {
			return nil, errors.New("non-public feed address rejected")
		}
	}
	d := &net.Dialer{Timeout: 5 * time.Second}
	for _, ip := range ips {
		conn, err := d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
	}
	return nil, errors.New("feed connection failed")
}
func plainTerminal(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, s)
}
func decodeFeed(r io.Reader) (*RSSFeed, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxFeed+1))
	if err != nil || len(raw) > maxFeed {
		return nil, errors.New("feed too large or unreadable")
	}
	var feed RSSFeed
	if err = xml.Unmarshal(raw, &feed); err != nil {
		return nil, errors.New("invalid RSS document")
	}
	feed.Channel.Title = plainTerminal(html.UnescapeString(feed.Channel.Title))
	feed.Channel.Description = plainTerminal(html.UnescapeString(feed.Channel.Description))
	feed.Channel.Link = plainTerminal(feed.Channel.Link)
	for i := range feed.Channel.Item {
		item := &feed.Channel.Item[i]
		item.Title = plainTerminal(html.UnescapeString(item.Title))
		item.Description = plainTerminal(html.UnescapeString(item.Description))
		item.Link = plainTerminal(item.Link)
		item.PubDate = plainTerminal(item.PubDate)
	}
	return &feed, nil
}
func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	u, err := url.Parse(feedURL)
	if err != nil {
		return nil, errors.New("invalid feed URL")
	}
	if err = safeURL(u); err != nil {
		return nil, err
	}
	direct := &http.Transport{DialContext: publicDial, TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 8 * time.Second}
	defer direct.CloseIdleConnections()
	trusted := &http.Transport{Proxy: http.ProxyFromEnvironment, TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 8 * time.Second}
	defer trusted.CloseIdleConnections()
	rt := feedTransport{direct: direct, trusted: trusted}
	client := &http.Client{Transport: rt, Timeout: 15 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 4 {
			return errors.New("too many redirects")
		}
		return safeURL(req.URL)
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, errors.New("invalid feed request")
	}
	req.Header.Set("User-Agent", "gator")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("feed request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("feed returned HTTP %d", resp.StatusCode)
	}
	return decodeFeed(resp.Body)
}

type feedTransport struct{ direct, trusted http.RoundTripper }

func (t feedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := safeURL(r.URL); err != nil {
		return nil, err
	}
	// Only explicitly enumerated public training origins use the platform's configured proxy.
	if r.URL.Scheme == "https" && r.URL.User == nil {
		switch strings.ToLower(r.URL.Host) {
		case "www.wagslane.dev", "hnrss.org", "news.ycombinator.com", "techcrunch.com":
			return t.trusted.RoundTrip(r)
		}
	}
	return t.direct.RoundTrip(r)
}
