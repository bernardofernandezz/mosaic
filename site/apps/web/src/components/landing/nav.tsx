import Link from "next/link";

import { Brand } from "@/components/brand";
import { repository } from "@/lib/links";

import { wrap } from "./ui";

const item = "px-[9px] py-[11px] text-[15px] hover:text-bright tablet:px-3";

export function Nav() {
  return (
    <header className="sticky top-0 z-10 h-16 bg-ground/88 backdrop-blur-md">
      <div className={`${wrap} flex h-full items-center justify-between`}>
        <a href="#top" aria-label="MOSAIC, top of the page">
          <Brand />
        </a>
        <nav className="-mr-3 flex gap-1" aria-label="Main">
          <Link className={item} href="/docs">
            Docs
          </Link>
          <a className={`${item} hidden tablet:block`} href="#roadmap">
            Roadmap
          </a>
          <a className={item} href={repository}>
            GitHub
          </a>
          <a className={`${item} hidden min-[371px]:block`} href="#install">
            Install
          </a>
        </nav>
      </div>
    </header>
  );
}
