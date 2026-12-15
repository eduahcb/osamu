import { describe, expect, it } from 'vitest';
import { checksumsUrl, installSteps, toDownloads } from './cli-install.ts';

describe('cli install', () => {
	const server = 'https://osamu.example.com';
	const steps = installSteps(server);

	it('uses the address of the server for the install and the login', () => {
		expect(steps.map((s) => s.command)).toEqual([
			'curl -fsSL https://osamu.example.com/install.sh | sh',
			'osamu login --server https://osamu.example.com',
			'osamu project add'
		]);
	});

	it('never puts an API key in a command', () => {
		for (const step of steps) expect(step.command).not.toMatch(/osu_|--key/);
	});

	it('lists only the files the server has, in a fixed order, from the server', () => {
		const listing = {
			files: [
				{ name: 'osamu_linux_amd64.tar.gz', size: 8 * 1024 * 1024 },
				{ name: 'osamu_darwin_arm64.tar.gz', size: 1024 * 1024 },
				{ name: 'unknown.tar.gz', size: 1 }
			],
			checksums: true
		};
		expect(toDownloads(listing, server)).toEqual([
			{
				label: 'macOS (Apple Silicon)',
				file: 'osamu_darwin_arm64.tar.gz',
				size: '1.0 MB',
				href: `${server}/downloads/osamu_darwin_arm64.tar.gz`
			},
			{
				label: 'Linux (amd64)',
				file: 'osamu_linux_amd64.tar.gz',
				size: '8.0 MB',
				href: `${server}/downloads/osamu_linux_amd64.tar.gz`
			}
		]);
		expect(checksumsUrl(server)).toBe(`${server}/downloads/checksums.txt`);
	});

	it('lists nothing when the server has no builds', () => {
		expect(toDownloads({ files: [], checksums: false }, server)).toEqual([]);
	});
});
