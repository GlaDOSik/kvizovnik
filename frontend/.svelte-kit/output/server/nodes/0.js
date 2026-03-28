

export const index = 0;
let component_cache;
export const component = async () => component_cache ??= (await import('../entries/pages/_layout.svelte.js')).default;
export const universal = {
  "ssr": false
};
export const universal_id = "src/routes/+layout.ts";
export const imports = ["_app/immutable/nodes/0._nJJf0WV.js","_app/immutable/chunks/mt_mPAtX.js","_app/immutable/chunks/B0OOM_MK.js","_app/immutable/chunks/BwD51SFk.js","_app/immutable/chunks/CV19mm8V.js"];
export const stylesheets = ["_app/immutable/assets/0.CpDKxbh1.css"];
export const fonts = [];
