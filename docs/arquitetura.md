# Osamu: arquitetura

## Visão geral

```mermaid
flowchart LR
    UI["Web (SvelteKit)"]
    AS["Assistente<br/>(Claude Code, Cursor)"]
    MCP["osamu mcp<br/>(MCP em stdio)"]
    S["Server (Go)<br/>API, orquestrador, biblioteca"]
    DB[("PostgreSQL")]
    R["Runner (Go)"]
    W["git worktree do card"]
    C["Agent Runtime (ou Claude Code)"]
    M["Modelo (API ou local)"]
    V["Comandos de verificação"]

    UI -- "HTTP (ações)" --> S
    S -- "SSE (atualizações)" --> UI
    AS -- "inicia, fala MCP" --> MCP
    MCP -- "HTTP, com a sua API key" --> S
    S --> DB
    R -- "abre WebSocket" --> S
    R --> W
    R --> C
    C --> M
    R --> V
    C --> W
```

- **Server:** guarda os dados e decide o que roda e quando. Só ele acessa o banco.
- **Runner:** roda na máquina onde está o código. Recebe o trabalho, prepara o ambiente, chama o agente e devolve os eventos.
- **MCP:** `osamu mcp` dá a um assistente de código as mesmas ações da tela. Veja a seção abaixo.

## Uma execução

```mermaid
sequenceDiagram
    actor U as Você
    participant S as Server
    participant R as Runner
    participant A as Agente

    U->>S: move o card para "Planejar"
    S->>R: trabalho: card, agente, skills, artefatos anteriores
    R->>R: prepara o worktree e a pasta temporária
    R->>A: inicia
    A-->>R: eventos
    R-->>S: eventos ao vivo
    A->>R: grava o artefato na pasta temporária
    R->>R: roda a verificação
    R->>S: resultado e artefato
    S-->>U: card "aguardando revisão"
```

## Provedores do runner

O runner pode ter vários **provedores** de modelos, cada um com um nome (`osamu provider add`). Ao conectar, a cada 6
horas e quando recarrega a configuração (`SIGHUP`), ele manda ao server a mensagem `models` com a lista `providers`
(`name`, `type`, `names`, `error`) e o `default`; os campos antigos `executor`, `names` e `error` repetem os do provedor
padrão, para um server ou uma tela mais antiga seguir funcionando. O server guarda o último anúncio (tabela
`runner_models`). A coluna guarda o nome do provedor (`board_columns.provider`), o trabalho o leva em `Job.Provider`, e
o runner escolhe o executor e o modelo (`internal/runner/providers`). Antes de começar, ele manda os eventos `provider` e
`model`, que o server guarda na execução (`runs.provider` e o contexto) e não mostra no log.

## Assistentes (MCP)

`osamu mcp` é um servidor MCP em **stdio**: o Claude Code, o Cursor ou outro cliente o inicia como processo filho
e conversa por stdin e stdout. Ele **não acessa o banco nem o server por dentro**: age como você, chamando a API
HTTP com a chave de `~/.osamu`. Por isso o que o assistente faz aparece na tela na hora, e o server não precisa
saber que existe um assistente.

```mermaid
flowchart LR
    A["Assistente"] -- "MCP (stdio)" --> T["ferramentas<br/>internal/mcp"]
    T --> B{{"interface Backend"}}
    B --> H["APIBackend<br/>HTTP + API key"]
    H --> S["Server"]
    B -. "no futuro" .-> D["backend em processo<br/>(MCP em /mcp)"]
    D -.-> V["serviços do server"]
```

- As ferramentas (`internal/mcp`) só conhecem a interface `Backend`, com ids e tipos simples. Achar um quadro ou
  uma coluna **pelo nome** é trabalho das ferramentas, igual para qualquer backend.
- O `APIBackend` é o único backend de hoje. Um MCP por HTTP dentro do server seria outro `Backend`, chamando os
  serviços direto, sem reescrever as ferramentas. Também é o que permite testá-las com um backend em memória.
- O estado do card (`idle`, `queued`, `running`, `in_review`, `succeeded`, `failed`, `canceled`) é **derivado no
  server** da última execução e vem pronto na API; web e MCP não o recalculam.
- Só o fluxo de trabalho é exposto (cards, execuções, revisão, publicação). Configuração (quadros, colunas, agentes,
  skills, modelo) e apagar coisas ficam na tela. A lista de ferramentas está em `docs/mcp-tools.json`.

## Estados de um card numa coluna com agente

```mermaid
stateDiagram-v2
    [*] --> na_fila: card entra na coluna com agente
    na_fila --> rodando
    rodando --> verificando
    verificando --> rodando: falhou, ainda há tentativas
    verificando --> aguardando_revisao: passou
    verificando --> falhou: tentativas esgotadas
    rodando --> falhou: erro na execução
    aguardando_revisao --> na_fila: devolvido com comentário
    aguardando_revisao --> [*]: você avança o card
```

