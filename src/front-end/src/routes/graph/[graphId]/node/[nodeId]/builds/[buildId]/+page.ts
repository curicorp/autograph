import { fetchBuildLogs, fetchBuildsForNode, fetchGraphMetadata } from '$lib/api.svelte.js';
import type { BuildsHashMap } from '$lib/app.js';
import { SvelteMap } from 'svelte/reactivity';

export const load = async ({ fetch, params }) => {
	const [buildsResponse] = await Promise.all([
		fetchBuildLogs(params.graphId, params.nodeId, params.buildId, fetch)
	]);

	return {
		build: buildsResponse
	};
};
