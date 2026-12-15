# Osamu: MVP

**Osamu** é uma product factory open source para orquestrar agentes no fluxo de desenvolvimento.

A pasta local continua `factory`.

## Objetivo

Aprender harness engineering e agent orchestration construindo uma product factory.
Quando aprendizado e produto pronto entrarem em conflito, o aprendizado vence.

## Conceitos

- **Harness:** tudo em volta do modelo que o torna um agente útil: loop, ferramentas, contexto, permissões e verificação.
- **Orquestração:** o que coordena os agentes: quem roda, quando, com que entrada, o que passa adiante e o que fazer na falha.

## O que o MVP faz

Você cadastra projetos (repositórios git locais), monta um quadro com as colunas do kanban, atrela um agente
a cada uma e move os cards. Cada card trabalha em um projeto. O agente roda quando o card entra na coluna,
o harness verifica o resultado, você revisa e avança o card, e no fim pede o PR.

## Decisões

| Tema | Decisão |
|---|---|
| Usuários | Só você, local. Entra com o Google; os dados são de todos |
| Execução | **Agent Runtime próprio** é a base; Claude Code é um executor opcional |
| Modelos | Qualquer provedor compatível com a API da OpenAI (chave de API) ou modelo local |
| Autonomia | Híbrida: o agente trabalha sozinho dentro dos limites do harness e das skills |
| Colunas | Um agente por coluna (o modelo de dados aceita vários no futuro) |
| Fluxo | Entrar na coluna dispara o agente; avançar o card é manual |
| Isolamento | Um git worktree por card e ferramentas permitidas por coluna. **Não é sandbox**: usar só em repositórios próprios |
| Verificação | O harness roda comandos por coluna (ex.: `go test ./...`); a falha volta ao agente, com limite de tentativas |
| Biblioteca | Skills (`SKILL.md`), references e agentes no banco, versionados. Cada execução registra as versões usadas |
| Fluxo padrão | Template de board inspirado no Spec Kit; o fluxo é configurável e agnóstico (ver `arquitetura.md`) |
| Banco | PostgreSQL; skills, agentes e artefatos ficam nele, nada no repositório |
| Visibilidade | Log ao vivo, tokens e custo estimado por execução |
| GitHub | Push da branch e PR quando você pedir |

## Fatias

| Fatia | Entrega | Aprendizado |
|---|---|---|
| 0 ✅ | Runner chama o `claude -p` e mostra os eventos | O loop do agente visto por fora |
| 1 ✅ | Agent Runtime mínimo, no terminal | O loop do agente por dentro |
| 2 ✅ | Kanban: quadros, projetos, colunas, cards (API e tela) | Go: HTTP, PostgreSQL, estrutura |
| 3 ✅ | Server e runner conectados; card dispara o agente; log ao vivo na tela | Orquestração: fila, estados, falhas |
| 4 ✅ | Skills, references e agentes versionados | Engenharia de contexto |
| 5 (artefatos e aprovação ✅) | Artefatos entre etapas e comandos de verificação | Handoff e ciclos de correção |
| 6 ✅ | Push e PR no GitHub | Fluxo completo |

## Iniciativas (depois da fatia 5)

Uma iniciativa pode envolver vários projetos (ex.: back e front), com `spec.md`, `plan.md` e o contrato
da API compartilhados. Ao **promover** o plano, um agente cria os cards, cada um com o seu projeto.
Dependência entre cards e leitura de outro projeto ficam para depois.

## Próximas waves

| Wave | Conteúdo |
|---|---|
| 2 | Sandbox em Docker, CLI `osamu`, servidor MCP |
| 3 | Agent Runtime avançado: controle de contexto, mais ferramentas, outros executores (ex.: Codex) |
| 4 | Vários agentes por coluna, times e papéis, e-mail e senha, runners remotos |
| 5 | Integração com o GitHub (listar repositórios e preencher o projeto por URL, com clone e push, PR automático), Jira, GitLab, visualização no estilo do Orca |

## Fora do MVP

Times e papéis, lista de permitidos, e-mail e senha, sandbox, CLI, MCP, avanço automático e importação de issues.

## Jeito de trabalhar

Uma fatia pequena por vez. O Claude implementa (Go e Svelte) e explica o conceito de cada parte.