Nomes no código: `queued`, `running`, `succeeded` (aguardando revisão), `failed` e `canceled`. Para quem lê o
card na API, o servidor junta a execução e a revisão em um só `status`: `idle` (nunca rodou), `queued`, `running`,
`in_review` (terminou e espera aprovação), `succeeded`, `failed` e `canceled`.
A verificação chega na fatia 5. A fila é a própria tabela `runs`, consumida com `FOR UPDATE SKIP LOCKED`.

## Modelo de dados

```mermaid
erDiagram
    BOARD ||--o{ COLUMN : tem
    BOARD ||--o{ CARD : reune
    COLUMN ||--o{ CARD : contem
    PROJECT ||--o{ CARD : recebe
    AGENT |o--o{ COLUMN : atende
    AGENT ||--o{ AGENT_VERSION : versiona
    AGENT_VERSION }o--o{ SKILL : "usa, em ordem"
    SKILL ||--o{ SKILL_VERSION : "versiona, com as references"
    CARD ||--o{ RUN : executa
    RUN ||--o{ RUN_EVENT : registra
```

O projeto é do **card**, não do quadro: um time acompanha no mesmo quadro o trabalho de vários.
Regras do projeto e comandos de verificação, quando existirem, acompanham o projeto.

## Artefatos

**Artefato** é o texto que uma etapa produz para a próxima (ou para você ler): um plano, uma
especificação, um relatório. **Código não é artefato**: código fica na branch do git.

Ele é um campo em markdown guardado no PostgreSQL, **sem arquivo em disco**. A coluna diz o título
(ex.: "Plano"), e o agente preenche com a ferramenta `write_artifact`. Cada gravação, do agente ou
sua, é uma versão nova.

| Campo | Exemplo |
|---|---|
| card_id | 12 |
| run_id | 34 (vazio quando foi você que editou) |
| name | `Plano` |
| version | 2 |
| content | o markdown inteiro |

A execução seguinte recebe a última versão de todos, inteiros no contexto, junto com o diff da
branch do card.

## Stack

| Camada | Escolha |
|---|---|
| Server e runner | Go, `net/http`, `coder/websocket` |
| Banco | PostgreSQL 18 (Docker Compose), `pgx`, `sqlc`, `goose` |
| Recarga em desenvolvimento | `air` |
| Web | SvelteKit 3 em modo SPA, Svelte 5, TypeScript, CSS com design tokens, `svelte-dnd-action`, Valibot |
| Qualidade | Vitest, ESLint, Prettier |
| Monorepo | pnpm workspace, commitlint (githooks nativo), release-please |

## Contrato de coluna

Cada coluna com agente define:

- **Lê:** quais artefatos anteriores recebe.
- **Entrega:** nome do artefato e modelo com as seções obrigatórias.
- **Conferência:** o harness verifica se o artefato existe, se tem as seções e roda os comandos da coluna.

Como o que passa adiante é markdown, cada coluna pode usar um modelo diferente.
A limitação: o que o agente descobriu e não escreveu se perde.

## Templates de board

O fluxo é **dado, não código**: um template descreve colunas, agentes, skills e contratos.
O Osamu não conhece o significado de cada etapa.

Template padrão do MVP, inspirado no Spec Kit:

| Coluna | Lê | Entrega |
|---|---|---|
| Especificar | card | `spec.md` |
| Planejar | card, `spec.md` | `plan.md` |
| Quebrar em tarefas | `spec.md`, `plan.md` | `tasks.md` (checklist) |
| Implementar | `spec.md`, `plan.md`, `tasks.md` | commits na branch |
| Revisar / QA | `spec.md`, diff da branch | `qa.md` |

A "constitution" (regras do projeto) é uma reference entregue a todas as colunas.

Futuro: transformar itens de `tasks.md` em cards filhos e integrar com o Spec Kit.

## Independência de modelo

O Osamu tem o seu próprio mecanismo de execução e não depende de um fornecedor.

| Camada | O que é | Opções |
|---|---|---|
| Executor (harness) | Quem roda o loop do agente | **Agent Runtime** (base), Claude Code (opcional), no futuro Codex |
| Provedor (modelo) | Quem responde dentro do loop | API compatível com a da OpenAI: Gemini, OpenRouter, Ollama e outros |

Cuidados para a troca ser barata:

1. O orquestrador só conhece a interface `executor`, nunca uma implementação.
2. O agente guarda **executor e modelo** como dados.
3. As ferramentas permitidas têm nomes nossos (`read`, `edit`, `terminal`), e cada executor os traduz.
4. Os eventos são convertidos para um formato próprio antes de chegar ao server.

Skills e artefatos são markdown, então passam para outro modelo, embora o resultado
possa piorar em um modelo mais fraco.
