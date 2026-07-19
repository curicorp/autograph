<script lang="ts">
	import type { BranchToGitCommitsMap, CommitInfo, Option } from '../app';
	import { fetchCommits } from '$lib/api.svelte';
	import BranchIcon from '$lib/icons/branch-icon.svelte';
	import CommitIcon from '$lib/icons/commit-icon.svelte';
	import CustomSelect from './custom-select.svelte';
	import { onMount, untrack } from 'svelte';

	interface Props {
		/**
		 * TODO: Performance of a select element is potato with large lists
		 * I think we'll have to use virtual lists or alternatively just present the commits
		 * as a page with pagination.
		 */
		graphId: string;
		nodeId: string;
		children?: import('svelte').Snippet<[any]>;
	}

	let { children, graphId, nodeId }: Props = $props();

	let branchOptions = [] as Option[];
	let commitAndBranchInfo = new Map() as BranchToGitCommitsMap;

	let selectedCommit = $state('HEAD');
	let selectedBranch = $state<string>('');

	function updateCommit(value: string) {
		selectedCommit = value;
	}

	function updateBranch(value: string) {
		selectedBranch = value;
	}

	let commitOptions = $derived.by<Option[]>(() => {
		const base = [{ value: 'HEAD', label: 'HEAD' }] as Option[];
		if (!selectedBranch) return base;

		const formattedCommitData = commitAndBranchInfo
			.get(selectedBranch)!
			.map((commit: CommitInfo) => ({
				value: commit.sha,
				label: `${commit.sha.slice(0, 10)} - ${commit.message.length > 50 ? `${commit.message.slice(0, 50)}...` : commit.message} - ${commit.author} - ${commit.dateCreated}`
			}));
		return base.concat(formattedCommitData);
	});

	onMount(() => {
		fetchCommits(graphId, nodeId, fetch).then((value) => {
			const options = Object.keys(value);
			const data = Object.entries(value);
			selectedBranch = options[0];
			branchOptions = options.map((option) => ({ value: option, label: option }));
			commitAndBranchInfo = new Map(data) as BranchToGitCommitsMap;
		});
	});
</script>

<div class="git-fields">
	<div class="git-field">
		<label class="git-label" for="build-commit">Commit to execute</label>
		<CustomSelect
			id="build-commit"
			options={commitOptions}
			bind:value={selectedCommit}
			onchange={updateCommit}
		>
			{#snippet icon()}
				<CommitIcon />
			{/snippet}
		</CustomSelect>
	</div>

	<div class="git-field">
		<label class="git-label" for="build-branch">Branch</label>
		<CustomSelect
			id="build-branch"
			options={branchOptions}
			bind:value={selectedBranch}
			onchange={updateBranch}
		>
			{#snippet icon()}
				<BranchIcon />
			{/snippet}
		</CustomSelect>
	</div>

	{@render children?.({ commitRef: selectedCommit, branch: selectedBranch })}
</div>

<style>
	.git-fields {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}

	.git-field {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}

	.git-label {
		font-size: var(--font-size-14);
		color: color-mix(in srgb, var(--color-black) 80%, transparent);
	}
</style>
