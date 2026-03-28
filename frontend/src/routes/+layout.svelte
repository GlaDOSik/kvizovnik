<script lang="ts">
	import '../app.css';
	import { page } from '$app/stores';
	import { t, locale, languages } from '$lib/i18n';
</script>

<nav>
	<a href="/quizzes" class="nav-brand">{$t('nav.brand')}</a>
	<div class="nav-links">
		<a href="/quizzes" class="nav-link" class:active={$page.url.pathname.startsWith('/quizzes')}>
			{$t('nav.quizzes')}
		</a>
		<a href="/folders" class="nav-link" class:active={$page.url.pathname.startsWith('/folders')}>
			{$t('nav.folders')}
		</a>
	</div>
	<div class="nav-locale">
		<select bind:value={$locale} class="locale-select">
			{#each Object.entries(languages) as [code, label]}
				<option value={code}>{label}</option>
			{/each}
		</select>
	</div>
</nav>

<main>
	<slot />
</main>

<style>
	.nav-locale {
		margin-left: auto;
	}

	.locale-select {
		font-size: 0.8125rem;
		padding: 0.25rem 0.5rem;
		border: 1px solid var(--border);
		border-radius: var(--radius);
		background: var(--bg);
		color: var(--text);
		cursor: pointer;
	}

	.locale-select:focus {
		outline: 2px solid var(--primary);
		outline-offset: 1px;
	}
</style>
