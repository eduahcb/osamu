# Guia do Osamu

Para quem está chegando: o que é o projeto, os conceitos por trás dele e como as peças se encaixam.
Não é preciso conhecer agentes de IA.

## O que é o Osamu

Uma **product factory** open source. Você monta um quadro kanban com as etapas do seu desenvolvimento
(especificar, planejar, implementar, testar), coloca um agente de IA em cada coluna e move os cards.
O agente faz o trabalho da etapa, e você revisa antes de o card avançar.

É também um projeto de estudo de **harness engineering** e **agent orchestration**.

> **Estado atual:** existem o runner no terminal (com o Agent Runtime próprio e o executor do Claude Code)
> o kanban (API e tela) e a ligação entre os dois: mover um card dispara o agente. O estado e o log
> aparecem ao vivo na tela. A biblioteca de skills e agentes já existe.
> Ainda faltam de agentes, os artefatos e o PR. Este guia descreve o desenho completo e marca o que já existe.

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
| Agente (no Osamu) | Instruções, ferramentas, skills e references. O modelo é escolhido na coluna, não no agente | "Revisor de QA" |

### Quadro, projeto, card e iniciativa

| Termo | O que é |
|---|---|
| Quadro (board) | As colunas do fluxo. No futuro, pertence a um time |
| Projeto (project) | Um repositório git de código cadastrado no Osamu |
| Card | Uma tarefa do quadro, sempre ligada a **um** projeto |
| Iniciativa (planejada) | Um objetivo que pode envolver vários projetos, com spec e plano próprios |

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
[tool]        list_files .
[tool]        read_file main.go
[agent]       O arquivo define uma função de soma...
[done]        3 turns · 2.6s · 818 tokens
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
| Web | A tela (SvelteKit) | Mostra o quadro e o que os agentes estão fazendo | Navegador | Sim, só o kanban |
| Server | O cérebro (Go) | Guarda os dados, controla o quadro e decide o que roda | Sua máquina ou um servidor | Sim, só o kanban |
| PostgreSQL | O banco | Quadros, projetos, cards, skills, agentes e artefatos | Junto do server | Sim, quadros, projetos, colunas e cards |
| Runner | O braço (Go) | Recebe o trabalho, roda o agente e devolve o que aconteceu | Máquina onde está o código | Sim, no terminal |
| Executor | A interface de quem roda o loop | Permite trocar de harness sem mudar o resto | Dentro do runner | Sim |
| Agent Runtime | O nosso harness | Roda o Agent Loop | Dentro do runner | Sim, versão mínima |
| Claude Code | Harness de terceiros | Alternativa ao nosso runtime | Dentro do runner | Sim, opcional |

### Por que server e runner são separados

O código e os agentes ficam na máquina de quem desenvolve. O server só coordena: ele não precisa do
seu repositório nem de chave de modelo. No futuro, um server poderá atender vários runners.

## Como um card anda

Cada coluna é configurada à parte, em **Configure**. O Osamu não conhece nomes de coluna.

| Opção | O que faz |
|---|---|
| Agent | quem roda quando o card entra. Sem agente, o card só fica ali |
| Model | o provedor e o modelo que o agente usa **nesta coluna**, numa lista só: um grupo por provedor (o nome que você deu no `osamu provider add`, com `(default)` no padrão e o tipo: Claude Code ou model API) e, embaixo, os modelos dele. Escolher um item guarda os dois e o resumo da coluna mostra `provedor › modelo`. Digitar um nome livre guarda só o modelo, e o runner decide o provedor (veja abaixo). Vazio usa o padrão do runner |
| Produces | título do documento que o agente preenche (opcional) |
| When the agent finishes | ficar, esperar sua aprovação ou avançar sozinho (modo autônomo) |

O modelo é da coluna, não do agente: o mesmo agente pode rodar em vários boards, cada coluna com um modelo
(mais forte para planejar, mais barato para implementar), e trocá-lo vale para os próximos cards. A lista
vem do seu runner: ao conectar, ele pergunta ao provedor quais modelos tem e os anuncia ao server, que a guarda
(`GET /api/runner/models`). O último item da lista, **Refresh list**, pede a lista de novo, sem reiniciar o runner (some sem runner conectado). Sem runner
conectado, a tela mostra a última lista; se o provedor falhar, mostra o motivo, e em todo caso o nome pode ser
digitado. No executor `claude` a lista é fixa (`sonnet`, `opus` e `haiku`, os apelidos do `claude --model`), porque o Claude Code não lista modelos; um nome completo também serve, digitado, e o nome de outro provedor (como `models/gemini-...`) não serve. A tela avisa se o provedor da coluna não está no runner (a execução falha até você rodar `osamu provider add <nome>`), se ele
deu erro ao listar, e se o modelo não está em nenhuma lista; sem provedor escolhido e com o modelo em dois provedores, ela
diz que o padrão será usado. Um nome fora da lista é avisado, e a execução falha com a mensagem do provedor se ele não o conhecer.
Sem modelo na coluna e sem padrão no provedor, a execução falha antes de começar, dizendo as duas saídas (no
Claude Code o último recurso é `sonnet`). O log do card mostra o provedor e o modelo que a execução usou (`Model provedor › modelo`).

