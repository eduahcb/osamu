# Osamu: estrutura de pastas

As pastas guardam **código**. Skills, references, agentes e artefatos são **dados** e ficam no PostgreSQL.

```
factory/
├── cmd/
│   ├── server/           # main do servidor
│   └── osamu/            # main da CLI e do runner
├── internal/
│   ├── cli/              # comandos: init, login, config, project, runner, mcp, exec
│   ├── mcp/              # servidor MCP: ferramentas e a interface Backend (APIBackend fala com a API)
│   ├── gitorigin/        # normaliza a URL do origin (server e runner usam)
│   ├── protocol/         # mensagens entre server e runner
│   ├── server/
│   │   ├── api/          # HTTP e SSE
│   │   ├── auth/         # login com o Google e sessões (authtest/ é um Google de mentira)
│   │   ├── board/        # quadros, projetos, colunas, cards
│   │   ├── library/      # código de skills, references e agentes
│   │   ├── orchestrator/ # fila e estados das execuções
│   │   ├── hub/          # conexões com os runners
│   │   └── store/        # migrations/, queries/ e db/ (gerado pelo sqlc)
│   └── runner/
│       ├── client/       # conexão com o server
│       ├── projects/     # mapa origin -> pasta do clone (projects.json)
│       ├── worktree/     # cópia de trabalho de cada card
│       ├── executor/     # interface + agentruntime/ e claudecode/
│       └── verify/       # comandos de verificação
├── web/                  # SvelteKit
│   └── src/
│       ├── lib/api/      # chamadas ao server e schemas (Valibot)
│       ├── lib/components/board/  # componentes do kanban
│       ├── lib/styles/   # design tokens
│       ├── lib/types.ts  # tipos compartilhados, reunidos
│       └── routes/       # páginas
├── .githooks/            # validação de commits
├── .github/workflows/    # release-please
├── docs/
└── compose.yaml          # PostgreSQL local
```

## Convenções do Go

- **`cmd/`**: uma pasta por programa. O `main` só lê a configuração, monta as peças e inicia.
- **`internal/`**: o compilador impede que outros módulos importem o que está aqui.
- **Pacote = pasta**: os arquivos de uma pasta formam um pacote e se enxergam sem `import`.

## Server

| Pasta | O que faz | Exemplo | Conceito que ensina |
|---|---|---|---|
| `api/` | Recebe requisições, valida e chama o pacote certo. Sem regra de negócio | `POST /cards/12/move` | HTTP em Go, SSE |
| `board/` | Regras do kanban | Mover o card 12 para "Planejar" | Modelagem de domínio |
| `library/` | Cadastro e versionamento da biblioteca | Salvar a versão 3 de uma skill | Engenharia de contexto |
| `orchestrator/` | Decide o que roda e quando, e muda os estados | Verificação falhou: tentar de novo ou parar | Orquestração |
| `hub/` | Mantém os WebSockets e entrega o trabalho ao runner | Runner caiu no meio de uma execução | Concorrência (goroutines, channels) |
| `store/` | SQL e migrações. Único lugar que fala com o banco | Buscar o último `plan.md` do card | `sqlc`, transações |

## Runner

| Pasta | O que faz | Exemplo | Conceito que ensina |
|---|---|---|---|
| `client/` | Conecta ao server, recebe trabalhos, envia eventos | Reconectar após uma queda | Comunicação resiliente |
| `worktree/` | Cria e remove o git worktree e a pasta temporária | Branch do card 12 | Isolamento |
| `executor/` | Roda o agente e emite os eventos no nosso formato | O loop em `agentruntime/` | Harness: o loop do agente |
| `verify/` | Executa os comandos da coluna e devolve o resultado | `go test ./...` | Ciclo de feedback |

## Compartilhado

`protocol/` define as mensagens trocadas entre server e runner, por exemplo "execute este trabalho"
e "aqui está um evento". É o único pacote que os dois lados importam.

## Regras de dependência

- `server/` e `runner/` nunca importam um ao outro.
- Só `store/` acessa o banco.
- O `orchestrator/` não sabe qual modelo ou executor está em uso além do nome guardado no agente.

## O caminho de um card

1. `api/` recebe o movimento e chama `board/`.
2. `orchestrator/` cria a execução e a coloca na fila.
3. `hub/` envia o trabalho, no formato de `protocol/`.
4. `client/` recebe, e `worktree/` prepara o ambiente.
5. `executor/` roda o agente, e os eventos voltam ao server.
6. `verify/` confere o resultado.
7. `orchestrator/` atualiza o estado, e `api/` avisa a tela por SSE.

## O que acontece com uma skill

1. Você cria a skill na tela.
2. `library/` salva a versão no PostgreSQL.
3. Na execução, a skill vai junto com o trabalho enviado ao runner.
4. O runner grava o `SKILL.md` em uma pasta temporária, fora do repositório.
5. O executor aponta o agente para essa pasta. A forma exata de fazer isso com o Claude Code será testada na fatia 3.
