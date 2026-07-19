<script lang="ts">
	import { onMount } from 'svelte';
	import '../app.css';

	let { children } = $props();

	onMount(() => {
		document.body.dataset.appReady = 'true';
	});
</script>

{@render children?.()}
