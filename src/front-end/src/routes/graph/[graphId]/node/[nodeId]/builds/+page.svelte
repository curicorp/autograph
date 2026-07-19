<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import type {
		Build,
		NodesRequestResponse,
		BuildsPageData,
		Connectors,
		GitSettings,
		GraphNode,
		GraphPageData,
		Vector2D
	} from '$lib/app';
	import { EventType } from '$lib/enums';
	import { getNodesMapContext, getRunningPipelineState } from '$lib/utils.svelte';
	import Link from '$lib/components/link.svelte';
	import { SvelteMap } from 'svelte/reactivity';

	let nodeId: string = page.params.nodeId!;
	let graphId: string = page.params.graphId!;
	let graphHref = `/graph/${graphId}`;

	interface Props {
		data: BuildsPageData;
		children?: import('svelte').Snippet;
	}

	let { data } = $props();

	let nodesMap = getNodesMapContext()();
	let projectSettings = data.projectSettings;

	// TODO: Icky most of this is unused on this page and hence defaulted
	let buildsMap = new SvelteMap<string, Build>();

	for (const [buildId, build] of Object.entries(data.builds)) {
		let reactiveBuild = $state(build) as Build;
		buildsMap.set(buildId, reactiveBuild);
	}

	let graphNode = $state<GraphNode>({
		id: page.params.nodeId!,
		markedForDeletion: false,
		coordinates: {} as Vector2D,
		command: null,
		builds: buildsMap,
		name: data.graph.name,
		gitSettings: {} as GitSettings,
		failed: false,
		running: false,
		connectors: {} as Connectors
	});

	// in case we navigated client side clear the entire map
	nodesMap.clear();
	nodesMap.set(page.params.nodeId!, graphNode);

	let builds = $derived(Array.from(graphNode.builds.values()).reverse());

	let nodeName = $derived(data.graph.name);

	function getStatusLabel(status: EventType) {
		return status
			.toLowerCase()
			.replaceAll('_', ' ')
			.replace(/\b\w/g, (character) => character.toUpperCase());
	}

	function getStatusClass(status: EventType) {
		switch (status) {
			case EventType.NodeCompletedSuccessfully:
				return 'success';
			case EventType.NodeStarted:
			case EventType.NodeRunning:
				return 'running';
			case EventType.NodeCancelled:
				return 'cancelled';
			case EventType.NodeCompletedFailed:
			case EventType.NodeCompletedInternalServerError:
			case EventType.Unauthorised:
				return 'failed';
			default:
				return 'idle';
		}
	}

	function getBuildDuration(build: Build) {
		if (!build.dateCompleted) {
			return 'In progress';
		}

		new Date(build.dateCompleted - build.dateStarted);

		const durationMs = Math.max(0, build.dateCompleted - build.dateStarted);
		const totalSeconds = Math.round(durationMs / 1000);
		const minutes = Math.floor(totalSeconds / 60);
		const seconds = totalSeconds % 60;

		if (minutes === 0) {
			return `${seconds}s`;
		}

		return `${minutes}m ${seconds}s`;
	}
</script>

