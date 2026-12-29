"use client";

import { type ComponentType, type CSSProperties, useEffect, useRef, useSyncExternalStore } from "react";

import { Claude, OpenAI, OpenCode } from "@/components/icons";

import { B, Heading, slant, Step, wrap } from "./ui";

type Kind = "running" | "leftover" | "other";
type Group = { name: string; note?: string; icon?: ComponentType<{ className: string }>; kind: Kind; processes: string };

const groups: Group[] = [
  { name: "Claude Code", note: "412 MiB", icon: Claude, kind: "running", processes: "claude node gopls zsh go compile compile" },
  { name: "Codex", note: "198 MiB, started by Claude Code", icon: OpenAI, kind: "running", processes: "codex node" },
  { name: "OpenCode", note: "61.0 MiB, left behind", icon: OpenCode, kind: "leftover", processes: "node" },
  {
    name: "Everything else on the machine",
    kind: "other",
    processes:
      "systemd zsh firefox node ssh-agent code bash pipewire firefox tmux nvim dbus postgres code zsh redis firefox gvfsd python3 code gpg-agent slack git firefox node wireplumb less code make spotify",
  },
];

// --p goes from 0, all tiles alike in a shuffled grid, to 1, every tile at its agent. The page is laid
// out sorted, so without scripts or with reduced motion the result is all there is.
const progress = "var(--p, 1)";
const blend = (to: string, from: string) => `color-mix(in srgb, ${to} calc(${progress} * 100%), ${from})`;
const raised = "var(--color-raised)";

const shapes: Record<Kind, CSSProperties> = {
  running: { background: blend("var(--color-violet)", raised), borderColor: "transparent" },
  leftover: { background: blend("var(--color-ground)", raised), borderColor: blend("var(--color-bright)", raised) },
  other: { background: blend("#111318", raised), borderColor: "transparent" },
};

const pinnable = "(prefers-reduced-motion: no-preference) and (min-height: 700px)";

function usePinned() {
  return useSyncExternalStore(
    (changed) => {
      const query = matchMedia(pinnable);
      query.addEventListener("change", changed);
      return () => query.removeEventListener("change", changed);
    },
    () => matchMedia(pinnable).matches,
    () => false,
  );
}

export function SortScene() {
  const scene = useRef<HTMLElement>(null);
  const area = useRef<HTMLDivElement>(null);
  const pinned = usePinned();

  useEffect(() => {
    if (!pinned || !scene.current || !area.current) return;
    return play(scene.current, area.current);
  }, [pinned]);

  return (
    <section ref={scene} className="group/scene mt-24 data-pinned:h-[260vh]" data-pinned={pinned || undefined} aria-labelledby="sort">
      <div className="top-0 overflow-clip group-data-pinned/scene:sticky group-data-pinned/scene:h-svh">
        <div className={`${wrap} flex h-full flex-col gap-[22px] pt-[72px] tablet:gap-[clamp(28px,5vh,56px)] tablet:pt-[84px]`}>
          <Heading size="huge" id="sort">
            Forty processes. <Step style={{ opacity: `calc(.16 + .84 * ${progress})` }}>Three agents.</Step>
          </Heading>
          <div ref={area} className="grid gap-[clamp(12px,2.2vh,22px)]">
            {groups.map((group) => (
              <Row key={group.name} {...group} />
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}

function Row({ name, note, icon: Icon, kind, processes }: Group) {
  const other = kind === "other";
  return (
    <div className="grid items-center gap-2 tablet:grid-cols-[250px_1fr] tablet:gap-5">
      <p
        className={`flex items-center gap-2 text-[14px] leading-[1.35] tablet:text-[15px] ${other ? "col-span-full mt-2" : "tablet:grid tablet:grid-cols-[24px_1fr] tablet:gap-x-3.5 tablet:gap-y-0"}`}
        style={{ opacity: `clamp(0, (${progress} - .6) * 2.5, 1)` }}
      >
        {Icon && <Icon className="size-[18px] text-bright tablet:row-span-2 tablet:size-6" />}
        {other ? name : <span className="text-[15px] tablet:text-[18px]"><B>{name}</B></span>}
        {note && <span>{note}</span>}
      </p>
      <ul
        className={`grid grid-cols-4 gap-x-0.5 gap-y-1.5 tablet:flex tablet:flex-wrap tablet:gap-x-1.5 tablet:gap-y-2 desktop:gap-x-3.5 desktop:gap-y-2.5 ${other ? "col-span-full" : ""}`}
      >
        {processes.split(" ").map((process, i) => (
          <li
            key={i}
            className="relative grid h-[27px] place-items-center font-mono text-[11px] leading-none font-medium tablet:h-[clamp(30px,4.4vh,40px)] tablet:w-[92px] tablet:text-[12.5px] desktop:w-[101px]"
            style={{
              color: other ? blend("var(--color-faint)", "#fff") : "#fff",
              translate: `calc(var(--dx, 0px) * (1 - ${progress})) calc(var(--dy, 0px) * (1 - ${progress}))`,
            }}
          >
            <i className={`absolute inset-x-2 inset-y-0 ${slant}`} style={shapes[kind]} />
            <span className="relative">{process}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}

/** Ties the progress to the scroll position. Returns how to stop. It bypasses React, which would render on every frame. */
function play(scene: HTMLElement, area: HTMLElement) {
  const tiles = [...area.querySelectorAll("li")];

  function measure() {
    scene.style.setProperty("--p", "1");
    const box = area.getBoundingClientRect();
    const columns = box.width > 700 ? 8 : 4;
    const rows = tiles.length / columns;
    const places = tiles.map((tile) => tile.getBoundingClientRect());
    places.forEach((place, i) => {
      const slot = (i * 17 + 5) % tiles.length; // 17 and 40 share no factor, so every slot is used once
      const x = ((slot % columns) * (box.width - place.width)) / (columns - 1);
      const y = (Math.floor(slot / columns) * (box.height - place.height)) / (rows - 1);
      tiles[i]?.style.setProperty("--dx", `${box.left + x - place.left}px`);
      tiles[i]?.style.setProperty("--dy", `${box.top + y - place.top}px`);
    });
    scrub();
  }

  function scrub() {
    const { top, height } = scene.getBoundingClientRect();
    const t = Math.min(1, Math.max(0, (-top / (height - innerHeight) - 0.1) / 0.6));
    scene.style.setProperty("--p", String(t * t * (3 - 2 * t)));
  }

  const listeners = new AbortController();
  const { signal } = listeners;
  let frame = 0;
  addEventListener("scroll", () => {
    cancelAnimationFrame(frame);
    frame = requestAnimationFrame(scrub);
  }, { passive: true, signal });
  addEventListener("resize", measure, { signal });
  document.fonts.ready.then(() => signal.aborted || measure());
  measure();

  return () => {
    listeners.abort();
    cancelAnimationFrame(frame);
    scene.style.removeProperty("--p");
  };
}
