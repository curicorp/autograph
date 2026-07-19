import { fetchAllNodes, getProjectSettings } from '$lib/api.svelte';

export const load = async ({ params, fetch }) => {
	const graphId: string | null = params.graphId;

	const [nodes] = await Promise.all([fetchAllNodes(graphId, fetch)]);

	return {
		nodes: nodes
	};
};
