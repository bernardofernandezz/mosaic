"use client";

import { type ComponentType, type CSSProperties, useEffect, useRef, useSyncExternalStore } from "react";

import { grind, type Lens, refracts, slope } from "@/components/glass";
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

// The page is laid out sorted, so without scripts or with reduced motion the result is all there is.
// When pinned, play() drives only compositor properties (transform and opacity) on active tiles, skipping idle ones.
const travel = 1.6; // widths of the screen that the pane moves
const paneWidth = "clamp(110px, 17vw, 260px)";
const rim = 60;
const padX = 2; // displacement normals point strictly inward horizontally; 2px covers the 0.6px blur
const padY = 20; // > (scale / 2) * sin(24deg) = 18

const finalShapes: Record<Kind, CSSProperties> = {
  running: { background: "var(--color-tint)", borderColor: "var(--color-tint-edge)" },
  leftover: { background: "var(--color-ground)", borderColor: "var(--color-bright)" },
  other: { background: "#111318", borderColor: "transparent" },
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
    <section ref={scene} id="agents" className="group/scene relative mt-24 data-pinned:h-[200vh]" data-pinned={pinned || undefined} aria-labelledby="sort">
      <div className="top-0 overflow-clip group-data-pinned/scene:sticky group-data-pinned/scene:h-svh">
        <div className={`${wrap} flex h-full flex-col gap-[22px] pt-[72px] tablet:gap-[clamp(28px,5vh,56px)] tablet:pt-[84px]`}>
          <Heading size="huge" id="sort">
            Forty processes.{" "}
            <Step>
              <span data-step>Three agents.</span>
            </Step>
          </Heading>
          <div ref={area} className="grid gap-[clamp(12px,2.2vh,22px)]">
            {groups.map((group) => (
              <Row key={group.name} pinned={pinned} {...group} />
            ))}
          </div>
        </div>
        {pinned && <Pane />}
      </div>
      {/* The navigation leads to the result, not to the shuffled start. */}
      <span id="sorted" className="absolute top-0 group-data-pinned/scene:top-auto group-data-pinned/scene:bottom-[100svh]" />
    </section>
  );
}

/**
 * The pane crosses the edges of the window, so the filtered layer stays clamped inside the viewport and content bounds.
 * While inside those bounds its width, map offset and clip polygon stay constant and only translate3d moves.
 */
function Pane() {
  return (
    <div className="pointer-events-none absolute inset-0 overflow-clip" aria-hidden="true">
      <svg className="absolute size-0">
        <filter id="sweep" colorInterpolationFilters="sRGB" filterUnits="userSpaceOnUse" x="0" y="0" width="1" height="1">
          <feImage y={-rim} preserveAspectRatio="none" result="map" />
          <feDisplacementMap in="SourceGraphic" in2="map" scale="88" xChannelSelector="R" yChannelSelector="G" />
          <feGaussianBlur stdDeviation="0.6" />
        </filter>
      </svg>
      <div className="invisible absolute top-0 left-0 [contain:strict] will-change-transform" data-bends />
      <div
        className="glass sweep absolute inset-y-0 left-0 -skew-x-24 will-change-transform"
        data-skin
        style={{ width: paneWidth }}
      />
    </div>
  );
}

function Row({ name, note, icon: Icon, kind, processes, pinned }: Group & { pinned: boolean }) {
  const other = kind === "other";
  return (
    <div className="grid items-center gap-2 tablet:grid-cols-[250px_1fr] tablet:gap-5">
      <p
        data-label
        className={`flex items-center gap-2 text-[14px] leading-[1.35] tablet:text-[15px] ${other ? "col-span-full mt-2" : "tablet:grid tablet:grid-cols-[24px_1fr] tablet:gap-x-3.5 tablet:gap-y-0"}`}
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
            data-kind={kind}
            className="relative grid h-[27px] place-items-center font-mono text-[11px] leading-none font-medium group-data-pinned/scene:will-change-transform tablet:h-[clamp(30px,4.4vh,40px)] tablet:w-[92px] tablet:text-[12.5px] desktop:w-[101px]"
            style={{ color: other ? "var(--color-faint)" : "#fff" }}
          >
            <i className={`absolute inset-x-2 inset-y-0 ${slant}`} style={finalShapes[kind]} />
            {pinned && (
              <i
                data-shuf
                className={`absolute inset-x-2 inset-y-0 ${slant} bg-raised ${other ? "border-transparent" : "border-raised"}`}
              />
            )}
            <span className="relative" data-txt>
              {process}
            </span>
          </li>
        ))}
      </ul>
    </div>
  );
}

