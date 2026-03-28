<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { getQuiz, getFolderMedia, saveQuizStat } from '$lib/api';
	import type { Quiz, Question, Answer, Media } from '$lib/types';
	import { t, tr } from '$lib/i18n';

	type State = 'loading' | 'ready' | 'question' | 'feedback' | 'finished';

	let state: State = 'loading';
	let error = '';
	let quiz: Quiz | null = null;

	// Standard quiz
	let questions: Question[] = [];
	let currentIndex = 0;
	let currentQuestion: Question | null = null;
	let shuffledAnswers: Answer[] = [];
	let selectedAnswer: Answer | null = null;
	let freeInput = '';
	let gapInputs: string[] = [];
	let isCorrect = false;
	let correctCount = 0;
	let wrongCount = 0;

	// Cross quiz
	let mediaQueue: Media[] = [];
	let currentMedia: Media | null = null;
	let crossChoices: string[] = [];
	let selectedChoice = '';
	let allMedia: Media[] = [];
	let incorrectAnswersCount = 3;
	let readdWrongAnswer = true;
	let variantRegex = '';
	let questionCount = 0;
	let crossTotal = 0;
	let startedAt: Date | null = null;

	$: quizId = parseInt($page.params.id ?? '0');
	$: total = quiz?.type === 'cross' ? crossTotal : questions.length;
	$: progress = total > 0 ? ((currentIndex) / total) * 100 : 0;

	onMount(async () => {
		await load();
	});

	async function load() {
		state = 'loading';
		error = '';
		try {
			quiz = await getQuiz(quizId);
			if (quiz.type === 'standard') {
				await initStandard();
			} else {
				await initCross();
			}
			state = 'ready';
		} catch (e: unknown) {
			error = e instanceof Error ? e.message : tr('quizTake.errors.load');
			state = 'loading';
		}
	}

	function shuffle<T>(arr: T[]): T[] {
		const a = [...arr];
		for (let i = a.length - 1; i > 0; i--) {
			const j = Math.floor(Math.random() * (i + 1));
			[a[i], a[j]] = [a[j], a[i]];
		}
		return a;
	}

	async function initStandard() {
		if (!quiz?.questions) {
			questions = [];
			return;
		}
		questions = shuffle(quiz.questions);
		currentIndex = 0;
		correctCount = 0;
		wrongCount = 0;
	}

	async function initCross() {
		if (!quiz) return;
		const cfgCount = quiz.configs?.find(c => c.key === 'incorrect_answers_count');
		const cfgReadd = quiz.configs?.find(c => c.key === 'readd_wrong_answer');
		const cfgVariant = quiz.configs?.find(c => c.key === 'variant_regex');
		const cfgQCount = quiz.configs?.find(c => c.key === 'question_count');
		incorrectAnswersCount = cfgCount ? parseInt(cfgCount.value) || 3 : 3;
		readdWrongAnswer = cfgReadd ? cfgReadd.value === 'true' : true;
		variantRegex = cfgVariant?.value ?? '';
		questionCount = cfgQCount ? parseInt(cfgQCount.value) || 0 : 0;

		// Collect folder IDs: use many-to-many Folders first, fall back to legacy FolderID
		const folderIDs: number[] = quiz.folders && quiz.folders.length > 0
			? quiz.folders.map(f => f.id)
			: quiz.folderID ? [quiz.folderID] : [];

		if (folderIDs.length === 0) {
			error = tr('quizTake.errors.noFolder');
			throw new Error(error);
		}

		const mediaArrays = await Promise.all(folderIDs.map(id => getFolderMedia(id)));
		allMedia = mediaArrays.flat();

		if (allMedia.length === 0) {
			error = tr('quizTake.errors.noMedia');
			throw new Error(error);
		}
		mediaQueue = buildQueue();
		crossTotal = mediaQueue.length;
		currentIndex = 0;
		correctCount = 0;
		wrongCount = 0;
	}

	function buildQueue(): Media[] {
		let selected = pickOnePerVariantGroup(allMedia);
		if (questionCount > 0 && questionCount < selected.length) {
			selected = shuffle(selected).slice(0, questionCount);
		}
		return shuffle(selected);
	}

	function nameWithoutExt(name: string): string {
		return name.replace(/\.[^.]+$/, '');
	}

	// Returns the answer label for a media item: filename without extension, with variant
	// specifier stripped when a variantRegex is configured.
	function getAnswerLabel(name: string): string {
		const base = nameWithoutExt(name);
		if (!variantRegex) return base;
		try {
			return base.replace(new RegExp(variantRegex), '').trim();
		} catch {
			return base;
		}
	}

	// Groups all media by their answer label and picks one representative per group.
	function pickOnePerVariantGroup(media: Media[]): Media[] {
		if (!variantRegex) return media;
		const groups = new Map<string, Media[]>();
		for (const m of media) {
			const label = getAnswerLabel(m.name);
			if (!groups.has(label)) groups.set(label, []);
			groups.get(label)!.push(m);
		}
		return Array.from(groups.values()).map(g => g[Math.floor(Math.random() * g.length)]);
	}

	function buildCrossChoices(media: Media): string[] {
		const correct = getAnswerLabel(media.name);
		// Collect unique labels from all media, excluding the correct one
		const otherLabels = [...new Set(allMedia.map(m => getAnswerLabel(m.name)))].filter(l => l !== correct);
		const pool = shuffle(otherLabels).slice(0, incorrectAnswersCount);
		return shuffle([correct, ...pool]);
	}

	function startQuiz() {
		startedAt = new Date();
		if (quiz?.type === 'standard') {
			if (questions.length === 0) return;
			loadQuestion(0);
		} else {
			if (mediaQueue.length === 0) return;
			loadCrossItem(0);
		}
	}

	function loadQuestion(idx: number) {
		const q = questions[idx];
		currentQuestion = q;
		freeInput = '';
		selectedAnswer = null;

		if (q.answerType === 'text' || q.answerType === 'image') {
			shuffledAnswers = shuffle(q.answers || []);
		} else if (q.type === 'gaps') {
			gapInputs = (q.gaps || []).map(() => '');
		}

		state = 'question';
	}

	function loadCrossItem(idx: number) {
		const m = mediaQueue[idx];
		currentMedia = m;
		crossChoices = buildCrossChoices(m);
		selectedChoice = '';
		state = 'question';
	}

	function selectAnswer(answer: Answer) {
		if (state !== 'question') return;
		selectedAnswer = answer;
		isCorrect = answer.isCorrect;
		if (isCorrect) correctCount++; else wrongCount++;
		state = 'feedback';
	}

	function submitFreeAnswer() {
		if (state !== 'question' || !currentQuestion) return;
		const correct = (currentQuestion.answers || []).find(a => a.isCorrect);
		const userInput = freeInput.trim().toLowerCase();
		const correctText = correct?.text?.trim().toLowerCase() ?? '';
		isCorrect = userInput === correctText;
		if (isCorrect) correctCount++; else wrongCount++;
		state = 'feedback';
	}

	function submitGapAnswers() {
		if (state !== 'question' || !currentQuestion) return;
		const gaps = currentQuestion.gaps || [];
		let allOk = true;
		for (let i = 0; i < gaps.length; i++) {
			const gap = gaps[i];
			if (gap.isFreeText) {
				const correct = (gap.choices || []).find(c => c.isCorrect);
				if (gapInputs[i]?.trim().toLowerCase() !== correct?.text.toLowerCase()) {
					allOk = false;
					break;
				}
			} else {
				const correct = (gap.choices || []).find(c => c.isCorrect);
				if (gapInputs[i] !== correct?.text) {
					allOk = false;
					break;
				}
			}
		}
		isCorrect = allOk;
		if (isCorrect) correctCount++; else wrongCount++;
		state = 'feedback';
	}

	function selectCrossChoice(choice: string) {
		if (state !== 'question' || !currentMedia) return;
		selectedChoice = choice;
		const correct = getAnswerLabel(currentMedia.name);
		isCorrect = choice === correct;
		if (isCorrect) {
			correctCount++;
		} else {
			wrongCount++;
			if (readdWrongAnswer) {
				const remaining = mediaQueue.slice(currentIndex + 1);
				const insertAt = Math.floor(Math.random() * (remaining.length + 1));
				remaining.splice(insertAt, 0, currentMedia);
				mediaQueue = [...mediaQueue.slice(0, currentIndex + 1), ...remaining];
			}
		}
		state = 'feedback';
	}

	function next() {
		if (quiz?.type === 'standard') {
			const nextIdx = currentIndex + 1;
			if (nextIdx >= questions.length) {
				finishQuiz();
			} else {
				currentIndex = nextIdx;
				loadQuestion(nextIdx);
			}
		} else {
			const nextIdx = currentIndex + 1;
			if (nextIdx >= mediaQueue.length) {
				finishQuiz();
			} else {
				currentIndex = nextIdx;
				loadCrossItem(nextIdx);
			}
		}
	}

	function finishQuiz() {
		state = 'finished';
		if (startedAt) {
			saveQuizStat(quizId, {
				startedAt: startedAt.toISOString(),
				finishedAt: new Date().toISOString(),
				correctAnswers: correctCount,
				incorrectAnswers: wrongCount
			}).catch(() => {/* non-fatal */});
		}
	}

	function playAgain() {
		if (quiz?.type === 'standard') {
			questions = shuffle(quiz.questions || []);
			currentIndex = 0;
			correctCount = 0;
			wrongCount = 0;
			loadQuestion(0);
		} else {
			mediaQueue = buildQueue();
			crossTotal = mediaQueue.length;
			currentIndex = 0;
			correctCount = 0;
			wrongCount = 0;
			loadCrossItem(0);
		}
	}

	$: scorePercent = (correctCount + wrongCount) > 0
		? Math.round((correctCount / (correctCount + wrongCount)) * 100)
		: 0;

	function getGapSegments(text: string): string[] {
		return text.split(/___+/);
	}
