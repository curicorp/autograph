<script lang="ts">
	import type { PanZoom } from '$lib/app';
	import { snapToDevicePixels } from '$lib/pan-zoom.svelte';

	interface Props {
		panZoom: PanZoom;
	}

	let { panZoom }: Props = $props();

	let gridSize = $state(48);
	let gridMix = $state(68);
	let maskWidth = $state(68);
	let maskHeight = $state(73);
	let maskCenterX = $state(50);
	let maskCenterY = $state(50);
	let maskSolidStop = $state(45);
	let maskFadeStop = $state(84);
	let patternOffsetX = $state(0);
	let patternOffsetY = $state(0);

	function wrapOffset(value: number, size: number) {
		if (size === 0) return 0;
		return ((value % size) + size) % size;
	}

	let patternX = $derived.by(() => {
		return snapToDevicePixels(
			wrapOffset(panZoom.screenSpaceDisplacementVector.x + patternOffsetX, gridSize)
		);
	});

	let patternY = $derived.by(() => {
		return snapToDevicePixels(
			wrapOffset(panZoom.screenSpaceDisplacementVector.y + patternOffsetY, gridSize)
		);
	});
</script>

<div
	class="viewport-background"
	aria-hidden="true"
	style:--grid-size={`${gridSize}px`}
	style:--grid-mix={`${gridMix}%`}
	style:--mask-width={`${maskWidth}%`}
	style:--mask-height={`${maskHeight}%`}
	style:--mask-center-x={`${maskCenterX}%`}
	style:--mask-center-y={`${maskCenterY}%`}
	style:--mask-solid-stop={`${maskSolidStop}%`}
	style:--mask-fade-stop={`${maskFadeStop}%`}
>
	<div
		class="viewport-background__grid"
		style:transform={`translate3d(${patternX}px, ${patternY}px, 0)`}
	></div>
</div>

<style>
	.viewport-background {
		--grid-size: 48px;
		--grid-line: rgba(136, 130, 108, 0.12);
		--grid-dot: rgba(154, 151, 126, 0.26);
		--mask-width: 68%;
		--mask-height: 73%;
		--mask-center-x: 50%;
		--mask-center-y: 50%;
		--mask-solid-stop: 45%;
		--mask-fade-stop: 84%;

		position: absolute;
		inset: 0;
		pointer-events: none;
		overflow: hidden;
		background: var(--color-canvas);
		z-index: 0;
		/*-webkit-mask-image: radial-gradient(
			ellipse var(--mask-width) var(--mask-height) at var(--mask-center-x) var(--mask-center-y),
			black var(--mask-solid-stop),
			transparent var(--mask-fade-stop)
		);
		mask-image: radial-gradient(
			ellipse var(--mask-width) var(--mask-height) at var(--mask-center-x) var(--mask-center-y),
			black var(--mask-solid-stop),
			transparent var(--mask-fade-stop)
		);*/
	}

	.viewport-background__grid {
		position: absolute;
		inset: calc(-2 * var(--grid-size));
		will-change: transform;
		transform-origin: 0 0;
		background-image: linear-gradient(to right, var(--grid-line) 1px, transparent 1px),
			linear-gradient(to bottom, var(--grid-line) 1px, transparent 1px),
			radial-gradient(circle at 1px 1px, var(--grid-dot) 1.2px, transparent 0);
		background-size:
			var(--grid-size) var(--grid-size),
			var(--grid-size) var(--grid-size),
			var(--grid-size) var(--grid-size);
		background-position:
			0 0,
			0 0,
			0 0;
	}
</style>