**Como o runner escolhe o provedor.** O runner anuncia ao server **todos** os provedores dele, cada um com a sua lista
de modelos; um provedor que falha só mostra o próprio erro. A coluna manda o nome do provedor com o trabalho, e:

1. com `provider` na coluna, é esse. Se ele não estiver configurado neste runner, a execução **falha antes de
   começar** (sem worktree e sem chamar modelo), dizendo para rodar `osamu provider add <nome>` ou escolher outro;
2. sem `provider`, mas com um modelo que aparece na última lista de **um só** provedor, é esse provedor;
3. senão, o provedor padrão (`osamu provider default`).

A flag `--executor claude|runtime` do `osamu runner` continua valendo: força o primeiro provedor daquele tipo em todas as
execuções, ignorando a coluna.

**Recarregar sem reiniciar.** `osamu provider add|remove|default` e `osamu config set` avisam o runner em segundo plano
(`SIGHUP`), que relê o `config.json`, troca os provedores e anuncia de novo, e a saída diz
`The runner reloaded the providers.`. Uma execução em andamento termina com o provedor que já tinha. Se o runner roda
em primeiro plano, mande o `kill -HUP <pid>` você mesmo. Além disso, o runner anuncia os modelos de novo a cada 6 horas
enquanto está conectado, e o `osamu init` só oferece reiniciar quando o login muda. A API devolve a lista completa em
`GET /api/runner/models` (`providers`, com `name`, `type`, `models` e `error`, e `default`), e mantém `executor`,
`models` e `error` do provedor padrão para telas antigas.

Um card nasce pelo botão **New card**, no alto do quadro, onde você escolhe a coluna. Se ela tiver
agente, ele começa assim que o card é criado.

1. Você move o card para uma coluna com agente.
2. O agente recebe o card, os documentos já escritos e o diff da branch.
3. Ao terminar, o documento aparece em uma aba do card. Se o agente não o gravar, o harness cobra
   duas vezes e depois falha.
4. Com aprovação: **Approve** leva o card à coluna da direita; **Request changes** roda a etapa de
   novo com o seu comentário. Você também pode editar o documento antes de aprovar.
5. Mover o card à mão continua valendo e encerra a espera.

Avançar é sempre para a direita, e o card para na primeira coluna sem agente. As setas no topo da
coluna mudam a ordem.

Um **artefato** (o documento) substitui a memória que o modelo não tem entre uma etapa e outra.
A verificação com build e testes ainda não existe.

Para estudar: `server/board/review.go` e `agentruntime/skills.go` (`write_artifact`).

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
go run ./cmd/osamu init                     # login, provedor e runner, passo a passo
# ou, sem as telas:
go run ./cmd/osamu config set base-url https://generativelanguage.googleapis.com/v1beta/openai
go run ./cmd/osamu config set api-key       # a chave é lida da entrada, fora do histórico
go run ./cmd/osamu config list --models     # confere a chave e mostra os nomes dos modelos
go run ./cmd/osamu config set model <nome>  # o modelo padrão do provedor padrão (opcional: a coluna escolhe o dela)
go run ./cmd/osamu exec --repo /caminho/de/um/repo-de-teste --prompt "Explique este projeto"
```

Para rodar o mesmo pedido no Claude Code, se você o tiver instalado, acrescente `--executor claude`.
Em desenvolvimento, `--env-file .env` carrega as variáveis do `.env` (o `make run-runner` faz isso).

Para entender o runtime pelo código, leia em `internal/runner/executor/agentruntime/`, nesta ordem:
`loop.go`, `tools.go`, `model.go`.

O que você pede e os arquivos lidos são enviados ao provedor do modelo. Em planos gratuitos, esse
conteúdo pode ser usado para treinamento.

## Login

O Osamu entra com o Google (OAuth 2.0 com OpenID Connect). Para usar localmente você cria o seu cliente
OAuth, como o `README` explica, e preenche `OSAMU_GOOGLE_CLIENT_ID` e `OSAMU_GOOGLE_CLIENT_SECRET`.

| Variável | Padrão | Para quê |
|---|---|---|
| `OSAMU_GOOGLE_CLIENT_ID`, `OSAMU_GOOGLE_CLIENT_SECRET` | vazio | As credenciais do Google. Sem elas o login responde 503 |
| `OSAMU_PUBLIC_URL` | `http://localhost:8080` | Onde o navegador enxerga o server. O callback do Google é esta URL + `/api/auth/google/callback`. Com `https`, os cookies ganham `Secure` |
| `OSAMU_WEB_URL` | `http://localhost:5173` | Para onde o navegador volta depois do login |
| `OSAMU_OIDC_ISSUER` | `https://accounts.google.com` | O emissor OpenID. Só muda nos testes, que usam um Google de mentira |

