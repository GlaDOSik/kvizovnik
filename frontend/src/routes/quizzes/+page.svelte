<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { getQuizzes, deleteQuiz } from '$lib/api';
	import ConfirmModal from '$lib/ConfirmModal.svelte';
	import type { Quiz } from '$lib/types';
	import { t, tr } from '$lib/i18n';

	let quizzes: Quiz[] = [];
	let loading = true;
	let error = '';
	let pendingDelete: Quiz | null = null;

	onMount(async () => {
		await load();
	});

	async function load() {
		loading = true;
		error = '';
		try {
			quizzes = await getQuizzes();
		} catch (e: unknown) {
			error = e instanceof Error ? e.message : tr('quizzes.errors.load');
		} finally {
			loading = false;
		}
	}

	async function confirmDelete() {
		if (!pendingDelete?.id) return;
		const quiz = pendingDelete;
		pendingDelete = null;
		try {
			await deleteQuiz(quiz.id!);
			quizzes = quizzes.filter(q => q.id !== quiz.id);
		} catch (e: unknown) {
			error = e instanceof Error ? e.message : tr('quizzes.errors.delete');
		}
	}
</script>

{#if pendingDelete}
	<ConfirmModal
		title={$t('quizzes.deleteTitle')}
		message={$t('confirm.permanentDelete', { name: pendingDelete.name })}
		on:confirm={confirmDelete}
		on:cancel={() => (pendingDelete = null)}
	/>
{/if}

<div class="page-header">
	<h1>{$t('quizzes.title')}</h1>
	<a href="/quizzes/new" class="btn btn-primary">{$t('quizzes.newQuiz')}</a>
</div>

{#if error}
	<div class="error">{error}</div>
{/if}

{#if loading}
	<div class="loading">{$t('quizzes.loading')}</div>
{:else if quizzes.length === 0}
	<div class="empty-state">
		<p>{$t('quizzes.noQuizzes')}</p>
		<a href="/quizzes/new" class="btn btn-primary">{$t('quizzes.createFirst')}</a>
	</div>
{:else}
	<div class="quiz-grid">
		{#each quizzes as quiz}
			<div class="quiz-card">
				<div class="quiz-card-meta">
					<span class="badge badge-{quiz.type}">{quiz.type}</span>
				</div>
				<div class="quiz-card-title">{quiz.name}</div>
				<div class="quiz-card-actions">
					<button class="btn btn-primary btn-sm" on:click={() => goto(`/quizzes/${quiz.id}/take`)}>
						{$t('quizzes.takeQuiz')}
					</button>
					<button class="btn btn-secondary btn-sm" on:click={() => goto(`/quizzes/${quiz.id}`)}>
						{$t('quizzes.edit')}
					</button>
					<button class="btn btn-danger btn-sm" on:click={() => (pendingDelete = quiz)}>
						{$t('quizzes.delete')}
					</button>
				</div>
			</div>
		{/each}
	</div>
{/if}