<main class="build-history-page">
	<div class="top-page">
		<header class="build-history-header">
			<h1>Build History</h1>
			<h4>{nodeName}</h4>
			<em><strong>Repository</strong>: {projectSettings.gitSettings.repository}</em>
		</header>
		<div class="top-page-ctas">
			<Link href={graphHref}>Back to Graph</Link>
		</div>
	</div>

	<section class="build-history-card" aria-labelledby="build-history-title">
		<div class="table-header">
			<div>
				<p>
					{builds.length}
					{builds.length === 1 ? 'build' : 'builds'}
				</p>
			</div>
		</div>

		<div class="table-scroll">
			<table class="build-table">
				<thead>
					<tr>
						<th scope="col">Build ID</th>
						<th scope="col">Status</th>
						<th scope="col">Author</th>
						<th scope="col">Message</th>
						<th scope="col">Date Started</th>
						<th scope="col">Duration</th>
					</tr></thead
				>
				<tbody>
					{#if builds.length > 0}
						{#each builds as build}
							<tr>
								<td title={build.id}>
									<Link
										className="status-link"
										href={`/graph/${graphId}/node/${nodeId}/builds/${build.id}`}
										aria-label={`Open build TODO actually aria label so a visually impaired person doesn't have to listen to a 128 bit UUID regurgitated back at them`}
									>
										{build.id}
									</Link>
								</td>
								<td>
									<div class="status-cell">
										<span class={`status-marker ${getStatusClass(build.status)}`}>
											<span class="status-dot" aria-hidden="true"></span>
										</span>
										<div>
											{getStatusLabel(build.status)}
										</div>
									</div>
								</td>
								<td title={build.commitInfo.author}>{build.commitInfo.author}</td>
								<td title={build.commitInfo.message}>{build.commitInfo.message}</td>
								<td>{new Date(build.dateStarted).toLocaleString()}</td>
								<td>{getBuildDuration(build)}</td>
							</tr>
						{/each}
					{:else}
						<tr>
							<td class="empty-state" colspan="6">No builds have run for this node yet.</td>
						</tr>
					{/if}
				</tbody>
			</table>
		</div>
	</section>
</main>

<style>
	.build-history-page {
		min-height: 100vh;
		padding: var(--space-48) 0;
		background: var(--color-white);
		color: var(--color-black);
		box-sizing: border-box;
	}

	.top-page,
	.build-history-card {
		width: min(1120px, calc(100% - 24px));
		margin: 0 auto;
	}

	.top-page {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-24);
		margin-bottom: var(--space-32);
	}

	.build-history-header {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.build-history-header h1 {
		margin: 0;
	}

	.build-history-header p,
	.table-header p {
		margin: 0;
		color: color-mix(in srgb, var(--color-black) 72%, transparent);
		font-size: var(--font-size-14);
	}

	.top-page-ctas {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-16);
	}

	.build-history-card {
		box-sizing: border-box;
	}

	.table-header {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-16);
		margin-bottom: var(--space-16);
	}

	.table-header h2 {
		margin: 0;
	}

	.table-scroll {
		overflow-x: auto;
	}

	.build-table {
		width: 100%;
		min-width: 900px;
		border-collapse: collapse;
		overflow: hidden;
		border: 1px solid var(--color-black);
		background: color-mix(in srgb, var(--color-yellow) 10%, transparent);
		font-size: var(--font-size-14);
	}

	.build-table,
	.build-table thead,
	.build-table tbody {
		box-sizing: border-box;
	}

	th,
	td {
		max-width: 220px;
		padding: var(--space-8);
		text-align: left;
		vertical-align: middle;
		border-bottom: 1px solid var(--color-black);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	th {
		font-weight: 700;
	}

	tr:last-child td {
		border-bottom: none;
	}

	.status-cell {
		display: inline-flex;
		align-items: center;
		gap: var(--space-8);
		max-width: 100%;
	}

	.status-marker {
		display: inline-flex;
		align-items: center;
		padding: var(--space-4) var(--space-8);
		border: 1px solid color-mix(in srgb, var(--color-black) 10%, transparent);
		border-radius: var(--rounded-corner-12);
		background: var(--color-grey);
	}

	.status-link {
		font: inherit;
		text-align: left;
		text-decoration: underline;
		text-underline-offset: 3px;
		white-space: nowrap;
	}

	.status-link:focus-visible {
		outline: 2px solid color-mix(in srgb, var(--color-black) 42%, transparent);
		outline-offset: 2px;
	}

	.status-marker.success {
		background: var(--color-success);
	}

	.status-marker.failed {
		background: var(--color-failed);
	}

	.status-marker.running {
		background: var(--color-yellow);
	}

	.status-marker.cancelled,
	.status-marker.idle {
		background: var(--color-grey);
	}

	.status-dot {
		flex: 0 0 auto;
		width: 10px;
		height: 10px;
		border-radius: 50%;
		background: var(--color-black);
		opacity: 0.72;
	}

	.status-marker.running .status-dot {
		animation: pulse 1.4s ease-in-out infinite;
	}

	.empty-state {
		padding: var(--space-32);
		color: color-mix(in srgb, var(--color-black) 68%, transparent);
		text-align: center;
	}

	@keyframes pulse {
		0% {
			opacity: 1;
		}
		50% {
			opacity: 0.5;
		}
		100% {
			opacity: 1;
		}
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
