<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { getFolders, getFolder, createFolder, deleteFolder, uploadMedia, deleteMedia } from '$lib/api';
	import type { Folder, Media } from '$lib/types';
	import ConfirmModal from '$lib/ConfirmModal.svelte';
	import { t, tr } from '$lib/i18n';

	let confirmModal: { titleKey: string; name: string; onConfirm: () => void } | null = null;

	type BreadcrumbEntry = { id: number | null; name: string };

	let loading = true;
	let error = '';
	let rootFolders: Folder[] = [];
	let currentFolder: Folder | null = null;
	let breadcrumb: BreadcrumbEntry[] = [{ id: null, name: '' }];

	let newFolderName = '';
	let creatingFolder = false;
	let addingFolder = false;
	let newFolderInput: HTMLInputElement;

	let uploadInput: HTMLInputElement;
	let dropZoneInput: HTMLInputElement;
	let uploading = false;
	let uploadError = '';
	let dragOver = false;

	$: subFolders = currentFolder?.children ?? [];
	$: medias = currentFolder?.medias ?? [];
	$: atRoot = currentFolder === null;

	onMount(async () => {
		await loadRoot();
	});

	async function loadRoot() {
		loading = true;
		error = '';
		try {
			rootFolders = await getFolders();
		} catch (e: unknown) {
			error = e instanceof Error ? e.message : tr('folders.errors.load');
		} finally {
			loading = false;
		}
	}

	async function openFolder(id: number, name: string) {
		loading = true;
		error = '';
		try {
			const f = await getFolder(id);
			currentFolder = f;
			const existing = breadcrumb.findIndex(b => b.id === id);
			if (existing >= 0) {
				breadcrumb = breadcrumb.slice(0, existing + 1);
			} else {
				breadcrumb = [...breadcrumb, { id, name }];
			}
		} catch (e: unknown) {
			error = e instanceof Error ? e.message : tr('folders.errors.open');
		} finally {
			loading = false;
		}
	}

	async function navigateBreadcrumb(entry: BreadcrumbEntry) {
		if (entry.id === null) {
			currentFolder = null;
			breadcrumb = [{ id: null, name: '' }];
			await loadRoot();
		} else {
			await openFolder(entry.id, entry.name);
		}
	}

	async function startNewFolder() {
		addingFolder = true;
		newFolderName = '';
		await tick();
		newFolderInput?.focus();
	}

	function cancelNewFolder() {
		addingFolder = false;
		newFolderName = '';
	}

	function handleNewFolderKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter') {
			e.preventDefault();
			handleCreateFolder();
		} else if (e.key === 'Escape') {
			cancelNewFolder();
		}
	}

	async function handleCreateFolder() {
		if (!newFolderName.trim()) return;
		creatingFolder = true;
		try {
			const payload: { name: string; parentID?: number } = { name: newFolderName.trim() };
			if (currentFolder) payload.parentID = currentFolder.id;
			await createFolder(payload);
			addingFolder = false;
			newFolderName = '';
			if (currentFolder) {
				await openFolder(currentFolder.id, currentFolder.name);
			} else {
				await loadRoot();
			}
		} catch (e: unknown) {
			error = e instanceof Error ? e.message : tr('folders.errors.create');
		} finally {
			creatingFolder = false;
		}
	}

	async function handleDeleteFolder(folder: Folder, e: MouseEvent) {
		e.stopPropagation();
		confirmModal = {
			titleKey: 'folders.deleteFolder',
			name: folder.name,
			onConfirm: async () => {
				confirmModal = null;
				try {
					await deleteFolder(folder.id);
					if (currentFolder) {
						await openFolder(currentFolder.id, currentFolder.name);
					} else {
						await loadRoot();
					}
				} catch (err: unknown) {
					error = err instanceof Error ? err.message : tr('folders.errors.deleteFolder');
				}
			}
		};
	}

	async function uploadFiles(files: File[]) {
		if (!currentFolder) return;
		uploading = true;
		uploadError = '';
		const errors: string[] = [];
		for (const file of files) {
			try {
				await uploadMedia(currentFolder.id, file);
			} catch (e: unknown) {
				errors.push(`${file.name}: ${e instanceof Error ? e.message : 'Failed'}`);
			}
		}
		if (errors.length) uploadError = errors.join('\n');
		await openFolder(currentFolder.id, currentFolder.name);
		uploading = false;
	}

	async function handleUpload(e: Event) {
		const input = e.target as HTMLInputElement;
		const files = Array.from(input.files ?? []);
		input.value = '';
		if (!files.length || !currentFolder) return;
		await uploadFiles(files);
	}

	async function handleDrop(e: DragEvent) {
		dragOver = false;
		if (!e.dataTransfer || !currentFolder) return;
		await uploadFiles(Array.from(e.dataTransfer.files));
	}

	async function handleDeleteMedia(media: Media) {
		if (!currentFolder) return;
		confirmModal = {
			titleKey: 'folders.deleteFile',
			name: media.name,
			onConfirm: async () => {
				confirmModal = null;
				if (!currentFolder) return;
				try {
					await deleteMedia(currentFolder.id, media.id);
					await openFolder(currentFolder.id, currentFolder.name);
				} catch (err: unknown) {
					error = err instanceof Error ? err.message : tr('folders.errors.deleteMedia');
				}
			}
		};
	}

	function isImage(media: Media): boolean {
		return media.type === 'image';
	}

	let lightbox: Media | null = null;

	function openLightbox(media: Media) {
		lightbox = media;
	}

	function closeLightbox() {
		lightbox = null;
	}

	function handleLightboxKey(e: KeyboardEvent) {
		if (e.key === 'Escape') closeLightbox();
	}
