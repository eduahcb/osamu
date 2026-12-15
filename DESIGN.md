---
name: Osamu
description: Pixel art noturno e contido para acompanhar e aprovar o trabalho de agentes.
colors:
  grafite: "#16181d"
  grafite-superficie: "#1f2229"
  grafite-elevado: "#262a33"
  grafite-borda: "#333845"
  borda-forte: "#6d7482"
  nevoa: "#e6e8ec"
  nevoa-fraca: "#9aa1ae"
  verde-vez: "#a6f06c"
  verde-fundo: "#262d24"
  vermelho-falha: "#ff8a80"
  azul-andamento: "#8cc8ff"
  papel: "#eceee7"
  papel-superficie: "#ffffff"
  papel-elevado: "#e1e4da"
  papel-borda: "#c9cec0"
  tinta-fraca: "#565e6b"
  verde-vez-claro: "#2f6b12"
  verde-fundo-claro: "#e2f4d6"
  vermelho-falha-claro: "#a8241c"
  azul-andamento-claro: "#1c5b9e"
typography:
  display:
    fontFamily: "Pixelify Sans, system-ui, sans-serif"
    fontSize: "1.875rem"
    fontWeight: 700
    letterSpacing: "0.04em"
  headline:
    fontFamily: "Pixelify Sans, system-ui, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 700
    letterSpacing: "0.04em"
  body:
    fontFamily: "Chivo, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.5
  small:
    fontFamily: "Chivo, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
  label:
    fontFamily: "Silkscreen, ui-monospace, monospace"
    fontSize: "0.75rem"
    fontWeight: 400
rounded:
  none: "0px"
spacing:
  step: "3px"
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "24px"
  xxl: "32px"
components:
  button:
    backgroundColor: "{colors.grafite-elevado}"
    textColor: "{colors.nevoa}"
    rounded: "{rounded.none}"
    padding: "8px 16px"
  button-primary:
    backgroundColor: "{colors.verde-vez}"
    textColor: "{colors.grafite}"
    rounded: "{rounded.none}"
    padding: "8px 16px"
  input:
    backgroundColor: "{colors.grafite}"
    textColor: "{colors.nevoa}"
    rounded: "{rounded.none}"
    padding: "8px 12px"
  card:
    backgroundColor: "{colors.grafite-superficie}"
    textColor: "{colors.nevoa}"
    rounded: "{rounded.none}"
    padding: "12px 16px"
  card-waiting:
    backgroundColor: "{colors.verde-fundo}"
  nav-current:
    backgroundColor: "{colors.verde-vez}"
    textColor: "{colors.grafite}"
---

# Design System: Osamu

## Overview

**Creative North Star: "Noturno"**

Um jogo em pixel art visto à noite: grafite, um único verde e cantos em degrau. O pixel art mora na
letra dos títulos, nos ícones e nas molduras; o texto que se lê continua em uma fonte comum, para quem
não programa também acompanhar.

A tela tem um assunto: o que espera pela pessoa. Todo o resto é neutro para que isso apareça no
próprio card, sem faixa de avisos.

**Key Characteristics:**

- Um acento só, com significado.
- Sem cantos redondos e sem sombras de profundidade.
- Estado sempre com ícone e palavra.
- Tema escuro por padrão; o claro é uma escolha no menu, salva no navegador.

## Colors

Grafite neutro com um verde que significa "é a sua vez" ou "ação principal".

### Primary

- **Verde vez** (`#a6f06c`, claro `#2f6b12`): botão principal, página atual, card esperando por
  você, sucesso e foco.
- **Verde fundo** (`#262d24`, claro `#e2f4d6`): fundo do card e do passo que pedem ação.

### Secondary

- **Vermelho falha** (`#ff8a80`, claro `#a8241c`): falha, runner desligado e ações destrutivas.
- **Azul andamento** (`#8cc8ff`, claro `#1c5b9e`): execução rodando.

### Neutral

- **Grafite** (`#16181d`) e **papel** (`#eceee7`): fundo.
- **Superfície** (`#1f2229`, `#ffffff`): cards, itens de lista e diálogos.
- **Elevado** (`#262a33`, `#e1e4da`): botões comuns e hover.
- **Borda** (`#333845`, `#c9cec0`): divisórias. **Borda forte** (`#6d7482`): campos de formulário.
- **Névoa** (`#e6e8ec`) para texto; **névoa fraca** (`#9aa1ae`, `#565e6b`) para o secundário.

### Named Rules

**The Sua Vez Rule.** O verde preenchido só marca ação principal, lugar atual ou o que espera por
você. Não serve de enfeite.

## Typography

**Display:** Pixelify Sans. **Body:** Chivo. **Label:** Silkscreen. Todas pelo Fontsource, servidas
junto com o app.

### Hierarchy

- **Display** (700, 1.875rem): título da página.
- **Headline** (700, 1.25rem): coluna, seção e passo.
- **Título do card** (Pixelify 500, 1.125rem).
- **Body** (Chivo 400, 1rem, medida de até 70ch em documentos).
- **Small** (Chivo 400, 0.875rem): metadados e estados.
- **Label** (Silkscreen, 0.75rem): número do card e "Your turn".