Como funciona, em ordem:

1. O botão da landing abre `GET /api/auth/google`. O server guarda `state`, um verificador PKCE e um `nonce`
   num cookie curto e manda o navegador ao Google.
2. O Google volta em `GET /api/auth/google/callback`. O server confere o `state`, troca o código pelo `id_token`
   e valida a assinatura, o emissor, a audiência, a validade e o `nonce`. O e-mail precisa estar verificado.
3. A pessoa é achada pelo `sub` do Google, e não pelo e-mail, que pode mudar. No primeiro acesso ela é cadastrada.
4. O server abre uma **sessão**: um token aleatório vai no cookie `osamu_session` (`HttpOnly`, `SameSite=Lax`),
   e só o **hash** dele fica no banco. A sessão vale 30 dias e é renovada com o uso.

As tabelas são `users`, `accounts` (o jeito de entrar) e `sessions`, no modelo do Better Auth. Toda a API
exige sessão ou chave de API (401 sem elas), menos o login e o WebSocket do runner, que confere a própria credencial. `GET /api/me`
diz quem está logado, e `POST /api/auth/logout` apaga a sessão.

A tela e o server precisam estar no mesmo *site* para o cookie viajar: use `localhost` nos dois, ou `127.0.0.1`
nos dois. Misturar não funciona.

### Chaves de API

Para a CLI e o runner, que não têm navegador, existe a **chave de API**: pessoal, com o mesmo acesso da sua
sessão e sem escopos. Você cria em **Settings** (menu da conta), em `/settings/api-keys` (a tela Settings tem as abas **API keys** e **MCP**), com um nome e uma
validade opcional (90 dias vêm sugeridos; "Never" também vale).

- O formato é `osu_` + 43 caracteres. A chave inteira aparece **uma vez**, ao criar. O banco guarda só o hash
  (SHA-256) e os 4 últimos caracteres, que a lista mostra para você reconhecê-la.
- Vale em `Authorization: Bearer osu_...` em qualquer rota da API. Chave revogada, vencida ou desconhecida dá 401,
  e uma chave ruim não cai para o cookie.
- Chave não cria nem revoga chaves (403): isso é só pela sessão do navegador.
- O botão **CLI setup**, na mesma página, abre uma drawer com os três passos (instalar, `osamu login --server`,
  `osamu project add`), cada um com um botão de copiar, e a lista de downloads por plataforma, que vem do server (`GET /api/cli`): só
  aparecem os arquivos que existem na pasta dele, e sem nenhum a drawer avisa que o server não tem builds. Os
  comandos usam o endereço do server, e nenhum leva a chave. O passo do runner não está lá.
- Rotas: `GET /api/api-keys`, `POST /api/api-keys` (`{"name", "expires_in_days"}`; nulo é "nunca vence") e
  `DELETE /api/api-keys/{id}` (revoga).
- O WebSocket do runner exige a chave (não há mais `OSAMU_RUNNER_TOKEN`); o server registra no log de
  quem é a chave que conectou.

```sh
curl -H "Authorization: Bearer osu_..." http://localhost:8080/api/me
```

Por enquanto qualquer conta Google entra, e os dados (quadros, projetos, agentes, skills) são de todos.
Lista de permitidos, times e papéis ficam para depois, assim como e-mail e senha.

## O kanban (API)

Precisa também de Docker, para o PostgreSQL 18.

```bash
make dev        # sobe o banco e o server, com recarga automática (air)
make test       # os testes da API usam um banco temporário
make generate   # regenera o código depois de mudar o SQL (sqlc)
make db-stop    # desliga o banco
make db-reset   # apaga o banco e o volume (pede confirmação)
```

Em outro terminal, monte um quadro (os ids abaixo valem para um banco recém-criado). A API exige sessão:
entre pela tela, abra as ferramentas do navegador e copie o valor do cookie `osamu_session`.

```bash
api=http://localhost:8080/api
json='Content-Type: application/json'
session='Cookie: osamu_session=COLE_AQUI'   # vale 30 dias

curl -X POST $api/projects -H "$session" -H "$json" -d '{"origin":"git@github.com:acme/backend.git"}'
curl -X POST $api/boards -H "$session" -H "$json" -d '{"name":"time"}'
curl -X POST $api/boards/1/columns -H "$session" -H "$json" -d '{"name":"Especificar"}'
curl -X POST $api/boards/1/columns -H "$session" -H "$json" -d '{"name":"Planejar"}'
curl -X POST $api/columns/1/cards -H "$session" -H "$json" -d '{"title":"Adicionar login","project_id":1}'
curl $api/cards/1 -H "$session"                  # um card (o MCP usa isto no `get_card`)
curl -X POST $api/cards/1/move -H "$session" -H "$json" -d '{"column_id":2,"position":0}'
curl -H "$session" $api/boards/1
```

A API escuta só na sua máquina e **não deve ser exposta na internet**: o login existe, mas qualquer conta Google entra.

Ordem de leitura do código, em `internal/server/`: `store/migrations`, `store/queries`, `board`, `api`,
e por fim `cmd/server/main.go`.

