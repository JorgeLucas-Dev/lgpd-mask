package lgpdmask_test

import (
	"fmt"

	lgpdmask "github.com/JorgeLucas-Dev/lgpd-mask"
)

func Example() {
	m := lgpdmask.New()
	v := lgpdmask.NewVault()

	prompt := m.Mask("Resuma o caso do cliente CPF 529.982.247-25, e-mail joao@exemplo.com.", v)
	fmt.Println(prompt)

	// ... send prompt to the LLM; suppose it answers:
	answer := "O cliente [CPF_1] deve ser contatado em [EMAIL_1]."
	fmt.Println(v.Unmask(answer))

	// Output:
	// Resuma o caso do cliente CPF [CPF_1], e-mail [EMAIL_1].
	// O cliente 529.982.247-25 deve ser contatado em joao@exemplo.com.
}

func ExampleMasker_Redact() {
	m := lgpdmask.New()
	fmt.Println(m.Redact("login de joao@exemplo.com com cartão 4111 1111 1111 1111"))
	// Output: login de [EMAIL] com cartão [CARTAO]
}
