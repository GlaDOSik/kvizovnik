import { writable, derived, get } from 'svelte/store';
import en from './en';
import cs from './cs';
import type { Translations } from './en';

const translations: Record<string, Translations> = { en, cs };

export const languages: Record<string, string> = {
	en: 'English',
	cs: 'Čeština',
};

export const locale = writable<string>('en');

function getNestedValue(obj: unknown, key: string): string {
	const val = key.split('.').reduce((o: unknown, k: string) => {
		if (o && typeof o === 'object') return (o as Record<string, unknown>)[k];
		return undefined;
	}, obj);
	return typeof val === 'string' ? val : key;
}

export const t = derived(locale, ($locale) => {
	const dict: unknown = translations[$locale] ?? translations.en;
	return (key: string, params?: Record<string, string | number>): string => {
		const value = getNestedValue(dict, key);
		if (!params) return value;
		return value.replace(/\{(\w+)\}/g, (_: string, k: string) => String(params[k] ?? ''));
	};
});

/** Use in non-reactive JS contexts (event handlers, async functions). */
export function tr(key: string, params?: Record<string, string | number>): string {
	return get(t)(key, params);
}
