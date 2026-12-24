# Osamu

**English** · [Português](README.pt-BR.md)

An open source product factory that orchestrates AI agents across the development flow: a kanban
board where each column can have an agent, powered by its own Agent Runtime.

- **Your own board:** you create the columns; each card works on one project (a git repository).
- **Versioned agents and skills**, each with its model and permissions.
- **A flow you control:** documents per step (such as a plan), approval or automatic advance.
- **Isolated work:** every card gets a git worktree and a branch; a pull request is only opened when you ask.
- **Any model** with an OpenAI-compatible API, including local ones. Claude Code is an optional executor.

## Getting started

You need Go 1.27, Node 24, pnpm, Docker and git (plus [`gh`](https://cli.github.com) to open pull requests).

```bash
cp .env.example .env   # fill in your API key, model and Google credentials
pnpm install
make dev               # database and server
pnpm dev               # web app at http://localhost:5173 (landing page; the app is at /dashboard)
make runner            # the process that runs the agents (see below)
```

### Signing in

Osamu signs you in with Google, so you need your own OAuth client (it takes a couple of minutes):

1. In the [Google Cloud console](https://console.cloud.google.com/apis/credentials), create an **OAuth client ID** of type **Web application**. If asked, set up the consent screen as *External* and add your own email under *Test users*.
2. Under **Authorized redirect URIs**, add exactly `http://localhost:8080/api/auth/google/callback`. *Authorized JavaScript origins* can stay empty.
3. Put the client ID and secret in `.env` as `OSAMU_GOOGLE_CLIENT_ID` and `OSAMU_GOOGLE_CLIENT_SECRET`, and restart `make dev`.
4. Open **http://localhost:5173** (use `localhost`, not `127.0.0.1`: the session cookie only travels between addresses of the same site) and click **Sign in with Google**.

Without the credentials the server still starts, and signing in answers with what is missing.

### Connecting the runner

The runner is part of the `osamu` CLI and signs in with an API key, not a browser:

0. Install the CLI: `curl -fsSL http://localhost:8080/install.sh | sh` (the server serves the script and the binaries from `OSAMU_DOWNLOADS_DIR`, see the guide; it installs `osamu` in `~/.local/bin`, no `sudo`). Or build it: `go build -o osamu ./cmd/osamu`.
1. `osamu init`, once. It signs you in (create the API key in **Settings**, it is shown once), lets you add one or more named providers (model APIs with a key, or Claude Code), starts the runner in the background (`osamu runner status|logs|stop`) and offers to connect Claude Code to your boards over MCP (other assistants: **Settings → MCP**). The model key stays on your machine (`osamu provider`). Without a terminal, pass flags: `osamu init --yes --key ... --base-url ...`.
2. Inside the clone of each project, run `osamu project add`. It registers the repository by its `origin` URL.
3. On the board, configure a column: pick its agent and the model it uses (the list comes from your runner). Then move a card to it. `make runner` keeps the runner in the foreground for development.

The **[Osamu guide](docs/guia.md)** (in Portuguese) explains the concepts and how to use it.

## Tests

```bash
make cover           # Go tests with coverage
pnpm test:coverage   # web unit tests
make e2e             # browser tests with a fake model
```

## Warnings

This is an MVP built for learning, meant for **local, single-user use**:

- **anyone with a Google account can sign in**: there is no allowlist or roles yet, so do not expose the server to the network;
- **there is no sandbox**: use it on your own repositories, with no secrets in files;
- whatever the agent reads is **sent to the model provider** you configure.

## License

[MIT](LICENSE)
