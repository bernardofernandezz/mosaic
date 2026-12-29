import { Consent } from "@/components/landing/consent";
import { Footer } from "@/components/landing/footer";
import { Hero } from "@/components/landing/hero";
import { Install } from "@/components/landing/install";
import { Leftovers } from "@/components/landing/leftovers";
import { Measures } from "@/components/landing/measures";
import { Nav } from "@/components/landing/nav";
import { PrivateAndScripts } from "@/components/landing/private-and-scripts";
import { Roadmap } from "@/components/landing/roadmap";
import { SortScene } from "@/components/landing/sort-scene";

import "./global.css";

export default function Page() {
  return (
    <div className="overflow-x-clip text-[17px] leading-[1.55] text-pretty text-muted selection:bg-violet selection:text-white tablet:text-[18px] [&_:focus-visible]:outline-2 [&_:focus-visible]:outline-offset-3 [&_:focus-visible]:outline-lilac">
      <a
        className="fixed top-2.5 left-2.5 z-30 -translate-y-20 rounded-[10px] bg-bright px-4 py-2.5 text-ground focus:translate-y-0"
        href="#main"
      >
        Skip to content
      </a>
      <Nav />
      <main id="main">
        <Hero />
        <SortScene />
        <Leftovers />
        <Measures />
        <Consent />
        <PrivateAndScripts />
        <Roadmap />
        <Install />
      </main>
      <Footer />
    </div>
  );
}
