<script lang="ts">
	type SpacerSize = '0' | '4' | '8' | '12' | '16' | '24' | '32' | '48' | '64';
	type SpacerAxis = 'vertical' | 'horizontal' | 'both';

	interface Props {
		size?: SpacerSize;
		axis?: SpacerAxis;
	}

	let { size = '16', axis = 'vertical' }: Props = $props();

	let spacerSize = $derived(`var(--space-${size})`);
	let spacerWidth = $derived(axis === 'vertical' ? '1px' : spacerSize);
	let spacerHeight = $derived(axis === 'horizontal' ? '1px' : spacerSize);
</script>

<span
	class="spacer"
	aria-hidden="true"
	style={`--spacer-width: ${spacerWidth}; --spacer-height: ${spacerHeight};`}
></span>

<style>
	.spacer {
		display: block;
		width: var(--spacer-width);
		height: var(--spacer-height);
		flex: 0 0 auto;
		pointer-events: none;
	}
</style>
