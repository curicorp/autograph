<script lang="ts">
	import type { CordCoordinates } from '../app';
	import Line from './line.svelte';
	interface Props {
		coordinates: CordCoordinates;
	}

	let { coordinates }: Props = $props();
</script>

<Line enableDraw={false} {coordinates} isDraggedCord={true} />
