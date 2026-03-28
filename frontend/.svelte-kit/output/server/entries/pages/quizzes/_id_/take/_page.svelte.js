import { c as create_ssr_component, b as subscribe } from "../../../../../chunks/ssr.js";
import { p as page } from "../../../../../chunks/stores.js";
import "@sveltejs/kit/internal";
import "../../../../../chunks/exports.js";
import "../../../../../chunks/utils.js";
import "@sveltejs/kit/internal/server";
import "../../../../../chunks/state.svelte.js";
const Page = create_ssr_component(($$result, $$props, $$bindings, slots) => {
  let $page, $$unsubscribe_page;
  $$unsubscribe_page = subscribe(page, (value) => $page = value);
  parseInt($page.params.id ?? "0");
  $$unsubscribe_page();
  return `${`<div class="loading" data-svelte-h="svelte-ggeou2">Loading quiz…</div>`}`;
});
export {
  Page as default
};
