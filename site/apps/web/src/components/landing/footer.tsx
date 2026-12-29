import Link from "next/link";

import { onGitHub, repository } from "@/lib/links";

import { small, wrap } from "./ui";

const links = {
  Docs: "/docs",
  Changelog: onGitHub("CHANGELOG.md"),
  Security: onGitHub("SECURITY.md"),
  Contributing: onGitHub("CONTRIBUTING.md"),
  GitHub: repository,
};

export function Footer() {
  return (
    <footer className={`border-t border-line pt-7 pb-9 ${small}`}>
      <div className={`${wrap} flex flex-wrap justify-between gap-x-10 gap-y-4`}>
        <p className="max-w-[44em]">
          Apache License 2.0. Claude, Codex and OpenCode are trademarks of their owners, who are not affiliated with MOSAIC.
        </p>
        <nav className="flex flex-wrap gap-x-[22px]" aria-label="Footer">
          {Object.entries(links).map(([name, href]) => (
            <Link key={name} className="py-1 hover:text-bright" href={href}>
              {name}
            </Link>
          ))}
        </nav>
      </div>
    </footer>
  );
}
