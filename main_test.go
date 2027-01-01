package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

func get(s http.Handler, path string, h ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	for i := 0; i < len(h); i += 2 {
		r.Header.Set(h[i], h[i+1])
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestDefaultLanguage(t *testing.T) {
	s := newServer()
	for _, c := range []struct{ want, k, v, cookie string }{
		{"/fa", "X-Real-IP", "2.144.1.1", ""}, {"/en", "X-Real-IP", "8.8.8.8", ""}, {"/en", "X-Real-IP", "2001:4860:4860::8888", ""},
		{"/fa", "CF-IPCountry", "IR", ""}, {"/en", "CF-IPCountry", "DE", ""}, {"/en", "X-Real-IP", "bad", ""},
		{"/en", "X-Real-IP", "2.144.1.1", "lang=en"}, {"/fa", "X-Real-IP", "8.8.8.8", "lang=fa"}, {"/fa", "X-Real-IP", "2.144.1.1", "lang=xx"},
	} {
		w := get(s, "/", c.k, c.v, "Cookie", c.cookie)
		if w.Code != 302 || w.Header().Get("Location") != c.want {
			t.Errorf("%+v: got %d %s", c, w.Code, w.Header().Get("Location"))
		}
	}
	if g := s.geo; g.contains(netip.MustParseAddr("0.0.0.0")) || g.contains(netip.MustParseAddr("255.255.255.255")) || !g.contains(netip.MustParseAddr("::ffff:2.144.0.1")) {
		t.Error("range edges")
	}
}

func TestPages(t *testing.T) {
	s := newServer()
	ref := regexp.MustCompile(`(?:href|src)="(/[^"#]*)`)
	for _, l := range langs {
		w := get(s, "/"+l)
		body := w.Body.String()
		for _, x := range []string{`<html lang="` + l + `"`, `rel="canonical" href="https://aminettefagh.ir/` + l + `"`, `hreflang="x-default"`, "https://dropo.ir", "application/ld+json"} {
			if !strings.Contains(body, x) {
				t.Errorf("%s: missing %s", l, x)
			}
		}
		for _, x := range []string{"<no value>", "ZgotmplZ", " style=\"", ".docx"} {
			if strings.Contains(body, x) {
				t.Errorf("%s: contains %q", l, x)
			}
		}
		if n := strings.Count(body, "<h1"); n != 1 {
			t.Errorf("%s: %d h1", l, n)
		}
		if n := strings.Count(body, "download="); n != 3 {
			t.Errorf("%s: %d résumés", l, n)
		}
		if other := map[string]string{"fa": "Resume-EN", "en": "Resume-FA"}[l]; strings.Contains(body, other) {
			t.Errorf("%s offers the other language's résumé", l)
		}
		_, ld, _ := strings.Cut(body, `ld+json">`)
		ld, _, _ = strings.Cut(ld, "</script>")
		if !json.Valid([]byte(ld)) {
			t.Errorf("%s: invalid JSON-LD", l)
		}
		ids := map[string]bool{}
		for _, m := range regexp.MustCompile(` id="([^"]+)"`).FindAllStringSubmatch(body, -1) {
			if ids[m[1]] {
				t.Errorf("%s: duplicate id %s", l, m[1])
			}
			ids[m[1]] = true
		}
		for _, m := range regexp.MustCompile(`href="#([^"]+)"`).FindAllStringSubmatch(body, -1) {
			if !ids[m[1]] {
				t.Errorf("%s: broken anchor %s", l, m[1])
			}
		}
		for _, m := range ref.FindAllStringSubmatch(body, -1) {
			if c := get(s, m[1]).Code; c != 200 {
				t.Errorf("%s: %s gives %d", l, m[1], c)
			}
		}
		// Every inline script and style must match the hashes in the policy.
		for _, m := range regexp.MustCompile(`(?s)<(?:script|style)>(.*?)</`).FindAllStringSubmatch(body, -1) {
			if !strings.Contains(w.Header().Get("Content-Security-Policy"), base64.StdEncoding.EncodeToString(sha([]byte(m[1])))) {
				t.Errorf("%s: blocked by CSP: %.60s", l, m[1])
			}
		}
	}
}

func TestRoutes(t *testing.T) {
	s := newServer()
	for p, code := range map[string]int{"/fa/": 301, "/robots.txt": 200, "/sitemap.xml": 200, "/llms.txt": 200, "/site.webmanifest": 200, "/favicon.ico": 200, "/CV/AminEttefagh.pdf": 301, "/nope": 404, "/fa/nope": 404, "/static/": 404, "/static/../main.go": 404, "/api/contact": 405, "/healthz": 200} {
		if w := get(s, p); w.Code != code {
			t.Errorf("%s: %d, want %d", p, w.Code, code)
		}
	}
	if err := xml.Unmarshal(get(s, "/sitemap.xml").Body.Bytes(), new(struct{})); err != nil {
		t.Error(err)
	}
	w := get(s, "/en", "Accept-Encoding", "gzip")
	if w.Header().Get("Content-Encoding") != "gzip" || get(s, "/en", "Accept-Encoding", "gzip", "If-None-Match", w.Header().Get("ETag")).Code != 304 {
		t.Error("compression or ETag")
	}
}

// fakeSMTP accepts messages and hands them over on a channel.
func fakeSMTP(t *testing.T) (string, chan string) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	got := make(chan string, 9)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			io.WriteString(c, "220 test\r\n")
			b := bufio.NewReader(c)
			for {
				line, err := b.ReadString('\n')
				if err != nil {
					break
				}
				if strings.HasPrefix(line, "DATA") {
					io.WriteString(c, "354 go\r\n")
					var m strings.Builder
					for line, err = b.ReadString('\n'); err == nil && line != ".\r\n"; line, err = b.ReadString('\n') {
						m.WriteString(line)
					}
					got <- m.String()
				}
				io.WriteString(c, "250 ok\r\n")
			}
			c.Close()
		}
	}()
	return l.Addr().String(), got
}

