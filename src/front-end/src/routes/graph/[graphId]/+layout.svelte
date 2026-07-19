<script lang="ts">
	import { page } from '$app/state';
	import type { CordMap, GraphMetadata, NodesMap } from '$lib/app';
	import createSSE from '$lib/sse.svelte';
	import { setCordsMapContext, setNodesMapContext } from '$lib/utils.svelte';
	import { onMount } from 'svelte';
	import { SvelteMap } from 'svelte/reactivity';

	let nodesMap = new SvelteMap() as NodesMap;
	let cordsMap = new SvelteMap() as CordMap;

	interface Props {
		data: GraphMetadata;
	}

	let { children, data } = $props();

	setNodesMapContext(() => nodesMap);
	setCordsMapContext(() => cordsMap);

	onMount(() => {
		const serverSentEvents = createSSE(nodesMap, page.params.graphId!, data.graph.name);

		serverSentEvents.connect();

		return () => {
			serverSentEvents.disconnect();
		};
	});
</script>

{@render children?.()}
