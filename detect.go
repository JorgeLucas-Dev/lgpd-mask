package lgpdmask

import (
	"regexp"
	"sort"
	"strings"
)

// Kind identifies a category of personal data. Its value is the label used
// in tokens, e.g. [CPF_1] or [CPF].
type Kind string

const (
	CPF     Kind = "CPF"
	CNPJ    Kind = "CNPJ"
	Email   Kind = "EMAIL"
	Phone   Kind = "TELEFONE"
	CEP     Kind = "CEP"
	CardNum Kind = "CARTAO"
)

// AllKinds lists every supported kind, in priority order: when two
// detections cover exactly the same text, the earlier kind wins.
var AllKinds = []Kind{CPF, CNPJ, CardNum, Email, Phone, CEP}

// Match is one detected value.
type Match struct {
	Kind  Kind
	Start int // byte offset, inclusive
	End   int // byte offset, exclusive
	Value string
}

type detector struct {
	kind     Kind
	re       *regexp.Regexp
	valid    func(string) bool
	key      func(string) string // normalized form, so formatting variants share a token
	priority int
}

var detectors = map[Kind]detector{
	CPF: {
		kind:  CPF,
		re:    regexp.MustCompile(`\d{3}\.?\d{3}\.?\d{3}-?\d{2}`),
		valid: ValidCPF,
		key:   onlyDigits,
	},
	CNPJ: {
		kind: CNPJ,
		// Letters are only accepted in upper case: the alphanumeric CNPJ is
		// always written that way, and it avoids matching base64/hashes.
		re:    regexp.MustCompile(`[0-9A-Z]{2}\.?[0-9A-Z]{3}\.?[0-9A-Z]{3}/?[0-9A-Z]{4}-?\d{2}`),
		valid: ValidCNPJ,
		key:   onlyAlnumUpper,
	},
	CardNum: {
		kind:  CardNum,
		re:    regexp.MustCompile(`\d(?:[ -]?\d){12,18}`),
		valid: ValidLuhn,
		key:   onlyDigits,
	},
	Email: {
		kind:  Email,
		re:    regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,}`),
		valid: func(string) bool { return true },
		key:   strings.ToLower,
	},
	Phone: {
		kind: Phone,
		// Optional +55, area code (11-99), then a mobile (9 + 8 digits) or
		// landline (2-5 + 7 digits) number, with optional separators.
		re:    regexp.MustCompile(`(?:\+55[ -]?)?\(?[1-9][1-9]\)?[ -]?(?:9[ -]?\d{4}|[2-5]\d{3})[ -]?\d{4}`),
		valid: func(string) bool { return true },
		key:   phoneKey,
	},
	CEP: {
		kind: CEP,
		// Only the formatted form: eight loose digits are too ambiguous.
		re:    regexp.MustCompile(`\d{5}-\d{3}`),
		valid: func(string) bool { return true },
		key:   onlyDigits,
	},
}

func init() {
	for i, k := range AllKinds {
		d := detectors[k]
		d.priority = i
		detectors[k] = d
	}
}

// phoneKey normalizes a phone number to its national digits (without +55).
func phoneKey(s string) string {
	d := onlyDigits(s)
	if strings.HasPrefix(strings.TrimSpace(s), "+55") {
		d = d[2:]
	}
	return d
}

// isWordByte reports whether c would glue a match to its neighbour.
func isWordByte(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c == '_'
}

// bounded reports whether text[start:end] is not part of a longer word or
// number, e.g. a CPF inside a 20-digit protocol number.
func bounded(text string, start, end int, kind Kind) bool {
	if start > 0 {
		prev := text[start-1]
		if isWordByte(prev) {
			return false
		}
		// "+5562..." should not yield a phone without its country code.
		if kind != Email && prev == '+' {
			return false
		}
	}
	if end < len(text) && isWordByte(text[end]) {
		return false
	}
	return true
}

type candidate struct {
	Match
	priority int
}

func find(text string, kinds []Kind) []Match {
	var cands []candidate
	for _, k := range kinds {
		d := detectors[k]
		for _, loc := range d.re.FindAllStringIndex(text, -1) {
			start, end := loc[0], loc[1]
			v := text[start:end]
			if !bounded(text, start, end, k) || !d.valid(v) {
				continue
			}
			cands = append(cands, candidate{Match{k, start, end, v}, d.priority})
		}
	}
	// Earliest first; on the same start, the longest; then by priority.
	sort.Slice(cands, func(i, j int) bool {
		a, b := cands[i], cands[j]
		if a.Start != b.Start {
			return a.Start < b.Start
		}
		if a.End != b.End {
			return a.End > b.End
		}
		return a.priority < b.priority
	})
	out := make([]Match, 0, len(cands))
	lastEnd := -1
	for _, c := range cands {
		if c.Start >= lastEnd {
			out = append(out, c.Match)
			lastEnd = c.End
		}
	}
	return out
}
