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
cp .env.example .env   # preencha a chave e o modelo
pnpm install
make dev               # banco e server
pnpm dev               # tela, em http://localhost:5173 (landing; o app fica em /dashboard)
make runner            # quem executa os agentes
```

O **[Guia do Osamu](docs/guia.md)** explica os conceitos e como usar.

## Testes

```bash
make cover           # testes em Go, com cobertura
pnpm test:coverage   # testes unitários do front
make e2e             # testes de navegador, com um modelo falso
```

## Avisos

É um MVP para aprendizado, para **uso local e de uma pessoa**:

- **não há login**: não exponha a API na rede;
- **não há sandbox**: use em repositórios seus, sem segredos em arquivos;
- o que o agente lê é **enviado ao provedor do modelo** que você configurar.

## Licença

[MIT](LICENSE)
