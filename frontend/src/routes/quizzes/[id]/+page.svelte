<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { getQuiz, updateQuiz, getQuizStats, getAllFolders } from '$lib/api';
	import type { Quiz, QuizStat, Question, Folder } from '$lib/types';
	import { t, tr } from '$lib/i18n';

	let quiz: Quiz | null = null;
	let stats: QuizStat[] = [];
	let allFolders: Folder[] = [];
	let loading = true;
	let error = '';
	let saveError = '';
	let saveSuccess = false;
	let editName = '';

	let newQuestion: Partial<Question> & { answersRaw: { text: string; isCorrect: boolean }[] } = {
		text: '',
		type: 'text',
		answerType: 'text',
		answersRaw: [
			{ text: '', isCorrect: true },
			{ text: '', isCorrect: false }
		]
	};
	let addQError = '';

	$: quizId = parseInt($page.params.id ?? '0');

	onMount(async () => {
		await load();
	});

	async function load() {
		loading = true;
		error = '';
		try {
			[quiz, stats, allFolders] = await Promise.all([
				getQuiz(quizId),
				getQuizStats(quizId).catch(() => []),
				getAllFolders().catch(() => [])
			]);
			editName = quiz.name;
		} catch (e: unknown) {
			error = e instanceof Error ? e.message : tr('quizEdit.errors.load');
		} finally {
			loading = false;
		}
	}

	async function saveName() {
		if (!quiz) return;
		saveError = '';
		saveSuccess = false;
		try {
			const updated = await updateQuiz(quizId, { ...quiz, name: editName });
			quiz = { ...quiz, name: updated.name };
			saveSuccess = true;
			setTimeout(() => (saveSuccess = false), 2000);
		} catch (e: unknown) {
			saveError = e instanceof Error ? e.message : tr('quizEdit.errors.save');
		}
	}

	async function saveConfig(key: string, value: string, type = 'string') {
		if (!quiz) return;
		saveError = '';
		const existing = quiz.configs || [];
		const configs = existing.some(c => c.key === key)
			? existing.map(c => c.key === key ? { ...c, value } : c)
			: [...existing, { key, value, type }];
		try {
			await updateQuiz(quizId, { ...quiz, configs });
			quiz = { ...quiz, configs };
		} catch (e: unknown) {
			saveError = e instanceof Error ? e.message : tr('quizEdit.errors.saveConfig');
		}
	}

	function getConfigValue(key: string, defaultVal: string): string {
		const c = quiz?.configs?.find(c => c.key === key);
		return c ? c.value : defaultVal;
	}

	function durationMs(stat: QuizStat): number {
		if (!stat.startedAt || !stat.finishedAt) return 0;
		return new Date(stat.finishedAt).getTime() - new Date(stat.startedAt).getTime();
	}

	function formatMs(ms: number): string {
		const s = Math.round(ms / 1000);
		if (s < 60) return `${s}s`;
		return `${Math.floor(s / 60)}m ${s % 60}s`;
	}

	function formatDuration(stat: QuizStat): string {
		const ms = durationMs(stat);
		return ms > 0 ? formatMs(ms) : '—';
	}

	$: totalAttempts = stats.length;
	$: totalMs = stats.reduce((sum, s) => sum + durationMs(s), 0);
	$: totalCorrect = stats.reduce((sum, s) => sum + (s.correctAnswers ?? 0), 0);
	$: totalAnswered = stats.reduce((sum, s) => sum + (s.correctAnswers ?? 0) + (s.incorrectAnswers ?? 0), 0);
	$: successRate = totalAnswered > 0 ? Math.round((totalCorrect / totalAnswered) * 100) : null;
	$: recentStats = stats.slice(0, 5);

	function formatDate(str?: string): string {
		if (!str) return '—';
		return new Date(str).toLocaleString();
	}

	function addAnswerRow() {
		newQuestion.answersRaw = [...newQuestion.answersRaw, { text: '', isCorrect: false }];
	}

	function removeAnswerRow(i: number) {
		newQuestion.answersRaw = newQuestion.answersRaw.filter((_, idx) => idx !== i);
	}

	function handleCountChange(e: Event) {
		saveConfig('incorrect_answers_count', (e.target as HTMLInputElement).value, 'int');
	}

	function handleReaddChange(e: Event) {
		saveConfig('readd_wrong_answer', (e.target as HTMLInputElement).checked ? 'true' : 'false', 'bool');
	}

	function handleVariantRegexChange(e: Event) {
		saveConfig('variant_regex', (e.target as HTMLInputElement).value, 'string');
	}

	function handleQuestionCountChange(e: Event) {
		saveConfig('question_count', (e.target as HTMLInputElement).value, 'int');
	}

	// Effective folder list: use quiz.folders if populated, fall back to legacy quiz.folder
	$: effectiveFolders = (quiz?.folders && quiz.folders.length > 0)
		? quiz.folders
		: (quiz?.folder ? [quiz.folder] : []);

	$: availableFolders = allFolders.filter(f => !effectiveFolders.some(ef => ef.id === f.id));

	async function addFolder(folderId: number) {
		if (!quiz || !folderId) return;
		const folder = allFolders.find(f => f.id === folderId);
		if (!folder) return;
		const newFolders = [...effectiveFolders, folder];
		try {
			quiz = await updateQuiz(quizId, { ...quiz, folders: newFolders });
		} catch (e: unknown) {
			saveError = e instanceof Error ? e.message : tr('quizEdit.errors.saveConfig');
		}
	}

	async function removeFolder(folderId: number) {
		if (!quiz) return;
		const newFolders = effectiveFolders.filter(f => f.id !== folderId);
		try {
			quiz = await updateQuiz(quizId, { ...quiz, folders: newFolders });
		} catch (e: unknown) {
			saveError = e instanceof Error ? e.message : tr('quizEdit.errors.saveConfig');
		}
	}

