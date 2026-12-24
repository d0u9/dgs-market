package guard

import (
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// publicHosts are the sites this repository may name. Any other host is invented,
// under example.test.
var publicHosts = []string{"biomejs.dev", "bugs.webkit.org", "gcr.io", "ghcr.io", "github.com", "www.tradingview.com", "www.w3.org"}

var (
	links     = regexp.MustCompile(`\b[a-z][a-z+]*://[^\s"'<>()\x60]+`)
	domains   = regexp.MustCompile(`(?i)\b([a-z0-9-]+\.)+(com|net|org|cc|cn|io|me|app|dev|lan|home|internal)\b`)
	addresses = regexp.MustCompile(`\b\d{1,3}(\.\d{1,3}){3}\b`)
	mails     = regexp.MustCompile(`[\w.%+-]+@[\w-]+(\.[\w-]+)*\.[a-z]{2,}\b`)
	homes     = regexp.MustCompile(`/(Users|home)/\w+|\b[A-Z]:\\\\?Users`)
)

func publicHost(host string) bool {
	if ip, err := netip.ParseAddr(host); err == nil {
		return publicAddress(ip)
	}
	return host == "localhost" || host == "example.test" || strings.HasSuffix(host, ".example.test") || slices.Contains(publicHosts, host)
}

// publicAddress: the only addresses to write here are this machine and any.
func publicAddress(ip netip.Addr) bool { return ip.IsLoopback() || ip.IsUnspecified() }

// private returns what in a text belongs to somebody.
func private(text string) []string {
	var out []string
	for _, l := range links.FindAllString(text, -1) {
		if u, err := url.Parse(l); err != nil || !publicHost(u.Hostname()) {
			out = append(out, l)
		}
	}
	for _, d := range domains.FindAllString(text, -1) {
		if !publicHost(strings.ToLower(d)) {
			out = append(out, d)
		}
	}
	for _, a := range addresses.FindAllString(text, -1) {
		if ip, err := netip.ParseAddr(a); err == nil && !publicAddress(ip) {
			out = append(out, a)
		}
	}
	for _, m := range mails.FindAllString(text, -1) {
		if m != "git@github.com" { // the user of every clone address
			out = append(out, m)
		}
	}
	return append(out, homes.FindAllString(text, -1)...)
}

// TestPrivate: no file names a real host, address, mail or user's directory.
func TestPrivate(t *testing.T) {
	for p, text := range texts(t) {
		for _, found := range private(text) {
			t.Errorf("%s: %s", p, found)
		}
	}
}

// TestPrivateFinds: the check above sees what it is for. The examples are put
// together here, so that this file passes it.
func TestPrivateFinds(t *testing.T) {
	for _, s := range []string{
		"https" + "://quotes.invalid/a", "http" + "://10.0" + ".0.7:80/", "at 192.168" + ".1.2.", "somebody" + "@quotes.shop",
		"host: quotes" + "." + "org", "quotes" + "." + "lan:80", "/Us" + "ers/somebody/x", "/ho" + "me/somebody",
	} {
		if len(private(s)) == 0 {
			t.Errorf("%q passes", s)
		}
	}
	for _, s := range []string{"https://a.example.test/x", "http://127.0.0.1:8080", "0.0.0.0:80", "version 5.4.0", "name@v1"} {
		if got := private(s); len(got) > 0 {
			t.Errorf("%q: %v", s, got)
		}
	}
}