</script>

<svelte:window on:keydown={handleLightboxKey} />

{#if lightbox}
	<div class="lightbox-backdrop" on:click={closeLightbox} role="presentation">
		<img class="lightbox-img" src={lightbox.path} alt={lightbox.name} on:click={closeLightbox} />
		<div class="lightbox-name" on:click|stopPropagation>{lightbox.name}</div>
	</div>
{/if}

{#if confirmModal}
	<ConfirmModal
		title={$t(confirmModal.titleKey)}
		message={$t('confirm.permanentDelete', { name: confirmModal.name })}
		on:confirm={confirmModal.onConfirm}
		on:cancel={() => (confirmModal = null)}
	/>
{/if}

<div class="page-header">
	<h1>{$t('folders.title')}</h1>
	<div style="display:flex;gap:.5rem;">
		<button class="btn btn-secondary" on:click={addingFolder ? cancelNewFolder : startNewFolder}>
			{addingFolder ? $t('folders.cancel') : $t('folders.newFolder')}
		</button>
		{#if currentFolder && medias.length > 0}
			<label class="btn btn-secondary" style="cursor:pointer;">
				{uploading ? $t('folders.uploading') : $t('folders.uploadMedia')}
				<input
					bind:this={uploadInput}
					type="file"
					accept="image/*,audio/*"
					multiple
					style="display:none;"
					on:change={handleUpload}
					disabled={uploading}
				/>
			</label>
		{/if}
	</div>
</div>

<div class="breadcrumb">
	{#each breadcrumb as entry, i}
		{#if i < breadcrumb.length - 1}
			<span class="breadcrumb-item" on:click={() => navigateBreadcrumb(entry)} role="button" tabindex="0" on:keydown={e => e.key === 'Enter' && navigateBreadcrumb(entry)}>
				{entry.id === null ? $t('folders.home') : entry.name}
			</span>
			<span class="breadcrumb-sep">›</span>
		{:else}
			<span class="breadcrumb-current">{entry.id === null ? $t('folders.home') : entry.name}</span>
		{/if}
	{/each}
</div>

{#if error}
	<div class="error">{error}</div>
{/if}

{#if uploadError}
	<div class="error">{uploadError}</div>
{/if}


{#if loading}
	<div class="loading">{$t('folders.loading')}</div>
{:else if atRoot}
	{#if rootFolders.length === 0 && !addingFolder}
		<div class="empty-state">
			<p>{$t('folders.noFolders')}</p>
			<button class="btn btn-primary" on:click={startNewFolder}>{$t('folders.createFolder')}</button>
		</div>
	{:else}
		<div class="section-box">
			<div class="section-title">{$t('folders.sectionFolders')}</div>
			<div class="folder-grid">
				{#each rootFolders as folder}
					<div class="folder-item" on:click={() => openFolder(folder.id, folder.name)} role="button" tabindex="0" on:keydown={e => e.key === 'Enter' && openFolder(folder.id, folder.name)}>
						<svg class="folder-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 6h-8l-2-2H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2z"/></svg>
						<span class="folder-name">{folder.name}</span>
						<button class="btn btn-danger btn-sm folder-delete-btn" on:click={e => handleDeleteFolder(folder, e)} title={$t('folders.deleteFolder')}>✕</button>
					</div>
				{/each}
				{#if addingFolder}
					<div class="folder-item folder-item-new" role="presentation" on:click|stopPropagation>
						<svg class="folder-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 6h-8l-2-2H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2z"/></svg>
						<input bind:this={newFolderInput} class="folder-name-input" type="text" bind:value={newFolderName} placeholder={$t('folders.folderNamePlaceholder')} on:keydown={handleNewFolderKeydown} disabled={creatingFolder} />
						<button class="btn btn-danger btn-sm folder-delete-btn" on:click={cancelNewFolder} title={$t('folders.cancel')}>✕</button>
					</div>
				{/if}
			</div>
		</div>
	{/if}
{:else}
	{#if subFolders.length > 0 || addingFolder}
		<div class="section-box">
			<div class="section-title">{$t('folders.sectionSubfolders')}</div>
			<div class="folder-grid">
				{#each subFolders as folder}
					<div class="folder-item" on:click={() => openFolder(folder.id, folder.name)} role="button" tabindex="0" on:keydown={e => e.key === 'Enter' && openFolder(folder.id, folder.name)}>
						<svg class="folder-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 6h-8l-2-2H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2z"/></svg>
						<span class="folder-name">{folder.name}</span>
						<button class="btn btn-danger btn-sm folder-delete-btn" on:click={e => handleDeleteFolder(folder, e)} title={$t('folders.deleteFolder')}>✕</button>
					</div>
				{/each}
				{#if addingFolder}
					<div class="folder-item folder-item-new" role="presentation" on:click|stopPropagation>
						<svg class="folder-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 6h-8l-2-2H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2z"/></svg>
						<input bind:this={newFolderInput} class="folder-name-input" type="text" bind:value={newFolderName} placeholder={$t('folders.folderNamePlaceholder')} on:keydown={handleNewFolderKeydown} disabled={creatingFolder} />
						<button class="btn btn-danger btn-sm folder-delete-btn" on:click={cancelNewFolder} title={$t('folders.cancel')}>✕</button>
					</div>
				{/if}
			</div>
		</div>
	{/if}

	<div class="section-box">
		<div class="section-title">{$t('folders.mediaCount', { count: medias.length })}</div>

		{#if medias.length === 0}
			<div
				class="drop-zone"
				class:drag-over={dragOver}
				role="button"
				tabindex="0"
				on:click={() => dropZoneInput.click()}
				on:keydown={e => e.key === 'Enter' && dropZoneInput.click()}
				on:dragover|preventDefault={() => (dragOver = true)}
				on:dragleave={() => (dragOver = false)}
				on:drop|preventDefault={handleDrop}
			>
				<input bind:this={dropZoneInput} type="file" accept="image/*,audio/*" multiple style="display:none;" on:change={handleUpload} disabled={uploading} />
				{#if uploading}
					<p class="drop-zone-label">{$t('folders.dropUploading')}</p>
				{:else}
					<p class="drop-zone-label">{$t('folders.dropLabel')}</p>
					<p class="drop-zone-hint">{$t('folders.dropHint')}</p>
				{/if}
			</div>
		{:else}
			<div class="media-grid">
				{#each medias as media}
					<div class="media-item">
						<div class="media-preview">
							{#if isImage(media)}
								<img class="media-thumbnail" src={media.path} alt={media.name} loading="lazy" style="cursor:zoom-in;" on:click={() => openLightbox(media)} role="button" tabindex="0" on:keydown={e => e.key === 'Enter' && openLightbox(media)} />
							{:else}
								<div class="media-sound-icon">
									<svg class="media-sound-svg" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 9v6h4l5 5V4L7 9H3zm13.5 3A4.5 4.5 0 0 0 14 7.97v8.05c1.48-.73 2.5-2.25 2.5-4.02z"/></svg>
								</div>
							{/if}
							<button class="media-delete-btn" on:click={() => handleDeleteMedia(media)} title={$t('confirm.defaultConfirm')}>
								<svg viewBox="0 0 24 24" fill="currentColor" width="12" height="12" aria-hidden="true"><path d="M6 19c0 1.1.9 2 2 2h8c1.1 0 2-.9 2-2V7H6v12zM19 4h-3.5l-1-1h-5l-1 1H5v2h14V4z"/></svg>
							</button>
						</div>
						<div class="media-name">{media.name}</div>
					</div>
				{/each}
			</div>
		{/if}
	</div>
{/if}
