<svg
	class="settings-icon"
	viewBox="0 0 24 24"
	fill="none"
	xmlns="http://www.w3.org/2000/svg"
	aria-hidden="true"
>
	<g class="slider-row">
		<line x1="4" y1="4.5" x2="20" y2="4.5" />
		<circle class="slider-knob knob-1" cx="12.5" cy="4.5" r="2.5" />
	</g>
	<g class="slider-row">
		<line x1="4" y1="12" x2="20" y2="12" />
		<circle class="slider-knob knob-2" cx="15.5" cy="12" r="2.5" />
	</g>
	<g class="slider-row">
		<line x1="4" y1="19.5" x2="20" y2="19.5" />
		<circle class="slider-knob knob-3" cx="13.5" cy="19.5" r="2.5" />
	</g>
</svg>

<style>
	.settings-icon {
		width: 100%;
		height: 100%;
		padding: var(--space-4);
		--settings-icon-line-color: var(--color-dark-blue);
		--settings-icon-circle-color: var(--color-dark-blue);
		--settings-icon-circle-fill-1: var(--color-yellow);
		--settings-icon-circle-fill-2: var(--color-action-2);
		--settings-icon-circle-fill-3: var(--color-action-5);
		--settings-icon-animation-distance: 5.1px;
		--settings-icon-animation-duration: 930ms;
		--settings-icon-stroke-width: 1.05px;
	}

	.slider-row line {
		stroke: var(--settings-icon-line-color);
		stroke-width: var(--settings-icon-stroke-width);
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	.slider-knob {
		stroke: var(--settings-icon-circle-color);
		stroke-width: var(--settings-icon-stroke-width);
		transform-box: fill-box;
		transform-origin: center;
		animation-duration: var(--settings-icon-animation-duration);
		animation-timing-function: ease-in-out;
		animation-iteration-count: infinite;
		animation-play-state: paused;
	}

	.knob-1,
	.knob-3 {
		animation-name: knob-slide-left;
	}

	.knob-1 {
		fill: var(--settings-icon-circle-fill-1);
	}

	.knob-2 {
		fill: var(--settings-icon-circle-fill-2);
		animation-name: knob-slide-right;
	}

	.knob-3 {
		fill: var(--settings-icon-circle-fill-3);
	}

	@keyframes knob-slide-left {
		0%,
		100% {
			transform: translateX(0);
		}

		50% {
			transform: translateX(calc(var(--settings-icon-animation-distance) * -1));
		}
	}

	@keyframes knob-slide-right {
		0%,
		100% {
			transform: translateX(0);
		}

		50% {
			transform: translateX(var(--settings-icon-animation-distance));
		}
	}

	:global(button.settings:hover .slider-knob) {
		animation-play-state: running;
	}
</style>
