
// this file is generated — do not edit it


declare module "svelte/elements" {
	export interface HTMLAttributes<T> {
		'data-sveltekit-keepfocus'?: true | '' | 'off' | undefined | null;
		'data-sveltekit-noscroll'?: true | '' | 'off' | undefined | null;
		'data-sveltekit-preload-code'?:
			| true
			| ''
			| 'eager'
			| 'viewport'
			| 'hover'
			| 'tap'
			| 'off'
			| undefined
			| null;
		'data-sveltekit-preload-data'?: true | '' | 'hover' | 'tap' | 'off' | undefined | null;
		'data-sveltekit-reload'?: true | '' | 'off' | undefined | null;
		'data-sveltekit-replacestate'?: true | '' | 'off' | undefined | null;
	}
}

export {};


declare module "$app/types" {
	type MatcherParam<M> = M extends (param : string) => param is (infer U extends string) ? U : string;

	export interface AppTypes {
		RouteId(): "/" | "/folders" | "/quizzes" | "/quizzes/new" | "/quizzes/[id]" | "/quizzes/[id]/take";
		RouteParams(): {
			"/quizzes/[id]": { id: string };
			"/quizzes/[id]/take": { id: string }
		};
		LayoutParams(): {
			"/": { id?: string };
			"/folders": Record<string, never>;
			"/quizzes": { id?: string };
			"/quizzes/new": Record<string, never>;
			"/quizzes/[id]": { id: string };
			"/quizzes/[id]/take": { id: string }
		};
		Pathname(): "/" | "/folders" | "/quizzes" | "/quizzes/new" | `/quizzes/${string}` & {} | `/quizzes/${string}/take` & {};
		ResolvedPathname(): `${"" | `/${string}`}${ReturnType<AppTypes['Pathname']>}`;
		Asset(): string & {};
	}
}