// Ponto único de importação dos tipos compartilhados.
// Os tipos da API saem dos schemas do Valibot: aqui só são reunidos, nunca redefinidos.
export type { Card } from './api/cards.ts';
export type { Column } from './api/columns.ts';
export type { Board, Project, ProjectInput } from './api/projects.ts';
