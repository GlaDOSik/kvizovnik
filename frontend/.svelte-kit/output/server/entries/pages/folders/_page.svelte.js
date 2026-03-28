import { c as create_ssr_component, e as escape, d as each } from "../../../chunks/ssr.js";
const Page = create_ssr_component(($$result, $$props, $$bindings, slots) => {
  let breadcrumb = [{ id: null, name: "Home" }];
  return `<div class="page-header"><h1 data-svelte-h="svelte-zuxao1">Folders</h1> <div style="display:flex;gap:.5rem;"><button class="btn btn-secondary">${escape("+ New Folder")}</button> ${``}</div></div> <div class="breadcrumb">${each(breadcrumb, (entry, i) => {
    return `${i < breadcrumb.length - 1 ? `<span class="breadcrumb-item" role="button" tabindex="0">${escape(entry.name)}</span> <span class="breadcrumb-sep" data-svelte-h="svelte-1x4zvq3">›</span>` : `<span class="breadcrumb-current">${escape(entry.name)}</span>`}`;
  })}</div> ${``} ${``} ${``} ${`<div class="loading" data-svelte-h="svelte-1ui9job">Loading…</div>`}`;
});
export {
  Page as default
};
