<script lang="ts">
	import type { HTMLInputAttributes } from 'svelte/elements';

	type Props = HTMLInputAttributes & {
		value?: string;
		placeholder?: string;
		invalid?: boolean;
		hideOverlay?: boolean;
		selectOnFocus?: boolean;
		stopMouseDownPropagation?: boolean;
		className?: string;
		onClick?: (event: MouseEvent) => void;
		onBlur?: (event: FocusEvent) => void;
		onInput?: (event: Event) => void;
		onKeyDown?: (event: KeyboardEvent) => void;
		uppercase?: boolean;
	};

	let {
		placeholder = '',
		autocomplete = 'off',
		invalid = false,
		hideOverlay = false,
		selectOnFocus = false,
		stopMouseDownPropagation = false,
		className = '',
		onClick,
		onBlur,
		onInput,
		onKeyDown,
		type,
		value = $bindable(''),
		checked = $bindable(false),
		uppercase,
		...rest
	}: Props = $props();

	function handleFocus(event: FocusEvent) {
		if (!selectOnFocus) return;
		const target = event.currentTarget as HTMLInputElement | HTMLTextAreaElement;
		target.select();
	}

	function handleMouseDown(event: MouseEvent) {
		if (!stopMouseDownPropagation) return;
		event.stopPropagation();
	}

	function handleBlur(event: FocusEvent) {
		const target = event.currentTarget as HTMLInputElement;
		target.setSelectionRange(0, 0);

		requestAnimationFrame(() => {
			target.scrollLeft = 0;
		});

		onBlur?.(event);
	}

	function handleKeyDown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			const target = event.currentTarget as HTMLInputElement;
			target.blur();
		}

		onKeyDown?.(event);
	}
</script>

<div class="container">
	{#if value.length > 0 && !hideOverlay}
		<p class="no-highlight">
			{placeholder}
		</p>
	{/if}
	{#if type === 'checkbox'}
		<input
			type="checkbox"
			bind:checked
			class={`input ${className}`.trim()}
			class:invalid
			onblur={handleBlur}
			onclick={onClick}
			onfocus={handleFocus}
			oninput={onInput}
			onkeydown={handleKeyDown}
			onmousedown={handleMouseDown}
			{placeholder}
			{...rest}
		/>
	{:else}
		<input
			{type}
			bind:value
			{autocomplete}
			class={`input ${className}`.trim()}
			class:invalid
			onblur={handleBlur}
			onclick={onClick}
			onfocus={handleFocus}
			oninput={onInput}
			onkeydown={handleKeyDown}
			onmousedown={handleMouseDown}
			style:text-transform={uppercase ? 'uppercase' : 'none'}
			{placeholder}
			{...rest}
		/>
	{/if}
</div>

<style>
	p {
		font-size: var(--font-size-10);
		position: absolute;
		left: 16px;
		transform: translateY(-50%);
		margin: 0;
		padding: 2px 8px;
		color: inherit;
		background-color: var(--color-yellow);
		border-radius: var(--rounded-corner-12);
		pointer-events: none;
	}

	.container {
		position: relative;
	}

	.input {
		display: block;
		width: 100%;
		padding: var(--space-8);
		font-size: var(--font-size-14);
		background-color: var(--color-white);
		border-radius: var(--rounded-corner-4);
		border: 1px solid var(--color-black);
		box-sizing: border-box;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.input:focus {
		outline: none;
	}

	.invalid {
		outline: 1.5px solid red !important;
	}
</style>
