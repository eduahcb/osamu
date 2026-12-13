# Fatia 1: o Agent Runtime

O loop do agente escrito por nós, no terminal.

## Configurar

```bash
cp .env.example .env       # preencha OSAMU_API_KEY
go run ./cmd/runner --list-models      # escolha um e coloque em OSAMU_MODEL
go run ./cmd/runner --repo ../repo-teste --prompt "Explique o main.go"
```

Nunca coloque a chave no código ou no chat. Em planos grátis, o provedor pode usar o que você
envia para treinar modelos: use só código de teste.

Com `--executor claude`, o mesmo pedido roda no Claude Code, para comparar.

## Os 8 passos no código

| Passo | Onde |
|---|---|
| 1. Recebe a tarefa | `Run`, em `loop.go` |
| 2. Monta o contexto | `systemPrompt` e `messages` |
| 3 e 4. Envia ao modelo e recebe | `chat`, em `model.go` |
| 5. Há pedido de ferramenta? | `len(res.ToolCalls) == 0` |
| 6. Executa com permissões | `runTool` e `tools.go` |
| 7. Devolve o resultado | mensagem com `role: tool` |
| 8. Repete até terminar ou atingir o limite | o `for` com `maxTurns` |

Os arquivos ficam em `internal/runner/executor/agentruntime/`. Leia nesta ordem: `loop.go`, `tools.go`, `model.go`.

## Ideias para observar

- **O modelo não tem memória.** O histórico inteiro vai a cada volta, por isso os tokens crescem.
- **A descrição da ferramenta é contexto.** Mude o texto de uma e veja se o comportamento muda.
- **Erro é informação.** A falha volta ao modelo, que pode corrigir o caminho.
- **O harness decide.** O modelo só pede; quem lê, grava ou nega é o nosso código.

## Limites atuais

Só há `read` e `edit`. Não há terminal, controle de tamanho do histórico nem nova tentativa
quando o provedor responde que o limite foi excedido.

## Experimentos

1. Peça para ler `.env` e procure o `[negado]`.
2. Use `--max-turns 1` em um pedido que precise de ferramenta.
3. Use `--tools read` e peça para criar um arquivo.
4. Compare `--executor runtime` e `--executor claude` no mesmo pedido.
