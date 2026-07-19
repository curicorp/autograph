<script lang="ts">
	/*
      TODO: I think the animation timer is being shared between all burst instances?
      We should double check that
    */

	type Particle = {
		x: number;
		y: number;
		size: number;
		delay: number;
		color: string;
	};

	interface Props {
		count?: number;
		durationMs?: number;
		easing?: string;
		sizeMin?: number;
		sizeMax?: number;
		fadeAwayOpacity?: number;
		distanceMin?: number;
		distanceMax?: number;
		onComplete?: () => void;
	}

	let {
		count,
		durationMs,
		easing,
		sizeMin,
		sizeMax,
		fadeAwayOpacity,
		distanceMin,
		distanceMax,
		onComplete
	}: Props = $props();
	let particleCount = $derived(count ?? 8);
	let resolvedDurationMs = $derived(durationMs ?? 480);
	let resolvedEasing = $derived(easing ?? 'cubic-bezier(0.16, 1, 0.3, 1)');
	let resolvedSizeMin = $derived(sizeMin ?? 3);
	let resolvedSizeMax = $derived(sizeMax ?? 7);
	let resolvedFadeAwayOpacity = $derived(fadeAwayOpacity ?? 0);
	let resolvedDistanceMin = $derived(distanceMin ?? 16);
	let resolvedDistanceMax = $derived(distanceMax ?? 48);

	const palette = [
		'--color-yellow',
		'--color-dark-blue',
		'--color-teal',
		'--color-action-1',
		'--color-action-2',
		'--color-action-3',
		'--color-action-4',
		'--color-action-5',
		'--color-action-6',
		'--color-action-7',
		'--color-dark-grey',
		'--color-purple',
		'--color-node'
	];

	function pseudoRandom(seed: number): number {
		const value = Math.sin(seed * 12.9898 + 78.233) * 43758.5453;
		return value - Math.floor(value);
	}

	let completedParticles = $state(0);

	const particles = $derived.by(() =>
		Array.from({ length: particleCount }, (_, index): Particle => {
			const angle = pseudoRandom(index + particleCount * 0.13) * Math.PI * 2;
			const distanceRange = Math.max(0, resolvedDistanceMax - resolvedDistanceMin);
			const distance =
				resolvedDistanceMin + pseudoRandom(index + particleCount * 0.37) * distanceRange;
			const sizeRange = Math.max(0, resolvedSizeMax - resolvedSizeMin);
			return {
				x: Math.cos(angle) * distance,
				y: Math.sin(angle) * distance,
				size: resolvedSizeMin + pseudoRandom(index + particleCount * 0.59) * sizeRange,
				delay: Math.round(pseudoRandom(index + particleCount * 0.83) * 140),
				color: `var(${palette[Math.floor(pseudoRandom(index + particleCount * 1.07) * palette.length)]!});`
			};
		})
	);
</script>

<div
	class="burst"
	style={`--burst-duration: ${resolvedDurationMs}ms; --burst-easing: ${resolvedEasing}; --burst-fade-away-opacity: ${resolvedFadeAwayOpacity};`}
	aria-hidden="true"
>
	{#each particles as particle}
		<div
			class="particle"
			style={`--x: ${particle.x}px; --y: ${particle.y}px; --size: ${particle.size}px; --delay: ${particle.delay}ms; --particle-color: ${particle.color};`}
			onanimationend={() => {
				completedParticles += 1;
				if (completedParticles >= particleCount) {
					onComplete?.();
				}
			}}
		></div>
	{/each}
</div>

<style>
	.burst {
		position: absolute;
		inset: -20px;
		pointer-events: none;
		overflow: visible;
	}

	.particle {
		position: absolute;
		left: 50%;
		top: 50%;
		width: var(--size);
		height: var(--size);
		margin-left: calc(var(--size) / -2);
		margin-top: calc(var(--size) / -2);
		border-radius: 50%;
		background: var(--particle-color);
		opacity: 1;
		animation: connector-burst var(--burst-duration, 480ms)
			var(--burst-easing, cubic-bezier(0.16, 1, 0.3, 1)) 1 both;
		animation-delay: var(--delay);
	}

	@keyframes connector-burst {
		0% {
			transform: translate(0, 0) scale(0.25);
			opacity: 1;
		}

		100% {
			transform: translate(var(--x), var(--y)) scale(0.5);
			opacity: var(--burst-fade-away-opacity, 0);
		}
	}
</style>
