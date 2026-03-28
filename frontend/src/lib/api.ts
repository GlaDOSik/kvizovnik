import type { Folder, Media, Quiz, QuizStat } from './types';

async function request<T>(url: string, options?: RequestInit): Promise<T> {
	const res = await fetch(url, options);
	if (!res.ok) {
		if (res.status === 501) {
			throw new Error('Not yet implemented on server');
		}
		const text = await res.text().catch(() => res.statusText);
		throw new Error(text || `Request failed: ${res.status}`);
	}
	if (res.status === 204) {
		return undefined as unknown as T;
	}
	return res.json();
}

export function getFolders(): Promise<Folder[]> {
	return request<Folder[]>('/api/folders');
}

export function getAllFolders(): Promise<Folder[]> {
	return request<Folder[]>('/api/folders/flat');
}

export function getFolder(id: number): Promise<Folder> {
	return request<Folder>(`/api/folders/${id}`);
}

export function createFolder(folder: { name: string; parentID?: number }): Promise<Folder> {
	return request<Folder>('/api/folders', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(folder)
	});
}

export function deleteFolder(id: number): Promise<void> {
	return request<void>(`/api/folders/${id}`, { method: 'DELETE' });
}

export function getFolderMedia(id: number): Promise<Media[]> {
	return request<Media[]>(`/api/folders/${id}/media`);
}

export function uploadMedia(folderId: number, file: File): Promise<Media> {
	const form = new FormData();
	form.append('file', file);
	return request<Media>(`/api/folders/${folderId}/media`, {
		method: 'POST',
		body: form
	});
}

export function deleteMedia(folderId: number, mediaId: number): Promise<void> {
	return request<void>(`/api/folders/${folderId}/media/${mediaId}`, { method: 'DELETE' });
}

export function getQuizzes(): Promise<Quiz[]> {
	return request<Quiz[]>('/api/quizzes');
}

export function getQuiz(id: number): Promise<Quiz> {
	return request<Quiz>(`/api/quizzes/${id}`);
}

export function createQuiz(quiz: Partial<Quiz>): Promise<Quiz> {
	return request<Quiz>('/api/quizzes', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(quiz)
	});
}

export function updateQuiz(id: number, quiz: Partial<Quiz>): Promise<Quiz> {
	return request<Quiz>(`/api/quizzes/${id}`, {
		method: 'PUT',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(quiz)
	});
}

export function deleteQuiz(id: number): Promise<void> {
	return request<void>(`/api/quizzes/${id}`, { method: 'DELETE' });
}

export function getQuizStats(id: number): Promise<QuizStat[]> {
	return request<QuizStat[]>(`/api/quizzes/${id}/stats`);
}

export function saveQuizStat(quizId: number, stat: QuizStat): Promise<QuizStat> {
	return request<QuizStat>(`/api/quizzes/${quizId}/stats`, {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(stat)
	});
}