/** Ties the progress to the scroll position. Returns how to stop. It bypasses React, which would render on every frame. */
function play(scene: HTMLElement, area: HTMLElement) {
  const tiles = [...area.querySelectorAll<HTMLLIElement>("li")];
  const shufs = tiles.map((tile) => tile.querySelector<HTMLElement>("[data-shuf]"));
  const texts = tiles.map((tile) => tile.querySelector<HTMLElement>("[data-txt]"));
  const isOther = tiles.map((tile) => tile.dataset.kind === "other");
  const labels = [...area.querySelectorAll<HTMLElement>("[data-label]")];
  const heading = scene.querySelector<HTMLElement>("#sort");
  const stepEl = scene.querySelector<HTMLElement>("[data-step]");
  const bends = scene.querySelector<HTMLElement>("[data-bends]");
  const skin = scene.querySelector<HTMLElement>("[data-skin]");
  const filter = scene.querySelector("filter");
  const map = scene.querySelector("feImage");

  const n = tiles.length;
  const dx = new Float32Array(n);
  const dy = new Float32Array(n);
  const at = new Float32Array(n);
  const lastQ = new Float32Array(n).fill(-1);

  const canRefract = refracts();
  let lens: Lens | undefined;
  let lensKey = "";
  let scrollRange = 1;
  let viewW = innerWidth;
  let stageH = innerHeight;
  let skinW = 0;
  let boxT = 0;
  let boxB = 0;
  let boxH = 1;
  let contentL = 0;
  let contentR = innerWidth;
  let areaW = 0;
  let areaH = 0;
  let lastP = -1;
  let lastLabelOp = -1;
  let lastW = -1;
  let lastMapX = NaN;
  let lastClip = "";
  let bendsActive = false;
  let hasTransforms = false;

  // Compositing opaque bg-raised at opacity (1 - own) over the sorted shape is algebraically identical to color-mix(in srgb).
  function applyTile(i: number, q: number) {
    lastQ[i] = q;
    const own = q * q * (3 - 2 * q);
    const inv = 1 - own;
    tiles[i].style.transform = inv === 0 ? "translate3d(0,0,0)" : `translate3d(${(dx[i] * inv).toFixed(2)}px,${(dy[i] * inv).toFixed(2)}px,0)`;
    const shuf = shufs[i];
    if (shuf) shuf.style.opacity = String(inv);
    if (isOther[i]) {
      const txt = texts[i];
      if (txt) {
        if (own === 1) {
          txt.style.color = "";
          txt.style.opacity = "1";
        } else {
          txt.style.color = "#fff";
          txt.style.opacity = String(0.51 + 0.49 * inv);
        }
      }
    }
  }

  function ensureLens() {
    if (!canRefract || !skin || !bends || !filter || !map) return;
    const mapH = Math.round(stageH) + 2 * rim;
    const key = `${skinW}x${mapH}`;
    if (key !== lensKey) {
      // Longer than the window so only the sides bend; 8x downscale preserves the smooth quadratic rim.
      lens = grind(skinW, mapH, 0, rim, 8);
      lensKey = key;
      if (lens) {
        map.setAttribute("width", String(lens.width));
        map.setAttribute("height", String(lens.height));
        map.setAttribute("href", lens.map);
      }
    }
    bends.style.top = `${boxT}px`;
    bends.style.height = `${boxH}px`;
    filter.setAttribute("height", String(boxH));
    map.setAttribute("y", String(-rim - boxT));
    lastW = -1;
    lastMapX = NaN;
    lastClip = "";
  }

  function measure(checkUnchanged = false) {
    if (checkUnchanged) {
      const b = area.getBoundingClientRect();
      if (Math.abs(b.width - areaW) < 0.5 && Math.abs(b.height - areaH) < 0.5) return;
    }
    if (hasTransforms) {
      for (let i = 0; i < n; i++) tiles[i].style.transform = "";
    }
    viewW = innerWidth;
    const sceneRect = scene.getBoundingClientRect();
    scrollRange = Math.max(1, sceneRect.height - innerHeight);
    const stage = (scene.firstElementChild ?? scene).getBoundingClientRect();
    stageH = stage.height;
    const box = area.getBoundingClientRect();
    areaW = box.width;
    areaH = box.height;
    const headBox = heading ? heading.getBoundingClientRect() : box;
    const columns = box.width > 700 ? 8 : 4;
    const rows = n / columns;
    const places = tiles.map((tile) => tile.getBoundingClientRect());

    for (let i = 0; i < n; i++) {
      const place = places[i];
      const slot = (i * 17 + 5) % n; // 17 and 40 share no factor, so every slot is used once
      const x = ((slot % columns) * (box.width - place.width)) / (columns - 1);
      const y = (Math.floor(slot / columns) * (box.height - place.height)) / (rows - 1);
      dx[i] = box.left + x - place.left;
      dy[i] = box.top + y - place.top;
      // The pane is slanted, so it reaches the lower tiles later.
      const pos = box.left + x + place.width / 2 + slope * (box.top + y - stage.top - stageH / 2);
      at[i] = Math.min(1, Math.max(0, pos / viewW));
    }

    boxT = Math.max(0, Math.floor(Math.min(headBox.top, box.top) - stage.top - padY));
    boxB = Math.min(Math.ceil(stageH), Math.ceil(Math.max(headBox.bottom, box.bottom) - stage.top + padY));
    boxH = Math.max(1, boxB - boxT);
    contentL = Math.max(0, Math.floor(Math.min(headBox.left, box.left) - 44));
    contentR = Math.min(viewW, Math.ceil(Math.max(headBox.right, box.right) + 44));

    if (skin) skinW = skin.offsetWidth;
    if (sceneRect.top <= innerHeight * 1.2 || lens) ensureLens();

    hasTransforms = true;
    lastP = -1;
    lastLabelOp = -1;
    lastQ.fill(-1);
    scrub();
  }

  function scrub() {
    const top = scene.getBoundingClientRect().top;
    const t = Math.min(1, Math.max(0, (-top / scrollRange - 0.05) / 0.8));
    const p = t * t * (3 - 2 * t);
    if (p === lastP) return;
    lastP = p;

    if (stepEl) stepEl.style.opacity = String(0.16 + 0.84 * p);

    const labelOp = p <= 0.6 ? 0 : p >= 1 ? 1 : (p - 0.6) * 2.5;
    if (labelOp !== lastLabelOp) {
      lastLabelOp = labelOp;
      const op = String(labelOp);
      for (let i = 0; i < labels.length; i++) labels[i].style.opacity = op;
    }

    const pt = p * travel;
    for (let i = 0; i < n; i++) {
      const raw = (pt - at[i]) * 2.2;
      const q = raw <= 0 ? 0 : raw >= 1 ? 1 : raw;
      if (q !== lastQ[i]) applyTile(i, q);
    }

    const front = pt * viewW;
    if (skin) skin.style.translate = `${(front - skinW).toFixed(2)}px 0`;

    if (!canRefract || !bends || !map || !filter) return;
    if (p > 0 && p < 1 && !lens) ensureLens();
    if (!lens) return;

    const midY = stageH / 2;
    const xTopR = front - slope * (boxT - midY);
    const xTopL = xTopR - skinW;
    const xBotR = front - slope * (boxB - midY);
    const xBotL = xBotR - skinW;

    if (p <= 0 || p >= 1 || xTopR <= contentL || xBotL >= contentR) {
      if (bendsActive) {
        bends.style.backdropFilter = "";
        bends.style.visibility = "hidden";
        bendsActive = false;
      }
      return;
    }

    const boxL = Math.max(contentL, xBotL - padX);
    const boxR = Math.min(contentR, xTopR + padX);
    const boxW = Math.ceil(boxR - boxL);
    bends.style.transform = `translate3d(${boxL.toFixed(2)}px,0,0)`;

    if (boxW !== lastW) {
      bends.style.width = `${boxW}px`;
      filter.setAttribute("width", String(boxW));
      lastW = boxW;
    }
    const mapX = +(front - skinW - lens.lean - boxL).toFixed(2);
    if (mapX !== lastMapX) {
      map.setAttribute("x", String(mapX));
      lastMapX = mapX;
    }
    const clip = `polygon(${(xTopL - boxL).toFixed(1)}px 0,${(xTopR - boxL).toFixed(1)}px 0,${(xBotR - boxL).toFixed(1)}px 100%,${(xBotL - boxL).toFixed(1)}px 100%)`;
    if (clip !== lastClip) {
      bends.style.clipPath = clip;
      lastClip = clip;
    }
    if (!bendsActive) {
      bends.style.visibility = "visible";
      bends.style.backdropFilter = "url(#sweep)";
      bendsActive = true;
    }
  }

  const listeners = new AbortController();
  const { signal } = listeners;
  let frame = 0;
  let idleId = 0;
  addEventListener(
    "scroll",
    () => {
      if (frame) return;
      frame = requestAnimationFrame(() => {
        frame = 0;
        scrub();
      });
    },
    { passive: true, signal },
  );
  addEventListener("resize", () => measure(false), { signal });
  document.fonts.ready.then(() => {
    if (!signal.aborted) measure(true);
  });
  measure(false);

  if (canRefract && !lens) {
    const schedule = window.requestIdleCallback ?? ((cb: () => void) => window.setTimeout(cb, 250));
    idleId = schedule(() => {
      if (!signal.aborted && !lens) ensureLens();
    });
  }

  return () => {
    listeners.abort();
    cancelAnimationFrame(frame);
    if (idleId) (window.cancelIdleCallback ?? clearTimeout)(idleId);
    for (let i = 0; i < n; i++) applyTile(i, 1);
    if (stepEl) stepEl.style.opacity = "";
    for (let i = 0; i < labels.length; i++) labels[i].style.opacity = "";
  };
}