## A tela

Precisa de Node 24 e pnpm. Com o server no ar (`make dev`), em outro terminal:

```bash
pnpm install    # também liga o hook que valida as mensagens de commit
pnpm dev        # abre em http://localhost:5173 (a landing; o app fica em /dashboard)
```

```bash
pnpm check      # tipos
pnpm lint       # Prettier e ESLint
pnpm test       # Vitest
pnpm build      # gera os arquivos estáticos em web/build
```

É uma SPA (renderizada só no navegador), com SvelteKit 3, CSS puro e design tokens em
`web/src/lib/styles/tokens.css`. O arrastar usa `svelte-dnd-action`, isolado em `column-view.svelte`.
Nomes de arquivo usam kebab-case (`card-dialog.svelte`), e o lint recusa os demais.
A tela chama o server pelo endereço em `API_URL` (`web/.env`, gravado no build). O server só aceita,
pelo navegador, as origens em `OSAMU_ALLOWED_ORIGINS`. Os valores padrão já funcionam localmente.
O server ainda não entrega a tela pronta em produção.

O projeto configura o MCP oficial do Svelte em `.mcp.json`, para assistentes de código consultarem a documentação.

## Commits e versões

As mensagens seguem o padrão [Conventional Commits](https://www.conventionalcommits.org/pt-br/),
como `feat: ...` e `fix: ...`, e o commitlint recusa as demais. O release-please usa essas mensagens
para calcular a versão e abrir um pull request de release no GitHub.

## Instalar a CLI

O server entrega a CLI: não precisa do GitHub nem de a release ser pública.

```bash
curl -fsSL http://localhost:8080/install.sh | sh      # use o endereço do seu server
```

O `install.sh` é embutido no server (`internal/server/clidist`), que escreve o próprio endereço
(`OSAMU_PUBLIC_URL`) dentro dele. Ele detecta macOS ou Linux e amd64 ou arm64, baixa o arquivo de
`<server>/downloads/`, **confere o checksum** (`checksums.txt`) e instala em `~/.local/bin`, sem `sudo`.
Não mexe no seu `.zshrc`: se a pasta não estiver no `PATH`, mostra a linha `export PATH=...` para você colar.
Variáveis: `OSAMU_INSTALL_DIR` e `OSAMU_DOWNLOAD_URL` (um espelho). Windows não tem binário.
Confira com `osamu --version`.

As rotas são públicas (o `curl` não tem sessão, e o binário é aberto): `GET /install.sh`,
`GET /downloads/<arquivo>` (só os quatro `osamu_<os>_<arch>.tar.gz` e o `checksums.txt`) e `GET /api/cli`, que
lista o que existe e alimenta a drawer **CLI setup**.

### De onde vêm os binários

O server lê os arquivos de uma pasta, `OSAMU_DOWNLOADS_DIR`, com a saída do **goreleaser**
(`.goreleaser.yaml`): os quatro `osamu_<os>_<arch>.tar.gz` e o `checksums.txt`. Sem a variável, `/downloads`
responde 404 e a drawer avisa "This server has no CLI builds".

- **Dev:** `make cli-dist` gera os arquivos em `dist/`; use `OSAMU_DOWNLOADS_DIR=dist`.
- **VPS:** a cada release, o deploy copia os arquivos para a pasta, por exemplo
  `gh release download --repo eduahcb/osamu --clobber --pattern 'osamu_*' --pattern checksums.txt --dir /var/lib/osamu/downloads`
  (o workflow `release-please` compila o `osamu` e anexa os arquivos à release, que é onde eles nascem).
- **Testar sem publicar:** `make cli-dist` e `scripts/test-install.sh` (o CI faz o mesmo).

### O runner como serviço (systemd)

Para um runner que fica ligado numa VPS ou numa máquina sua, depois de `osamu login` e `osamu project add`
com o mesmo usuário. O serviço usa `--foreground`: o systemd é quem cuida do processo. Salve como `/etc/systemd/system/osamu-runner.service`, troque `eu` e o caminho:

```ini
[Unit]
Description=Osamu runner
After=network-online.target
Wants=network-online.target

[Service]
User=eu
ExecStart=/home/eu/.local/bin/osamu runner --foreground
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

`sudo systemctl enable --now osamu-runner` liga, e `journalctl -u osamu-runner -f` mostra o log. O serviço lê
`~/.osamu` do usuário `eu`. Se a chave for revogada, o runner sai com a mensagem para rodar `osamu login`
(e o `Restart=always` tenta de novo a cada 5 s até você entrar).

## A CLI `osamu`

Um só binário (`cmd/osamu`, com [cobra](https://cobra.dev)) faz a CLI e o runner. O server é outro binário (`cmd/server`).
Todo comando funciona sem tela, e os que devolvem dados aceitam `--json` (o `osamu mcp` fala o protocolo MCP, não JSON de comando). Só o `osamu init` tem telas interativas (Bubble Tea), e ele tem um modo sem perguntas. Todo texto que a CLI mostra (ajuda, flags, erros e telas) está em inglês.

| Comando | O que faz |
|---|---|
| `osamu init` | Configura tudo de uma vez, uma vez só, em quatro passos com telas no terminal: **login** (pede a chave, abre a página de chaves e confere no server), **provedores** (adiciona um ou mais provedores, cada um com um nome: Claude Code ou uma API de modelos, cuja chave ele confere listando os modelos; se falhar, oferece tentar de novo, trocar o provedor ou salvar assim mesmo. O provedor padrão é o das colunas sem modelo), **runner** (liga em segundo plano) e **assistentes** (se o `claude` está no PATH e o servidor `osamu` ainda não está registrado nele, pergunta se deve rodar `claude mcp add --scope user osamu -- osamu mcp`; sem o `claude`, só explica como ligar outro assistente). Passo já feito aparece com o valor atual e fica, a menos que você escolha refazer; se o login mudou e há um runner rodando, oferece reiniciá-lo; se só os provedores mudaram, o runner os recarrega sozinho. Não pede o modelo: cada coluna do board escolhe o seu. Termina com um resumo e as próximas ações: `osamu project add` no clone e configurar a coluna na tela. Sem terminal, com `--yes` ou `--json`, não pergunta: use `--server`, `--key`, `--executor`, `--base-url`, `--api-key`, `--model` (o modelo padrão do runner, opcional) e `--no-runner`. O passo dos assistentes **nunca mexe no Claude Code sem a sua resposta**: com `--yes`, `--json` ou sem terminal ele só mostra o comando, e `--no-mcp` o pula |
| `osamu login [--server URL] [--key osu_...]` | Confere a chave no server e a guarda em `~/.osamu/credentials` (0600). Sem `--key`, lê da entrada padrão |
| `osamu logout` | Apaga a chave guardada aqui. Ela continua valendo até você revogá-la em Settings |
| `osamu config list --models` | Pergunta ao provedor configurado quais modelos ele tem (`--json` também): serve para conferir a chave e ver o que digitar na coluna |
| `osamu provider add\|list\|remove\|default\|models` | Gerencia os provedores do runner, cada um com nome. Ex.: `osamu provider add gemini --type gemini` e `osamu provider add claude --type claude-code`; `osamu provider default gemini` troca o padrão. A coluna escolhe o provedor pelo nome, e o runner em segundo plano recarrega a lista na hora, sem reiniciar |
| `osamu config set\|get\|list` | As chaves antigas (`base-url`, `api-key`, `model`, `executor`) agora atuam no **provedor padrão**; o arquivo `~/.osamu/config.json` (0600) guarda uma lista de provedores, e arquivos do formato antigo migram sozinhos ao serem lidos. O server nunca vê as chaves. `OSAMU_BASE_URL`, `OSAMU_API_KEY`, `OSAMU_MODEL` e `OSAMU_EXECUTOR` valem mais que o arquivo. A flag `--executor` do runner vale mais que a configuração |
| `osamu project add [pasta]` | Cadastra o repositório e liga o projeto a este clone |
| `osamu mcp` | Servidor MCP em stdio, para Claude Code, Cursor e outros assistentes (veja abaixo) |
| `osamu runner` | Conecta ao server com a chave, avisa `runner is connected` e passa para **segundo plano**, devolvendo o terminal. Se o server estiver fora do ar (ou não responder em 10 s) ou a chave for recusada, falha na hora dizendo o motivo, e não sobe |
| `osamu runner status [--json]` · `logs [-f] [-n 50]` · `stop` | Vê se está rodando (pid, desde quando), lê o log e o encerra. `stop` cancela a execução em andamento antes de sair |
| `osamu runner --foreground` | Fica neste terminal, com os eventos na tela (Ctrl+C sai). É o que o systemd e o `make runner` usam. Sem rede, tenta de novo com espera crescente (até 30 s); chave recusada: para e manda rodar `osamu login` |
| `osamu exec --repo --prompt` | Roda um pedido numa pasta, sem server |

### MCP

`osamu mcp` fala o protocolo MCP pelo stdin e stdout: o assistente o inicia como um processo filho, e ele age
**como você**, com a chave que o `osamu login` guardou. Cada ferramenta chama a API do server, então o que o
assistente faz aparece na tela na hora. Sem login, o comando falha com "you are not logged in".

```bash
claude mcp add --scope user osamu -- osamu mcp     # Claude Code (o `osamu init` oferece fazer isso)
# Cursor e outros: {"command": "osamu", "args": ["mcp"]}
```

A tela mostra os mesmos comandos, prontos para copiar, e a lista das ferramentas em **Settings → MCP**.

Se o assistente não enxergar o Osamu, rode `osamu mcp --check` (ou `--json`): ele **não serve nada e não muda nada**,
só diz se você está logado, se o server responde e se o Claude Code tem o servidor registrado, com o comando que
falta. Falha (código 1) quando o login ou o server não funcionam; o Claude Code ausente é só um aviso. No dia a
dia basta abrir o `claude` normal em qualquer pasta: o MCP vale em todos os seus projetos. Ao conectar, o servidor
entrega ao assistente as instruções do fluxo (status do card, `next`, quando aprovar ou publicar), em
`internal/mcp/tools.go`.

Quadro, coluna e projeto aceitam o **nome** (inteiro, sem diferenciar maiúsculas; ou um pedaço que só uma
opção tenha) ou o **id**. Nome ambíguo ou inexistente dá um erro que lista as opções com os ids, para o
assistente acertar na chamada seguinte. Sem quadro citado, vale o único que existir.

**O projeto vem do repositório onde o assistente foi aberto.** O Claude Code inicia o `osamu mcp` na pasta em que
você o abriu, e o servidor lê o `origin` dela (o mesmo critério do `osamu project add`). Se o repositório já está
cadastrado, o `create_card` usa esse projeto sem perguntar. Se **não** está, ele recusa e manda cadastrar (em
Projects na tela, ou `osamu project add` no clone), e **nunca** cai em outro projeto, nem que só exista um. Citar o
`project` na chamada vale sempre. Numa pasta que não é um repositório, vale o único projeto cadastrado, ou o erro com as
opções. O `list_projects` diz qual é o projeto desta pasta (`current`).

| Ferramenta | O que faz |
|---|---|
| `list_boards`, `get_board` | Quadros; um quadro com colunas (agente, modelo, documento) e os cards de cada uma, com o `status` |
| `list_projects` | Projetos cadastrados |
| `get_card` | Card com quadro, coluna, projeto, `status`, última execução e documentos (o plano, por exemplo) |
| `list_card_runs`, `get_run_events` | Execuções do card; log de uma execução (as últimas 50 linhas, até 500 com `limit`) |
| `runner_status` | Se há runner conectado e os modelos que ele oferece |
| `list_agents`, `list_skills` | A biblioteca |
| `create_card`, `update_card` | Cria (na primeira coluna, se não disser) e edita. Entrar numa coluna com agente coloca o card na fila |
| `move_card` | A coluna é do quadro do card: nome, id ou `next` (a seguinte). `position` começa em 1; sem ela, vai para o fim. Um card com execução em andamento não muda de coluna |
| `approve_run`, `request_changes`, `cancel_run` | Revisão e cancelamento, pelo id da execução (`last_run` do `get_card`) |
| `publish_card`, `edit_artifact` | Abre o PR; troca o conteúdo de um documento |

Não há ferramenta para apagar nada, nem para configurar quadros, colunas, agentes ou skills: isso fica na tela.
Cada ferramenta leva as anotações do MCP (somente leitura, destrutiva ou não), e o assistente as usa para pedir
a sua confirmação. A lista, com as descrições, está em `docs/mcp-tools.json` (um teste confere que ela diz o que
o servidor oferece). O código fica em `internal/mcp`: as ferramentas só conhecem a interface `Backend`, que hoje
é a API HTTP (`APIBackend`).

Sem login, os comandos que precisam da chave dizem: "you are not logged in: run `osamu login`". A pasta
`~/.osamu` pode mudar com `OSAMU_HOME`. Por enquanto a CLI não lê o `.env` sozinha (um clone seu poderia ter
um): só com `--env-file`.

## Rodar um agente a partir do quadro

Com o server (`make dev`) e a tela (`pnpm dev`) no ar, prepare a CLI uma vez e ligue o runner:

```bash
# 1. Crie uma chave em Settings (menu da conta) e entre com ela:
go run ./cmd/osamu login --key osu_...
# 2. Dentro do clone de cada projeto, registre-o (cadastra no server e anota a pasta):
cd ~/code/backend && osamu project add
# 3. Ligue o runner:
osamu runner       # conecta e volta ao terminal; em desenvolvimento: make runner (fica na tela, usa o .env)
```

`osamu` é o binário de `cmd/osamu` (`go build -o osamu ./cmd/osamu`); com `go run ./cmd/osamu` vale o mesmo.

O runner em segundo plano guarda o pid em `~/.osamu/runner.pid` e o log em `~/.osamu/runner.log` (0600, trocado
por `runner.log.1` ao passar de 5 MB). O `stop` só envia o sinal se o pid for mesmo de um `osamu runner`: um arquivo
que sobrou de antes de reiniciar a máquina é ignorado. Ele sobrevive ao fechar o terminal, mas não ao reiniciar a
máquina: para isso, use o serviço do systemd acima.

Antes do primeiro card, diga ao runner onde está o clone de cada projeto (veja
[Projetos na API](#projetos-na-api)). Sem isso o card falha com o motivo na tela.

**Agentes de exemplo.** Um banco novo já nasce com dois agentes, para testar sem cadastrar nada (o server os cria ao
subir, só se a biblioteca estiver vazia: quem já tem agentes não ganha os outros de volta ao apagá-los):

- **`dev-plan`** (permissão `read`): investiga o projeto e planeja a implementação ou a correção a partir do título e
  da descrição do card. Entrega o plano como documento.
- **`dev-implement`** (`read` e `edit`): recebe o card **com o plano** e implementa, escrevendo os testes previstos.
  Não tem terminal, então diz no fim o que você deve rodar.

Para ligá-los: crie duas colunas (por exemplo **Plan** e **Implement**); em **Plan** escolha o `dev-plan`, escreva
`Plan` em "produces" e use aprovação; em **Implement** escolha o `dev-implement`. Aprove o plano e o card segue para a
coluna da direita já com o documento. Os agentes são comuns: dá para editá-los em **Agents** (cada gravação cria uma
versão). O texto deles está em `internal/server/library/seed.go`.

1. Em **Skills**, cadastre o passo a passo de uma tarefa (ou importe um `SKILL.md`) e as references.
   Em **Agents**, crie o agente: instruções, skills em ordem e permissões. Na coluna, escolha-o e o **modelo** que ele usa ali.
2. Arraste um card para essa coluna (ou crie um card nela).
3. O card mostra o estado; clique em **Open** para ver o log ao vivo, o commit ou o erro, e para
   cancelar. A tela avisa quando não há runner conectado.

O agente trabalha em um **git worktree** do repositório git do projeto do card, em `~/.osamu/worktrees`, na branch
`osamu/card-<número>`. O seu diretório não muda. Para ver o resultado:

```bash
git -C /caminho/do/repo diff HEAD osamu/card-1
```

Regras atuais:

- o repositório precisa ter ao menos um commit;
- há um runner por vez, e um card por vez;
- se o provedor recusar por limite de uso (429), o runtime espera o tempo indicado e tenta de novo,
  até 5 vezes. Se a espera passar de 2 minutos, a execução falha;
- enquanto o agente trabalha, o card fica travado;
- só há commit quando a execução termina bem, e os hooks do git ficam desligados nele;
- avançar o card continua sendo manual.

A tela recebe as novidades por **Server-Sent Events**: `GET /api/stream` (estados e runner) e
`GET /api/runs/{id}/stream` (log). O aviso interno não leva dados (`server/notify`): quem o recebe
consulta o banco, então uma reconexão não perde linhas. O histórico de execuções anteriores está só
na API: `GET /api/cards/{id}/runs`.

O card não guarda estado: o servidor o deriva da execução mais recente e o devolve em `GET /api/cards/{id}`
e nos cards de `GET /api/boards/{id}`, junto com o resto dos campos:

| Campo | Valores |
|---|---|
| `status` | `idle` (nunca rodou), `queued`, `running`, `in_review` (terminou e espera aprovação), `succeeded`, `failed`, `canceled` |
| `error` | o motivo, quando a última execução falhou; vazio nos demais casos |
| `last_run_id` | id da última execução, ou `null` |

Pendências conhecidas: apagar um card não remove o worktree dele, e muitas abas abertas esgotam o
limite de conexões do navegador por endereço.

Ordem de leitura do código: `internal/protocol`, `server/orchestrator`, `server/hub`, `server/api/stream.go`, `runner/client`,
`runner/worker`, `runner/worktree`.

## O que o modelo recebe (engenharia de contexto)

| Parte | Quando entra |
|---|---|
| Instruções do harness e do agente | sempre, no início |
| Nome e descrição de cada skill, numerados | sempre, no início |
| Texto de uma skill | quando o modelo chama `read_skill` |
| Uma reference | quando o modelo chama `read_reference` |
| Título e descrição do card | sempre, como pedido |

Carregar sob demanda chama-se *progressive disclosure*: economiza contexto, mas custa uma chamada
a mais por leitura, e a ordem das skills é um **pedido** ao modelo, não uma garantia. Para garantir
uma etapa, use uma coluna. O log da execução mostra o que foi aberto.

Cada gravação cria uma versão; a execução usa a última e registra quais foram. No executor do
Claude Code as skills vão inteiras no texto, porque não temos como lhe dar a ferramenta `read_skill`.

Para estudar: `server/library`, `server/orchestrator/job.go`, `agentruntime/skills.go`.

## Pull request

Quando o card tem um commit, o diálogo ganha a aba **Pull request**. O botão envia a branch
`osamu/card-<número>` ao `origin` do repositório git do projeto do card e abre o PR com o
[`gh`](https://cli.github.com), usando o seu login (`gh auth login`). O Osamu não guarda token, e
nada é enviado sem o clique. Se já houver um PR aberto, o envio só o atualiza.

Ele recusa publicar quando:

- a branch leva um commit que não está no `origin` e não foi feito para o card (a branch nasce do
  seu `HEAD`, então um trabalho local seu iria junto);
- há mudanças em `.github/`, porque um workflow escrito pelo agente rodaria com os segredos do
  repositório.

## Lista de quadros

A página inicial lista os quadros em uma tabela, os mais novos primeiro, 10 por página. A busca é por
parte do nome, e ela e a página ficam na URL. A API é `GET /api/boards?q=&page=`.

Enquanto não há quadro, aparecem os primeiros passos. Depois disso, o que ainda falta para um agente
rodar (projeto, agente ou skill) vira um aviso no canto da tela.

## Menu e integrações

O menu da conta fica no rodapé: o gatilho é a sua foto do Google (ou um ícone, se ela faltar) com o seu nome. Ao abrir, ele mostra
nome e e-mail e traz Projects, Integrations, a troca de tema e, por último, o **Sign out**. A foto é o endereço que o Google
manda no login, guardado em `users.image`; no celular o gatilho mostra só a foto. A tela de
integrações mostra o GitHub, ainda sem conexão de verdade.

## Projetos na API

`GET /api/projects` devolve todos, para o campo de escolha dos cards.
`GET /api/projects/search?q=&page=` procura no nome e na URL, 10 por página.

Um projeto é um repositório git, identificado pela **URL do `origin`** normalizada: `POST /api/projects`
recebe só `{"origin": "..."}` e o nome vem do repositório. `git@github.com:o/r.git`,
`https://github.com/o/r` e `HTTPS://GitHub.com/o/r.git/` viram `github.com/o/r`, então são o mesmo projeto
(repetir dá 409). O host fica em minúsculas, e o caminho mantém as maiúsculas. Um repositório no disco
(`/caminho` ou `file://`) também vale, e é como os testes simulam o GitHub. O código está em `internal/gitorigin`.

O server não sabe em que pasta está o clone: isso é de cada runner. O runner lê o mapa
`$OSAMU_HOME/projects.json` (`~/.osamu/projects.json`), de URL normalizada para pasta, a cada trabalho,
e confere que a pasta ainda tem aquele `origin`:

```json
{ "github.com/acme/backend": "/Users/eu/code/backend" }
```

O comando `osamu project add`, dentro do clone, cadastra o projeto no server (ou reaproveita o que já
existe) e preenche esse arquivo. Ele recusa um repositório sem `origin` e, se outra pasta já é o clone do
projeto, pede `--force` para trocá-la. Sem entrada no mapa, o card falha com "run `osamu project add`".
O job que o server manda ao runner leva o `origin`, no lugar do antigo caminho.

## Tela de projetos

Sem nenhum projeto, a tela convida a conectar o GitHub (ainda sem conexão de verdade) e deixa
adicionar pela URL do repositório. Depois, é uma tabela com busca por nome ou URL. **Remove** pede
confirmação e só faz o Osamu esquecer o projeto: o seu clone não é tocado.

## Telas de agentes e skills

Tabela com nome e descrição, versão e data, com busca por nome. A descrição é só para você
achar o agente: o modelo não a recebe. A tela de skills é igual. Na API:
`GET /api/agents/search?q=&page=` e `GET /api/skills/search?q=&page=`.

## Editar uma skill

A skill tem página própria (`/skills/new` e `/skills/:id`). O `SKILL.md` e os demais arquivos (**Files**) aparecem formatados; duplo clique
ou **Edit** mostra o markdown. Só o **Save** grava, criando uma versão nova.

## Editar um agente

O agente tem página própria (`/agents/new` e `/agents/:id`): permissões em cima, depois as instruções e, embaixo,
o workflow de skills. Arraste os cards para mudar a ordem (pelo teclado: Espaço, setas e
Espaço). Clicar em um card abre uma drawer com o preview da skill; **Add skill** procura outra.

## Tokens

Cada card mostra quantos tokens já gastou, somando todas as execuções, inclusive as que falharam ou
foram canceladas. O número sobe enquanto o agente trabalha. Ao abrir o card há o total, com entrada e
saída, e o consumo por execução. Com o Claude Code, o número só chega no fim da execução (e não chega
se ela for cancelada). Custo em dinheiro não é calculado.

## Testes

| Comando | O que roda |
|---|---|
| `make cli-dist` | gera em `dist/` os arquivos da CLI que o server entrega (precisa do goreleaser) |
| `make cover` | testes em Go, com cobertura (precisa do `make db`) |
| `pnpm test:coverage` | testes unitários do front, com cobertura |
| `make e2e` | navegador de verdade, com server, runner, banco e git; só o modelo e o Google são falsos |

O e2e usa as portas 8081, 5197 (o Google falso), 5198 (o modelo falso) e 5199 e o banco `osamu_e2e`, então não mexe
no seu ambiente. O login do e2e passa pelo fluxo de verdade: um `login.mjs` entra uma vez e todos os testes
começam logados.
O CI (`.github/workflows/ci.yml`) roda os três em cada PR. A cobertura mínima é 85% no Go e 90%
nas linhas da lógica do front; as telas são cobertas pelo e2e.

## Onde ler mais

| Documento | Conteúdo |
|---|---|
| [futuro.md](futuro.md) | O que ficou de fora e entra no futuro |
| [arquitetura.md](arquitetura.md) | Diagramas, artefatos e contratos de coluna |
| [estrutura.md](estrutura.md) | Pastas do projeto (parte ainda planejada) |
