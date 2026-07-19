<script lang="ts">
	import GraphViewer from '$lib/components/graph-viewer.svelte';
	let { data } = $props();
</script>

<main id="container" aria-label="Projects">
	<GraphViewer graphs={data} />
</main>

<style>
	#container {
		width: 100%;
		min-height: 100vh;
	}
</style>
