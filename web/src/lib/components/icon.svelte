<!-- Ícones em pixel do pacote pixelarticons (MIT). Só os usados entram no build. -->
<script module lang="ts">
	import arrowLeft from 'pixelarticons/svg/arrow-left.svg?raw';
	import arrowUp from 'pixelarticons/svg/arrow-up.svg?raw';
	import arrowRight from 'pixelarticons/svg/arrow-right.svg?raw';
	import board from 'pixelarticons/svg/layout.svg?raw';
	import moon from 'pixelarticons/svg/moon.svg?raw';
	import skill from 'pixelarticons/svg/book-open.svg?raw';
	import repository from 'pixelarticons/svg/git-branch.svg?raw';
	import agent from 'pixelarticons/svg/robot.svg?raw';
	import check from 'pixelarticons/svg/check.svg?raw';
	import clock from 'pixelarticons/svg/clock.svg?raw';
	import close from 'pixelarticons/svg/close.svg?raw';
	import github from 'pixelarticons/svg/github.svg?raw';
	import integration from 'pixelarticons/svg/plug.svg?raw';
	import hand from 'pixelarticons/svg/hand.svg?raw';
	import loader from 'pixelarticons/svg/loader.svg?raw';
	import plus from 'pixelarticons/svg/plus.svg?raw';
	import sun from 'pixelarticons/svg/sun.svg?raw';
	import pr from 'pixelarticons/svg/git-pull-request.svg?raw';
	import trash from 'pixelarticons/svg/trash.svg?raw';
	import user from 'pixelarticons/svg/user.svg?raw';
	import warning from 'pixelarticons/svg/warning-diamond.svg?raw';
	import zap from 'pixelarticons/svg/zap.svg?raw';

	const icons = {
		'arrow-left': arrowLeft,
		'arrow-right': arrowRight,
		'arrow-up': arrowUp,
		agent,
		board,
		check,
		clock,
		close,
		github,
		hand,
		integration,
		loader,
		moon,
		plus,
		pr,
		repository,
		skill,
		sun,
		trash,
		user,
		warning,
		zap
	};

	export type IconName = keyof typeof icons;
</script>

<script lang="ts">
	let { name, size = 16 }: { name: IconName; size?: number } = $props();
</script>

<!-- eslint-disable-next-line svelte/no-at-html-tags -- arquivo estático do pacote -->
<span aria-hidden="true" style:--size="{size}px">{@html icons[name]}</span>

<style>
	span {
		display: inline-flex;
		flex: none;
	}

	span :global(svg) {
		width: var(--size);
		height: var(--size);
		shape-rendering: crispEdges;
	}
</style>
