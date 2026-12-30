"use client";

import Link from "next/link";
import { useCallback, useEffect, useRef, useState } from "react";

import { Mark } from "@/components/brand";
import { DeferredSearch } from "@/components/deferred-search";
import { Glass } from "@/components/glass";
import { GitHub, Magnifier } from "@/components/icons";
import { repository } from "@/lib/links";

import { wrap } from "./ui";

export type Part = { id: string; name: string; target?: string };

const landing: Part[] = [
  { id: "agents", name: "Agents", target: "sorted" },
  { id: "measures", name: "Measures" },
  { id: "safety", name: "Safety" },
  { id: "roadmap", name: "Roadmap" },
  { id: "install", name: "Install" },
];

/** The part of the page in the middle of the screen. A section without an id belongs to the one before it. */
function usePart(parts: Part[]) {
  const [part, setPart] = useState(-1);
  useEffect(() => {
    const observer = new IntersectionObserver(
      (entries) => {
        const entry = entries.find(({ isIntersecting }) => isIntersecting);
        if (!entry) return;
        let section: Element | null = entry.target;
        while (section && !section.id) section = section.previousElementSibling;
        setPart(parts.findIndex(({ id }) => id === section?.id));
      },
      { rootMargin: "-45% 0px -54%" },
    );
    for (const section of document.querySelectorAll("main > section")) observer.observe(section);
    return () => observer.disconnect();
  }, [parts]);
  return part;
}

const frost = "brightness(.18) saturate(1.8) blur(7px)";
const item = "relative grid h-full place-items-center text-[#e2e3e9] transition-colors duration-150 hover:text-white";

/** Without parts it is the one of the landing page. */
export function Nav({ parts }: { parts?: Part[] }) {
  const [searchOpen, setSearchOpen] = useState(false);
  const trigger = useRef<HTMLElement | null>(null);

  const onOpenChange = useCallback((next: boolean) => {
    if (next && document.activeElement instanceof HTMLElement) {
      trigger.current = document.activeElement;
    }
    setSearchOpen(next);
    if (!next) {
      const restore = trigger.current;
      trigger.current = null;
      if (restore && restore.isConnected) {
        requestAnimationFrame(() => {
          if (document.activeElement === document.body) restore.focus();
        });
      }
    }
  }, []);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        onOpenChange(!searchOpen);
      }
    };
    addEventListener("keydown", onKeyDown);
    return () => removeEventListener("keydown", onKeyDown);
  }, [onOpenChange, searchOpen]);

  return (
    <>
      <DeferredSearch open={searchOpen} onOpenChange={onOpenChange} />
      <header className="pointer-events-none fixed inset-x-0 top-3 z-10 before:absolute before:inset-x-0 before:-top-4 before:h-24 before:bg-linear-to-b before:from-ground/90 before:via-ground/50 before:to-transparent tablet:top-4">
        <div className={`${wrap} relative flex h-12 items-stretch justify-between *:pointer-events-auto`}>
          {/* No Link: to the start page below a base path it asks for a file that does not exist. */}
          <a
            className="relative flex items-center gap-3 px-4 text-[15px] font-medium tracking-[.2em] text-bright tablet:px-5"
            href={parts ? `${process.env.NEXT_PUBLIC_BASE_PATH ?? ""}/` : "#top"}
            aria-label={parts ? "MOSAIC, start page" : "MOSAIC, top of the page"}
          >
            <Glass frost={frost} />
            <Mark className="relative h-[17px] w-[35px]" />
            <span className="relative max-[370px]:hidden tablet:max-desktop:hidden">MOSAIC</span>
          </a>
          <Dock parts={parts ?? landing} />
          <nav className="relative flex items-stretch px-1.5 text-[15px]" aria-label="Documents and source">
            <Glass frost={frost} />
            <button type="button" className={`${item} w-12 cursor-pointer`} aria-label="Search the documents" onClick={() => onOpenChange(true)}>
              <Magnifier className="size-[18px]" />
            </button>
            <Link className={`${item} px-2.5`} href="/docs" prefetch={false}>
              Docs
            </Link>
            <a className={`${item} w-12`} href={repository} aria-label="GitHub">
              <GitHub className="size-[18px]" />
            </a>
          </nav>
        </div>
      </header>
    </>
  );
}

/** The parts of the page. On a phone it is under the thumb and waits until the top of the page is read. A lens lies over the one that is on the screen. */
function Dock({ parts }: { parts: Part[] }) {
  const part = usePart(parts);
  return (
    <nav
      className={`${part < 0 ? "max-tablet:[@media(scripting:enabled)]:invisible max-tablet:[@media(scripting:enabled)]:translate-y-24" : ""} transition-[translate,visibility] duration-300 motion-reduce:transition-none max-tablet:[@media(max-height:520px)]:hidden fixed inset-x-6 bottom-[max(14px,env(safe-area-inset-bottom))] h-13 tablet:relative tablet:inset-auto tablet:h-12 desktop:absolute desktop:left-1/2 desktop:-translate-x-1/2`}
      aria-label="On this page"
    >
      <Glass frost={frost} />
      <div className="relative grid h-full auto-cols-fr grid-flow-col px-1.5">
        <Lens part={part} parts={parts.length} />
        {parts.map(({ id, name, target = id }, i) => (
          <a
            key={id}
            className={`${item} text-[12.5px] aria-[current]:text-white min-[371px]:text-[13.5px] tablet:w-[74px] desktop:w-[96px] desktop:text-[15px]`}
            href={`#${target}`}
            aria-current={i === part ? "location" : undefined}
          >
            {name}
          </a>
        ))}
      </div>
    </nav>
  );
}

function Lens({ part, parts }: { part: number; parts: number }) {
  return (
    <span
      className="pointer-events-none absolute inset-y-1.5 left-1.5 transition-[translate,opacity] duration-500 ease-[cubic-bezier(.3,1.25,.4,1)] motion-reduce:transition-none"
      style={{ width: `calc((100% - 12px) / ${parts})`, translate: `${Math.max(part, 0) * 100}%`, opacity: part < 0 ? 0 : 1 }}
    >
      <Glass className="lens" radius={9} rim={12} bend={9} />
    </span>
  );
}