</script>

{#if state === 'loading' && !error}
	<div class="loading">{$t('quizTake.loading')}</div>
{:else if error}
	<div class="error">{error}</div>
	<div style="margin-top:1rem;">
		<button class="btn btn-secondary" on:click={() => goto(`/quizzes/${quizId}`)}>{$t('quizTake.backToQuiz')}</button>
	</div>
{:else if state === 'ready'}
	<div class="score-screen">
		<h1 style="font-size:1.5rem;font-weight:700;margin-bottom:.5rem;">{quiz?.name}</h1>
		<p style="color:var(--text-muted);margin-bottom:2rem;">
			{#if quiz?.type === 'standard'}
				{$t('quizTake.questions', { count: questions.length, s: questions.length !== 1 ? 's' : '' })}
			{:else}
				{$t('quizTake.images', { count: mediaQueue.length, s: mediaQueue.length !== 1 ? 's' : '' })}
			{/if}
		</p>
		<button class="btn btn-primary" style="font-size:1.0625rem;padding:.625rem 1.5rem;" on:click={startQuiz}>
			{$t('quizTake.startQuiz')}
		</button>
	</div>

{:else if state === 'question' || state === 'feedback'}
	{@const isWide = (quiz?.type === 'cross' && !!currentMedia) || (currentQuestion?.type === 'image' && !!currentQuestion?.media)}
	<div class="question-wrapper" class:question-wrapper--wide={isWide}>
		<div class="progress-bar-container">
			<div class="progress-bar-fill" style="width:{progress}%"></div>
		</div>
		<div class="question-counter">
			{$t('quizTake.questionProgress', { current: currentIndex + 1, total })}
		</div>

		<div class="question-card" class:question-card--wide={isWide}>
			{#if quiz?.type === 'cross' && currentMedia}
				<div class="image-split-layout">
					<div class="image-pane">
						<img
							class="question-image"
							src={currentMedia.path}
							alt={currentMedia.name}
						/>
					</div>
					<div class="answer-pane">
						<p style="font-size:1rem;font-weight:500;color:var(--text-muted);margin-bottom:1rem;">
							{$t('quizTake.crossPrompt')}
						</p>
						<div class="choices-list choices-two-col">
							{#each crossChoices as choice}
								{@const isSelected = selectedChoice === choice}
								{@const isCorrectChoice = choice === getAnswerLabel(currentMedia.name)}
								<button
									class="choice-btn"
									class:correct={state === 'feedback' && isCorrectChoice}
									class:wrong={state === 'feedback' && isSelected && !isCorrectChoice}
									disabled={state === 'feedback'}
									on:click={() => selectCrossChoice(choice)}
								>
									{choice}
								</button>
							{/each}
						</div>
						{#if state === 'feedback'}
							<div class="feedback-banner" class:correct={isCorrect} class:wrong={!isCorrect}>
								{isCorrect ? $t('quizTake.correct') : $t('quizTake.wrong')}
							</div>
							<div style="margin-top:1rem;text-align:right;">
								<button class="btn btn-primary" on:click={next}>
									{currentIndex + 1 >= total ? $t('quizTake.seeResults') : $t('quizTake.next')}
								</button>
							</div>
						{/if}
					</div>
				</div>

			{:else if currentQuestion}
				{#if currentQuestion.type === 'image' && currentQuestion.media}
					<!-- Wide layout on large screens: sticky image left, scrollable answers right -->
					<div class="image-split-layout">
						<div class="image-pane">
							<img
								class="question-image"
								src={currentQuestion.media.path}
								alt={currentQuestion.text || 'Question image'}
							/>
						</div>
						<div class="answer-pane">
							{#if currentQuestion.text}
								<div class="question-text">{currentQuestion.text}</div>
							{/if}

							{#if currentQuestion.answerType === 'free'}
								<div class="free-answer-form">
									<input
										type="text"
										bind:value={freeInput}
										placeholder={$t('quizTake.typeAnswer')}
										disabled={state === 'feedback'}
										on:keydown={e => e.key === 'Enter' && state === 'question' && submitFreeAnswer()}
									/>
									{#if state === 'question'}
										<button class="btn btn-primary" on:click={submitFreeAnswer}>{$t('quizTake.submit')}</button>
									{/if}
								</div>
							{:else}
								<div class="choices-list choices-two-col">
									{#each shuffledAnswers as answer}
										{@const isSelected = selectedAnswer?.id === answer.id || selectedAnswer === answer}
										<button
											class="choice-btn"
											class:correct={state === 'feedback' && answer.isCorrect}
											class:wrong={state === 'feedback' && isSelected && !answer.isCorrect}
											class:selected={isSelected && state === 'question'}
											disabled={state === 'feedback'}
											on:click={() => selectAnswer(answer)}
										>
											{#if answer.text}
												{answer.text}
											{:else if answer.media}
												<img src={answer.media.path} alt="Answer" style="max-height:80px;max-width:100%;object-fit:contain;" />
											{/if}
										</button>
									{/each}
								</div>
							{/if}

							{#if state === 'feedback'}
								<div class="feedback-banner" class:correct={isCorrect} class:wrong={!isCorrect}>
									{#if isCorrect}
										{$t('quizTake.correct')}
									{:else}
										{$t('quizTake.wrong')}
										{#if currentQuestion.answerType === 'free'}
											{@const correctAns = (currentQuestion.answers || []).find(a => a.isCorrect)}
											{#if correctAns?.text}
												{$t('quizTake.correctAnswer', { answer: correctAns.text })}
											{/if}
										{/if}
									{/if}
								</div>
								<div style="margin-top:1rem;text-align:right;">
									<button class="btn btn-primary" on:click={next}>
										{currentIndex + 1 >= total ? $t('quizTake.seeResults') : $t('quizTake.next')}
									</button>
								</div>
							{/if}
						</div>
					</div>

				{:else}
					<!-- Non-image question: original single-column layout -->
					{#if currentQuestion.type === 'gaps' && currentQuestion.text}
						{@const segments = getGapSegments(currentQuestion.text)}
						{@const gaps = currentQuestion.gaps || []}
						<div class="question-text">
							<div class="gaps-container">
								{#each segments as seg, si}
									<span>{seg}</span>
									{#if si < gaps.length}
										{@const gap = gaps[si]}
										{#if gap.isFreeText}
											<input
												class="gap-input"
												type="text"
												bind:value={gapInputs[si]}
												disabled={state === 'feedback'}
												placeholder="…"
											/>
										{:else}
											<select
												class="gap-select"
												bind:value={gapInputs[si]}
												disabled={state === 'feedback'}
											>
												<option value="">—</option>
												{#each shuffle(gap.choices || []) as c}
													<option value={c.text}>{c.text}</option>
												{/each}
											</select>
										{/if}
									{/if}
								{/each}
							</div>
						</div>
					{:else if currentQuestion.text}
						<div class="question-text">{currentQuestion.text}</div>
					{/if}

					{#if currentQuestion.answerType === 'free'}
						<div class="free-answer-form">
							<input
								type="text"
								bind:value={freeInput}
								placeholder={$t('quizTake.typeAnswer')}
								disabled={state === 'feedback'}
								on:keydown={e => e.key === 'Enter' && state === 'question' && submitFreeAnswer()}
							/>
							{#if state === 'question'}
								<button class="btn btn-primary" on:click={submitFreeAnswer}>{$t('quizTake.submit')}</button>
							{/if}
						</div>
					{:else if currentQuestion.type === 'gaps'}
						{#if state === 'question'}
							<div style="margin-top:1rem;">
								<button class="btn btn-primary" on:click={submitGapAnswers}>{$t('quizTake.submit')}</button>
							</div>
						{/if}
					{:else}
						<div class="choices-list">
							{#each shuffledAnswers as answer}
								{@const isSelected = selectedAnswer?.id === answer.id || selectedAnswer === answer}
								<button
									class="choice-btn"
									class:correct={state === 'feedback' && answer.isCorrect}
									class:wrong={state === 'feedback' && isSelected && !answer.isCorrect}
									class:selected={isSelected && state === 'question'}
									disabled={state === 'feedback'}
									on:click={() => selectAnswer(answer)}
								>
									{#if answer.text}
										{answer.text}
									{:else if answer.media}
										<img src={answer.media.path} alt="Answer" style="max-height:80px;max-width:100%;object-fit:contain;" />
									{/if}
								</button>
							{/each}
						</div>
					{/if}

					{#if state === 'feedback'}
						<div class="feedback-banner" class:correct={isCorrect} class:wrong={!isCorrect}>
							{#if isCorrect}
								{$t('quizTake.correct')}
							{:else}
								{$t('quizTake.wrong')}
								{#if currentQuestion.answerType === 'free'}
									{@const correctAns = (currentQuestion.answers || []).find(a => a.isCorrect)}
									{#if correctAns?.text}
										{$t('quizTake.correctAnswer', { answer: correctAns.text })}
									{/if}
								{/if}
							{/if}
						</div>
						<div style="margin-top:1rem;text-align:right;">
							<button class="btn btn-primary" on:click={next}>
								{currentIndex + 1 >= total ? $t('quizTake.seeResults') : $t('quizTake.next')}
							</button>
						</div>
					{/if}
				{/if}
			{/if}
		</div>
	</div>

{:else if state === 'finished'}
	<div class="score-screen">
		<h2 style="font-size:1.25rem;font-weight:700;margin-bottom:1.5rem;">{$t('quizTake.quizComplete')}</h2>
		<div class="score-circle">
			<span class="score-percent">{scorePercent}%</span>
			<span class="score-label">{$t('quizTake.score')}</span>
		</div>
		<div class="score-details">
			<div class="score-detail-item">
				<span class="score-detail-value correct">{correctCount}</span>
				<span class="score-detail-label">{$t('quizTake.correctLabel')}</span>
			</div>
			<div class="score-detail-item">
				<span class="score-detail-value wrong">{wrongCount}</span>
				<span class="score-detail-label">{$t('quizTake.wrongLabel')}</span>
			</div>
			<div class="score-detail-item">
				<span class="score-detail-value">{correctCount + wrongCount}</span>
				<span class="score-detail-label">{$t('quizTake.totalLabel')}</span>
			</div>
		</div>
		<div class="score-actions">
			<button class="btn btn-primary" on:click={playAgain}>{$t('quizTake.playAgain')}</button>
			<button class="btn btn-secondary" on:click={() => goto(`/quizzes/${quizId}`)}>
				{$t('quizTake.backToQuiz')}
			</button>
		</div>
	</div>
{/if}
