import type { ReactNode } from "react";

import { Footer } from "./footer";
import { Nav, type Part } from "./nav";

/** What every page outside of the documents has around its content. */
export function Shell({ parts, children }: { parts?: Part[]; children: ReactNode }) {
  return (
    <div className="overflow-x-clip text-[17px] leading-[1.55] text-pretty text-muted selection:bg-violet selection:text-white tablet:text-[18px] [&_:focus-visible]:outline-2 [&_:focus-visible]:outline-offset-3 [&_:focus-visible]:outline-lilac">
      <a
        className="fixed top-2.5 left-2.5 z-30 -translate-y-20 rounded-[10px] bg-bright px-4 py-2.5 text-ground focus:translate-y-0"
        href="#main"
      >
        Skip to content
      </a>
      <Nav parts={parts} />
      <main id="main">{children}</main>
      <Footer />
    </div>
  );
}
