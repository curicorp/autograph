import { fetchBuildsForNode, fetchGraphMetadata } from '$lib/api.svelte.js';
import type { BuildsHashMap } from '$lib/app.js';
import { SvelteMap } from 'svelte/reactivity';

export const load = async ({ fetch, params }) => {
	const [buildsResponse, graphResponse] = await Promise.all([
		fetchBuildsForNode(params.graphId, params.nodeId, fetch),
		fetchGraphMetadata(params.graphId, fetch)
	]);

	return {
		graph: graphResponse,
		builds: buildsResponse
	};
};
