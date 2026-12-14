import type { ComponentDef } from "./types";
import { nebulaOrb } from "./nebula-orb";
// <components:imports> (tools/new-component.mjs adds a line above this marker)

/** Every component the site documents. The sidebar, the gallery, the routes and the tests are all built from this list. */
export const components: ComponentDef[] = [
  nebulaOrb,
  // <components:list> (tools/new-component.mjs adds a line above this marker)
];

export function findComponent(slug: string): ComponentDef | undefined {
  return components.find((c) => c.slug === slug);
}
