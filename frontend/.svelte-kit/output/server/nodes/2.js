

export const index = 2;
let component_cache;
export const component = async () => component_cache ??= (await import('../entries/pages/_page.svelte.js')).default;
export const imports = ["_app/immutable/nodes/2.C66CCJ3K.js","_app/immutable/chunks/mt_mPAtX.js","_app/immutable/chunks/B0OOM_MK.js","_app/immutable/chunks/CV19mm8V.js"];
export const stylesheets = [];
export const fonts = [];
