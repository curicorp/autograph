<script lang="ts">
	import { getActionMotionContext } from '$lib/action-motion';
	import { ActionContext } from '$lib/enums';
	import { onMount } from 'svelte';
	import { Tween } from 'svelte/motion';

	let {
		coordinates,
		children,
		variant,
		context,
		href,
		disabled,
		displayDelay,
		backgroundColour,
		onClick = $bindable()
	}: {
		disabled: boolean;
		displayDelay: number;
		coordinates: { x: number; y: number };
		motionOffset: { x: number; y: number };
		children?: import('svelte').Snippet;
		variant: string;
		context: ActionContext | string;
		backgroundColour: string;
		href: string | undefined;
		onClick: (event: MouseEvent) => void;
	} = $props();

	const config = getActionMotionContext();
	const ACTION_STYLE = {
		outerBorderPattern: 'solid',
		innerBorderPattern: 'solid'
	} as const;

	const tweenScale = new Tween(config.startScale);

	let shouldDisplay = $state(false);
	let currentScale = $derived(tweenScale.current);

	onMount(() => {
		const timer = setTimeout(() => {
			shouldDisplay = true;
			tweenScale.set(1, {
				duration: config.tweenDuration,
				easing: config.easing
			});
		}, displayDelay);

		return () => {
			clearTimeout(timer);
		};
	});
</script>

<div
	class="action-shell"
	style:position={'absolute'}
	style:top={`${coordinates.y}px`}
	style:left={`${coordinates.x}px`}
>
	<div class:disabled-action={disabled} class="action-hover-shell">
		<svelte:element
			this={variant === 'button' ? 'button' : 'a'}
			{disabled}
			{href}
			data-sveltekit-preload-data="hover"
			style:font-size={context === ActionContext.Canvas
				? 'var(--font-size-14)'
				: 'var(--font-size-12)'}
			style:display={shouldDisplay ? null : 'none'}
			style:pointer-events={disabled ? 'none' : null}
			style:transform={`scale(${currentScale})`}
			style:--action-base-color={`var(${backgroundColour})`}
			class={`no-highlight contextual-button outer-border-${ACTION_STYLE.outerBorderPattern} inner-border-${ACTION_STYLE.innerBorderPattern}`}
			onclick={onClick}
			role="button"
			tabindex="0"
		>
			<p>
				{@render children?.()}
			</p>
		</svelte:element>
	</div>
</div>

<style>
	.action-shell {
		translate: -50% -50%;
	}

	p {
		user-select: none;
	}

	.action-hover-shell {
		transition: transform 200ms ease;
	}

	.action-hover-shell:not(.disabled-action):hover {
		transform: scale(1.15);
	}

	p {
		position: relative;
		z-index: 1;
		display: flex;
		align-items: center;
		justify-content: center;
		width: calc(100% - (var(--action-circle-gap) * 2));
		height: calc(100% - (var(--action-circle-gap) * 2));
		margin: 0;
		padding: var(--space-8);
		border: var(--action-inner-border-width) solid var(--color-black);
		border-radius: 50%;
		background: var(--action-fill-color);
		color: var(--action-text-color);
		box-sizing: border-box;
	}

	.contextual-button {
		/* Normalize: make anchor behave like a button */
		--action-outer-border-pattern: none;
		--action-inner-border-pattern: none;
		--action-circle-gap: 6px;
		--action-outer-border-width: 0px;
		--action-inner-border-width: 0px;
		--action-outer-color-mix: 60%;
		--action-outer-opacity: 0.7;
		--action-fill-color: var(--action-base-color);
		--action-outer-color: color-mix(
			in srgb,
			var(--action-fill-color) var(--action-outer-color-mix),
			white
		);
		--action-text-color: var(--color-black);
		position: relative;
		display: inline-flex;
		border: var(--action-outer-border-width) solid var(--color-black);
		align-items: center;
		justify-content: center;
		text-decoration: none;
		color: inherit;
		cursor: pointer;
		padding: 0;
		font: inherit;
		font-size: var(--font-size-14);
		box-sizing: border-box;
		text-align: center;
		width: 100px;
		height: 100px;
		background-color: transparent;
		border-radius: 50%; /* Makes them circular */
		transform-origin: center;
		overflow: hidden;
	}

	.contextual-button:disabled {
		filter: saturate(0.2);
	}

	.disabled-action .contextual-button {
		--action-fill-color: color-mix(in srgb, var(--action-base-color) 51%, var(--color-grey));
		--action-outer-color: color-mix(
			in srgb,
			var(--action-fill-color) var(--action-outer-color-mix),
			white
		);
		--action-text-color: var(--color-dark-blue);
	}

	.contextual-button::before {
		position: absolute;
		inset: 0;
		border-radius: inherit;
		background: var(--action-outer-color);
		content: '';
		opacity: var(--action-outer-opacity);
	}

	.contextual-button.outer-border-dashed,
	.contextual-button.outer-border-dotted,
	.contextual-button.outer-border-dash-dot,
	.contextual-button.outer-border-diagonal {
		border-color: transparent;
		background:
			linear-gradient(transparent, transparent) padding-box,
			var(--action-outer-border-pattern) border-box;
	}

	.contextual-button.inner-border-dashed p,
	.contextual-button.inner-border-dotted p,
	.contextual-button.inner-border-dash-dot p,
	.contextual-button.inner-border-diagonal p {
		border-color: transparent;
		background:
			linear-gradient(var(--action-fill-color), var(--action-fill-color)) padding-box,
			var(--action-inner-border-pattern) border-box;
	}

	.contextual-button.outer-border-dashed {
		--action-outer-border-pattern: repeating-linear-gradient(
			to right,
			var(--color-black) 0 8px,
			transparent 8px 12px
		);
	}

	.contextual-button.inner-border-dashed {
		--action-inner-border-pattern: repeating-linear-gradient(
			to right,
			var(--color-black) 0 8px,
			transparent 8px 12px
		);
	}

	.contextual-button.outer-border-dotted {
		--action-outer-border-pattern: radial-gradient(
			circle,
			var(--color-black) 0 2px,
			transparent 2px 6px
		);
	}

	.contextual-button.inner-border-dotted {
		--action-inner-border-pattern: radial-gradient(
			circle,
			var(--color-black) 0 2px,
			transparent 2px 6px
		);
	}

	.contextual-button.outer-border-dash-dot {
		--action-outer-border-pattern: repeating-linear-gradient(
			to right,
			var(--color-black) 0 8px,
			transparent 8px 12px,
			var(--color-black) 12px 16px,
			transparent 16px 20px
		);
	}

	.contextual-button.inner-border-dash-dot {
		--action-inner-border-pattern: repeating-linear-gradient(
			to right,
			var(--color-black) 0 8px,
			transparent 8px 12px,
			var(--color-black) 12px 16px,
			transparent 16px 20px
		);
	}

	.contextual-button.outer-border-diagonal {
		--action-outer-border-pattern: repeating-linear-gradient(
			45deg,
			var(--color-black) 0 5px,
			transparent 5px 10px
		);
	}

	.contextual-button.inner-border-diagonal {
		--action-inner-border-pattern: repeating-linear-gradient(
			45deg,
			var(--color-black) 0 5px,
			transparent 5px 10px
		);
	}
</style>
