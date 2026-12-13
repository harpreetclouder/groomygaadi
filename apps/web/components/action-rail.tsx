"use client";

import Image from "next/image";
import { useRef } from "react";
import { LazyRevealText } from "@/components/lazy-enhance";
import { VISIT_STEPS } from "@/lib/visit-story";

const clips = VISIT_STEPS.filter((step) => step.kind === "photo").map((step) => ({
  src: step.src,
  kicker: step.railKicker,
  title: step.railTitle,
  alt: step.alt,
}));

export function ActionRail() {
  const scroller = useRef<HTMLDivElement>(null);

  const move = (direction: number) => {
    const node = scroller.current;
    if (!node) return;
    node.scrollBy({ left: direction * Math.min(340, node.clientWidth * 0.72), behavior: "smooth" });
  };

  return (
    <div className="relative">
      <div
        ref={scroller}
        className="flex snap-x snap-mandatory gap-4 overflow-x-auto pb-2 [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
      >
        {clips.map((clip) => (
          <article
            key={clip.src}
            className="group relative h-[26rem] w-[15.5rem] shrink-0 snap-start overflow-hidden rounded-[1.15rem] border border-line bg-surface-sunken md:h-[30rem] md:w-[17.5rem]"
          >
            <Image
              src={clip.src}
              alt={clip.alt}
              fill
              sizes="280px"
              className="object-cover object-[center_28%] transition-transform duration-700 ease-out group-hover:scale-[1.04]"
            />
            <div className="absolute inset-0 bg-gradient-to-t from-(--gg-graphite-950)/90 via-(--gg-graphite-950)/20 to-transparent" />
            <div className="absolute inset-x-0 top-5 px-5">
              <p className="type-label text-(--gg-paper-100)/80">
                <LazyRevealText text={clip.kicker} mode="word" />
              </p>
              <h3 className="mt-2 font-display text-[1.85rem] leading-[1.05] tracking-[-0.03em] text-(--gg-paper-50)">
                <LazyRevealText text={clip.title.split(" ").slice(0, -1).join(" ")} mode="word" />{" "}
                <span className="text-accent">
                  <LazyRevealText text={String(clip.title.split(" ").slice(-1))} mode="word" delayMs={80} />
                </span>
              </h3>
            </div>
            <span
              aria-hidden="true"
              className="absolute left-1/2 top-1/2 flex h-14 w-14 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full border border-(--gg-paper-50)/40 bg-(--gg-graphite-950)/45 text-(--gg-paper-50) backdrop-blur-sm transition-transform duration-300 group-hover:scale-105"
            >
              <svg viewBox="0 0 20 20" className="ml-0.5 h-5 w-5 fill-current">
                <path d="M7 4.8v10.4L16 10 7 4.8Z" />
              </svg>
            </span>
          </article>
        ))}
      </div>

      <button
        type="button"
        aria-label="Previous visit photos"
        onClick={() => move(-1)}
        className="absolute left-0 top-1/2 hidden h-11 w-11 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full border border-line bg-surface text-fg shadow-lg focus-visible:focus-ring md:flex"
      >
        ‹
      </button>
      <button
        type="button"
        aria-label="Next visit photos"
        onClick={() => move(1)}
        className="absolute right-0 top-1/2 hidden h-11 w-11 translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full border border-line bg-surface text-fg shadow-lg focus-visible:focus-ring md:flex"
      >
        ›
      </button>
    </div>
  );
}
