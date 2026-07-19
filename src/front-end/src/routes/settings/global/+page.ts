import { getGlobalSettings } from '$lib/api.svelte';

export const load = async ({ fetch }) => {
	return await getGlobalSettings(fetch);
};
