"use client";

import Link from "next/link";
import { HeroLifecycleCarousel } from "@/components/hero-lifecycle-carousel";
import { LazyDrawLine, LazyHomeStage, LazyRevealText } from "@/components/lazy-enhance";

const benefits = [
  { label: "Price shown for your exact model", icon: "scope" },
  { label: "Inspection before extra work", icon: "inspect" },
  { label: "You approve every added rupee", icon: "approve" },
  { label: "Live arrival, from dispatch to handover", icon: "track" },
] as const;

function BenefitIcon({ name }: { name: (typeof benefits)[number]["icon"] }) {
  const common = "h-4 w-4 stroke-current";
  if (name === "scope") {
    return (
      <svg viewBox="0 0 20 20" fill="none" className={common} aria-hidden="true">
        <path d="M4 14.5 10 4l6 10.5H4Z" strokeWidth="1.4" />
        <path d="M10 9.2v2.4" strokeWidth="1.4" />
      </svg>
    );
  }
  if (name === "inspect") {
    return (
      <svg viewBox="0 0 20 20" fill="none" className={common} aria-hidden="true">
        <circle cx="9" cy="9" r="4.2" strokeWidth="1.4" />
        <path d="m12.4 12.4 3.2 3.2" strokeWidth="1.4" />
      </svg>
    );
  }
  if (name === "approve") {
    return (
      <svg viewBox="0 0 20 20" fill="none" className={common} aria-hidden="true">
        <path d="M4.5 10.2 8.2 14l7.3-8" strokeWidth="1.5" />
      </svg>
    );
  }
  return (
    <svg viewBox="0 0 20 20" fill="none" className={common} aria-hidden="true">
      <rect x="6.2" y="3.4" width="7.6" height="13.2" rx="1.4" strokeWidth="1.4" />
      <path d="M9 14.6h2" strokeWidth="1.4" />
    </svg>
  );
}

export function HomeHero() {
  return (
    <section className="relative isolate">
      <div aria-hidden="true" className="hero-stage-grid pointer-events-none absolute inset-0" />
      <div className="relative mx-auto grid w-full max-w-[88rem] items-center gap-8 px-margin py-8 sm:gap-10 sm:py-10 lg:min-h-[calc(100dvh-var(--gg-header-h))] lg:grid-cols-[1.05fr_0.95fr] lg:gap-12 lg:py-10">
        <div className="flex max-w-2xl flex-col gap-6 sm:gap-7">
          <p className="type-label text-fg-accent">
            <LazyRevealText text="South Bangalore · Doorstep car service" mode="word" immediate />
          </p>
          <h1 className="type-display-l text-fg md:type-display-xl">
            <LazyRevealText text="See actual" mode="char" speedMs={22} immediate cursor={false} />{" "}
            <span className="hero-mark">
              <LazyRevealText text="doorstep service" mode="char" speedMs={22} delayMs={180} immediate cursor={false} />
            </span>
            <br />
            <span className="text-fg-accent">
              <LazyRevealText text="before a wrench turns." mode="char" speedMs={22} delayMs={420} immediate cursor />
            </span>
          </h1>
          <LazyDrawLine dashed withDot delayMs={520} immediate className="max-w-sm" />

          <ul className="flex flex-col gap-3">
            {benefits.map((item) => (
              <li key={item.label} className="flex items-center gap-3 type-body text-fg-secondary">
                <span className="inline-flex h-8 w-8 items-center justify-center rounded-full border border-line bg-surface text-fg-accent">
                  <BenefitIcon name={item.icon} />
                </span>
                <LazyRevealText text={item.label} mode="word" immediate delayMs={520} />
              </li>
            ))}
          </ul>

          <div className="flex flex-wrap items-center gap-4">
            <Link
              href="/services"
              className="glow-cta inline-flex h-control-l items-center gap-2 rounded-xs border border-accent-edge bg-accent px-6 type-body font-semibold text-fg-on-accent transition-all hover:bg-accent-hover focus-visible:focus-ring"
            >
              <LazyRevealText text="Book a service" mode="word" immediate delayMs={640} />
              <span aria-hidden="true">→</span>
            </Link>
            <Link
              href="#how"
              className="inline-flex h-control-l items-center gap-2 rounded-xs px-2 type-body font-semibold text-fg-secondary transition-colors hover:text-fg focus-visible:focus-ring"
            >
              <span className="inline-flex h-8 w-8 items-center justify-center rounded-full border border-line" aria-hidden="true">
                ▶
              </span>
              <LazyRevealText text="See how a visit works" mode="word" immediate delayMs={700} />
            </Link>
          </div>
        </div>

        <LazyHomeStage className="hero-stage relative z-[2] mx-auto h-[clamp(28rem,calc(100dvh-var(--gg-header-h)-6rem),36rem)] w-full max-w-none max-lg:sticky max-lg:top-[calc(var(--gg-header-h)+0.45rem)] sm:h-[clamp(30rem,calc(100dvh-var(--gg-header-h)-5rem),40rem)] lg:relative lg:h-[clamp(32rem,calc(100dvh-var(--gg-header-h)-4.5rem),42rem)] lg:max-w-[min(28.5rem,100%)]">
          <div aria-hidden="true" className="hero-stage-glow pointer-events-none absolute inset-8" />
          <HeroLifecycleCarousel />
        </LazyHomeStage>
        <div aria-hidden="true" className="max-lg:h-[62svh] lg:hidden" />
      </div>
    </section>
  );
}
