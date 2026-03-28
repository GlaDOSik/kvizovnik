import { c as create_ssr_component } from "../../../chunks/ssr.js";
import "@sveltejs/kit/internal";
import "../../../chunks/exports.js";
import "../../../chunks/utils.js";
import "@sveltejs/kit/internal/server";
import "../../../chunks/state.svelte.js";
const Page = create_ssr_component(($$result, $$props, $$bindings, slots) => {
  return `<div class="page-header" data-svelte-h="svelte-17zeryk"><h1>Quizzes</h1> <a href="/quizzes/new" class="btn btn-primary">+ New Quiz</a></div> ${``} ${`<div class="loading" data-svelte-h="svelte-12y3556">Loading quizzes…</div>`}`;
});
export {
  Page as default
};
