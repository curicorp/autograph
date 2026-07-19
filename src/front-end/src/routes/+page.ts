import { fetchGraphs } from '$lib';

export const load = async ({ fetch }) => {
	return await fetchGraphs(fetch);
};
