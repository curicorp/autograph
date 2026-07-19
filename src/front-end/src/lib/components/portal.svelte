<script lang="ts">
	import { onMount, onDestroy } from 'svelte';

	interface Props {
		zIndex?: number;
		children?: import('svelte').Snippet;
		root?: string;
	}

	let { root, children, zIndex = 0 }: Props = $props();

	let host: HTMLDivElement | undefined;
	let visible = $state(false);

	onMount(() => {
		const portalRoot = root
			? document.getElementById(root)
			: document.getElementById('portal-root');
		if (portalRoot && host) {
			portalRoot.appendChild(host);
		}
		visible = true;
	});

	onDestroy(() => {
		host?.remove();
	});
</script>

<!-- do not remove position relative it allows z index to function -->
<div
	bind:this={host}
	style="z-index:{zIndex};visibility:{visible ? 'visible' : 'hidden'}; position: relative;"
>
	{@render children?.()}
</div>
