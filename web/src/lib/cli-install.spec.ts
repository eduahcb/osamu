import { describe, expect, it } from 'vitest';
import { checksums, downloads, installSteps } from './cli-install.ts';

describe('cli install', () => {
	const steps = installSteps('https://osamu.example.com', 'https://api.example.com');

	it('uses the real addresses of the web app and the server', () => {
		expect(steps.map((s) => s.command)).toEqual([
			'curl -fsSL https://osamu.example.com/install.sh | sh',
			'osamu login --server https://api.example.com',
			'osamu project add'
		]);
	});

	it('never puts an API key in a command', () => {
		for (const step of steps) expect(step.command).not.toMatch(/osu_|--key/);
	});

	it('lists the four platforms the release builds', () => {
		expect(downloads.map((d) => d.file)).toEqual([
			'osamu_darwin_arm64.tar.gz',
			'osamu_darwin_amd64.tar.gz',
			'osamu_linux_arm64.tar.gz',
			'osamu_linux_amd64.tar.gz'
		]);
		for (const d of downloads) {
			expect(d.href).toBe(`https://github.com/eduahcb/osamu/releases/latest/download/${d.file}`);
		}
		expect(checksums.endsWith('/checksums.txt')).toBe(true);
	});
});
