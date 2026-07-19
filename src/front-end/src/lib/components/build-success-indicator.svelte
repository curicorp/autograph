<script lang="ts">
	import { NodeVisualState } from '$lib/enums';

	interface Props {
		opacity: number;
		visualState: NodeVisualState;
		persistent?: boolean;
	}

	let { visualState, persistent = false }: Props = $props();

	const dotColours: Record<NodeVisualState, string> = {
		[NodeVisualState.Completed]: 'var(--color-node-completed)',
		[NodeVisualState.LastKnownBuild]: 'var(--color-teal)',
		[NodeVisualState.NoHistory]: 'var(--color-dark-grey)',
		[NodeVisualState.Running]: 'var(--color-uplifted-teal)',
		[NodeVisualState.Cancelled]: 'var(--color-yellow)',
		[NodeVisualState.Failed]: 'var(--color-node-failed)',
		[NodeVisualState.DependencyFailed]: 'var(--color-yellow)',
		[NodeVisualState.BrokenUpstream]: 'var(--color-yellow)'
	};

	let dotColour = $derived(dotColours[visualState]);
</script>

<div class="build-indicator">
	<div class="no-highlight wrapper" class:persistent aria-hidden="true">
		<span class="icon">
			<span class="dot" style:background-color={dotColour}></span>
		</span>
	</div>
</div>

<style>
	.wrapper {
		pointer-events: none;
		z-index: 2;
	}

	.icon {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 14px;
		height: 14px;
		border-radius: 50%;
		background-color: var(--color-black);
		flex-shrink: 0;
	}

	.dot {
		width: 12px;
		height: 12px;
		border-radius: 50%;
	}
</style>
