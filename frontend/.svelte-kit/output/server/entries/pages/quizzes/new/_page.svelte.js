import { c as create_ssr_component, f as add_attribute, e as escape } from "../../../../chunks/ssr.js";
import "@sveltejs/kit/internal";
import "../../../../chunks/exports.js";
import "../../../../chunks/utils.js";
import "@sveltejs/kit/internal/server";
import "../../../../chunks/state.svelte.js";
const Page = create_ssr_component(($$result, $$props, $$bindings, slots) => {
  let name = "";
  return `<div class="page-header" data-svelte-h="svelte-1okq63l"><h1>New Quiz</h1> <a href="/quizzes" class="btn btn-secondary">Cancel</a></div> ${``} <div class="card" style="max-width: 480px;"><form><div class="form-group"><label for="name" data-svelte-h="svelte-1ughju1">Quiz Name</label> <input id="name" type="text" placeholder="Enter quiz name" required${add_attribute("value", name, 0)}></div> <div class="form-group"><span class="form-group" style="font-size:.875rem;font-weight:500;color:var(--text);" data-svelte-h="svelte-1wz88y1">Quiz Type</span> <div class="radio-group"><label class="radio-option"><input type="radio" value="standard"${add_attribute("checked", true, 1)}>
					Standard</label> <label class="radio-option"><input type="radio" value="cross"${""}>
					Cross (Image-based)</label></div></div> ${``} <button type="submit" class="btn btn-primary" ${""}>${escape("Create Quiz")}</button></form></div>`;
});
export {
  Page as default
};
