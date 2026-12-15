# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Desenvolvedores e pessoas de produto. As duas participam do fluxo de desenvolvimento: as de produto
não ficam só olhando o quadro.

Quem chega pelo repositório público precisa entender a ferramenta sozinho, na primeira vez.

## Product Purpose

O Osamu é uma product factory open source: um kanban em que cada coluna pode ter um agente de IA, para
conduzir um trabalho da descrição até o pull request.

Também é um projeto de aprendizado de harness engineering e orquestração de agentes. Quando aprendizado
e produto pronto entram em conflito, o aprendizado vence.

## Positioning

Controle do fluxo: a pessoa vê o que o agente faz, aprova as etapas e nada é publicado sem o clique
dela. O Agent Runtime é próprio e funciona com qualquer modelo de API compatível com a da OpenAI,
inclusive local.

## Operating Context

- Cada card trabalha em um projeto (um repositório git), em um worktree e uma branch próprios.
- A coluna define o agente, o documento que a etapa produz (como um plano) e o avanço: manual, com
  aprovação ou automático.
- A pessoa acompanha a execução ao vivo, lê os documentos, aprova ou pede mudanças e abre o pull
  request.
- Um runner, processo separado, precisa estar ligado para os agentes rodarem.

## Capabilities and Constraints

- Telas: landing pública, dashboard (quadros), quadro, projetos, skills e agentes.
- Hoje roda localmente e sem sandbox. A entrada é por login com o Google, mas os dados são de todos:
  a participação de várias pessoas ainda depende de lista de permitidos, times e papéis.
- Interface em inglês; documentação em português; README em inglês e português.
- Front em SvelteKit, renderizado no cliente, com CSS puro e design tokens, sem biblioteca de
  componentes.
- Termos do domínio: board, column, card, project, skill, reference, agent, run, runner,
  artifact (o documento que uma etapa produz), approval, pull request.
- Em aberto: verificação por comandos, iniciativas com vários projetos e integração com o GitHub.

## Brand Commitments

Nome: Osamu.

## Evidence on Hand

É um MVP recém-publicado. Não há usuários externos, depoimentos, métricas nem estudos de caso: não
inventar nenhum.

## Product Principles

1. A pessoa está no comando: o estado de cada execução é sempre visível e nada sai da máquina sem um
   clique.
2. Nunca mostrar sucesso sem ter acontecido: falhas aparecem com o motivo e o que fazer.
3. Quem não programa também participa: acompanhar, escrever e aprovar não podem exigir ler log ou
   código.
4. O funcionamento do agente fica à mostra para quem quiser aprender, sem atrapalhar quem só quer o
   resultado.

## Accessibility & Inclusion

- WCAG 2.2 nível AA.
- Tudo utilizável por teclado e com leitor de tela, inclusive mover cards.
- Tema escuro por padrão, com opção de tema claro.
