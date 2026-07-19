<script lang="ts">
	import { page } from '$app/state';
	import Link from './link.svelte';

	interface Props {
		nodeId: string;
	}

	let { nodeId }: Props = $props();
</script>

<Link className="no-highlight" href={`/graph/${page.params.graphId}/node/${nodeId}/builds`}
	>Build History</Link
>
