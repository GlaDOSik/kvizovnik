<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { createQuiz, getAllFolders } from '$lib/api';
	import type { Folder } from '$lib/types';
	import { t, tr } from '$lib/i18n';

	let name = '';
	let type: 'standard' | 'cross' = 'standard';
	let selectedFolderIDs: number[] = [];
	let folders: Folder[] = [];
	let loading = false;
	let error = '';

	onMount(async () => {
		try {
			folders = await getAllFolders();
		} catch {
			// non-fatal
		}
	});

	function toggleFolder(id: number) {
		if (selectedFolderIDs.includes(id)) {
			selectedFolderIDs = selectedFolderIDs.filter(fid => fid !== id);
		} else {
			selectedFolderIDs = [...selectedFolderIDs, id];
		}
	}

	async function handleSubmit() {
		if (!name.trim()) {
			error = tr('quizNew.errors.nameRequired');
			return;
		}
		loading = true;
		error = '';
		try {
			const payload: Record<string, unknown> = { name: name.trim(), type };
			if (type === 'cross' && selectedFolderIDs.length > 0) {
				payload.folders = selectedFolderIDs.map(id => ({ id }));
			}
			const quiz = await createQuiz(payload);
			goto(`/quizzes/${quiz.id}`);
		} catch (e: unknown) {
			error = e instanceof Error ? e.message : tr('quizNew.errors.create');
		} finally {
			loading = false;
		}
	}
</script>

<div class="page-header">
	<h1>{$t('quizNew.title')}</h1>
	<a href="/quizzes" class="btn btn-secondary">{$t('quizNew.cancel')}</a>
</div>

{#if error}
	<div class="error">{error}</div>
{/if}

<div class="card" style="max-width: 480px;">
	<form on:submit|preventDefault={handleSubmit}>
		<div class="form-group">
			<label for="name">{$t('quizNew.quizName')}</label>
			<input id="name" type="text" bind:value={name} placeholder={$t('quizNew.quizNamePlaceholder')} required />
		</div>

		<div class="form-group">
			<span class="form-group" style="font-size:.875rem;font-weight:500;color:var(--text);">{$t('quizNew.quizType')}</span>
			<div class="radio-group">
				<label class="radio-option">
					<input type="radio" bind:group={type} value="standard" />
					{$t('quizNew.standard')}
				</label>
				<label class="radio-option">
					<input type="radio" bind:group={type} value="cross" />
					{$t('quizNew.cross')}
				</label>
			</div>
		</div>

		{#if type === 'cross'}
			<div class="form-group">
				<label>{$t('quizNew.mediaFolder')}</label>
				{#if folders.length === 0}
					<p style="color:var(--text-muted);font-size:.875rem;">{$t('quizNew.noFoldersAvailable')}</p>
				{:else}
					<div style="display:flex;flex-direction:column;gap:.25rem;max-height:200px;overflow-y:auto;border:1px solid var(--border);border-radius:var(--radius);padding:.5rem;">
						{#each folders as folder}
							<label class="radio-option" style="cursor:pointer;">
								<input
									type="checkbox"
									checked={selectedFolderIDs.includes(folder.id)}
									on:change={() => toggleFolder(folder.id)}
								/>
								{folder.name}
							</label>
						{/each}
					</div>
				{/if}
			</div>
		{/if}

		<button type="submit" class="btn btn-primary" disabled={loading}>
			{loading ? $t('quizNew.creating') : $t('quizNew.createQuiz')}
		</button>
	</form>
</div>
