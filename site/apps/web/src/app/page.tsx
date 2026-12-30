import { Consent } from "@/components/landing/consent";
import { Hero } from "@/components/landing/hero";
import { Install } from "@/components/landing/install";
import { Leftovers } from "@/components/landing/leftovers";
import { Measures } from "@/components/landing/measures";
import { PrivateAndScripts } from "@/components/landing/private-and-scripts";
import { Roadmap } from "@/components/landing/roadmap";
import { Shell } from "@/components/landing/shell";
import { SortScene } from "@/components/landing/sort-scene";

import "./global.css";

export default function Page() {
  return (
    <Shell>
      <Hero />
      <SortScene />
      <Leftovers />
      <Measures />
      <Consent />
      <PrivateAndScripts />
      <Roadmap />
      <Install />
    </Shell>
  );
}
