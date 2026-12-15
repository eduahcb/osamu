// O que a drawer "CLI setup" mostra: os comandos e os arquivos de cada plataforma.

const releases = 'https://github.com/eduahcb/osamu/releases/latest/download';

export interface Step {
	title: string;
	detail: string;
	command: string;
}

/** Os três passos. A chave de API não entra em nenhum comando: o login a pede. */
export function installSteps(webOrigin: string, apiUrl: string): Step[] {
	return [
		{
			title: 'Install',
			detail: 'Installs osamu in ~/.local/bin. No sudo, and it never edits your shell profile.',
			command: `curl -fsSL ${webOrigin}/install.sh | sh`
		},
		{
			title: 'Sign in',
			detail: 'Asks for an API key. Paste one from the list below.',
			command: `osamu login --server ${apiUrl}`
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
	href: string;
}

const platforms = [
	['macOS (Apple Silicon)', 'darwin_arm64'],
	['macOS (Intel)', 'darwin_amd64'],
	['Linux (arm64)', 'linux_arm64'],
	['Linux (amd64)', 'linux_amd64']
] as const;

export const downloads: Download[] = platforms.map(([label, target]) => ({
	label,
	file: `osamu_${target}.tar.gz`,
	href: `${releases}/osamu_${target}.tar.gz`
}));

export const checksums = `${releases}/checksums.txt`;
