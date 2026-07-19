<script lang="ts">
	import { getNodesMapContext } from '$lib/utils.svelte';
	// import { isValidCommand } from '$lib/command-regex';
	import Button from './button.svelte';
	import NodeSettingsIcon from './node-settings-icon.svelte';
	import Spacer from './spacer.svelte';

	interface Props {
		nodeId: string;
		onRequestClose: () => void;
	}

	let { nodeId, onRequestClose }: Props = $props();

	let nodesMap = getNodesMapContext()();

	let node = $derived.by(() => nodesMap.get(nodeId)!);
	let previousCommand = node.command;
	let title = $derived.by(() => (node!.name ? 'Node Command' + ' - Build Images' : `Node Command`));
	// let validCommand = $derived(isValidCommand(node!.command!));
	let showCommand = $derived(node!.command);
	let previewFocused = $state(false);
	let textareaEl = $state<HTMLTextAreaElement | null>(null);

	function selectAll(el: HTMLTextAreaElement) {
		el.select();
	}

	function activateTextarea() {
		previewFocused = true;
		textareaEl!.focus();
	}

	function closeDialog() {
		previewFocused = false;
		onRequestClose();
	}

	function onCancel() {
		node.command = previousCommand;
		closeDialog();
	}

	function mouseClickEvents(event: Event) {
		const target = event.target as HTMLElement;
		if (['canvas', 'viewport'].includes(target.id)) {
			closeDialog();
		}
	}

	function keyDown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			event.preventDefault();
			closeDialog();
		}
	}
</script>

<svelte:window onkeydown={keyDown} oncontextmenu={mouseClickEvents} onclick={mouseClickEvents} />

<div
	id="script-dialog"
	class="script-dialog force-allow-highlight"
	role="dialog"
	aria-modal="true"
	tabindex="-1"
>
	<div class="flex">
		<div class="title-wrap">
			<h2>{title}</h2>
		</div>
		<div class="settings-icon-container">
			<div class="icon-wrapper">
				<NodeSettingsIcon {nodeId} />
			</div>
		</div>
	</div>

	<p style="margin-bottom: 0;">There are five pre-configured env vars available:</p>
	<ul style="margin-bottom: 0;">
		<li>
			<strong>AG_PIPELINE_RUN_ID</strong> - UUID that is consistent across the entire pipeline run.
		</li>
		<li><strong>AG_PIPELINE_RUN_COUNTER</strong> - Counter variant of the run ID.</li>
		<li><strong>AG_NODE_BUILD_ID</strong> - UUID that is specific to a build on a given node.</li>
		<li><strong>AG_NODE_BUILD_COUNTER</strong> - Counter variant of the build ID.</li>
		<li>
			<strong>AG_DOCKER_SOCKET</strong> - Useful when you need to mount the docker socket into a container.
		</li>
		<li>
			<strong>COMMIT_SHA</strong> - A per node commit SHA. If every node points at the same repo, then
			each node will be for the same SHA.
		</li>
	</ul>

	<p style="margin-bottom: var(--space-16);">
		To reference env vars in your command, use the <code>$ENV</code> notation:
		<!-- <code>{'${{ .ENV }}'}</code> -->
		<!-- notation. Example of the latter: -->
		<code>{'docker build -t foo:v$RUN_ID-$COMMIT_SHA'}.</code>
	</p>

	<textarea
		spellcheck="false"
		bind:this={textareaEl}
		autocomplete="off"
		use:selectAll
		class="fullscreen-text-area"
		onmousedown={(event) => event.stopPropagation()}
		bind:value={node!.command}
		onfocusout={() => {
			previewFocused = false;
		}}
	>
	</textarea>

	<div class="button">
		<Button variant="tertiary" onclick={onRequestClose}>Esc to close</Button>
		<Button variant="secondary" onclick={onCancel}>Cancel</Button>
		<Button variant="primary" onclick={closeDialog}>Submit</Button>
	</div>

	<!-- {#if !validCommand}
		<p>
			<b>Warning</b>
			<br /> <br />
			Only alphanumeric, underscore and dot characters are permitted when referencing environment variables.
			<br /> <br />For dot notation: $&#123;&#123; .FOO &#125;&#125; is valid, but nested dots e.g.
			$&#123;&#123; .FOO.BAR &#125;&#125; are not. <br /> <br />To escape the delimeters, use this
			notation '$&#123;&#123; "$&#123;&#123;" &#125;&#125; .FOO $&#123;&#123; "&#125;&#125;"
			&#125;&#125;'
		</p>
	{/if} -->
</div>

<style>
	.title-wrap {
		width: 80%;
	}

	.settings-icon-container {
		width: 20%;
	}

	h2 {
		text-transform: capitalize;
	}

	.flex {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}

	.button {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-8);
		margin-top: 16px;
	}

	.script-dialog {
		text-overflow: ellipsis;
		overflow: clip;
		cursor: auto;
		position: fixed;
		top: 50%;
		left: 50%;
		transform: translate(-50%, -50%);
		display: flex;
		flex-direction: column;
		width: 50vw;
		height: 70vh;
		padding: var(--space-48);
		box-sizing: border-box;
		background: var(--color-modal-backdrop-white);
		border-radius: var(--rounded-corner-16);
		box-shadow:
			0 1px 100px rgba(0, 0, 0, 0.1),
			0 100px 100px rgba(0, 0, 0, 0.01);
		pointer-events: auto;
		z-index: 1000;
		min-height: 700px;
	}

	.icon-wrapper {
		width: 60px;
		height: 60px;
		margin-left: auto;
	}

	.fullscreen-text-area {
		border-radius: var(--rounded-corner-4);
		backface-visibility: hidden;
		cursor: auto;
		text-rendering: optimizeLegibility;
		width: 100%;
		height: 100%;
		background-color: var(--color-modal-text);
		font-family: 'Courier New', monospace;
		font-size: 14px;
		resize: vertical;
		box-sizing: border-box;
		border: var(--border-width-1);
	}

	.fullscreen-text-area:focus {
		border-color: var(--command-dialog-focus-border-color);
		outline: none;
	}

	.fullscreen-text-area.invalid {
		outline: 3px solid var(--color-yellow-saturated);
	}

	:global(.command-dialog-cancel),
	:global(.command-dialog-submit) {
		font-size: var(--font-size-18);
	}

	:global(.command-dialog-cancel) {
		background-color: var(--color-yellow);
	}

	:global(.command-dialog-submit) {
		background: var(--color-black);
		color: var(--color-white);
	}

	code {
		font-size: var(--font-size-14);
	}
</style>
