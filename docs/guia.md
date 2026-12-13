# Guia do Osamu

Para quem está chegando: o que é o projeto, os conceitos por trás dele e como as peças se encaixam.
Não é preciso conhecer agentes de IA.

## O que é o Osamu

Uma **product factory** open source. Você monta um quadro kanban com as etapas do seu desenvolvimento
(especificar, planejar, implementar, testar), coloca um agente de IA em cada coluna e move os cards.
O agente faz o trabalho da etapa, e você revisa antes de o card avançar.

É também um projeto de estudo de **harness engineering** e **agent orchestration**.

> **Estado atual:** existe o runner no terminal, com o Agent Runtime próprio e o executor do Claude Code.
> O kanban, o server e a tela ainda estão por fazer. Este guia descreve o desenho completo e marca o que já existe.

## Conceitos

### Modelo (LLM)

O programa que recebe texto e devolve texto, como o Gemini ou o Claude. Sozinho, ele **não lê nem grava
arquivos**, não roda comandos e não lembra da conversa anterior.

### Agente

Um modelo que pode **pedir ações** e receber o resultado delas, repetindo até concluir a tarefa.

### Ferramenta

Uma ação que o programa oferece ao modelo, com nome, descrição e parâmetros. Exemplo: `read_file(path)`.
O modelo só pede; quem executa é o programa.

### Harness

Tudo em volta do modelo que faz dele um agente útil e seguro:

| Parte | Pergunta que responde |
|---|---|
| Loop | Como o modelo pede uma ação e recebe o resultado? |
| Ferramentas | O que ele pode fazer? |
| Contexto | O que ele sabe nesta execução? |
| Permissões | O que ele não pode fazer? |
| Verificação | Como sabemos que o trabalho ficou certo? |

**Harness engineering** é projetar essas partes. Com o mesmo modelo, um harness melhor dá resultado melhor.

### Orquestração de agentes

Coordenar vários agentes: quem roda, quando, com que entrada, o que passa para o próximo e o que fazer
quando falha. No Osamu, o kanban é a parte visível da orquestração.

### Skill, reference e agente

| Termo | O que é | Exemplo |
|---|---|---|
| Skill | Instruções de como fazer um tipo de tarefa | "como escrever testes neste time" |
| Reference | Material de consulta | padrão de API, regras do projeto |
| Agente (no Osamu) | Instruções, modelo, ferramentas, skills e references | "Revisor de QA" |

## O Agent Loop

É o coração do runner.

```mermaid
flowchart TD
    A["Tarefa e instruções"] --> B["Envia o histórico ao modelo"]
    B --> C{"Pediu uma ferramenta?"}
    C -- sim --> D{"Permitida?"}
    D -- sim --> E["Executa"]
    D -- não --> F["Recusa"]
    E --> G["Junta o resultado ao histórico"]
    F --> G
    G --> B
    C -- não --> H["Fim: resposta do agente"]
```

Há também um limite de voltas, para um agente confuso não rodar para sempre.

Uma execução real:

```
[ferramenta] list_files .
[ferramenta] read_file main.go
[agente]     O arquivo define uma função de soma...
[fim]        3 turnos · 2.6s · 818 tokens
```

## Arquitetura

```mermaid
flowchart LR
    UI["Web"] --> S["Server"]
    S --> DB[("PostgreSQL")]
    R["Runner"] -- WebSocket --> S
    R --> RT["Agent Runtime"]
    R -. opcional .-> CC["Claude Code"]
    RT --> M["Modelo: API ou local"]
    RT --> W["Repositório"]
    CC --> W
```

| Peça | O que é | O que faz | Onde roda | Existe? |
|---|---|---|---|---|
| Web | A tela (SvelteKit) | Mostra o quadro e o que os agentes estão fazendo | Navegador | Não |
| Server | O cérebro (Go) | Guarda os dados, controla o quadro e decide o que roda | Sua máquina ou um servidor | Não |
| PostgreSQL | O banco | Projetos, cards, skills, agentes e artefatos | Junto do server | Não |
| Runner | O braço (Go) | Recebe o trabalho, roda o agente e devolve o que aconteceu | Máquina onde está o código | Sim, no terminal |
| Executor | A interface de quem roda o loop | Permite trocar de harness sem mudar o resto | Dentro do runner | Sim |
| Agent Runtime | O nosso harness | Roda o Agent Loop | Dentro do runner | Sim, versão mínima |
| Claude Code | Harness de terceiros | Alternativa ao nosso runtime | Dentro do runner | Sim, opcional |

### Por que server e runner são separados

O código e os agentes ficam na máquina de quem desenvolve. O server só coordena: ele não precisa do
seu repositório nem de chave de modelo. No futuro, um server poderá atender vários runners.

## Como um card vai andar (desenho, ainda não implementado)

1. Você move o card para "Planejar".
2. O server coloca o trabalho na fila e envia ao runner.
3. O runner separa uma cópia do repositório (**git worktree**) e entrega ao agente as instruções e os artefatos anteriores.
4. O agente trabalha, e você acompanha ao vivo.
5. O runner roda as verificações, como os testes. Se falharem, o erro volta ao agente.
6. O card fica aguardando sua revisão. Você aprova ou devolve com um comentário.

Um **artefato** é o documento que uma etapa deixa para a próxima, como uma especificação ou um plano.
Ele é o que substitui a memória que o modelo não tem.

## Autonomia com limites

O agente trabalha sozinho, mas dentro do que o harness permite. Hoje:

- ferramentas liberadas por execução (`read`, `edit`);
- acesso só dentro da pasta do repositório;
- `.git` e `.env` bloqueados;
- limite de voltas.

Isso **não é um sandbox** completo. Use em repositórios seus, sem segredos em arquivos.

## Começar

Precisa de Go 1.27 e de um modelo: uma chave de API compatível com o formato da OpenAI, ou um modelo local (Ollama).

```bash
cp .env.example .env                    # preencha a chave
go run ./cmd/runner --list-models       # escolha um modelo para OSAMU_MODEL
go run ./cmd/runner --repo /caminho/de/um/repo-de-teste --prompt "Explique este projeto"
```

Para rodar o mesmo pedido no Claude Code, se você o tiver instalado, acrescente `--executor claude`.

Para entender o runtime pelo código, leia em `internal/runner/executor/agentruntime/`, nesta ordem:
`loop.go`, `tools.go`, `model.go`.

O que você pede e os arquivos lidos são enviados ao provedor do modelo. Em planos gratuitos, esse
conteúdo pode ser usado para treinamento.

## Onde ler mais

| Documento | Conteúdo |
|---|---|
| [mvp.md](mvp.md) | Escopo, decisões, fatias e waves |
| [arquitetura.md](arquitetura.md) | Diagramas, artefatos e contratos de coluna |
| [estrutura.md](estrutura.md) | Pastas do projeto (parte ainda planejada) |
