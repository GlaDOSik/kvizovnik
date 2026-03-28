import { c as create_ssr_component, b as subscribe } from "../../chunks/ssr.js";
import { p as page } from "../../chunks/stores.js";
const Layout = create_ssr_component(($$result, $$props, $$bindings, slots) => {
  let $page, $$unsubscribe_page;
  $$unsubscribe_page = subscribe(page, (value) => $page = value);
  $$unsubscribe_page();
  return `<nav><a href="/quizzes" class="nav-brand" data-svelte-h="svelte-7ox7zx">Kvizovnik</a> <div class="nav-links"><a href="/quizzes" class="${[
    "nav-link",
    $page.url.pathname.startsWith("/quizzes") ? "active" : ""
  ].join(" ").trim()}" data-svelte-h="svelte-1wq2yi">Quizzes</a> <a href="/folders" class="${[
    "nav-link",
    $page.url.pathname.startsWith("/folders") ? "active" : ""
  ].join(" ").trim()}" data-svelte-h="svelte-piwkxy">Folders</a></div></nav> <main>${slots.default ? slots.default({}) : ``}</main>`;
});
export {
  Layout as default
};
