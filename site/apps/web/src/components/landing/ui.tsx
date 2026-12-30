import Link from "next/link";
import type { ComponentProps, CSSProperties, ReactNode } from "react";

export const wrap = "mx-auto w-[calc(100%-40px)] max-w-[1200px] tablet:w-[calc(100%-48px)]";
export const section = `${wrap} mt-[clamp(120px,16vw,220px)]`;
export const small = "text-[14px]";
/** The slanted tile of the brand. */
export const slant = "rounded-[7px] border -skew-x-24";

const sizes = {
  normal: "text-[34px] leading-[1.02] tracking-[-.045em] tablet:text-[clamp(36px,4.6vw,64px)]",
  huge: "text-[clamp(44px,8vw,116px)] leading-[.96] tracking-[-.048em]",
  column: "text-[clamp(36px,4vw,56px)] leading-[1.02] tracking-[-.045em]",
  half: "text-[clamp(34px,3.6vw,50px)] leading-[1.02] tracking-[-.045em]",
};

export function Heading({ size = "normal", as: Tag = "h2", children, ...rest }: { size?: keyof typeof sizes; as?: "h1" | "h2" } & ComponentProps<"h2">) {
  return (
    <Tag className={`font-semibold text-balance text-bright ${sizes[size]}`} {...rest}>
      {children}
    </Tag>
  );
}

/** The second line of a heading, one step to the right. */
export function Step({ children, style }: { children: ReactNode; style?: CSSProperties }) {
  return (
    <span className="block pl-[.35em] tablet:pl-[.9em]" style={style}>
      {children}
    </span>
  );
}

export function B({ children }: { children: ReactNode }) {
  return <b className="font-medium text-bright">{children}</b>;
}

export function TextLink({ href, children }: { href: string; children: ReactNode }) {
  const style = "text-bright underline decoration-[#555862] underline-offset-4 hover:decoration-current";
  return href.startsWith("/") ? (
    <Link className={style} href={href} prefetch={false}>
      {children}
    </Link>
  ) : (
    <a className={style} href={href}>
      {children}
      <Leaves />
    </a>
  );
}

const panel = "rounded-[14px] border border-edge";
export const output = "font-mono leading-[1.75] text-[#a9abb4] [font-variant-ligatures:none]";

/** Marks a link that leaves the site. */
export function Leaves() {
  return (
    <>
      <span aria-hidden="true"> ↗</span>
      <span className="sr-only"> (on GitHub)</span>
    </>
  );
}

/** A terminal that is read, so it scrolls and takes the focus. */
export function Terminal({ label, className = "", children }: { label: string; className?: string; children: ReactNode }) {
  return (
    <div className={`overflow-auto bg-panel ${panel} ${className}`} tabIndex={0} role="region" aria-label={label}>
      <pre className={`px-6 py-[22px] text-[12px] tablet:text-[13px] ${output}`}>{children}</pre>
    </div>
  );
}

/** A terminal with a title bar, for the picture at the top of the page. */
export function Window({ title, note, className, children }: { title: string; note?: string; className: string; children: ReactNode }) {
  return (
    <div className={`glass absolute overflow-hidden rounded-[14px] backdrop-blur-xl backdrop-brightness-[.45] backdrop-saturate-150 ${className}`}>
      <div className="flex items-center gap-2 border-b border-white/10 px-5 py-3.5 font-mono text-[13px] leading-none text-bright">
        {[1, 2, 3].map((i) => (
          <i key={i} className="size-[11px] rounded-full bg-white/15" />
        ))}
        <span className="ml-2">{title}</span>
        {note && <small className="ml-2 text-[length:inherit] text-faint">{note}</small>}
      </div>
      <pre className={`px-5 py-[22px] text-[10.5px] tablet:text-[13px] ${output}`}>{children}</pre>
    </div>
  );
}

/** The heading of a table in a terminal. */
export function Dim({ children }: { children: ReactNode }) {
  return <span className="text-faint">{children}</span>;
}

/** The part of an output that the text talks about. */
export function Point({ children }: { children: ReactNode }) {
  return <span className="text-lilac">{children}</span>;
}
