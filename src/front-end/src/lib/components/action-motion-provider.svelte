<script lang="ts">
	import { setActionMotionContext } from '$lib/action-motion';
	import { cubicOut } from 'svelte/easing';

	let { children } = $props();

	let config = $state({
		startScale: 0.1,
		tweenDuration: 150,
		easing: cubicOut
	});

	setActionMotionContext(config);
</script>

{@render children?.()}
