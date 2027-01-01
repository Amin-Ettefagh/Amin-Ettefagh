// Personal website of Amin Ettefagh: two pre-rendered pages (/fa, /en), static files and a contact form, in one binary.
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"sort"
	"strings"
	"time"
)

//go:embed content static web
var files embed.FS

const (
	lastModified = "2027-01-01"
	heroHeight   = 1018
)

var (
	site  = strings.TrimSuffix(env("SITE_URL", "https://aminettefagh.ir"), "/")
	langs = []string{"fa", "en"}
)

type asset struct {
	raw, gz     []byte
	etag, ctype string
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func read(name string) []byte {
	b, err := files.ReadFile(name)
	check(err)
	return b
}

func sha(b []byte) []byte { s := sha256.Sum256(b); return s[:] }

func newAsset(b []byte, ctype string) *asset {
	a := &asset{raw: b, ctype: ctype, etag: hex.EncodeToString(sha(b)[:8])}
	if strings.HasPrefix(ctype, "text/") || strings.Contains(ctype, "json") || strings.Contains(ctype, "xml") {
		var buf bytes.Buffer
		w, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		check(err)
		w.Write(b)
		w.Close()
		a.gz = buf.Bytes()
	}
	return a
}

func (a *asset) serve(w http.ResponseWriter, r *http.Request, status int, cache string) {
	h := w.Header()
	h.Set("Content-Type", a.ctype)
	h.Set("Cache-Control", cache)
	etag, body := `"`+a.etag+`"`, a.raw
	if a.gz != nil {
		h.Add("Vary", "Accept-Encoding")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			h.Set("Content-Encoding", "gzip")
			etag, body = `"`+a.etag+`-gz"`, a.gz
		}
	}
	h.Set("ETag", etag)
	if status == 200 && strings.Contains(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Length", fmt.Sprint(len(body)))
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		w.Write(body)
	}
}

func ctype(name string) string {
	switch path.Ext(name) {
	case ".woff2":
		return "font/woff2"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	case ".ico":
		return "image/x-icon"
	case ".pdf":
		return "application/pdf"
	}
	if t := mime.TypeByExtension(path.Ext(name)); t != "" {
		return t
	}
	return "application/octet-stream"
}

type server struct {
	pages, notFound, static, root map[string]*asset
	csp                           string
	geo                           *geo
	mail                          *mailer
	countries                     []country
}

func newServer() *server {
	s := &server{pages: map[string]*asset{}, notFound: map[string]*asset{}, static: map[string]*asset{}, root: map[string]*asset{}, geo: newGeo(), mail: newMailer(), countries: loadCountries()}
	check(fs.WalkDir(files, "static", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			s.static[strings.TrimPrefix(p, "static/")] = newAsset(read(p), ctype(p))
		}
		return err
	}))
	s.static["icons.svg"] = newAsset(sprite(), "image/svg+xml")
	url := func(name string) string {
		a, ok := s.static[name]
		if !ok {
			log.Fatalf("missing static file %s", name)
		}
		return "/static/" + name + "?v=" + a.etag
	}

	head, app, css := bytes.TrimSpace(read("web/head.js")), bytes.TrimSpace(read("web/app.js")), read("web/style.css")
	for _, f := range []string{"opensans", "montserrat", "sahel-400", "sahel-700"} {
		css = bytes.ReplaceAll(css, []byte("{{"+f+"}}"), []byte(url("fonts/"+f+".woff2")))
	}
	css = bytes.ReplaceAll(css, []byte("{{map}}"), []byte(url("img/shape.webp")))
	css = bytes.ReplaceAll(css, []byte("{{wave}}"), []byte(url("img/shape-2.webp")))
	css = bytes.ReplaceAll(css, []byte("{{flags}}"), []byte(url("img/flags.webp")))
	css = minify(css)
	hash := func(b []byte) string { return "'sha256-" + base64.StdEncoding.EncodeToString(sha(b)) + "'" }
	s.csp = "default-src 'none'; script-src " + hash(head) + " " + hash(app) + "; style-src " + hash(css) +
		"; img-src 'self' data:; font-src 'self'; connect-src 'self'; manifest-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"

	tpl := template.Must(template.New("").Funcs(template.FuncMap{
		"url":  url,
		"num":  number,
		"host": func(u string) string { return strings.TrimPrefix(u, "https://") },
	}).ParseFS(files, "web/*.html"))

	all := map[string]map[string]any{}
	for _, l := range langs {
		var c map[string]any
		check(json.Unmarshal(read("content/"+l+".json"), &c))
		all[l] = c
	}
	for i, l := range langs {
		c := all[l]
		ld, err := json.Marshal(structuredData(l, c))
		check(err)
		c["otherLang"], c["site"] = langs[1-i], site
		for k, src := range map[string]string{"tlJobs": "jobs", "tlEdu": "edu", "tlMore": "more"} {
			c[k] = map[string]any{"lang": l, "items": c[src]}
		}
		c["heroH"], c["sorted"] = heroHeight, byName(s.countries, l)
		c["css"], c["head"], c["app"], c["jsonld"] = template.CSS(css), template.JS(head), template.JS(app), template.JS(ld)
		for name, dst := range map[string]map[string]*asset{"page.html": s.pages, "404.html": s.notFound} {
			var buf bytes.Buffer
			check(tpl.ExecuteTemplate(&buf, name, c))
			dst[l] = newAsset(squeeze(buf.Bytes()), "text/html; charset=utf-8")
		}
	}
	s.root["/robots.txt"] = newAsset([]byte("User-agent: *\nAllow: /\nDisallow: /api/\n\nSitemap: "+site+"/sitemap.xml\n"), "text/plain; charset=utf-8")
	s.root["/sitemap.xml"] = newAsset(sitemap(), "application/xml; charset=utf-8")
	s.root["/llms.txt"] = newAsset(llms(all), "text/plain; charset=utf-8")
	s.root["/site.webmanifest"] = newAsset([]byte(`{"name":"Amin Ettefagh","short_name":"Amin","start_url":"/","display":"browser","background_color":"#0c0d10","theme_color":"#0c0d10","icons":[{"src":"/static/img/icon-192.png","sizes":"192x192","type":"image/png"},{"src":"/static/img/icon-512.png","sizes":"512x512","type":"image/png"}]}`), "application/manifest+json")
	s.root["/b8dafe1a9247359ee43e8b5722df7bc0.txt"] = newAsset([]byte("b8dafe1a9247359ee43e8b5722df7bc0"), "text/plain; charset=utf-8") // IndexNow key (Bing, Yandex)
	s.root["/favicon.ico"] = s.static["img/favicon.ico"]
	return s
}

