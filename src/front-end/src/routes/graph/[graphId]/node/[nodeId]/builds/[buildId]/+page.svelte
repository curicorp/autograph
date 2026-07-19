<script lang="ts">
	import { page } from '$app/state';
	import type { BuildsHashMap, Connectors, GitSettings, GraphNode, Vector2D } from '$lib/app';
	import Button from '$lib/components/button.svelte';
	import Link from '$lib/components/link.svelte';
	import { getNodesMapContext } from '$lib/utils.svelte';
	import { SvelteMap } from 'svelte/reactivity';

	let graphId = page.params.graphId!;
	let nodeId = page.params.nodeId!;
	let selectedBuildId = page.params.buildId;
	let trackBuildLog = $state(true);

	let { data } = $props();

	let nodesMap = getNodesMapContext()();

	let nodeName = data.graph.name;

	let commitInfo = data.build.commitInfo;

	// this is just a fudge to match our existing data structures, this page only every uses a single build
	let build = $state(data.build);
	let buildsMap = new SvelteMap() as BuildsHashMap;

	buildsMap.set(build.id, build);

	// TODO: FIX ANOTHER HACK HERE AND COME UP WITH A BETTER SOLUTION FOR AVOIDING FETCH BLOAT
	let node = $state<GraphNode>({
		id: page.params.nodeId!,
		markedForDeletion: false,
		coordinates: {} as Vector2D,
		command: null,
		builds: buildsMap,
		name: nodeName,
		gitSettings: {} as GitSettings,
		failed: false,
		running: false,
		connectors: {} as Connectors
	});

	// in case we navigated client side clear the entire map
	nodesMap.clear();
	nodesMap.set(page.params.nodeId!, node);

	if (!selectedBuildId) {
		throw new Error('Missing the build id');
	}

	if (!nodeId) {
		throw new Error('Missing the node id');
	}

	let selectedBuildLogs = $derived.by(() => {
		const selectedBuild = node.builds.get(selectedBuildId);
		if (!selectedBuild) {
			throw new Error(`Missing build ${selectedBuildId}`);
		}
		return selectedBuild.logs;
	});

	let logViewer = $state<HTMLDivElement | null>(null);
	let buildHistoryHref = `/graph/${graphId}/node/${nodeId}/builds`;
	let graphHref = `/graph/${graphId}`;

	function scrollToBottom() {
		if (!logViewer) {
			return;
		}

		logViewer.scrollTop = logViewer.scrollHeight;
	}

	// While following, pin to the bottom whenever new logs arrive.
	$effect(() => {
		selectedBuildLogs.length;

		if (!trackBuildLog || !logViewer) {
			return;
		}

		scrollToBottom();
	});

	function handleBuildLogTracking() {
		trackBuildLog = !trackBuildLog;

		if (trackBuildLog) {
			scrollToBottom();
		}
	}
</script>

<main class="build-log-page">
	<div class="top-page">
		<header class="build-log-header">
			<h1>Build Log</h1>
			<h4>{nodeName}</h4>
			<em><strong>Repository</strong>: {commitInfo.repository}</em>
			<em><strong>Author</strong>: {commitInfo.author}</em>
			<em><strong>Commit Message</strong>: {commitInfo.message}</em>
			<em style="margin-bottom: 0px"
				><strong>Date Created</strong>: {new Date(commitInfo.dateCreated).toLocaleString('en-GB', {
					day: 'numeric',
					month: 'short',
					hour: '2-digit',
					minute: '2-digit',
					year: 'numeric'
				})}</em
			>
			<em><strong>SHA</strong>: {commitInfo.sha}</em>
		</header>
		<nav class="top-page-links" aria-label="Build log navigation">
			<Link href={buildHistoryHref}>Back to Build History</Link>
			<Link href={graphHref}>Back to Graph</Link>
		</nav>
	</div>

	<section class="build-log-card" aria-labelledby="build-log-title">
		<div class="log-card-header">
			<Button variant="primary" type="button" onclick={handleBuildLogTracking}>
				{trackBuildLog ? 'Unfollow Log' : 'Follow Log'}
			</Button>
		</div>
		<div bind:this={logViewer} class="log-viewer" id="log-viewer" data-testid="log-viewer">
			{#if selectedBuildLogs.length > 0}
				<div class="log-output" role="log" aria-live="off">
					{#each selectedBuildLogs as log, index (index)}
						<div class="log-line">{new Date(log.timestamp).toLocaleString()} {log.message}</div>
					{/each}
				</div>
			{:else}
				<p class="empty-state">No log output has been recorded for this build yet.</p>
			{/if}
		</div>
	</section>
</main>

<style>
	.build-log-page {
		min-height: 100vh;
		padding: var(--space-48) 0;
		background: var(--color-white);
		color: var(--color-black);
		box-sizing: border-box;
	}

	.top-page,
	.build-log-card {
		width: min(1120px, calc(100% - 24px));
		margin: 0 auto;
	}

	.top-page {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-24);
		margin-bottom: var(--space-16);
	}

	.build-log-header {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.build-log-header h1 {
		margin: 0;
	}

	.top-page-links {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-16);
	}

	.build-log-card {
		display: flex;
		flex-direction: column;
		gap: var(--space-16);
		box-sizing: border-box;
	}

	.log-card-header {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-16);
	}

	.log-viewer {
		height: min(800px, calc(100vh - 260px));
		min-height: 360px;
		overflow: auto;
		padding: var(--space-16);
		background: var(--color-white);
		border: 1px solid color-mix(in srgb, var(--color-black) 12%, transparent);
		border-radius: var(--rounded-corner-8);
		box-sizing: border-box;
		font-family: monospace;
		font-size: var(--font-size-14);
	}

	.log-output {
		display: flex;
		flex-direction: column;
		min-height: 100%;
		padding: var(--space-16);
		background: var(--color-modal-text);
		border-radius: var(--rounded-corner-4);
		color: var(--color-black);
		box-sizing: border-box;
		line-height: 1.45;
		font-family: monospace;
		font-size: var(--font-size-14);
	}

	.log-line {
		white-space: pre-wrap;
		word-break: break-word;
		color: var(--color-black);
	}

	.empty-state {
		margin: auto;
		color: color-mix(in srgb, var(--color-black) 68%, transparent);
		text-align: center;
	}

	h1,
	h2,
	p {
		margin: 0;
	}

	h4 {
		text-transform: capitalize;
	}
</style>
