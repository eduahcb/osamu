# Osamu: arquitetura

## Visão geral

```mermaid
flowchart LR
    UI["Web (SvelteKit)"]
    S["Server (Go)<br/>API, orquestrador, biblioteca"]
    DB[("PostgreSQL")]
    R["Runner (Go)"]
    W["git worktree do card"]
    C["Agent Runtime (ou Claude Code)"]
    M["Modelo (API ou local)"]
    V["Comandos de verificação"]

    UI -- "HTTP (ações)" --> S
    S -- "SSE (atualizações)" --> UI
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

Nomes no código: `queued`, `running`, `succeeded` (aguardando revisão), `failed` e `canceled`.
A verificação chega na fatia 5. A fila é a própria tabela `runs`, consumida com `FOR UPDATE SKIP LOCKED`.

## Modelo de dados

```mermaid
erDiagram
    BOARD ||--o{ COLUMN : tem
    BOARD ||--o{ CARD : reune
    COLUMN ||--o{ CARD : contem
    REPOSITORY ||--o{ CARD : recebe
    AGENT |o--o{ COLUMN : atende
    AGENT ||--o{ AGENT_VERSION : versiona
    AGENT_VERSION }o--o{ SKILL : "usa, em ordem"
    SKILL ||--o{ SKILL_VERSION : "versiona, com as references"
    CARD ||--o{ RUN : executa
    RUN ||--o{ RUN_EVENT : registra
```

O repositório é do **card**, não do quadro: um time acompanha no mesmo quadro o trabalho de vários.
Regras do projeto e comandos de verificação, quando existirem, acompanham o repositório.

## Artefatos

**Artefato** é o documento que uma etapa produz para a próxima (ou para você ler):
especificação, plano, relatório de QA. **Código não é artefato**: código fica na branch do git.

Cada etapa gera o seu; um card acumula vários, cada um com suas versões. As colunas e os nomes estão em "Templates de board".

Onde ficam: como texto numa tabela do PostgreSQL.

| Campo | Exemplo |
|---|---|
| card_id | 12 |
| run_id | 34 (execução que gerou) |
| name | `plan.md` |
| version | 2 (após você devolver o card) |
| content | o markdown inteiro |

Na execução, o runner escreve os artefatos anteriores numa pasta temporária **fora do repositório**,
o agente lê e grava ali, e o runner envia o que foi produzido de volta ao server.
A pasta pode ser apagada depois.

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
