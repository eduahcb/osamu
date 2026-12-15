import { resolve } from '$app/paths';
import { getMe } from '#lib/api/auth.ts';
import { redirect } from '@sveltejs/kit';
import type { LayoutLoad } from './$types';

// Client-side rendering: nada é renderizado em servidor.
export const ssr = false;

// Só a landing é pública. O server também barra a API com 401: esta guarda é para a tela.
export const load: LayoutLoad = async ({ fetch, url }) => {
	const user = await getMe({ fetch });
	if (url.pathname === '/') {
		if (user) redirect(307, resolve('/dashboard'));
	} else if (!user) {
		redirect(307, resolve('/'));
	}
	return { user };
};
