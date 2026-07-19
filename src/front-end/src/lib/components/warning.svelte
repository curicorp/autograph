<script lang="ts">
	interface Props {
		isOpen: boolean;
		onClose?: () => void;
		title?: string;
	}

	let { isOpen, onClose, title = 'Warning' }: Props = $props();

	function close() {
		onClose?.();
	}
</script>

{#if isOpen}
	<div class="backdrop" role="presentation" onclick={close}>
		<div
			class="dialog"
			role="alertdialog"
			aria-modal="true"
			aria-labelledby="warning-title"
			onclick={(event) => event.stopPropagation()}
		>
			<h2 id="warning-title">{title}</h2>
			<div class="content">
				<slot />
			</div>
			<div class="actions">
				<button type="button" onclick={close}>OK</button>
			</div>
		</div>
	</div>
{/if}

<style>
	.backdrop {
		position: fixed;
		inset: 0;
		display: grid;
		place-items: center;
		padding: 24px;
		background: rgb(0 0 0 / 45%);
		z-index: 1100;
	}

	.dialog {
		width: min(420px, 100%);
		padding: 24px;
		background: white;
		border: 1px solid #d0d7de;
		border-radius: 12px;
		box-shadow: 0 16px 40px rgb(0 0 0 / 18%);
	}

	h2 {
		margin: 0 0 12px;
		font-size: 1.1rem;
	}

	.content {
		margin-bottom: 20px;
		line-height: 1.5;
	}

	.actions {
		display: flex;
		justify-content: flex-end;
	}

	button {
		padding: 8px 16px;
		border: 1px solid #1f2328;
		border-radius: 8px;
		background: #1f2328;
		color: white;
		cursor: pointer;
	}

	button:hover {
		background: #2f353d;
	}
</style>
