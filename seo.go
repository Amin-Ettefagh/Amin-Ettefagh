package main

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

var (
	cssNote  = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssSpace = regexp.MustCompile(`\s+`)
	cssPunct = regexp.MustCompile(`\s*([{};,>])\s*`)
	// A Persian comma right after a Latin word needs a right-to-left mark to stay on the correct side.
	latinComma = regexp.MustCompile(`([A-Za-z0-9])،`)
	htmlSpace  = regexp.MustCompile(`\s*\n\s*`)
)

func minify(b []byte) []byte {
	b = cssSpace.ReplaceAll(cssNote.ReplaceAll(b, nil), []byte(" "))
	b = cssPunct.ReplaceAll(b, []byte("$1"))
	return bytes.TrimSpace(bytes.ReplaceAll(b, []byte(": "), []byte(":")))
}

// squeeze removes indentation from the body; scripts and styles stay as they are because the CSP holds their hashes.
func squeeze(b []byte) []byte {
	i, j := bytes.Index(b, []byte("<body")), bytes.LastIndex(b, []byte("<script>"))
	if i < 0 || j < i {
		return b
	}
	out := append([]byte{}, b[:i]...)
	out = append(out, htmlSpace.ReplaceAll(b[i:j], []byte("\n"))...)
	out = latinComma.ReplaceAll(out, []byte("$1\u200f،"))
	return append(out, b[j:]...)
}

func list(c map[string]any, k string) []map[string]any {
	var out []map[string]any
	for _, v := range c[k].([]any) {
		out = append(out, v.(map[string]any))
	}
	return out
}

func structuredData(lang string, c map[string]any) any {
	type m = map[string]any
	ui := c["ui"].(m)
	person, page := m{"@id": site + "/#person"}, site+"/"+lang
	names := []string{"Amin Ettefagh", "امین اتفاق"}
	var same, knows, items, faq []any
	for _, x := range list(c, "social") {
		switch x["icon"] {
		case "coffee", "discord", "telegram", "whatsapp":
		default:
			same = append(same, x["url"])
		}
	}
	for _, x := range list(c, "skills") {
		knows = append(knows, x["v"].([]any)...)
	}
	for i, x := range list(c, "projects") {
		p := m{"@type": "CreativeWork", "name": x["name"], "description": x["text"], "author": person}
		if x["url"] != "" {
			p["url"] = x["url"]
		}
		items = append(items, m{"@type": "ListItem", "position": i + 1, "item": p})
	}
	for _, x := range list(c, "faq") {
		faq = append(faq, m{"@type": "Question", "name": x["q"], "acceptedAnswer": m{"@type": "Answer", "text": x["a"]}})
	}
	job, edu := list(c, "jobs")[0], list(c, "edu")
	return m{"@context": "https://schema.org", "@graph": []any{
		m{"@type": "WebSite", "@id": site + "/#website", "url": site + "/", "name": ui["name"], "alternateName": names, "inLanguage": langs, "publisher": person},
		m{"@type": "ProfilePage", "@id": page, "url": page, "name": ui["title"], "description": ui["desc"], "inLanguage": lang, "dateModified": lastModified, "isPartOf": m{"@id": site + "/#website"}, "mainEntity": person},
		m{"@type": "Person", "@id": person["@id"], "name": ui["name"], "alternateName": names, "jobTitle": ui["role"], "description": ui["desc"], "url": site + "/", "image": site + "/static/img/amin-ettefagh.jpg",
			"email": "mailto:contact@aminettefagh.ir", "telephone": "+989365105719",
			"address":  m{"@type": "PostalAddress", "addressLocality": "Karaj", "addressRegion": "Alborz", "addressCountry": "IR"},
			"worksFor": m{"@type": "Organization", "name": job["company"], "url": job["url"]},
			"alumniOf": m{"@type": "CollegeOrUniversity", "name": edu[1]["org"]}, "affiliation": m{"@type": "CollegeOrUniversity", "name": edu[0]["org"]},
			"knowsAbout": knows, "knowsLanguage": langs, "sameAs": same},
		m{"@type": "ItemList", "@id": page + "#projects", "name": ui["projTitle"], "itemListElement": items},
		m{"@type": "FAQPage", "@id": page + "#faq", "inLanguage": lang, "mainEntity": faq},
	}}
}

func sitemap() []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">` + "\n")
	for _, l := range langs {
		fmt.Fprintf(&b, "<url><loc>%s/%s</loc><lastmod>%s</lastmod>", site, l, lastModified)
		for _, x := range langs {
			fmt.Fprintf(&b, `<xhtml:link rel="alternate" hreflang="%s" href="%s/%s"/>`, x, site, x)
		}
		fmt.Fprintf(&b, `<xhtml:link rel="alternate" hreflang="x-default" href="%s/"/><image:image><image:loc>%s/static/img/amin-ettefagh.jpg</image:loc></image:image></url>`+"\n", site, site)
	}
	b.WriteString("</urlset>\n")
	return []byte(b.String())
}

// llms builds /llms.txt, a plain summary for AI assistants and answer engines.
func llms(all map[string]map[string]any) []byte {
	var b strings.Builder
	for _, l := range []string{"en", "fa"} {
		c := all[l]
		ui := c["ui"].(map[string]any)
		mark := "#"
		if l == "fa" {
			mark = "\n---\n\n##"
		}
		fmt.Fprintf(&b, "%s %s\n\n> %s\n\n", mark, ui["name"], ui["desc"])
		for _, p := range c["about"].([]any) {
			fmt.Fprintf(&b, "%s\n\n", p)
		}
		fmt.Fprintf(&b, "## %s\n\n", ui["projSub"])
		for _, x := range list(c, "projects") {
			name := x["name"]
			if x["url"] != "" {
				name = fmt.Sprintf("[%s](%s)", name, x["url"])
			}
			fmt.Fprintf(&b, "- %s: %s. %s\n", name, x["sub"], x["text"])
		}
		fmt.Fprintf(&b, "\n## %s\n\n", ui["expTitle"])
		for _, x := range list(c, "jobs") {
			fmt.Fprintf(&b, "- %s, [%s](%s), %s\n", x["title"], x["company"], x["url"], x["dates"])
		}
		fmt.Fprintf(&b, "\n## %s\n\n- %s/%s\n- contact@aminettefagh.ir\n", ui["contactTitle"], site, l)
		for _, x := range list(c, "cv") {
			fmt.Fprintf(&b, "- [%s: %s](%s/static/cv/%s.pdf)\n", ui["cv"], x["title"], site, x["file"])
		}
	}
	return []byte(b.String())
}
