# Osamu: o que ficou para o futuro

Lista do que ficou fora de propósito e por quê. Cada item entra quando houver necessidade real.

## Limite de hoje

- Os dados (quadros, projetos, cards, biblioteca) são **globais**: quem entra com o Google vê tudo. Não há dono.
- O server aceita **um runner por vez**, e o status "runner conectado" é global, não por usuário.
- Para uso pessoal isso basta. Os itens de roteamento e de times, abaixo, é que mudam isso.

## Itens

| Item | Por que ficou de fora |
|---|---|
| `osamu claude` | Abrir o `claude` na pasta atual, com contexto sobre os comandos `osamu card ... --json`. Fica para a próxima wave (issue #52) |
| MCP (`osamu mcp`) | Os comandos `osamu card ...` já dão ao agente o acesso ao quadro; o MCP é um segundo formato para a mesma coisa |
| Login da CLI pelo navegador (device flow) | Colar uma API key criada na tela é mais simples e cobre o uso inicial |
| Mais telas com Bubble Tea | Só o `osamu init` e o `osamu models` têm telas; os outros comandos seguem não interativos, com `--json`. Entram mais telas só onde ajudar de verdade |
| Automatizar o vínculo de projeto no `init` | O `init` não cadastra projetos: o `osamu project add` continua manual, dentro de cada clone. Melhorar isso (por exemplo, achar ou clonar o repositório sozinho) fica para depois |
| Aba Models com chaves guardadas no server | As chaves de modelo ficam no runner (`osamu config`) e o server nunca as vê; guardá-las exige criptografia em repouso. O desenho em "Próxima feature" evita isso: a web guarda só o nome do modelo |
| Clone automático e push | Hoje o projeto aponta para um clone que você já tem; clonar e enviar branches depende da integração com o Git |
| GitHub e GitLab | Listar repositórios e preencher o projeto pela URL pede OAuth de cada provedor |
| Vários runners | O server hoje recusa o segundo runner; suportar vários pede fila e escolha de runner |
| Roteamento por dono | Sem dono nos dados, não há o que rotear; depende de vários runners |
| Lista de permitidos, times e papéis | O uso é de uma pessoa só; permissões só fazem sentido com mais gente |
| E-mail e senha | O login só com o Google já resolve e evita guardar senhas |
| Sandbox | O isolamento atual é um git worktree por card, que **não é sandbox**: use só em repositórios próprios |
| Iniciativas | Uma iniciativa reúne vários projetos (ex.: back e front) com `spec.md`, `plan.md` e contrato da API; só depois de artefatos e aprovação estáveis |
| Verificação por comandos | O harness rodar comandos por coluna (ex.: `go test ./...`), com a falha voltando ao agente e limite de tentativas |

## Próxima feature: modelo escolhido na web, chave só no runner

Hoje o modelo é escolhido na CLI (`osamu init`, `osamu models`), e o agente na web não sabe qual usar.
O desenho combinado é a web escolher o **modelo** de cada agente, e a máquina do runner guardar o
**provedor e a chave**. A chave nunca sai da máquina, e o server nunca guarda segredo de terceiros.

Como fica:

1. **Agente ganha um campo de modelo, opcional.** Vazio significa "usar o modelo padrão do runner".
2. **O runner informa os modelos disponíveis ao server**, pelo WebSocket que já existe: ao conectar, ele
   lista os modelos no provedor configurado (`GET /models`, como o `osamu models` faz hoje) e envia os
   nomes. O server guarda a última lista e a web a mostra no formulário do agente. Sem runner
   conectado, a web mostra a última lista conhecida, marcada como desatualizada, e aceita digitar o nome.
3. **Ao executar um card, o modelo do agente viaja na mensagem de execução** e vale mais que o padrão do
   runner. O provedor e a chave continuam sendo os de `~/.osamu/config.json`.
4. **A CLI encolhe.** O `osamu init` pergunta só o executor, o provedor e a chave, e o modelo da CLI vira
   o padrão para agentes sem modelo. O seletor de `osamu models` deixa de ser necessário, mas a listagem
   (`--list`, `--json`) continua útil para depurar.

Pontos a decidir quando for feito:

- O que fazer se o modelo do agente não existe no provedor do runner (falhar a execução com uma mensagem
  clara, sem trocar de modelo em silêncio).
- Executor `claude`: o campo de modelo vira o nome que o `claude --model` aceita (ex.: `sonnet`), e a
  lista vem de um conjunto fixo, não do provedor.
- Mudança de protocolo: o runner anuncia `models` ao conectar e o server manda `model` na execução; os
  dois lados precisam aceitar a ausência do campo, para runner e server novos e antigos conviverem.
- Migração: coluna nova e opcional em `agents`; nada muda para quem não preencher.
- Teste e2e: precisa de um provedor falso que responda `/models`, como o `fakeModel` dos testes da CLI.

## Mais adiante

- Agent Runtime avançado: controle de contexto, mais ferramentas, outros executores (ex.: Codex).
- Vários agentes por coluna (o modelo de dados já aceita).
- PR automático, Jira e uma visualização no estilo do Orca.
