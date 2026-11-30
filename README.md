# lgpd-mask

[![CI](https://github.com/JorgeLucas-Dev/lgpd-mask/actions/workflows/ci.yml/badge.svg)](https://github.com/JorgeLucas-Dev/lgpd-mask/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/JorgeLucas-Dev/lgpd-mask.svg)](https://pkg.go.dev/github.com/JorgeLucas-Dev/lgpd-mask)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Mascaramento de dados pessoais brasileiros (LGPD) em Go, pensado para **enviar texto a LLMs sem expor dados pessoais** e **restaurá-los na resposta**.

```text
Entrada:  Cliente Maria, CPF 529.982.247-25, e-mail maria@exemplo.com.br, tel. (62) 99876-5432
Ao LLM:   Cliente Maria, CPF [CPF_1], e-mail [EMAIL_1], tel. [TELEFONE_1]
Resposta: Enviaremos a segunda via para [EMAIL_1].
Ao usuário: Enviaremos a segunda via para maria@exemplo.com.br.
```

- **Sem dependências** na biblioteca (só a biblioteca padrão do Go).
- **Validação por dígito verificador** (CPF, CNPJ e Luhn para cartões), o que reduz falsos positivos.
- **CNPJ alfanumérico** (formato adotado pela Receita Federal a partir de julho de 2026).
- **Tokens estáveis**: o mesmo dado vira sempre o mesmo token na conversa, mesmo com formatação diferente (`529.982.247-25` e `52998224725` viram `[CPF_1]`).
- **Ida e volta garantida**: `Unmask(Mask(x)) == x`, verificado com testes de fuzz.
- Seguro para uso concorrente.

## O que é detectado

| Tipo | Token | Exemplos | Validação |
|---|---|---|---|
| CPF | `[CPF_n]` | `529.982.247-25`, `52998224725` | dígitos verificadores |
| CNPJ | `[CNPJ_n]` | `11.222.333/0001-81`, `12.ABC.345/01DE-35` | dígitos verificadores (numérico e alfanumérico) |
| Cartão | `[CARTAO_n]` | `4111 1111 1111 1111` | Luhn, 13 a 19 dígitos |
| E-mail | `[EMAIL_n]` | `maria@exemplo.com.br` | formato |
| Telefone | `[TELEFONE_n]` | `(62) 99876-5432`, `+55 11 3456-7890` | DDD + celular (9 dígitos) ou fixo |
| CEP | `[CEP_n]` | `74000-000` | só no formato com hífen |

## Instalação

```bash
go get github.com/JorgeLucas-Dev/lgpd-mask
```

## Uso

```go
import lgpdmask "github.com/JorgeLucas-Dev/lgpd-mask"

m := lgpdmask.New()        // detecta todos os tipos
v := lgpdmask.NewVault()   // um cofre por conversa/requisição

prompt := m.Mask(textoDoUsuario, v)   // dados viram [CPF_1], [EMAIL_1]...
resposta := chamarLLM(prompt)         // o modelo nunca vê os dados
final := v.Unmask(resposta)           // tokens voltam a ser os dados originais
```

Para logs, onde não é preciso restaurar nada:

```go
log.Println(m.Redact(linha))   // "CPF [CPF], cartão [CARTAO]"
```

Outras opções:

```go
m := lgpdmask.New(lgpdmask.WithKinds(lgpdmask.CPF, lgpdmask.Email)) // só alguns tipos
achados := m.Find(texto)                                           // tipo e posição de cada dado
```

### Exemplo com Claude

[`examples/claude`](examples/claude) mascara um chamado de atendimento, envia ao Claude pelo SDK oficial da Anthropic para Go e restaura os dados na resposta:

```bash
cd examples/claude
export ANTHROPIC_API_KEY=...
go run .
```

O prompt de sistema pede ao modelo que repita os marcadores sem alterá-los, e o exemplo trata a recusa do modelo (`stop_reason: refusal`) com fallback automático.

### Linha de comando

```bash
go install github.com/JorgeLucas-Dev/lgpd-mask/cmd/lgpdmask@latest

cat atendimento.txt | lgpdmask              # tokens numerados: [CPF_1]
cat app.log         | lgpdmask -redact      # só o tipo: [CPF]
cat dados.csv       | lgpdmask -kinds CPF,CNPJ
cat dados.txt       | lgpdmask -find        # relatório JSON com tipo e posição, sem os valores
```

## Como funciona

1. Cada tipo tem uma expressão regular e um validador (dígito verificador quando existe).
2. Um dado só conta se não estiver colado a outras letras ou números. Assim, um CPF dentro de um número de protocolo maior é ignorado.
3. Quando dois tipos disputam o mesmo trecho, vence o mais longo e, em caso de empate, a ordem CPF > CNPJ > Cartão > E-mail > Telefone > CEP.
4. No `Mask`, o `Vault` guarda o par token→valor. Se o texto já contiver um token como `[CPF_1]`, o próximo número livre é usado, para que o `Unmask` nunca altere texto que já estava lá.

**Desempenho:** cerca de 10 MB/s em um MacBook com Apple Silicon (`go test -bench=.`), ou seja, um prompt de 1,4 KB é mascarado em 0,13 ms.

## Limitações

- A detecção é heurística: nomes, endereços e outros dados sem formato fixo **não** são detectados.
- Números de 10 ou 11 dígitos sem formatação podem ser lidos como telefone; números longos que passem no Luhn podem ser lidos como cartão.
- O `Vault` guarda os dados pessoais em memória: use um por conversa e descarte-o depois.
- Esta biblioteca ajuda a reduzir a exposição de dados, mas não garante, sozinha, conformidade com a LGPD.

## English

`lgpd-mask` is a dependency-free Go library that detects Brazilian personal data (CPF, CNPJ including the new alphanumeric format, e-mail, phone, CEP, card numbers), validates document check digits, and replaces each value with a stable token (`[CPF_1]`) before text is sent to an LLM. A per-conversation `Vault` restores the original values in the model's answer. It also offers irreversible redaction for logs and a CLI.

## Licença

[MIT](LICENSE)