async function addQuestion() {
		if (!quiz) return;
		addQError = '';
		if (!newQuestion.text?.trim()) {
			addQError = tr('quizEdit.errors.questionTextRequired');
			return;
		}
		const answers = newQuestion.answersRaw
			.filter(a => a.text.trim())
			.map(a => ({ text: a.text.trim(), isCorrect: a.isCorrect }));
		if (newQuestion.answerType !== 'free' && answers.length < 2) {
			addQError = tr('quizEdit.errors.atLeastTwoAnswers');
			return;
		}

		const q: Question = {
			text: newQuestion.text.trim(),
			type: newQuestion.type as Question['type'],
			answerType: newQuestion.answerType as Question['answerType'],
			answers
		};

		const updatedQuestions = [...(quiz.questions || []), q];
		try {
			const updated = await updateQuiz(quizId, { ...quiz, questions: updatedQuestions });
			quiz = updated;
			newQuestion = {
				text: '',
				type: 'text',
				answerType: 'text',
				answersRaw: [
					{ text: '', isCorrect: true },
					{ text: '', isCorrect: false }
				]
			};
		} catch (e: unknown) {
			addQError = e instanceof Error ? e.message : tr('quizEdit.errors.addQuestion');
		}
	}
</script>

{#if loading}
	<div class="loading">{$t('quizEdit.loading')}</div>
{:else if error}
	<div class="error">{error}</div>
{:else if quiz}
	<div class="page-header">
		<div class="inline-edit">
			<input
				type="text"
				bind:value={editName}
				on:blur={saveName}
				on:keydown={e => e.key === 'Enter' && saveName()}
				aria-label="Quiz name"
			/>
		</div>
		<div style="display:flex;gap:.5rem;align-items:center;flex-wrap:wrap;">
			<span class="badge badge-{quiz.type}">{quiz.type}</span>
			<button class="btn btn-primary" on:click={() => goto(`/quizzes/${quizId}/take`)}>
				{$t('quizEdit.takeQuiz')}
			</button>
		</div>
	</div>

	{#if saveError}
		<div class="error">{saveError}</div>
	{/if}
	{#if saveSuccess}
		<div class="success">{$t('quizEdit.saved')}</div>
	{/if}

	{#if quiz.type === 'cross'}
		<div class="card" style="margin-bottom:1.5rem;">
			<div class="section-title" style="margin-bottom:1rem;">{$t('quizEdit.crossSettings')}</div>

			<div class="config-item" style="margin-bottom:1rem;">
				<div class="config-key" style="margin-bottom:.5rem;">{$t('quizEdit.foldersLabel')}</div>
				{#if effectiveFolders.length === 0}
					<p style="color:var(--text-muted);font-size:.875rem;margin-bottom:.5rem;">{$t('quizEdit.noFoldersSelected')}</p>
				{:else}
					<div style="display:flex;flex-wrap:wrap;gap:.375rem;margin-bottom:.5rem;">
						{#each effectiveFolders as folder}
							<span style="display:inline-flex;align-items:center;gap:.375rem;background:var(--surface-alt);border:1px solid var(--border);border-radius:var(--radius);padding:.2rem .5rem;font-size:.875rem;">
								{folder.name}
								<button type="button" style="background:none;border:none;cursor:pointer;color:var(--text-muted);padding:0;line-height:1;font-size:.875rem;" on:click={() => removeFolder(folder.id)} title={$t('quizEdit.removeAnswer')}>✕</button>
							</span>
						{/each}
					</div>
				{/if}
				{#if availableFolders.length > 0}
					<div style="display:flex;flex-direction:column;gap:.25rem;max-height:160px;overflow-y:auto;border:1px solid var(--border);border-radius:var(--radius);padding:.375rem .5rem;">
						{#each availableFolders as folder}
							<label class="radio-option" style="cursor:pointer;">
								<input type="checkbox" on:change={() => addFolder(folder.id)} />
								{folder.name}
							</label>
						{/each}
					</div>
				{/if}
			</div>

			<div class="config-grid">
				<div class="config-item">
					<div class="config-key">{$t('quizEdit.incorrectAnswersCount')}</div>
					<input
						type="number"
						min="1"
						max="10"
						value={getConfigValue('incorrect_answers_count', '3')}
						on:change={handleCountChange}
						style="width:80px;padding:.25rem .5rem;border:1px solid var(--border);border-radius:var(--radius);font-family:inherit;"
					/>
				</div>
				<div class="config-item">
					<div class="config-key">{$t('quizEdit.readdWrongAnswer')}</div>
					<label class="radio-option" style="margin-top:.25rem;">
						<input
							type="checkbox"
							checked={getConfigValue('readd_wrong_answer', 'true') === 'true'}
							on:change={handleReaddChange}
						/>
						{$t('quizEdit.enabled')}
					</label>
				</div>
				<div class="config-item">
					<div class="config-key">{$t('quizEdit.questionCount')}</div>
					<input
						type="number"
						min="0"
						value={getConfigValue('question_count', '0')}
						on:change={handleQuestionCountChange}
						style="width:80px;padding:.25rem .5rem;border:1px solid var(--border);border-radius:var(--radius);font-family:inherit;"
					/>
					<div style="font-size:.8125rem;color:var(--text-muted);margin-top:.25rem;">{$t('quizEdit.questionCountHint')}</div>
				</div>
				<div class="config-item" style="grid-column:1/-1;">
					<div class="config-key">{$t('quizEdit.variantRegex')}</div>
					<input
						type="text"
						value={getConfigValue('variant_regex', '')}
						on:change={handleVariantRegexChange}
						placeholder="\([0-9]*\)"
						style="width:240px;padding:.25rem .5rem;border:1px solid var(--border);border-radius:var(--radius);font-family:monospace;"
					/>
					<div style="font-size:.8125rem;color:var(--text-muted);margin-top:.25rem;">{$t('quizEdit.variantRegexHint')}</div>
				</div>
			</div>
		</div>
	{/if}

	{#if quiz.type === 'standard'}
		<div class="card" style="margin-bottom:1.5rem;">
			<div class="section-title" style="margin-bottom:1rem;">
				{$t('quizEdit.questionsCount', { count: quiz.questions?.length ?? 0 })}
			</div>

			{#if !quiz.questions || quiz.questions.length === 0}
				<p style="color:var(--text-muted);font-size:.9375rem;margin-bottom:1rem;">{$t('quizEdit.noQuestions')}</p>
			{:else}
				<div class="question-list" style="margin-bottom:1rem;">
					{#each quiz.questions as q, i}
						<div class="question-item">
							<span class="question-item-num">{i + 1}.</span>
							<div class="question-item-content">
								<div class="question-item-text">{q.text || $t('quizEdit.imageQuestion')}</div>
								<div class="question-item-meta">
									{$t('quizEdit.questionMeta', { type: q.type, answerType: q.answerType, count: q.answers?.length ?? 0 })}
								</div>
							</div>
						</div>
					{/each}
				</div>
			{/if}

			<hr class="divider" />
			<div class="section-title" style="margin-bottom:.75rem;">{$t('quizEdit.addQuestion')}</div>

			{#if addQError}
				<div class="error">{addQError}</div>
			{/if}

			<div class="add-question-form">
				<div class="form-group">
					<label for="q-text">{$t('quizEdit.questionText')}</label>
					<input id="q-text" type="text" bind:value={newQuestion.text} placeholder={$t('quizEdit.questionTextPlaceholder')} />
				</div>

				<div style="display:flex;gap:1rem;flex-wrap:wrap;">
					<div class="form-group" style="flex:1;min-width:160px;">
						<label for="q-type">{$t('quizEdit.questionType')}</label>
						<select id="q-type" bind:value={newQuestion.type}>
							<option value="text">{$t('quizEdit.typeText')}</option>
							<option value="image">{$t('quizEdit.typeImage')}</option>
							<option value="gaps">{$t('quizEdit.typeGaps')}</option>
						</select>
					</div>
					<div class="form-group" style="flex:1;min-width:160px;">
						<label for="q-atype">{$t('quizEdit.answerType')}</label>
						<select id="q-atype" bind:value={newQuestion.answerType}>
							<option value="text">{$t('quizEdit.textChoices')}</option>
							<option value="image">{$t('quizEdit.imageChoices')}</option>
							<option value="free">{$t('quizEdit.freeText')}</option>
						</select>
					</div>
				</div>

				{#if newQuestion.answerType !== 'free'}
					<div class="form-group">
						<span style="font-size:.875rem;font-weight:500;color:var(--text);">{$t('quizEdit.answers')} <span style="color:var(--text-muted);font-weight:400;">{$t('quizEdit.checkCorrect')}</span></span>
						<div class="answers-editor">
							{#each newQuestion.answersRaw as ans, i}
								<div class="answer-row">
									<input
										type="checkbox"
										bind:checked={ans.isCorrect}
										title={$t('quizEdit.markAsCorrect')}
									/>
									<input type="text" bind:value={ans.text} placeholder={$t('quizEdit.answerPlaceholder', { n: i + 1 })} />
									{#if newQuestion.answersRaw.length > 2}
										<button
											type="button"
											class="btn btn-ghost btn-sm"
											on:click={() => removeAnswerRow(i)}
											title={$t('quizEdit.removeAnswer')}
										>✕</button>
									{/if}
								</div>
							{/each}
						</div>
						<button type="button" class="btn btn-secondary btn-sm" on:click={addAnswerRow}>
							{$t('quizEdit.addAnswer')}
						</button>
					</div>
				{/if}

				<button class="btn btn-primary" on:click={addQuestion}>{$t('quizEdit.addQuestion')}</button>
			</div>
		</div>
	{/if}

	<div class="card">
		<div class="section-title" style="margin-bottom:1rem;">{$t('quizEdit.attemptsCount', { count: totalAttempts })}</div>

		{#if stats.length === 0}
			<p style="color:var(--text-muted);font-size:.9375rem;">{$t('quizEdit.noAttempts')}</p>
		{:else}
			<div style="display:flex;gap:2rem;margin-bottom:1.25rem;flex-wrap:wrap;">
				<div>
					<div style="font-size:.75rem;color:var(--text-muted);text-transform:uppercase;letter-spacing:.05em;">{$t('quizEdit.attemptsLabel')}</div>
					<div style="font-size:1.25rem;font-weight:700;">{totalAttempts}</div>
				</div>
				<div>
					<div style="font-size:.75rem;color:var(--text-muted);text-transform:uppercase;letter-spacing:.05em;">{$t('quizEdit.totalTime')}</div>
					<div style="font-size:1.25rem;font-weight:700;">{formatMs(totalMs)}</div>
				</div>
				<div>
					<div style="font-size:.75rem;color:var(--text-muted);text-transform:uppercase;letter-spacing:.05em;">{$t('quizEdit.successRate')}</div>
					<div style="font-size:1.25rem;font-weight:700;">{successRate !== null ? `${successRate}%` : '—'}</div>
				</div>
			</div>

			<div style="font-size:.8125rem;color:var(--text-muted);margin-bottom:.5rem;">
				{$t('quizEdit.lastAttempts', { count: recentStats.length, s: recentStats.length !== 1 ? 's' : '' })}
			</div>
			<div style="overflow-x:auto;">
				<table class="stats-table">
					<thead>
						<tr>
							<th>{$t('quizEdit.started')}</th>
							<th>{$t('quizEdit.duration')}</th>
							<th>{$t('quizEdit.correct')}</th>
							<th>{$t('quizEdit.incorrect')}</th>
						</tr>
					</thead>
					<tbody>
						{#each recentStats as stat}
							<tr>
								<td>{formatDate(stat.startedAt)}</td>
								<td>{formatDuration(stat)}</td>
								<td style="color:var(--success);font-weight:600;">{stat.correctAnswers ?? 0}</td>
								<td style="color:var(--danger);font-weight:600;">{stat.incorrectAnswers ?? 0}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}
	</div>
{/if}
