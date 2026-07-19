<script lang="ts">
	import type { CordCoordinates, NewCord } from '../app';

	interface Props {
		isDraggedCord: boolean;
		coordinates: CordCoordinates;
		color?: string;
		onClickRemove?: () => void;
		onDeleteBurst?: (event: MouseEvent) => void;
		cordData?: NewCord;
	}

	let {
		coordinates,
		color,
		onClickRemove,
		onDeleteBurst,
		isDraggedCord = false,
		cordData
	}: Props = $props();

	const strokeColor = $derived(color ?? 'var(--color-dark-blue)');
	const strokeWidth = 2.5;
	const strokeDasharray = '10 10';
	const bezierHandleStrength = 0.5;
	const strokeInset = 0;

	let d = $derived.by(() => {
		const { x1, y1, x2, y2 } = coordinates;
		const sx1 = x1 + strokeInset;
		const sx2 = x2 - strokeInset;
		const offset = Math.abs(sx2 - sx1) * bezierHandleStrength;
		return `M ${sx1} ${y1} C ${sx1 + offset} ${y1}, ${sx2 - offset} ${y2}, ${sx2} ${y2}`;
	});

	let pathMidpoint = $derived.by(() => {
		const { x1, y1, x2, y2 } = coordinates;
		return {
			x: (x1 + x2) / 2,
			y: (y1 + y2) / 2
		};
	});

	function handleDeleteClick(event: MouseEvent) {
		if (isDraggedCord) return;
		event.stopPropagation();
		onDeleteBurst?.(event);
		onClickRemove?.();
	}
</script>

<path
	class="cord-line"
	shape-rendering="geometricPrecision"
	stroke-linecap="round"
	stroke-linejoin="round"
	stroke={strokeColor}
	stroke-width={strokeWidth}
	stroke-dasharray={strokeDasharray}
	fill="none"
	pointer-events="none"
	{d}
/>

{#if !isDraggedCord && cordData}
	<g transform="translate({pathMidpoint.x}, {pathMidpoint.y})">
		<g
			class="cord-delete-btn"
			aria-label={`Remove connection between ${cordData.inputNodeId} and ${cordData.outputNodeId}`}
			role="button"
			onclick={handleDeleteClick}
		>
			<circle r="15" />
			<path d="M -5 -5 L 5 5 M 5 -5 L -5 5" />
		</g>
	</g>
{/if}

<style>
	.cord-delete-btn {
		cursor: pointer;
		pointer-events: all;
		transform-origin: 0px 0px;
		transition: transform 220ms cubic-bezier(0.22, 1, 0.36, 1);
	}

	.cord-delete-btn circle {
		/*fill: #bfbfbf;*/
		fill: color-mix(in srgb, var(--color-action-4) 50%, white) !important;
	}

	.cord-delete-btn:hover {
		transform: rotate(180deg) scale(2.5);
	}

	.cord-delete-btn path {
		stroke: var(--color-black);
		stroke-width: 2.25;
		stroke-linecap: round;
	}
</style>