func post(s http.Handler, ip, origin string, kv ...string) *httptest.ResponseRecorder {
	f := url.Values{"name": {"سارا"}, "email": {"sara@example.com"}, "message": {"سلام\nHello"}, "lang": {"fa"}}
	for i := 0; i < len(kv); i += 2 {
		f.Set(kv[i], kv[i+1])
	}
	r := httptest.NewRequest("POST", "/api/contact", strings.NewReader(f.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("X-Real-IP", ip)
	r.Header.Set("Origin", origin)
	if ip != "nojs" {
		r.Header.Set("Accept", "application/json")
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestContact(t *testing.T) {
	s := newServer()
	addr, got := fakeSMTP(t)
	s.mail.addr = addr
	const ok = "http://example.com"
	if w := post(s, "1.1.1.1", ok, "name", "Sara\r\nBcc: x@evil.test"); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	select {
	case m := <-got:
		head, body, _ := strings.Cut(m, "\r\n\r\n")
		text, _ := base64.StdEncoding.DecodeString(strings.ReplaceAll(body, "\r\n", ""))
		if strings.Contains(head, "\r\nBcc:") || !strings.Contains(head, "<sara@example.com>") || !strings.Contains(string(text), "سلام\nHello") {
			t.Errorf("message:\n%s\n%s", head, text)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no message")
	}
	for _, c := range [][]string{{"email", "bad"}, {"email", "a@b"}, {"email", "x@y.z, q@w.e"}, {"email", ""}, {"email", "", "phone", "123", "country", "IR"}, {"phone", "9365105719"}, {"phone", "call me", "country", "IR"}, {"name", " "}, {"message", ""}, {"message", strings.Repeat("a", 5001)}} {
		if w := post(s, "1.1.1.2", ok, c...); w.Code != 400 {
			t.Errorf("%.40v: %d", c, w.Code)
		}
	}
	if w := post(s, "1.1.1.3", "https://evil.test"); w.Code != 403 {
		t.Error("foreign origin", w.Code)
	}
	if w := post(s, "1.1.1.4", ok, "website", "spam"); w.Code != 200 || len(got) != 0 {
		t.Error("trap field")
	}
	if w := post(s, "nojs", ok); w.Code != 303 || w.Header().Get("Location") != "/fa?form=ok#contact" {
		t.Error("plain form", w.Code, w.Header())
	}
	for i := 0; i < 6; i++ {
		if w := post(s, "1.1.1.5", ok); (w.Code == 429) != (i == 5) {
			t.Errorf("limit %d: %d", i, w.Code)
		}
	}
	s.mail.addr = "127.0.0.1:1"
	if w := post(s, "1.1.1.6", ok); w.Code != 502 {
		t.Error("mail server down", w.Code)
	}
}

func TestContactPhoneOnly(t *testing.T) {
	s := newServer()
	addr, got := fakeSMTP(t)
	s.mail.addr = addr
	if w := post(s, "2.2.2.2", "http://example.com", "email", "", "phone", "۰۹۱۲ ۳۴۵ ۶۷۸۹", "country", "IR"); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	head, body, _ := strings.Cut(<-got, "\r\n\r\n")
	text, _ := base64.StdEncoding.DecodeString(strings.ReplaceAll(body, "\r\n", ""))
	if strings.Contains(head, "Reply-To") || !strings.Contains(string(text), "Phone: +989123456789 (Iran)") {
		t.Errorf("message:\n%s\n%s", head, text)
	}
}

func TestPhone(t *testing.T) {
	list := loadCountries()
	for _, c := range [][4]string{
		{"IR", "0912 345 6789", "+989123456789", "IR"}, {"IR", "9123456789", "+989123456789", "IR"}, {"IR", "+98 (0)912-345-6789", "+989123456789", "IR"},
		{"", "00989123456789", "+989123456789", "IR"}, {"", "9123456789", "", ""}, {"IR", "912345678", "", ""}, {"IR", "0912345678", "", ""},
		{"IR", "+1 201 555 0123", "+12015550123", "US"}, {"CA", "+1 506 234 5678", "+15062345678", "CA"}, {"US", "1 201 555 0123", "+12015550123", "US"},
		{"IT", "06 1234 5678", "+390612345678", "IT"}, {"RU", "8 912 345 67 89", "+79123456789", "RU"}, {"HU", "06 20 123 4567", "+36201234567", "HU"},
		{"GB", "07400 123456", "+447400123456", "GB"}, {"XX", "1", "", ""}, {"IR", "+", "", ""}, {"IR", "0912x3456789", "", ""},
	} {
		if n, got := phone(list, c[0], c[1]); n != c[2] || got.ISO != c[3] {
			t.Errorf("%q: %q %q", c, n, got.ISO)
		}
	}
	// every country accepts its own example, typed with and without the trunk prefix and with the dial code
	for _, c := range list {
		want := "+" + c.Dial + digits(c.Ex)
		for _, in := range []string{c.Ex, c.Trunk + " " + c.Ex, "+" + c.Dial + " " + c.Ex} {
			if n, _ := phone(list, c.ISO, in); n != want {
				t.Errorf("%s %q: %q, want %q", c.ISO, in, n, want)
			}
		}
	}
}
