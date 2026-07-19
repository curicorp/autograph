<script lang="ts">
	import Button from './button.svelte';

	interface Props {
		title?: string;
		onRequestClose: () => void;
		children: import('svelte').Snippet;
	}

	let { title = 'Warning', onRequestClose, children }: Props = $props();

	function keyDown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			event.preventDefault();
			onRequestClose();
		}
	}
</script>

<svelte:window onkeydown={keyDown} />

<div class="warning-dialog" role="dialog" aria-modal="true" tabindex="-1">
	<h2>{title}</h2>
	<p class="message force-allow-highlight">{@render children()}</p>
	<div class="button">
		<Button variant="secondary" type="button" onclick={onRequestClose}>Esc to close</Button>
		<Button variant="primary" onclick={onRequestClose}>Acknowledge</Button>
	</div>
</div>

<style>
	.warning-dialog {
		cursor: auto;
		position: fixed;
		top: 50%;
		left: 50%;
		transform: translate(-50%, -50%);
		display: flex;
		flex-direction: column;
		width: 40vw;
		padding: var(--space-48);
		box-sizing: border-box;
		background: var(--color-modal-backdrop-white);
		border-radius: var(--rounded-corner-16);
		box-shadow:
			0 1px 100px rgba(0, 0, 0, 0.1),
			0 100px 100px rgba(0, 0, 0, 0.01);
		pointer-events: auto;
		z-index: 1000;
	}

	.message {
		margin-top: 16px;
		font-size: 16px;
		line-height: 1.5;
	}

	.button {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-8);
		margin-top: 24px;
	}

	.dialog-hint {
		border: none;
		background: transparent;
		padding: 0;
		color: color-mix(in srgb, var(--color-black) 70%, transparent);
		font-size: 15px;
		font-weight: 600;
		cursor: pointer;
		margin-right: auto;
	}
</style>
