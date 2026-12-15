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
cp .env.example .env   # fill in your API key and model
pnpm install
make dev               # database and server
pnpm dev               # web app at http://localhost:5173 (landing; o app fica em /dashboard)
make runner            # the process that runs the agents
```

The **[Osamu guide](docs/guia.md)** (in Portuguese) explains the concepts and how to use it.

## Tests

```bash
make cover           # Go tests with coverage
pnpm test:coverage   # web unit tests
make e2e             # browser tests with a fake model
```

## Warnings

This is an MVP built for learning, meant for **local, single-user use**:

- **there is no login**: do not expose the API to the network;
- **there is no sandbox**: use it on your own repositories, with no secrets in files;
- whatever the agent reads is **sent to the model provider** you configure.

## License

[MIT](LICENSE)
