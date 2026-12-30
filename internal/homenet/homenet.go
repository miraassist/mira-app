// Package homenet says whether an address lies in the home network
// (docs/spec/third-party-mark.md, Addresses).
package homenet

import (
	"context"
	"net"
	"strings"
	"time"
)

// IP: loopback, private, link-local and similar addresses.
func IP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() || ip.IsMulticast() || ip.IsInterfaceLocalMulticast() ||
		// carrier-grade NAT, 100.64.0.0/10
		(ip.To4() != nil && ip.To4()[0] == 100 && ip.To4()[1]&0xc0 == 64)
}

// suffixes are the names used only in a home network.
var suffixes = []string{".local", ".lan", ".home", ".internal", ".home.arpa", ".fritz.box", ".localhost"}

// Name says it by the host's name or IP address alone; sure is false for a
// name that has to be resolved.
func Name(host string) (home, sure bool) {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if i := strings.IndexByte(host, '%'); i >= 0 {
		host = host[:i] // an IPv6 zone
	}
	if ip := net.ParseIP(host); ip != nil {
		return IP(ip), true
	}
	if !strings.Contains(host, ".") || host == "fritz.box" {
		return true, true
	}
	for _, s := range suffixes {
		if strings.HasSuffix(host, s) {
			return true, true
		}
	}
	return false, false
}

// lookupBound is how long a name's lookup may take.
const lookupBound = 2 * time.Second

// Lookup resolves a name; net.DefaultResolver.LookupIPAddr outside tests.
type Lookup func(ctx context.Context, host string) ([]net.IPAddr, error)

// Host says whether a host is in the home network, resolving a name when it
// must. With an error the host counts as one: a name that resolves to nothing
// cannot be told from one only the home network knows.
func Host(ctx context.Context, lookup Lookup, host string) (bool, error) {
	if home, sure := Name(host); sure {
		return home, nil
	}
	// real time: bounds a DNS lookup, no test waits for it.
	ctx, cancel := context.WithTimeout(ctx, lookupBound)
	defer cancel()
	ips, err := lookup(ctx, host)
	if err != nil {
		return true, err
	}
	for _, ip := range ips {
		if IP(ip.IP) {
			return true, nil
		}
	}
	return len(ips) == 0, nil
}