### Named Rules

**The Pixel Só Onde Se Lê Pouco Rule.** Pixelify e Silkscreen ficam em títulos, botões, navegação e
códigos. Parágrafos, descrições, planos e campos usam Chivo.

Pixelify precisa de `font-variant-ligatures: none` e `letter-spacing: 0.04em`: sem isso, "fi" parece
outra letra.

## Layout

Menu lateral fixo de 13rem e conteúdo fluido. Abaixo de 48rem o menu vira uma faixa no topo. No
quadro, colunas de 14rem a 24rem com rolagem horizontal, numeradas na ordem do avanço automático.
Páginas de lista ocupam a largura toda, inclusive em monitor ultrawide; formulários e passos ficam
estreitos (até 46rem), à esquerda.

Nas listas, o topo tem o título e a ação principal; a linha abaixo é da busca e dos filtros. Espaçamento na escala de 4 a 32px.

## Elevation & Depth

Plano. A profundidade vem de tons (fundo, superfície, elevado). O único `box-shadow` é a moldura em
degrau, que desenha contorno e não sombra.

### Shadow Vocabulary

- **Moldura:** `0 -3px C, 0 3px C, -3px 0 C, 3px 0 C`, com `C` na cor do contorno (`--frame`).

## Shapes

Sem raio de canto. O degrau de 3px nos quatro cantos é a assinatura. Contorno tracejado marca o que
ainda não está disponível e o alvo de um card arrastado.

## Components

### Buttons

Pixelify 700 com moldura em degrau. Comum em grafite elevado; principal em verde; destrutivo com
texto vermelho; `icon` sem moldura. Hover clareia, ativo desce 2px, desabilitado a 45%.

### Inputs

Borda reta de 2px em borda forte, fundo da página. Foco: contorno verde de 2px, afastado 5px.

### Card

Número, projeto, título, estado com ícone e há quanto tempo. **Esperando você:** moldura e fundo
verdes e o selo "Your turn". **Falhou:** moldura vermelha e o motivo em até duas linhas. O card
inteiro abre com o clique; pelo teclado, o título é o botão.

### Navigation

Ícone e nome. A página atual é um bloco verde. O menu principal é o do trabalho (Boards, Agents,
Skills). No rodapé, o **menu da conta** (a foto do Google, quadrada, com o nome; sem foto, o ícone de
usuário) abre o que se mexe pouco: nome e e-mail, Projects, Integrations, o tema e, depois de uma linha, o
**Sign out**. Abaixo dele fica o estado do runner, sempre visível. No celular o gatilho mostra só a foto.
A landing (`/`) é pública e não tem esta navegação: só o título, uma frase e o botão de entrar.

### Card dialog

Cabeçalho com título e contexto, abas, corpo com rolagem e, quando há aprovação pendente, uma barra
fixa embaixo que diz para onde o card vai.

### Table

Dentro de uma moldura de superfície, cabeçalho em cinza com divisória de 3px, linhas separadas por
1px e hover em elevado. Tem `caption` para leitor de tela. A paginação são links, à direita: Previous,
"Page x of y" e Next.

### Empty state

Quando a lista ainda não tem nada e há um próximo passo claro: uma caixa centrada com ícone, uma frase,
a ação principal e a alternativa em botão sem moldura. Remover sempre pede confirmação em um diálogo.

### Listas

Boards, projetos, agentes e skills têm a mesma estrutura: título e botão, linha de busca, tabela e
paginação. Quando há descrição, ela vem abaixo do nome, em uma linha, cortada com "…".

### Página de edição

Dentro do markdown, títulos usam a fonte de texto (Chivo): a pixelada é só da interface.

Skill (e agente) se editam em página própria: voltar, título, **Cancel** e **Save** no topo. O markdown
aparece como página; duplo clique ou **Edit** mostra o texto, com **Done** e **Cancel**. Só o **Save**
grava. Sair com mudanças pede confirmação.

### Workflow e drawer

As skills de um agente são cards numerados, ligados por um fio, arrastáveis. A drawer entra pela
direita sobre o fundo escurecido: busca e lista em cima (ao adicionar), preview do markdown embaixo e
a ação no rodapé.

### Snackbar

No canto inferior direito, em elevado com moldura de borda forte: ícone, uma frase, o link que resolve
e o botão de fechar. Não some sozinha, não tira o foco e mostra um aviso por vez.

### Icons

`pixelarticons` (MIT), por meio de `icon.svelte`. 16px no texto, 20px no menu, 32px nos passos.

## Do's and Don'ts

### Do:

- **Do** usar os tokens semânticos de `web/src/lib/styles/tokens.css`, nunca a cor direta.
- **Do** dar a cada estado um ícone e uma palavra, além da cor.
- **Do** manter claro e escuro quando criar um componente.

### Don't:

- **Don't** colocar faixa de avisos no topo do quadro: o que espera aparece no card.
- **Don't** usar cantos redondos, gradientes ou sombras de profundidade.
- **Don't** escrever parágrafos em fonte de pixel.
- **Don't** usar caracteres como `×` ou `→` no lugar de ícones.
