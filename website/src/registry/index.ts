import type { ComponentDef } from "./types";
import { nebulaOrb } from "./nebula-orb";
import { spectralWave } from "./spectral-wave";
import { aurora } from "./aurora";
import { unstableOrb } from "./unstable-orb";
import { energyOrb } from "./energy-orb";
import { chromeBackdrop } from "./chrome-backdrop";
import { chromaRing } from "./chroma-ring";
import { touchGrid } from "./touch-grid";
import { grainyGradient } from "./grainy-gradient";
import { meshGradient } from "./mesh-gradient";
import { activityHeatmap } from "./activity-heatmap";
import { voiceRecorder } from "./voice-recorder";
import { rangeLens } from "./range-lens";
import { metal } from "./metal";
import { siriIos27 } from "./siri-ios-27";
import { appleIntelligence } from "./apple-intelligence";
import { shockwave } from "./shockwave";
import { skiaRipple } from "./skia-ripple";
import { waveScrawler } from "./wave-scrawler";
import { animatedText } from "./animated-text";
import { circularText } from "./circular-text";
import { curvedMarquee } from "./curved-marquee";
import { diaText } from "./dia-text";
import { animatedChip } from "./animated-chip";
import { animatedThemeToggle } from "./animated-theme-toggle";
import { auraLift } from "./aura-lift";
import { borderBeam } from "./border-beam";
import { circularStatusBarIphoneDuo } from "./circular-status-bar-iphone-duo";
import { elasticSlider } from "./elastic-slider";
import { flexiButton } from "./flexi-button";
import { gooeySwitch } from "./gooey-switch";
import { hamburger } from "./hamburger";
// <components:imports> (tools/new-component.mjs adds a line above this marker)

/** Every component the site documents. The sidebar, the gallery, the routes and the tests are all built from this list. */
export const components: ComponentDef[] = [
  nebulaOrb,
  spectralWave,
  aurora,
  unstableOrb,
  energyOrb,
  chromeBackdrop,
  chromaRing,
  touchGrid,
  grainyGradient,
  meshGradient,
  activityHeatmap,
  voiceRecorder,
  rangeLens,
  metal,
  siriIos27,
  appleIntelligence,
  shockwave,
  skiaRipple,
  waveScrawler,
  animatedText,
  circularText,
  curvedMarquee,
  diaText,
  animatedChip,
  animatedThemeToggle,
  auraLift,
  borderBeam,
  circularStatusBarIphoneDuo,
  elasticSlider,
  flexiButton,
  gooeySwitch,
  hamburger,
  // <components:list> (tools/new-component.mjs adds a line above this marker)
];

export function findComponent(slug: string): ComponentDef | undefined {
  return components.find((c) => c.slug === slug);
}
