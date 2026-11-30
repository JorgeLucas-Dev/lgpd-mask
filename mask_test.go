package lgpdmask

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestFind(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []Kind
	}{
		{"cpf formatted", "CPF 529.982.247-25.", []Kind{CPF}},
		{"cpf raw", "doc: 52998224725", []Kind{CPF}},
		{"invalid cpf ignored", "CPF 529.982.247-26", nil},
		{"cnpj numeric", "CNPJ 11.222.333/0001-81", []Kind{CNPJ}},
		{"cnpj alphanumeric", "empresa 12.ABC.345/01DE-35 ativa", []Kind{CNPJ}},
		{"email", "fale com Joao.Silva+teste@exemplo.com.br hoje", []Kind{Email}},
		{"mobile", "ligue (62) 99876-5432", []Kind{Phone}},
		{"landline with country code", "tel +55 11 3456-7890", []Kind{Phone}},
		{"cep", "CEP 74000-000, Goiânia", []Kind{CEP}},
		{"card", "cartão 4111 1111 1111 1111", []Kind{CardNum}},
		{"cpf inside longer number", "protocolo 9952998224725001", nil},
		{"several", "529.982.247-25 / joao@x.com / (62) 99876-5432", []Kind{CPF, Email, Phone}},
		{"plain text", "nenhum dado pessoal aqui, só o ano 2026", nil},
	}
	m := New()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []Kind
			for _, mt := range m.Find(tt.in) {
				got = append(got, mt.Kind)
			}
			if fmt.Sprint(got) != fmt.Sprint(tt.want) {
				t.Fatalf("Find(%q) kinds = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestMaskAndUnmask(t *testing.T) {
	m := New()
	v := NewVault()
	in := "Cliente 529.982.247-25 (joao@exemplo.com) mora no CEP 74000-000. CPF de novo: 52998224725."
	masked := m.Mask(in, v)

	want := "Cliente [CPF_1] ([EMAIL_1]) mora no CEP [CEP_1]. CPF de novo: [CPF_1]."
	if masked != want {
		t.Fatalf("Mask:\n got %q\nwant %q", masked, want)
	}
	if v.Len() != 3 {
		t.Fatalf("Vault.Len() = %d, want 3", v.Len())
	}

	answer := "Confirmado: o titular [CPF_1] receberá o contrato em [EMAIL_1]."
	got := v.Unmask(answer)
	wantAnswer := "Confirmado: o titular 529.982.247-25 receberá o contrato em joao@exemplo.com."
	if got != wantAnswer {
		t.Fatalf("Unmask:\n got %q\nwant %q", got, wantAnswer)
	}
}

func TestVaultKeepsTokensAcrossMessages(t *testing.T) {
	m := New()
	v := NewVault()
	first := m.Mask("CPF 529.982.247-25", v)
	second := m.Mask("outro 111.444.777-35 e o primeiro 52998224725", v)
	if first != "CPF [CPF_1]" {
		t.Fatalf("first = %q", first)
	}
	if second != "outro [CPF_2] e o primeiro [CPF_1]" {
		t.Fatalf("second = %q", second)
	}
}

func TestMaskSkipsTokensAlreadyInText(t *testing.T) {
	m := New()
	v := NewVault()
	in := "o texto já cita [CPF_1] e tem o CPF 529.982.247-25"
	masked := m.Mask(in, v)
	if !strings.Contains(masked, "[CPF_2]") {
		t.Fatalf("expected a fresh token, got %q", masked)
	}
	if got := v.Unmask(masked); got != in {
		t.Fatalf("roundtrip:\n got %q\nwant %q", got, in)
	}
}

func TestRedact(t *testing.T) {
	got := New().Redact("CPF 529.982.247-25, cartão 4111 1111 1111 1111")
	want := "CPF [CPF], cartão [CARTAO]"
	if got != want {
		t.Fatalf("Redact = %q, want %q", got, want)
	}
}

func TestWithKinds(t *testing.T) {
	m := New(WithKinds(Email))
	got := m.Redact("529.982.247-25 joao@x.com")
	if got != "529.982.247-25 [EMAIL]" {
		t.Fatalf("got %q", got)
	}
}

func TestZeroVault(t *testing.T) {
	var v Vault
	if got := New().Mask("a@b.co", &v); got != "[EMAIL_1]" {
		t.Fatalf("got %q", got)
	}
	if got := v.Unmask("[EMAIL_1]"); got != "a@b.co" {
		t.Fatalf("got %q", got)
	}
}

func TestConcurrentUse(t *testing.T) {
	m := New()
	v := NewVault()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out := m.Mask("529.982.247-25 e joao@x.com", v)
			if out != "[CPF_1] e [EMAIL_1]" {
				t.Errorf("got %q", out)
			}
		}()
	}
	wg.Wait()
}

func FuzzMaskUnmaskRoundtrip(f *testing.F) {
	for _, s := range []string{
		"CPF 529.982.247-25 e e-mail joao@exemplo.com",
		"[CPF_1] 52998224725 [CPF_2]",
		"12.ABC.345/01DE-35 (62) 99876-5432",
		"4111 1111 1111 1111",
		"",
	} {
		f.Add(s)
	}
	m := New()
	f.Fuzz(func(t *testing.T, in string) {
		v := NewVault()
		masked := m.Mask(in, v)
		if got := v.Unmask(masked); got != in {
			t.Fatalf("roundtrip failed\n in: %q\nmasked: %q\n got: %q", in, masked, got)
		}
	})
}

func BenchmarkMask(b *testing.B) {
	text := strings.Repeat("Cliente 529.982.247-25, e-mail joao@exemplo.com, tel (62) 99876-5432. ", 20)
	m := New()
	b.SetBytes(int64(len(text)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Mask(text, NewVault())
	}
}
