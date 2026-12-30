"use client";

import { type CSSProperties, useEffect, useId, useRef, useState } from "react";

export const slope = Math.tan((24 * Math.PI) / 180); // of -skew-x-24, the slant of the brand
const steep = Math.hypot(1, slope);

export type Lens = { width: number; height: number; lean: number; clip: string; map: string };

/**
 * Safari and Firefox accept an SVG filter for the backdrop and then draw nothing, so @supports cannot tell. They keep the
 * frost.
 */
export const refracts = () =>
  navigator.userAgent.includes("Chrome/") && !matchMedia("(prefers-reduced-transparency: reduce)").matches;

/**
 * A pane of glass with the slant of the brand, behind the content of a positioned parent. It bends what is under its rim.
 * It has to stay inside the window: Chromium crops the backdrop there, but not the map, and then shows a mirrored picture.
 */
export function Glass(props: {
  className?: string;
  style?: CSSProperties;
  radius?: number;
  /** How far the rim reaches into the pane, and how far it moves the picture, in pixels. */
  rim?: number;
  bend?: number;
  /** What the glass does to the light, as CSS filters. */
  frost?: string;
}) {
  const { className = "", style, radius = 12, rim = 16, bend = 14, frost = "" } = props;
  const pane = useRef<HTMLSpanElement>(null);
  const size = useRef({ w: 0, h: 0 });
  const [lens, setLens] = useState<Lens>();
  const id = useId();
  const softened = frost.includes("blur(");

  useEffect(() => {
    const element = pane.current;
    if (!element || !refracts()) return;
    const observer = new ResizeObserver(() => {
      const w = element.offsetWidth;
      const h = element.offsetHeight;
      if (!w || (w === size.current.w && h === size.current.h)) return;
      size.current = { w, h };
      setLens(grind(w, h, radius, rim));
    });
    observer.observe(element);
    return () => observer.disconnect();
  }, [radius, rim]);

  return (
    <span ref={pane} className={`pointer-events-none absolute inset-0 ${className}`} style={style} aria-hidden="true">
      {lens && (
        <>
          <svg className="absolute size-0">
            <filter id={id} colorInterpolationFilters="sRGB" filterUnits="userSpaceOnUse" x="0" y="0" width={lens.width} height={lens.height}>
              <feImage href={lens.map} x="0" y="0" width={lens.width} height={lens.height} preserveAspectRatio="none" result="map" />
              <feDisplacementMap in="SourceGraphic" in2="map" scale={bend * 2} xChannelSelector="R" yChannelSelector="G" />
              {!softened && <feGaussianBlur stdDeviation="0.6" />}
            </filter>
          </svg>
          <span
            className="absolute inset-y-0"
            style={{ left: -lens.lean, right: -lens.lean, clipPath: lens.clip, backdropFilter: `${frost} url(#${id})` }}
          />
        </>
      )}
      <span className="glass absolute inset-0 -skew-x-24" style={{ borderRadius: radius, backdropFilter: lens ? undefined : frost || undefined }} />
    </span>
  );
}

/**
 * Makes the displacement map of a slanted tile. A browser applies the map to the upright box around the element and ignores
 * a skew, so the slant is drawn into the map. Red moves the picture sideways, green moves it up and down. The map is smooth,
 * so a large pane can have a small one: "scale" is how many pixels of the pane one pixel of the map stands for.
 */
export function grind(tile: number, height: number, radius: number, rim: number, scale = 1): Lens | undefined {
  const lean = Math.ceil((slope * height) / 2);
  const width = tile + 2 * lean;
  const canvas = document.createElement("canvas");
  canvas.width = Math.round(width / scale);
  canvas.height = Math.round(height / scale);
  const context = canvas.getContext("2d");
  if (!context) return;
  const image = context.createImageData(canvas.width, canvas.height);

  const r = Math.min(radius, height / 2, tile / 2);
  const reach = Math.min(rim, tile / 4); // half of the pane stays clear, however narrow it is
  const depth = (x: number, y: number) => {
    const toSide = (tile / 2 - Math.abs(x + slope * y)) / steep;
    const toEnd = height / 2 - Math.abs(y);
    return toSide < r && toEnd < r ? r - Math.hypot(r - toSide, r - toEnd) : Math.min(toSide, toEnd);
  };
  for (let row = 0; row < canvas.height; row++) {
    for (let column = 0; column < canvas.width; column++) {
      const x = ((column + 0.5) / canvas.width - 0.5) * width;
      const y = ((row + 0.5) / canvas.height - 0.5) * height;
      const outside = Math.min(1, Math.max(0, 1 - depth(x, y) / reach));
      const strength = (outside * outside * reach) / rim; // nothing in the middle, most at the edge
      const right = depth(x + 1, y) - depth(x - 1, y);
      const down = depth(x, y + 1) - depth(x, y - 1);
      const length = Math.hypot(right, down) || 1;
      const i = (row * canvas.width + column) * 4;
      image.data[i] = 128 + (right / length) * strength * 127;
      image.data[i + 1] = 128 + (down / length) * strength * 127;
      image.data[i + 3] = 255;
    }
  }
  context.putImageData(image, 0, 0);

  // The same outline as a skewed box with round corners has.
  const at = (x: number, y: number) => `${lean + x - slope * (y - height / 2)} ${y}`;
  const clip = `path("M${at(r, 0)}L${at(tile - r, 0)}Q${at(tile, 0)} ${at(tile, r)}L${at(tile, height - r)}Q${at(tile, height)} ${at(tile - r, height)}L${at(r, height)}Q${at(0, height)} ${at(0, height - r)}L${at(0, r)}Q${at(0, 0)} ${at(r, 0)}Z")`;
  return { width, height, lean, clip, map: canvas.toDataURL() };
}
