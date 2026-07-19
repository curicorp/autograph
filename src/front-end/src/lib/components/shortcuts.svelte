<script lang="ts">
	let { graphName } = $props();

	function isMacOS() {
		if (typeof navigator === 'undefined') {
			return false;
		}

		// todo this is deprecated and we should try feature based checks.
		return navigator.platform.toLowerCase().includes('mac');
	}

	const undoShortcut = $derived(isMacOS() ? 'cmd + z' : 'ctrl + z');
	const redoShortcut = $derived(isMacOS() ? 'cmd + shift + z' : 'ctrl + shift + z');
</script>

<div class="no-high overlay shortcuts">
	<h4>{graphName}</h4>
	<h5>General Actions</h5>
	<p><em>Context Menu - Right Click</em></p>
	<p><em>Pan - Left Mouse</em></p>
	<p><em>Zoom - Mouse Wheel</em></p>
	<h5>Keyboard Shortcuts</h5>
	<p><em>Create node - n</em></p>
	<p><em>Delete node under cursor - d</em></p>
	<p><em>Undo - {undoShortcut}</em></p>
	<p><em>Redo - {redoShortcut}</em></p>
</div>

<style>
	.overlay {
		position: fixed;
		opacity: 0.4;
		user-select: none;
	}

	.shortcuts {
		top: 10px;
		left: 10px;
		font-size: var(--font-size-10);
	}

	em,
	h4,
	h5,
	p {
		margin: var(--space-0);
		margin-bottom: var(--space-8);
	}

	p:last-child {
		margin-bottom: var(--space-0);
	}

	.overlay {
		position: fixed;
		pointer-events: none;
	}

	h4 {
		text-transform: capitalize;
	}
</style>
