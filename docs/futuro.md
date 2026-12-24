# Osamu: o que ficou para o futuro

Lista do que ficou fora de propósito e por quê. Cada item entra quando houver necessidade real.

## Limite de hoje

- Os dados (quadros, projetos, cards, biblioteca) são **globais**: quem entra com o Google vê tudo. Não há dono.
- O server aceita **um runner por vez**, e o status "runner conectado" é global, não por usuário.
- Para uso pessoal isso basta. Os itens de roteamento e de times, abaixo, é que mudam isso.

## Itens

| Item | Por que ficou de fora |
|---|---|
| MCP por HTTP | O `osamu mcp` é stdio e fala com o server pela API. Um endpoint `/mcp` no server, chamando os serviços direto (basta outro `Backend`), serviria clientes remotos, mas pede expor o server e passar a chave no cabeçalho |
| Chave só de leitura | Hoje a chave do MCP faz tudo o que você faz; escopo por chave pede mudar a tabela `api_keys` |
| Login da CLI pelo navegador (device flow) | Colar uma API key criada na tela é mais simples e cobre o uso inicial |
| Mais telas com Bubble Tea | Só o `osamu init` tem telas; os outros comandos seguem não interativos, com `--json`. Entram mais telas só onde ajudar de verdade |
| Automatizar o vínculo de projeto no `init` | O `init` não cadastra projetos: o `osamu project add` continua manual, dentro de cada clone. Melhorar isso (por exemplo, achar ou clonar o repositório sozinho) fica para depois |
| Rodar de novo com outro modelo | Hoje o modelo é da coluna e vale para os próximos cards; trocar só para uma execução (por exemplo, repetir com um modelo mais forte) pede escolher o modelo por card ou por run |
| Aba Models com chaves guardadas no server | As chaves de modelo ficam no runner (`osamu config`) e o server nunca as vê; guardá-las exige criptografia em repouso. Hoje a web guarda só o nome do modelo de cada coluna, e o runner anuncia os que o provedor oferece |
| Clone automático e push | Hoje o projeto aponta para um clone que você já tem; clonar e enviar branches depende da integração com o Git |
| GitHub e GitLab | Listar repositórios e preencher o projeto pela URL pede OAuth de cada provedor |
| Vários runners | O server hoje recusa o segundo runner; suportar vários pede fila e escolha de runner |
| Roteamento por dono | Sem dono nos dados, não há o que rotear; depende de vários runners |
| Lista de permitidos, times e papéis | O uso é de uma pessoa só; permissões só fazem sentido com mais gente |
| E-mail e senha | O login só com o Google já resolve e evita guardar senhas |
| Sandbox | O isolamento atual é um git worktree por card, que **não é sandbox**: use só em repositórios próprios |
| Iniciativas | Uma iniciativa reúne vários projetos (ex.: back e front) com `spec.md`, `plan.md` e contrato da API; só depois de artefatos e aprovação estáveis |
| Provedores pela tela | Adicionar e remover provedores pela web, com a chave enviada ao runner pela conexão e nunca guardada pelo server, é um passo posterior; hoje só o `osamu provider` faz isso |
| Verificação por comandos | O harness rodar comandos por coluna (ex.: `go test ./...`), com a falha voltando ao agente e limite de tentativas |

## Mais adiante

- Agent Runtime avançado: controle de contexto, mais ferramentas, outros executores (ex.: Codex).
- Vários agentes por coluna (o modelo de dados já aceita).
- PR automático, Jira e uma visualização no estilo do Orca.
