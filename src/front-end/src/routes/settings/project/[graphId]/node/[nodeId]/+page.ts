import { getNodeSettings } from '$lib/api.svelte.js';

export const load = async ({ params, fetch }) => {
	return await getNodeSettings(params.graphId, params.nodeId, fetch);
};
