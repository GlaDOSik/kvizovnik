<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import { t } from '$lib/i18n';

	export let title = '';
	export let message = '';
	export let confirmLabel = '';

	$: resolvedTitle = title || $t('confirm.defaultTitle');
	$: resolvedConfirmLabel = confirmLabel || $t('confirm.defaultConfirm');

	const dispatch = createEventDispatcher<{ confirm: void; cancel: void }>();

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') dispatch('cancel');
	}
</script>

<svelte:window on:keydown={handleKeydown} />

<div class="modal-backdrop" on:click={() => dispatch('cancel')} role="presentation">
	<div class="modal" role="dialog" aria-modal="true" on:click|stopPropagation>
		<h2 class="modal-title">{resolvedTitle}</h2>
		{#if message}
			<p class="modal-message">{message}</p>
		{/if}
		<div class="modal-actions">
			<button class="btn btn-secondary" on:click={() => dispatch('cancel')}>{$t('confirm.cancel')}</button>
			<button class="btn btn-danger" on:click={() => dispatch('confirm')}>{resolvedConfirmLabel}</button>
		</div>
	</div>
</div>

<style>
	.modal-backdrop {
		position: fixed;
		inset: 0;
		background: rgba(15, 23, 42, 0.4);
		display: flex;
		align-items: center;
		justify-content: center;
		z-index: 200;
		animation: fade-in 0.15s ease;
	}

	.modal {
		background: white;
		border-radius: 12px;
		padding: 1.75rem;
		width: 100%;
		max-width: 380px;
		box-shadow: 0 20px 60px rgba(0, 0, 0, 0.18);
		animation: slide-up 0.15s ease;
	}

	.modal-title {
		font-size: 1.0625rem;
		font-weight: 600;
		color: #1e293b;
		margin: 0 0 0.5rem;
	}

	.modal-message {
		font-size: 0.9375rem;
		color: #64748b;
		margin: 0 0 1.5rem;
		line-height: 1.5;
	}

	.modal-actions {
		display: flex;
		justify-content: flex-end;
		gap: 0.625rem;
	}

	@keyframes fade-in {
		from { opacity: 0; }
		to   { opacity: 1; }
	}

	@keyframes slide-up {
		from { opacity: 0; transform: translateY(8px); }
		to   { opacity: 1; transform: translateY(0); }
	}
</style>
