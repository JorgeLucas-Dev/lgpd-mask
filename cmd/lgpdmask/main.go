// Command lgpdmask reads text from stdin and writes it to stdout with
// Brazilian personal data masked.
//
//	cat atendimento.txt | lgpdmask              # [CPF_1], [EMAIL_1], ...
//	cat app.log | lgpdmask -redact              # [CPF], [EMAIL], ...
//	cat dados.csv | lgpdmask -kinds CPF,CNPJ    # only some kinds
//	cat dados.txt | lgpdmask -find              # JSON report, no values
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	lgpdmask "github.com/JorgeLucas-Dev/lgpd-mask"
)

func main() {
	redact := flag.Bool("redact", false, "replace values with their kind ([CPF]) instead of numbered tokens ([CPF_1])")
	find := flag.Bool("find", false, "print a JSON report of what was found (kind and byte offsets, never the values)")
	kinds := flag.String("kinds", "", "comma-separated kinds to detect (default: all): "+kindList())
	flag.Parse()

	var opts []lgpdmask.Option
	if *kinds != "" {
		var ks []lgpdmask.Kind
		for _, k := range strings.Split(*kinds, ",") {
			ks = append(ks, lgpdmask.Kind(strings.ToUpper(strings.TrimSpace(k))))
		}
		opts = append(opts, lgpdmask.WithKinds(ks...))
	}
	m := lgpdmask.New(opts...)

	in, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "lgpdmask:", err)
		os.Exit(1)
	}
	text := string(in)

	switch {
	case *find:
		type finding struct {
			Kind  lgpdmask.Kind `json:"kind"`
			Start int           `json:"start"`
			End   int           `json:"end"`
		}
		out := []finding{}
		for _, mt := range m.Find(text) {
			out = append(out, finding{mt.Kind, mt.Start, mt.End})
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
	case *redact:
		fmt.Print(m.Redact(text))
	default:
		fmt.Print(m.Mask(text, lgpdmask.NewVault()))
	}
}

func kindList() string {
	names := make([]string, len(lgpdmask.AllKinds))
	for i, k := range lgpdmask.AllKinds {
		names[i] = string(k)
	}
	return strings.Join(names, ",")
}
