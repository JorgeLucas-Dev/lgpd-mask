package lgpdmask

import (
	"fmt"
	"strings"
	"sync"
)

// Masker finds and replaces personal data. The zero value is not usable;
// create one with New. A Masker is immutable and safe for concurrent use.
type Masker struct {
	kinds []Kind
}

// Option configures a Masker.
type Option func(*Masker)

// WithKinds restricts detection to the given kinds. Unknown kinds are
// ignored; order does not matter.
func WithKinds(kinds ...Kind) Option {
	return func(m *Masker) {
		want := make(map[Kind]bool, len(kinds))
		for _, k := range kinds {
			want[k] = true
		}
		m.kinds = m.kinds[:0]
		for _, k := range AllKinds {
			if want[k] {
				m.kinds = append(m.kinds, k)
			}
		}
	}
}

// New returns a Masker that detects every supported kind, unless options
// say otherwise.
func New(opts ...Option) *Masker {
	m := &Masker{kinds: append([]Kind(nil), AllKinds...)}
	for _, opt := range opts {
		opt(m)
	}
	return m
}

// Find returns the personal data found in text, in order of appearance and
// without overlaps.
func (m *Masker) Find(text string) []Match {
	return find(text, m.kinds)
}

// Redact replaces every value with its kind label, e.g. "[CPF]". Nothing is
// kept, so the operation cannot be reversed. Use it for logs.
func (m *Masker) Redact(text string) string {
	return m.replace(text, func(mt Match) string { return "[" + string(mt.Kind) + "]" })
}

// Mask replaces every value with a token such as "[CPF_1]" and records the
// mapping in v, so v.Unmask can restore the original data later. The same
// value always gets the same token within a Vault, even when it appears
// with different formatting (e.g. "529.982.247-25" and "52998224725").
func (m *Masker) Mask(text string, v *Vault) string {
	return m.replace(text, func(mt Match) string { return v.tokenFor(mt, text) })
}

func (m *Masker) replace(text string, repl func(Match) string) string {
	matches := m.Find(text)
	if len(matches) == 0 {
		return text
	}
	var b strings.Builder
	b.Grow(len(text))
	last := 0
	for _, mt := range matches {
		b.WriteString(text[last:mt.Start])
		b.WriteString(repl(mt))
		last = mt.End
	}
	b.WriteString(text[last:])
	return b.String()
}

// Vault keeps the token-to-value mapping created by Masker.Mask. Use one
// Vault per conversation or request and discard it afterwards: it holds the
// personal data in memory. A Vault is safe for concurrent use; its zero
// value is ready to use.
type Vault struct {
	mu       sync.Mutex
	byKey    map[string]string // kind+normalized value -> token
	original map[string]string // token -> first original spelling
	next     map[Kind]int
}

// NewVault returns an empty Vault.
func NewVault() *Vault { return &Vault{} }

func (v *Vault) tokenFor(mt Match, text string) string {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.byKey == nil {
		v.byKey = map[string]string{}
		v.original = map[string]string{}
		v.next = map[Kind]int{}
	}
	key := string(mt.Kind) + "\x00" + detectors[mt.Kind].key(mt.Value)
	if tok, ok := v.byKey[key]; ok {
		return tok
	}
	var tok string
	for {
		v.next[mt.Kind]++
		tok = fmt.Sprintf("[%s_%d]", mt.Kind, v.next[mt.Kind])
		// Skip tokens that already appear in the input, so Unmask never
		// rewrites text that was there from the start.
		if !strings.Contains(text, tok) {
			break
		}
	}
	v.byKey[key] = tok
	v.original[tok] = mt.Value
	return tok
}

// Unmask replaces every known token in text with the original value. Text
// without tokens is returned unchanged.
func (v *Vault) Unmask(text string) string {
	v.mu.Lock()
	pairs := make([]string, 0, 2*len(v.original))
	for tok, val := range v.original {
		pairs = append(pairs, tok, val)
	}
	v.mu.Unlock()
	if len(pairs) == 0 {
		return text
	}
	return strings.NewReplacer(pairs...).Replace(text)
}

// Len returns how many distinct values the Vault holds.
func (v *Vault) Len() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return len(v.original)
}
