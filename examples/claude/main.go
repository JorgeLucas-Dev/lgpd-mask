// This example masks personal data before sending a prompt to Claude and
// restores it in the answer. The model only ever sees tokens like [CPF_1].
//
//	export ANTHROPIC_API_KEY=...
//	go run .
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"

	lgpdmask "github.com/JorgeLucas-Dev/lgpd-mask"
)

const system = "Alguns dados pessoais foram substituídos por marcadores entre colchetes, " +
	"como [CPF_1] ou [EMAIL_1]. Quando precisar citar um desses dados, " +
	"repita o marcador exatamente como está, sem alterar nem completar."

func main() {
	ticket := "Cliente Maria, CPF 529.982.247-25, e-mail maria@exemplo.com.br, " +
		"telefone (62) 99876-5432. Pede a segunda via do contrato e quer " +
		"saber por que a cobrança veio no cartão 4111 1111 1111 1111."

	m := lgpdmask.New()
	v := lgpdmask.NewVault()
	masked := m.Mask(ticket, v)
	fmt.Println("Enviado ao modelo:\n ", masked)

	client := anthropic.NewClient() // reads ANTHROPIC_API_KEY
	resp, err := client.Beta.Messages.New(context.Background(), anthropic.BetaMessageNewParams{
		Model:     "claude-opus-5-5",
		MaxTokens: 16000,
		System:    []anthropic.BetaTextBlockParam{{Text: system}},
		Messages: []anthropic.BetaMessageParam{
			anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(
				"Escreva uma resposta curta para este chamado:\n\n" + masked)),
		},
		// If the request is declined by a safety classifier, the API
		// re-serves it with a fallback model inside the same call.
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
	})
	if err != nil {
		var apiErr *anthropic.Error
		if errors.As(err, &apiErr) {
			log.Fatalf("API error %d: %v", apiErr.StatusCode, apiErr)
		}
		log.Fatal(err)
	}
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		log.Fatal("the model declined the request")
	}

	var answer strings.Builder
	for _, block := range resp.Content {
		if text, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			answer.WriteString(text.Text)
		}
	}
	fmt.Println("\nResposta do modelo:\n ", answer.String())
	fmt.Println("\nResposta restaurada:\n ", v.Unmask(answer.String()))
}
