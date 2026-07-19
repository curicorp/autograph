<script lang="ts">
	import type { GraphNode } from '$lib/app';
	import Input from './input.svelte';

	interface Props {
		node: GraphNode;
		onOpenCommandDialog: (nodeId: string) => void;
		isFocusedOnCommand: boolean;
	}

	let {
		node = $bindable(),
		isFocusedOnCommand = $bindable(),
		onOpenCommandDialog
	}: Props = $props();

	let inputValue = $derived(node.command ?? '');

	function onInput(event: Event) {
		inputValue = (event.target as HTMLInputElement).value;
		node.command = inputValue;
	}

	function openCommandDialog(event: Event) {
		onOpenCommandDialog(node.id);
	}
</script>

<Input
	onClick={openCommandDialog}
	onkeypress={openCommandDialog}
	{onInput}
	stopMouseDownPropagation
	placeholder={'Command'}
	bind:value={inputValue}
	onfocusin={() => {
		isFocusedOnCommand = true;
	}}
	onfocusout={() => {
		isFocusedOnCommand = false;
	}}
/>
