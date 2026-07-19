import { error } from '@sveltejs/kit';
import type {
	GraphMetadataRequestResponse,
	CreateGraphRequest,
	BaseNode,
	NodesRequestResponse,
	ProjectSettings,
	GlobalSettings,
	TriggerBuildRequest,
	TriggerBuildOptions,
	Settings,
	NodeSettings,
	NodesMap,
	CordMap,
	BranchToGitCommitsMap,
	Build,
	GraphMetadata
} from '$lib/app';
import { browser } from '$app/environment';
import { page } from '$app/state';
import { env } from '$env/dynamic/public';

type FetchFn = typeof fetch;

function getApiUrl(): string {
	if (browser) {
		const url = env.PUBLIC_PROXY_URL;
		if (url === undefined || url === null || url === '') {
			throw new Error('PUBLIC_PROXY_URL has not been set!');
		}
		return url;
	} else {
		const url = process.env.BACKEND_URL;
		if (url === undefined || url === null || url === '') {
			throw new Error('BACKEND URL has not been set!');
		}
		return url;
	}
}

export async function saveProjectSettings(settings: ProjectSettings) {
	const response = await fetch(`${getApiUrl()}/api/settings/project`, {
		method: 'PUT',
		body: JSON.stringify(settings)
	});

	if (response.status != 200) {
		throw new Error(`Failed to save Graph Settings ${await response.text()}`);
	}
}

export async function saveGlobalSettings(settings: GlobalSettings) {
	const response = await fetch(`${getApiUrl()}/api/settings/global`, {
		method: 'PUT',
		body: JSON.stringify(settings)
	});

	if (![200, 201].includes(response.status)) {
		throw new Error(`Failed to save global settings ${await response.text()}`);
	} else {
		alert('Settings successfully saved');
	}
}

export async function deleteNodes(nodesMap: NodesMap, cordsMap: CordMap, graphId: string) {
	const response = await fetch(`${getApiUrl()}/api/node?graphId=${graphId}`, {
		method: 'DELETE'
	});

	if (response.status != 200) {
		throw new Error(`Failed to do the delete ${await response.text()}`);
	}
}

export async function saveNodes(graphId: string, graphName: string, nodes: NodesMap) {
	const nodesList: BaseNode[] = [];

	for (const [_, node] of nodes) {
		nodesList.push({
			id: node.id,
			command: node.command,
			connections: {
				input: Array.from(node.connectors.input.connectedNodeIds.keys()),
				output: Array.from(node.connectors.output.connectedNodeIds.keys())
			},
			coordinates: node.coordinates,
			name: node.name,
			gitSettings: node.gitSettings,
			markedForDeletion: node.markedForDeletion,
			// TODO: Refactor this it's just to shutup typescript
			latestBuild: {} as Build
		});
	}

	const response = await fetch(`${getApiUrl()}/api/graph/${graphId}/nodes`, {
		method: 'PUT',
		body: JSON.stringify(nodesList)
	});

	if (response.status != 200) {
		throw new Error(
			`!! Unable to persist your changes in the backend! Nothing is currently being saved ${await response.text()}`
		);
	}
}

export async function fetchGraphs(fetchFn: FetchFn): Promise<GraphMetadataRequestResponse> {
	/**
	 * TODO: NEED BETTER ERROR HANDLING AND A LOADING PHASE
	 */

	const response = await fetchFn(`${getApiUrl()}/api/graphs`);

	if (response.status != 200) {
		throw new Error(`Couldn't get the graphs ${await response.text()}`);
	}

	const json = await response.json();

	return json as GraphMetadataRequestResponse;
}

export async function fetchAllNodes(
	graphId: string,
	fetchFn: FetchFn
): Promise<NodesRequestResponse> {
	/**
	 * TODO: NEED BETTER ERROR HANDLING AND A LOADING PHASE
	 */

	const response = await fetchFn(`${getApiUrl()}/api/graph/${graphId}/nodes`);

	if (response.status != 200) {
		throw new Error(`Couldn't get the builds ${await response.text()}`);
	}

	const json = await response.json();

	return json;
}

export async function fetchBuildLogs(
	graphId: string,
	nodeId: string,
	buildId: string,
	fetchFn: FetchFn
): Promise<Build> {
	if (!buildId) {
		throw new Error('buildId is required');
	}

	const url = `${getApiUrl()}/api/graph/${graphId}/node/${nodeId}/build/${buildId}`;

	console.log(url);

	const response = await fetchFn(url);

	if (response.status != 200) {
		throw new Error(`Couldn't get the build ${await response.text()}`);
	}

	const json = await response.json();

	return json;
}

export async function fetchBuildsForNode(
	graphId: string,
	nodeId: string,
	fetchFn: FetchFn
): Promise<Record<string, Build>> {
	if (!nodeId) {
		throw new Error('nodeId is required');
	}

	const url = `${getApiUrl()}/api/graph/${graphId}/node/${nodeId}/builds`;

	const response = await fetchFn(url);

	if (response.status != 200) {
		throw new Error(`Couldn't get the builds for node ${await response.text()}`);
	}

	const json = await response.json();

	return json;
}

