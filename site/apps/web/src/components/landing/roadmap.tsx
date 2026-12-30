import { Mark } from "@/components/brand";
import { roadmap, type Topic } from "@/lib/roadmap";

import { lineOf, Spine, VersionTile } from "./flow";
import { Heading, section, Step, TextLink } from "./ui";

/** The map of /roadmap without its entries. */
export function Roadmap() {
  return (
    <section className={`${section} scroll-mt-24`} id="roadmap">
      <Heading>
        Observe first. <Step>Act later.</Step>
      </Heading>
      <div className="mt-12 flex flex-col desktop:mt-6 desktop:items-center">
        <Mark className="h-[30px] w-[62px]" />
      </div>
      <ol>
        {roadmap.versions.map((version) => {
          const half = Math.ceil(version.topics.length / 2);
          return (
            <li key={version.number} className={`relative grid pt-9 last:[&>i]:bottom-5 tablet:grid-cols-[320px_1fr_1fr] tablet:items-center desktop:grid-cols-[1fr_300px_1fr] ${lineOf(version)}`}>
              <Spine version={version} />
              <h3 className="relative max-tablet:mb-3 desktop:col-start-2">
                <VersionTile version={version} href={`/roadmap#${version.number}`} />
              </h3>
              <Topics topics={version.topics.slice(0, half)} className="desktop:col-start-1 desktop:row-start-1 desktop:[direction:rtl]" />
              <Topics topics={version.topics.slice(half)} />
            </li>
          );
        })}
      </ol>
      <p className="mt-12 max-w-[34em] tablet:ml-auto">
        A version ships when its exit criteria are met and measured, so there are no dates.{" "}
        <TextLink href="/roadmap">Open the map</TextLink>
      </p>
    </section>
  );
}

function Topics({ topics, className = "" }: { topics: Topic[]; className?: string }) {
  return (
    <ul className={`text-[16px] max-tablet:pl-10 desktop:grid desktop:gap-2.5 desktop:twigs ${className}`}>
      {topics.map(({ name }) => (
        <li key={name} className="desktop:px-3">
          <span className="[direction:ltr]">{name}</span>
        </li>
      ))}
    </ul>
  );
}
