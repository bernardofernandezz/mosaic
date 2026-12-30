import Link from "next/link";

import { onGitHub, repository } from "@/lib/links";

import { Leaves, small, wrap } from "./ui";

const links = {
  Docs: "/docs",
  Roadmap: "/roadmap",
  Changelog: onGitHub("CHANGELOG.md"),
  Security: "/docs/user/security",
  Contributing: onGitHub("CONTRIBUTING.md"),
  GitHub: repository,
};

export function Footer() {
  return (
    <footer className={`border-t border-line pt-7 pb-28 tablet:pb-9 ${small}`}>
      <div className={`${wrap} flex flex-wrap justify-between gap-x-10 gap-y-4`}>
        <p className="max-w-[44em]">
          Apache License 2.0. Claude, Codex and OpenCode are trademarks of their owners, who are not affiliated with MOSAIC.
        </p>
        <nav className="flex flex-wrap gap-x-[22px]" aria-label="Footer">
          {Object.entries(links).map(([name, href]) => (
            <Link key={name} className="py-2.5 hover:text-bright" href={href} prefetch={false}>
              {name}
              {href.startsWith("http") && <Leaves />}
            </Link>
          ))}
        </nav>
      </div>
    </footer>
  );
}
