import { SvelteSet } from 'svelte/reactivity';

/** Avisos que você fechou. Vive na memória: vale até recarregar a página. */
export const dismissed = new SvelteSet<string>();
