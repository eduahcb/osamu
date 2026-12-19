# Osamu

[English](README.md) · **Português**

Product factory open source para orquestrar agentes de IA no fluxo de desenvolvimento: um kanban em
que cada coluna pode ter um agente, com um Agent Runtime próprio.

- **Quadro livre:** você cria as colunas; cada card trabalha em um projeto (um repositório git).
- **Agentes e skills** versionados, com modelo e permissões.
- **Fluxo com controle:** documentos por etapa (como um plano), aprovação ou avanço automático.
- **Trabalho isolado:** cada card tem um git worktree e uma branch; o PR só é aberto quando você pede.
- **Qualquer modelo** com API no formato da OpenAI, inclusive local. O Claude Code é um executor opcional.

## Começar

Precisa de Go 1.27, Node 24, pnpm, Docker e git (e do [`gh`](https://cli.github.com), para abrir PRs).

```bash
cp .env.example .env   # preencha a chave, o modelo e as credenciais do Google
pnpm install
make dev               # banco e server
pnpm dev               # tela, em http://localhost:5173 (landing; o app fica em /dashboard)
make runner            # quem executa os agentes (veja abaixo)
```

### Entrar

O Osamu entra com o Google, então você precisa do seu próprio cliente OAuth (leva poucos minutos):

1. No [console do Google Cloud](https://console.cloud.google.com/apis/credentials), crie um **ID do cliente OAuth** do tipo **Aplicativo da Web**. Se pedir a tela de consentimento, escolha *Externo* e adicione o seu e-mail em *Usuários de teste*.
2. Em **URIs de redirecionamento autorizados**, adicione exatamente `http://localhost:8080/api/auth/google/callback`. As *Origens JavaScript autorizadas* podem ficar vazias.
3. Coloque o ID e o segredo no `.env`, como `OSAMU_GOOGLE_CLIENT_ID` e `OSAMU_GOOGLE_CLIENT_SECRET`, e reinicie o `make dev`.
4. Abra **http://localhost:5173** (use `localhost`, e não `127.0.0.1`: o cookie da sessão só acompanha chamadas entre endereços do mesmo site) e clique em **Sign in with Google**.

Sem as credenciais o server sobe do mesmo jeito, e o login responde dizendo o que falta.

### Ligar o runner

O runner faz parte da CLI `osamu` e entra com uma chave de API, não com o navegador:

0. Instale a CLI: `curl -fsSL http://localhost:8080/install.sh | sh` (o server serve o script e os binários da pasta `OSAMU_DOWNLOADS_DIR`, veja o guia; ele instala o `osamu` em `~/.local/bin`, sem `sudo`). Ou compile: `go build -o osamu ./cmd/osamu`.
1. `osamu init`, uma vez só. Ele faz o login (crie a chave de API em **Settings**; ela aparece uma única vez), deixa escolher quem executa os agentes (um provedor e a chave, ou o Claude Code) e liga o runner em segundo plano (`osamu runner status|logs|stop`). A chave do modelo fica na sua máquina (`osamu config`). Sem terminal, passe flags: `osamu init --yes --key ... --base-url ...`.
2. Dentro do clone de cada projeto, rode `osamu project add`. Ele cadastra o repositório pela URL do `origin`.
3. No board, configure uma coluna: escolha o agente e o modelo que ele usa ali (a lista vem do seu runner). Depois mova um card para ela. `make runner` deixa o runner na tela, para desenvolvimento.

O **[Guia do Osamu](docs/guia.md)** explica os conceitos e como usar.

## Testes

```bash
make cover           # testes em Go, com cobertura
pnpm test:coverage   # testes unitários do front
make e2e             # testes de navegador, com um modelo falso
```

## Avisos

É um MVP para aprendizado, para **uso local e de uma pessoa**:

- **qualquer conta Google consegue entrar**: ainda não há lista de permitidos nem papéis, então não exponha o server na rede;
- **não há sandbox**: use em repositórios seus, sem segredos em arquivos;
- o que o agente lê é **enviado ao provedor do modelo** que você configurar.

## Licença

[MIT](LICENSE)
