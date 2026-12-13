# Fatia 0: o loop do agente visto por fora

## Rodar

```bash
go run ./cmd/runner --executor claude --repo ../repo-teste --model haiku --prompt "Explique o main.go"
go test ./...          # não chama o modelo
```

Opções: `--tools read,edit,terminal` (padrão `read,edit`) e `--timeout 5m`.
Cada execução consome da sua cota do Claude. O valor em US$ é uma estimativa.

Nos experimentos abaixo, use `--executor claude`; sem isso, roda o Agent Runtime da fatia 1.

## O caminho do código

| Ordem | Arquivo | O que olhar | Go que aparece |
|---|---|---|---|
| 1 | `internal/runner/executor/executor.go` | O contrato: `Task`, `Event`, `Executor` | tipos, interface |
| 2 | `internal/runner/executor/claudecode/claudecode.go` | Como o processo é iniciado e lido | subprocesso, `context`, erros |
| 3 | `internal/runner/executor/claudecode/parse.go` | JSON do Claude Code vira evento nosso | structs com tags, `json.RawMessage` |
| 4 | `cmd/runner/main.go` | Parâmetros e impressão | `flag`, `signal`, closures |

## O loop

1. O harness envia o pedido e a lista de ferramentas ao modelo.
2. O modelo responde com texto ou com um **pedido** de ferramenta (`[ferramenta]`).
3. O harness decide se permite, executa e devolve o resultado (`[resultado]`, `[negado]`).
4. O modelo lê o resultado e volta ao passo 2, até não pedir mais nada (`[fim]`).

O modelo nunca toca no seu disco. Quem lê e escreve é o harness.

## Proteções ligadas

| Opção | Efeito |
|---|---|
| `--safe-mode`, `--strict-mcp-config` | Seu `CLAUDE.md`, plugins, hooks e servidores MCP ficam fora do contexto |
| `--restricted` | Ferramentas de arquivo presas à pasta do repositório |
| `--tools`, `--allowedTools` | Só existem as ferramentas listadas |
| `--permission-mode dontAsk` | O que não foi liberado é negado sem perguntar |

`terminal` é a exceção: um comando de shell **não** fica preso à pasta. O sandbox vem na wave 2.

## Experimentos

1. **Sem escrita:** `--tools read` e peça para criar um arquivo. O que o modelo faz quando não tem a ferramenta?
2. **Fora da pasta:** peça para ler `/etc/hosts`. Procure o `[negado]`.
3. **Modelos:** o mesmo pedido com `haiku` e `sonnet`. Compare turnos, tempo e custo.
4. **Vago e detalhado:** "melhore o projeto" contra "adicione a função `subtrai` e um teste para ela".
5. **Verificação:** peça um código com teste usando só `read,edit`. O agente consegue saber se funciona?

O experimento 5 mostra por que a fatia 4 existe: sem verificação, o "terminei" do agente é só uma afirmação.
