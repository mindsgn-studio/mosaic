import type { ComponentDef } from "./types";
import { nebulaOrb } from "./nebula-orb";
import { spectralWave } from "./spectral-wave";
import { aurora } from "./aurora";
import { unstableOrb } from "./unstable-orb";
<<<<<<< HEAD
import { energyOrb } from "./energy-orb";
=======
import { chromeBackdrop } from "./chrome-backdrop";
import { chromaRing } from "./chroma-ring";
>>>>>>> f4a7d4ab6188bc7c134ec6c047d1d28ca1b39467
// <components:imports> (tools/new-component.mjs adds a line above this marker)

/** Every component the site documents. The sidebar, the gallery, the routes and the tests are all built from this list. */
export const components: ComponentDef[] = [
  nebulaOrb,
  spectralWave,
  aurora,
  unstableOrb,
<<<<<<< HEAD
  energyOrb,
=======
  chromeBackdrop,
  chromaRing,
>>>>>>> f4a7d4ab6188bc7c134ec6c047d1d28ca1b39467
  // <components:list> (tools/new-component.mjs adds a line above this marker)
];

export function findComponent(slug: string): ComponentDef | undefined {
  return components.find((c) => c.slug === slug);
}
