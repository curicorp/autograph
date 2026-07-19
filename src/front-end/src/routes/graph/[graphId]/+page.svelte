<script lang="ts">
	import type { GraphPageData } from '$lib/app';
	import { page } from '$app/state';
	import { setupGraphStateMaps } from '$lib/graph-node/setup-graph-nodes.svelte';
	import { getCordsMapContext, getNodesMapContext } from '$lib/utils.svelte';
	import { createHistoryManager, setHistoryManagerFromContext } from '$lib/history-manager.svelte';
	import Graph from './graph.svelte';

	interface Props {
		data: GraphPageData;
	}

	let { data }: Props = $props();

	const nodesMap = getNodesMapContext()();
	const cordsMap = getCordsMapContext()();

	const graphId = page.params.graphId!;
	const baseNodes = $derived.by(() => data.nodes);
	const graphName = $derived(data.graph.name);

	setupGraphStateMaps(graphId, baseNodes, nodesMap, cordsMap);

	let historyManager = createHistoryManager(graphName, nodesMap, cordsMap);
	setHistoryManagerFromContext(historyManager);
</script>

<Graph {data} />
