package main

import (
	"encoding/json"
	"slices"
	"strings"
)

// country is one row of content/countries.json: dial code, trunk prefix ("0" in 0912…), lengths of the
// number after the dial code (libphonenumber) and the position of its flag in static/img/flags.webp.
type country struct {
	ISO   string `json:"iso"`
	Dial  string `json:"dial"`
	Trunk string `json:"trunk"`
	Len   []int  `json:"len"`
	Ex    string `json:"ex"`
	EN    string `json:"en"`
	FA    string `json:"fa"`
	Flag  int    `json:"flag"`
	Main  bool   `json:"main"` // the default among countries that share a dial code
}

func loadCountries() []country {
	var c []country
	check(json.Unmarshal(read("content/countries.json"), &c))
	return c
}

// digits keeps the digits of s, turning Persian and Arabic ones into 0-9.
func digits(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9':
			return r
		case r >= '۰' && r <= '۹':
			return r - '۰' + '0'
		case r >= '٠' && r <= '٩':
			return r - '٠' + '0'
		}
		return -1
	}, s)
}

// phone turns what the visitor typed into an international number, or returns "" when it cannot be one.
// A number typed with + or 00 wins over the chosen country. web/app.js follows the same rules.
func phone(list []country, iso, s string) (number string, c country) {
	for _, r := range s {
		if !strings.ContainsRune("+-(). /\u00a0\u200c\u200e\u200f\u202a\u202c", r) && digits(string(r)) == "" {
			return "", c
		}
	}
	n := digits(s)
	intl := strings.HasPrefix(strings.TrimLeft(s, " (\u200e\u200f\u202a"), "+")
	if !intl && strings.HasPrefix(n, "00") {
		n, intl = n[2:], true
	}
	for _, x := range list {
		if !intl && x.ISO == iso || intl && strings.HasPrefix(n, x.Dial) && (len(x.Dial) > len(c.Dial) || x.Dial == c.Dial && (x.ISO == iso || x.Main && c.ISO != iso)) {
			c = x
		}
	}
	if c.ISO == "" {
		return "", c
	}
	if intl {
		n = n[len(c.Dial):]
	}
	if c.Trunk != "" && strings.HasPrefix(n, c.Trunk) && (c.Trunk[0] == '0' || !slices.Contains(c.Len, len(n))) {
		n = n[len(c.Trunk):]
	}
	if !slices.Contains(c.Len, len(n)) {
		return "", country{}
	}
	return "+" + c.Dial + n, c
}

// byName sorts the countries by their name in one language.
func byName(list []country, lang string) []country {
	const order = "آابپتثجچحخدذرزژسشصضطظعغفقکگلمنوهیئ"
	key := func(c country) string {
		if lang == "fa" {
			return strings.Map(func(r rune) rune {
				if r == '\u200c' {
					return ' '
				}
				if i := strings.IndexRune(order, r); i >= 0 {
					return rune(0x600 + i)
				}
				return r
			}, c.FA)
		}
		return strings.NewReplacer("Å", "A", "é", "e", "ç", "c", "ô", "o", "ã", "a", "í", "i").Replace(c.EN)
	}
	out := slices.Clone(list)
	slices.SortFunc(out, func(a, b country) int { return strings.Compare(key(a), key(b)) })
	return out
}
