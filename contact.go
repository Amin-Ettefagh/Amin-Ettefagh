package main

import (
	"bytes"
	"cmp"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// mailer hands form messages to the mail server that hosts the mailbox, so no password is needed.
type mailer struct {
	addr, from, to string
	mu             sync.Mutex
	hits           map[string][]time.Time
}

func newMailer() *mailer {
	return &mailer{addr: env("SMTP_ADDR", "127.0.0.1:25"), from: env("MAIL_FROM", "website@aminettefagh.ir"), to: env("MAIL_TO", "contact@aminettefagh.ir"), hits: map[string][]time.Time{}}
}

// allow permits at most max events per key and hour.
func (m *mailer) allow(key string, max int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	cut := time.Now().Add(-time.Hour)
	for k, v := range m.hits {
		for len(v) > 0 && v[0].Before(cut) {
			v = v[1:]
		}
		if len(v) == 0 {
			delete(m.hits, k)
		} else {
			m.hits[k] = v
		}
	}
	if len(m.hits[key]) >= max {
		return false
	}
	m.hits[key] = append(m.hits[key], time.Now())
	return true
}

func (m *mailer) message(name, email, phone, text, lang, ip string) []byte {
	id := make([]byte, 12)
	rand.Read(id)
	var b bytes.Buffer
	h := func(k, v string) { fmt.Fprintf(&b, "%s: %s\r\n", k, v) }
	h("From", (&mail.Address{Name: name, Address: m.from}).String())
	h("To", m.to)
	if email != "" {
		h("Reply-To", (&mail.Address{Name: name, Address: email}).String())
	}
	h("Subject", mime.BEncoding.Encode("utf-8", "Website message from "+name))
	h("Date", time.Now().Format(time.RFC1123Z))
	h("Message-ID", "<"+hex.EncodeToString(id)+"@aminettefagh.ir>")
	h("MIME-Version", "1.0")
	h("Content-Type", "text/plain; charset=utf-8")
	h("Content-Transfer-Encoding", "base64")
	b.WriteString("\r\n")
	body := base64.StdEncoding.EncodeToString(fmt.Appendf(nil, "%s\r\n\r\n--\r\nName: %s\r\nEmail: %s\r\nPhone: %s\r\nPage: %s/%s\r\nIP: %s\r\n", text, name, cmp.Or(email, "-"), cmp.Or(phone, "-"), site, lang, ip))
	for len(body) > 76 {
		b.WriteString(body[:76] + "\r\n")
		body = body[76:]
	}
	b.WriteString(body + "\r\n")
	return b.Bytes()
}

func (m *mailer) send(msg []byte) error {
	conn, err := net.DialTimeout("tcp", m.addr, 8*time.Second)
	if err != nil {
		return err
	}
	conn.SetDeadline(time.Now().Add(25 * time.Second))
	c, err := smtp.NewClient(conn, "aminettefagh.ir")
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if err = c.Hello("aminettefagh.ir"); err != nil {
		return err
	}
	if err = c.Mail(m.from); err != nil {
		return err
	}
	if err = c.Rcpt(m.to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err = w.Write(msg); err != nil {
		return err
	}
	if err = w.Close(); err != nil {
		return err
	}
	c.Quit()
	return nil
}

func oneLine(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return ' '
		}
		return r
	}, s))
}

func validEmail(email string) bool {
	a, err := mail.ParseAddress(email)
	return err == nil && a.Address == email && strings.Contains(email[strings.LastIndex(email, "@"):], ".") && len(email) <= 200
}

func validText(name, text string) bool {
	return name != "" && text != "" && utf8.ValidString(name+text) && utf8.RuneCountInString(name) <= 100 && utf8.RuneCountInString(text) <= 5000
}

// contact answers JSON to the page's script and redirects plain form posts, so the form also works without JavaScript.
func (s *server) contact(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	lang := "en"
	reply := func(status int, code string) {
		if strings.Contains(r.Header.Get("Accept"), "application/json") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			json.NewEncoder(w).Encode(map[string]string{"result": code})
			return
		}
		http.Redirect(w, r, "/"+lang+"?form="+code+"#contact", http.StatusSeeOther)
	}
	if o := r.Header.Get("Origin"); o != "" {
		if u, err := url.Parse(o); err != nil || u.Host != r.Host {
			reply(http.StatusForbidden, "error")
			return
		}
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		reply(http.StatusBadRequest, "invalid")
		return
	}
	f := r.PostForm
	if f.Get("lang") == "fa" {
		lang = "fa"
	}
	if f.Get("website") != "" { // hidden field that only bots fill in
		reply(http.StatusOK, "ok")
		return
	}
	name, email, text := oneLine(f.Get("name")), strings.TrimSpace(f.Get("email")), strings.TrimSpace(f.Get("message"))
	tel, number := strings.TrimSpace(f.Get("phone")), ""
	if tel != "" && len(tel) <= 60 {
		if n, c := phone(s.countries, f.Get("country"), tel); n != "" {
			number = n + " (" + c.EN + ")"
		}
	}
	// an email address or a phone number is enough; whatever is filled in must be right
	for _, x := range []struct {
		bad  bool
		code string
	}{{!validText(name, text), "invalid"}, {email == "" && tel == "", "contact"}, {email != "" && !validEmail(email), "email"}, {tel != "" && number == "", "phone"}} {
		if x.bad {
			reply(http.StatusBadRequest, x.code)
			return
		}
	}
	ip := clientIP(r)
	if !s.mail.allow(ip, 5) || !s.mail.allow("all", 60) {
		reply(http.StatusTooManyRequests, "limit")
		return
	}
	if err := s.mail.send(s.mail.message(name, email, number, text, lang, ip)); err != nil {
		log.Printf("contact: delivery failed: %v", err)
		reply(http.StatusBadGateway, "error")
		return
	}
	reply(http.StatusOK, "ok")
}

// where tells the form which country to preselect.
func (s *server) where(w http.ResponseWriter, r *http.Request) {
	iso := r.Header.Get("CF-IPCountry")
	if iso == "" && s.geo.iran(r) {
		iso = "IR"
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"country": iso})
}