export async function fetchGraphMetadata(
	graphId: string,
	fetchFn: FetchFn
): Promise<GraphMetadata> {
	/**
	 * TODO: NEED BETTER ERROR HANDLING AND A LOADING PHASE
	 */
	const response = await fetchFn(`${getApiUrl()}/api/graph/${graphId}`);
	if (response.status != 200) {
		throw new Error(`Couldn't get the graphs for id ${graphId} ${await response.text()}`);
	}

	const json = await response.json();

	return json as GraphMetadataRequestResponse;
}

export async function fetchCommits(
	graphId: string,
	nodeId: string,
	fetchFn: FetchFn
): Promise<BranchToGitCommitsMap> {
	const response = await fetchFn(`${getApiUrl()}/api/graph/${graphId}/repo/${nodeId}`, {
		cache: 'default'
	});

	// if (response.status != 200) {
	// 	throw new Error(`Couldn't get the graph commits ${await response.text()}`);
	// }

	const json = await response.json();

	if (json.error === 'GITHUB_TOKEN_MISSING') {
		// TODO: Don't return siltently here, we must notify that a token is required
		return [];
	}

	if (json.error === 'GITHUB_TOKEN_INVALID_FOR_PROJECT') {
		error(500, {
			message:
				'We cannot access this github project with the supplied token. Did you make a github token that only has access to certain repos?'
		});
	}

	return json as BranchToGitCommitsMap;
}

export async function cancelBuild(graphId: string, executionId: string) {
	await fetch(`${getApiUrl()}/api/builds/cancel`, {
		method: 'POST',
		body: JSON.stringify({
			graphId: parseInt(graphId),
			executionId
		})
	});
}

export async function triggerBuild(options: TriggerBuildOptions) {
	// TODO: Have some actual UX to notify the user of a graph save before a build trigger
	await saveNodes(page.params.graphId!, options.graphName, options.nodes);
	/**
	 * TODO: The entire payload should be validated on the back-end
	 * e.g. head noTriggerBuildPayload checking we've not produced a cyclical graph?
	 */
	const payload: TriggerBuildRequest = {
		commitRef: options.commitRef,
		graphId: parseInt(options.graphId),
		tailEndNodeId: options.tailEndNodeId
	};

	const response = await fetch(`${getApiUrl()}/api/builds/trigger`, {
		body: JSON.stringify(payload),
		method: 'POST',
		headers: {
			'Content-Type': 'application/json'
		}
	});

	return response;
}

export async function getProjectSettings(graphId: string, fetchFn: FetchFn, bypassCache: boolean) {
	// todo dont use a query string, use a resource param
	const response = await fetchFn(
		`${getApiUrl()}/api/settings/project?graphId=${graphId}`,
		bypassCache
			? {
					headers: { 'Cache-Control': 'no-cache' }
				}
			: undefined
	);

	if (response.status !== 200) {
		throw error(response.status, { message: 'Failed to fetch settings' });
	}

	const json = await response.json();
	return json as ProjectSettings;
}

export async function createGraph(payload: CreateGraphRequest) {
	const response = await fetch(`${getApiUrl()}/api/graph`, {
		method: 'POST',
		body: JSON.stringify(payload)
	});

	return response;
}

export async function getGlobalSettings(fetchFn: FetchFn): Promise<GlobalSettings> {
	const response = await fetchFn(`${getApiUrl()}/api/settings/global`);

	if (response.status !== 200) {
		throw error(response.status, { message: 'Failed to fetch settings' });
	}

	const settingsResponse = (await response.json()) as Settings;

	const settings = {
		githubToken: settingsResponse.githubToken,
		envVars: settingsResponse.envVars ?? [],
		useLocalRepo: settingsResponse.useLocalRepo
	};
	return settings as GlobalSettings;
}

export async function createNode(payload: NodeSettings) {
	const response = await fetch(`${getApiUrl()}/api/node`, {
		method: 'PUT',
		body: JSON.stringify(payload)
	});
	return response;
}

export async function getNodeSettings(graphId: string, nodeId: string, fetchFn: FetchFn) {
	const response = await fetchFn(`${getApiUrl()}/api/settings/project/${graphId}/node/${nodeId}`);

	if (response.status !== 200) {
		throw error(response.status, { message: 'Failed to fetch settings' });
	}

	return (await response.json()) as NodeSettings;
}

export async function deleteGraph(graphId: string) {
	const response = await fetch(`${getApiUrl()}/api/graph/${graphId}`, {
		method: 'DELETE'
	});

	return response;
}

export async function deleteGraphs(graphIds: string[]) {
	const response = await fetch(`${getApiUrl()}/api/graphs?ids=${graphIds.join(',')}`, {
		method: 'DELETE'
	});

	return response;
}
