package i18n

import (
	"sort"
	"strconv"
	"strings"
)

// Code is used to represent a language code which follows the
// ISO 639-1 standard, with sub-tags aggregated with hyphens,
// as defined in [RFC5646](https://datatracker.ietf.org/doc/html/rfc5646).
// Examples include:
//
// fr, en-US, es-419, az-Arab, x-pig-latin, man-Nkoo-GN
type Code string

// String returns the string variant of the code.
func (c Code) String() string {
	return string(c)
}

// Base returns the base language code, without any subtags.
func (c Code) Base() Code {
	out := strings.SplitN(c.String(), "-", 2)
	return Code(out[0])
}

// ParseAcceptLanguage provides an ordered set of codes extracted
// from an HTTP "Accept-Language" header as defined in RFC9110, section
// 12.5.4: the codes with the highest quality value ("q") come first, and
// codes with the same quality value keep their order in the header. A code
// with a quality value of 0 is not acceptable to the client, so it is left
// out. A missing quality value counts as 1, and so does one that is not a
// number from 0 to 1.
func ParseAcceptLanguage(txt string) []Code {
	type weighted struct {
		code Code
		q    float64
	}
	ranges := make([]weighted, 0)
	for _, s := range strings.Split(txt, ",") {
		code, params, _ := strings.Cut(s, ";")
		w := weighted{code: Code(strings.TrimSpace(code)), q: 1}
		if w.code == "" {
			continue
		}
		for _, p := range strings.Split(params, ";") {
			k, v, _ := strings.Cut(p, "=")
			if !strings.EqualFold(strings.TrimSpace(k), "q") {
				continue
			}
			// The comparison also refuses NaN.
			if q, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil && q >= 0 && q <= 1 {
				w.q = q
			}
		}
		if w.q <= 0 {
			continue
		}
		ranges = append(ranges, w)
	}
	sort.SliceStable(ranges, func(i, j int) bool { return ranges[i].q > ranges[j].q })
	list := make([]Code, len(ranges))
	for i, r := range ranges {
		list[i] = r.code
	}
	return list
}