// sprite joins the brand icons into one cacheable SVG file.
func sprite() []byte {
	var icons map[string]string
	check(json.Unmarshal(read("content/icons.json"), &icons))
	keys := make([]string, 0, len(icons))
	for k := range icons {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	b := []byte(`<svg xmlns="http://www.w3.org/2000/svg">`)
	for _, k := range keys {
		b = fmt.Appendf(b, `<symbol id="%s" viewBox="0 0 24 24"><path d="%s"/></symbol>`, k, icons[k])
	}
	return append(b, "</svg>"...)
}

func number(lang string, i int) string {
	n := fmt.Sprintf("%02d", i+1)
	if lang == "fa" {
		n = strings.Map(func(r rune) rune { return r - '0' + '۰' }, n)
	}
	return n
}

// language picks the default language: the visitor's own choice, then the country (Iran: Persian, elsewhere: English).
func (s *server) language(r *http.Request) string {
	if c, err := r.Cookie("lang"); err == nil && (c.Value == "fa" || c.Value == "en") {
		return c.Value
	}
	if s.geo.iran(r) {
		return "fa"
	}
	return "en"
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", s.csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	p := r.URL.Path
	if p == "/api/country" {
		s.where(w, r)
		return
	}
	if p == "/api/contact" {
		s.contact(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		h.Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	switch p {
	case "/":
		h.Set("Cache-Control", "private, no-store")
		h.Set("Vary", "Cookie")
		http.Redirect(w, r, "/"+s.language(r), http.StatusFound)
		return
	case "/fa", "/en":
		h.Set("Content-Language", p[1:])
		s.pages[p[1:]].serve(w, r, 200, "public, max-age=300, stale-while-revalidate=86400, no-transform")
		return
	case "/fa/", "/en/":
		http.Redirect(w, r, p[:3], http.StatusMovedPermanently)
		return
	case "/index.html":
		http.Redirect(w, r, "/", http.StatusMovedPermanently)
		return
	case "/healthz":
		w.Write([]byte("ok"))
		return
	}
	if strings.HasPrefix(p, "/CV/") { // résumé addresses of the previous website
		http.Redirect(w, r, "/static/cv/Amin-Ettefagh-Resume-EN-2-pages.pdf", http.StatusMovedPermanently)
		return
	}
	if a := s.root[p]; a != nil {
		a.serve(w, r, 200, "public, max-age=3600")
		return
	}
	if a := s.static[strings.TrimPrefix(p, "/static/")]; a != nil && strings.HasPrefix(p, "/static/") {
		cache := "public, max-age=3600"
		if r.URL.Query().Get("v") == a.etag {
			cache = "public, max-age=31536000, immutable"
		}
		a.serve(w, r, 200, cache)
		return
	}
	lang := s.language(r)
	if strings.HasPrefix(p, "/fa/") || strings.HasPrefix(p, "/en/") {
		lang = p[1:3]
	}
	s.notFound[lang].serve(w, r, http.StatusNotFound, "no-store")
}

func main() {
	addr := env("ADDR", "127.0.0.1:18980")
	if len(os.Args) > 1 && os.Args[1] == "-health" {
		c := http.Client{Timeout: 3 * time.Second}
		if res, err := c.Get("http://" + addr + "/healthz"); err != nil || res.StatusCode != 200 {
			os.Exit(1)
		}
		return
	}
	srv := &http.Server{Addr: addr, Handler: newServer(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 90 * time.Second, MaxHeaderBytes: 16 << 10}
	log.Printf("listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
