// O que a drawer "CLI setup" mostra: os comandos e os arquivos que o server tem.
import type { CliListing } from '#lib/api/cli.ts';

export interface Step {
	title: string;
	detail: string;
	command: string;
}

/** Os três passos. A chave de API não entra em nenhum comando: o login a pede. */
export function installSteps(serverUrl: string): Step[] {
	return [
		{
			title: 'Install',
			detail: 'Installs osamu in ~/.local/bin. No sudo, and it never edits your shell profile.',
			command: `curl -fsSL ${serverUrl}/install.sh | sh`
		},
		{
			title: 'Sign in',
			detail: 'Asks for an API key. Paste one from the list below.',
			command: `osamu login --server ${serverUrl}`
		},
		{
			title: 'Register a project',
			detail: 'Run it inside the git clone of a project.',
			command: 'osamu project add'
		}
	];
}

export interface Download {
	label: string;
	file: string;
	size: string;
	href: string;
}

const labels: Record<string, string> = {
	darwin_arm64: 'macOS (Apple Silicon)',
	darwin_amd64: 'macOS (Intel)',
	linux_arm64: 'Linux (arm64)',
	linux_amd64: 'Linux (amd64)'
};

function megabytes(bytes: number) {
	return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

/** Os arquivos que o server listou, no endereço dele; os que ele não tem não aparecem. */
export function toDownloads(listing: CliListing, serverUrl: string): Download[] {
	return Object.entries(labels).flatMap(([target, label]) => {
		const file = `osamu_${target}.tar.gz`;
		const found = listing.files.find((f) => f.name === file);
		return found
			? [{ label, file, size: megabytes(found.size), href: `${serverUrl}/downloads/${file}` }]
			: [];
	});
}

export const checksumsUrl = (serverUrl: string) => `${serverUrl}/downloads/checksums.txt`;
