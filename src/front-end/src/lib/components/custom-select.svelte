<script lang="ts">
	import type { Option } from '$lib/app';
	import { onMount } from 'svelte';

	interface Props {
		id: string;
		options: Option[];
		value: string;
		onchange: (value: string) => void;
		icon?: import('svelte').Snippet;
	}

	let { id, options, value = $bindable(), onchange, icon }: Props = $props();

	let open = $state(false);
	let triggerRef: HTMLButtonElement;
	let listRef: HTMLUListElement;
	let focusedIndex = $state(-1);

	let selectedLabel = $derived(options.find((o) => o.value === value)?.label ?? value);

	function toggle() {
		open = !open;
		if (open) {
			focusedIndex = options.findIndex((o) => o.value === value);
		}
	}

	function select(option: Option) {
		value = option.value;
		open = false;
		onchange(option.value);
		triggerRef.focus();
	}

	function handleKeydown(event: KeyboardEvent) {
		if (!open) {
			if (event.key === 'Enter' || event.key === ' ' || event.key === 'ArrowDown') {
				event.preventDefault();
				open = true;
				focusedIndex = options.findIndex((o) => o.value === value);
			}
			return;
		}

		switch (event.key) {
			case 'ArrowDown':
				event.preventDefault();
				focusedIndex = Math.min(focusedIndex + 1, options.length - 1);
				break;
			case 'ArrowUp':
				event.preventDefault();
				focusedIndex = Math.max(focusedIndex - 1, 0);
				break;
			case 'Enter':
			case ' ':
				event.preventDefault();
				if (focusedIndex >= 0) select(options[focusedIndex]);
				break;
			case 'Escape':
			case 'Tab':
				event.stopPropagation();
				open = false;
				triggerRef.focus();
				break;
		}
	}

	function handleClickOutside(event: MouseEvent) {
		const target = event.target as Node;
		if (!triggerRef?.contains(target) && !listRef?.contains(target)) {
			open = false;
		}
	}

	onMount(() => {
		document.addEventListener('mousedown', handleClickOutside);
		return () => document.removeEventListener('mousedown', handleClickOutside);
	});

	$effect(() => {
		if (open && listRef && focusedIndex >= 0) {
			const el = listRef.children[focusedIndex] as HTMLElement;
			el.scrollIntoView({ block: 'nearest' });
		}
	});
</script>

<div class="custom-select" {id}>
	<button
		bind:this={triggerRef}
		type="button"
		class="select-trigger"
		class:has-icon={!!icon}
		aria-haspopup="listbox"
		aria-expanded={open}
		onkeydown={handleKeydown}
		onclick={toggle}
	>
		{#if icon}
			<span class="select-icon" aria-hidden="true">
				{@render icon()}
			</span>
		{/if}
		<span class="select-value">{selectedLabel}</span>
		<svg class="select-chevron" class:open viewBox="0 0 16 16" aria-hidden="true">
			<path d="M4 6 L8 10 L12 6" />
		</svg>
	</button>

	{#if open}
		<ul
			bind:this={listRef}
			class="select-dropdown"
			role="listbox"
			aria-activedescendant={focusedIndex >= 0 ? `${id}-option-${focusedIndex}` : undefined}
		>
			{#each options as option, i}
				<li
					id="{id}-option-{i}"
					class="select-option"
					class:focused={i === focusedIndex}
					class:selected={option.value === value}
					role="option"
					aria-selected={option.value === value}
					onmouseenter={() => (focusedIndex = i)}
					onclick={() => select(option)}
				>
					{option.label}
				</li>
			{/each}
		</ul>
	{/if}
</div>

<style>
	.custom-select {
		position: relative;
	}

	.select-trigger {
		width: 100%;
		min-height: 44px;
		padding: 10px 36px 10px 12px;
		border: 1px solid color-mix(in srgb, var(--color-black) 20%, transparent);
		border-radius: 10px;
		background: var(--color-off-white);
		color: var(--color-black);
		font-size: var(--font-size-14);
		text-align: left;
		cursor: pointer;
		outline: none;
		appearance: none;
		display: flex;
		align-items: center;
		gap: 8px;
		overflow: hidden;
	}

	.select-trigger.has-icon {
		padding-left: 36px;
	}

	.select-trigger:focus {
		border-color: var(--color-teal);
		box-shadow: 0 0 0 3px rgba(8, 126, 139, 0.14);
	}

	.select-icon {
		width: 16px;
		height: 16px;
		position: absolute;
		top: 50%;
		left: 12px;
		transform: translateY(-50%);
		color: color-mix(in srgb, var(--color-black) 72%, transparent);
		pointer-events: none;
		display: flex;
		align-items: center;
		justify-content: center;
	}

	.select-value {
		flex: 1;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.select-chevron {
		width: 14px;
		height: 14px;
		flex-shrink: 0;
		position: absolute;
		right: 12px;
		top: 50%;
		transform: translateY(-50%);
		transition: transform 150ms ease;
		fill: none;
		stroke: color-mix(in srgb, var(--color-black) 60%, transparent);
		stroke-width: 2;
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	.select-chevron.open {
		transform: translateY(-50%) rotate(180deg);
	}

	.select-dropdown {
		position: absolute;
		top: calc(100% + var(--space-8));
		left: 0;
		right: 0;
		max-height: 240px;
		max-width: 1000px;
		overflow-x: auto;
		overflow-y: auto;
		margin: 0;
		padding: 4px;
		list-style: none;
		border: 1px solid color-mix(in srgb, var(--color-black) 15%, transparent);
		border-radius: 10px;
		background: var(--color-warm-white);
		box-shadow: 0 4px 16px rgba(0, 0, 0, 0.12);
		z-index: 100;
	}

	.select-option {
		padding: 10px 12px;
		border-radius: 6px;
		font-size: var(--font-size-14);
		color: var(--color-black);
		background: var(--color-warm-white);
		cursor: pointer;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.select-option.focused {
		background: color-mix(in srgb, var(--color-black) 8%, transparent);
	}

	.select-option.selected {
		color: var(--color-black);
		font-weight: 500;
	}
</style>
