package main

import (
	"net"
	"net/http"
	"net/netip"
	"sort"
	"strings"
)

// geo answers one question, "is this address in Iran?", from content/ir4.txt and content/ir6.txt (ranges by ipdeny.com).
type geo struct{ nets []netip.Prefix }

func newGeo() *geo {
	g := &geo{}
	for _, f := range []string{"content/ir4.txt", "content/ir6.txt"} {
		for _, line := range strings.Fields(string(read(f))) {
			g.nets = append(g.nets, netip.MustParsePrefix(line).Masked())
		}
	}
	sort.Slice(g.nets, func(i, j int) bool { return g.nets[i].Addr().Less(g.nets[j].Addr()) })
	return g
}

func (g *geo) contains(ip netip.Addr) bool {
	ip = ip.Unmap()
	i := sort.Search(len(g.nets), func(i int) bool { return ip.Less(g.nets[i].Addr()) })
	return i > 0 && g.nets[i-1].Contains(ip)
}

func (g *geo) iran(r *http.Request) bool {
	if c := r.Header.Get("CF-IPCountry"); c != "" && c != "XX" {
		return c == "IR"
	}
	ip, err := netip.ParseAddr(clientIP(r))
	return err == nil && g.contains(ip)
}

// clientIP trusts X-Real-IP because only nginx on the same machine can reach this server.
func clientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}
