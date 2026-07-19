<script lang="ts">
	import type { HTMLButtonAttributes } from 'svelte/elements';

	interface Props {
		ref?: HTMLButtonElement;
		children?: () => any;
		onClick?: () => void;
		ariaLabel?: string;
		width?: string;
		height?: string;
		style?: string;
		tabIndex?: number | null | undefined;
		variant: 'primary' | 'secondary' | 'tertiary';
	}

	let {
		children,
		style = '',
		onClick,
		ariaLabel,
		width = '128px',
		height = '32px',
		ref = $bindable(),
		variant,
		...rest
	}: Props & HTMLButtonAttributes = $props();
</script>

<button
	bind:this={ref}
	{style}
	style:width
	style:height
	aria-label={ariaLabel ? ariaLabel : undefined}
	onclick={onClick}
	class:primary={variant === 'primary'}
	class:secondary={variant === 'secondary'}
	class:tertiary={variant === 'tertiary'}
	{...rest}
>
	{@render children?.()}
</button>

<style>
	button {
		padding: 0 12px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		border: none;

		color: var(--color-black);
		font-size: var(--font-size-14);
		font-weight: 400;
		pointer-events: auto;
		border-radius: var(--rounded-corner-1);
		cursor: default;
		transform: scale(1);
		transition: transform 140ms ease;
	}

	button:hover {
		transform: scale(1.1);
	}

	button:disabled {
		background-color: var(--color-grey) !important;
		cursor: not-allowed;
		transform: none;
	}

	button:disabled:hover {
		transform: none;
	}

	.primary {
		background: var(--color-black);
		color: var(--color-white) !important;
	}

	.secondary {
		background: transparent;
		color: var(--color-black);
		border: 1.5px solid var(--color-black) !important;
	}

	.tertiary {
		border: none;
		background: transparent;
		padding: 0;
		color: color-mix(in srgb, var(--color-black) 70%, transparent);
		font-size: 15px;
		font-weight: 600;
		cursor: pointer;
		margin-right: auto;
	}

	.tertiary:hover {
		text-decoration: underline;
		text-decoration-thickness: 2px;
	}
</style>
