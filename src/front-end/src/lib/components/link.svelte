<script lang="ts">
	import type { HTMLAnchorAttributes } from 'svelte/elements';

	interface Props {
		children?: import('svelte').Snippet;
		className?: string;
	}

	let { children, className = '', ...rest }: Props & HTMLAnchorAttributes = $props();
</script>

<a class={`link ${className}`.trim()} {...rest}>
	{@render children?.()}
</a>

<style>
	.link {
		margin: auto 0;
		color: var(--color-dark-blue);
		cursor: pointer;
		font-size: var(--font-size-14);
		text-decoration: none;
		text-decoration-thickness: 1px;
		text-underline-offset: 5px;
		transition:
			color 120ms ease,
			text-decoration-thickness 120ms ease;
	}

	.link:hover {
		text-decoration: underline;
		text-decoration-thickness: 2px;
	}

	.link:focus-visible {
		border-radius: var(--rounded-corner-4);
		outline: 2px solid var(--color-coral);
		outline-offset: 2px;
	}
</style>
