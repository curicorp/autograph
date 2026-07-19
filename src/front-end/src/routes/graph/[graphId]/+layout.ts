import { fetchGraphMetadata, getProjectSettings } from '$lib/api.svelte';

export const load = async ({ params, fetch }) => {
	const [projectSettings, graphMetadata] = await Promise.all([
		getProjectSettings(params.graphId, fetch, false),
		fetchGraphMetadata(params.graphId, fetch)
	]);

	return {
		projectSettings,
		graph: graphMetadata
	};
};
