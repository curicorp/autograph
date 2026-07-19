import { getProjectSettings } from '$lib/api.svelte';

export const load = async ({ params, fetch }) => {
	const settings = await getProjectSettings(params.graphId, fetch, true);
	return settings;
};
