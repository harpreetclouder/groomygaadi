"use client";

import Image from "next/image";
import { useEffect, useMemo, useRef, useState } from "react";
import { VISIT_STEPS } from "@/lib/visit-story";

const SLIDES = VISIT_STEPS;

const STEP_DEG = 360 / SLIDES.length;
const INTERVAL_MS = 3400;
const WIPE_MS = 720;
const SWIPE_PX = 40;

function usePrefersReducedMotion() {
  const [reduced, setReduced] = useState(false);

  useEffect(() => {
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    const sync = () => setReduced(mq.matches);
    sync();
    mq.addEventListener("change", sync);
    return () => mq.removeEventListener("change", sync);
  }, []);

  return reduced;
}

function useMinWidth(px: number) {
  const [matches, setMatches] = useState<boolean | null>(null);

  useEffect(() => {
    const mq = window.matchMedia(`(min-width: ${px}px)`);
    const sync = () => setMatches(mq.matches);
    sync();
    mq.addEventListener("change", sync);
    return () => mq.removeEventListener("change", sync);
  }, [px]);

  return matches;
}

function SlideCard({
  slide,
  slideIndex,
  active,
  photoClass,
  copyClass,
}: {
  slide: (typeof SLIDES)[number];
  slideIndex: number;
  active: boolean;
  photoClass: string;
  copyClass: string;
}) {
  return (
    <div className="flex h-full flex-col overflow-hidden rounded-[1.7rem] bg-surface">
      <div className="flex items-center justify-between border-b border-line bg-surface px-4 py-3">
        <p className="type-readout-s text-fg-accent">{slide.kicker}</p>
        <span className="h-2 w-2 rounded-full bg-accent" />
      </div>
      <div className="relative min-h-0 flex-1">
        <Image
          src={slide.src}
          alt={active ? slide.alt : ""}
          fill
          sizes="(max-width: 1023px) 92vw, 280px"
          className={`${photoClass} ${slide.kind === "screen" ? "hero-slide-screen object-contain object-top bg-canvas" : "object-cover object-[center_28%]"}`}
          priority={slideIndex === 0}
        />
      </div>
      <div className={`${copyClass} flex flex-col gap-2 p-4`}>
        <p className="type-title-s">{slide.title}</p>
        <p className="type-body-s text-fg-secondary">{slide.body}</p>
        <div className="mt-1 grid grid-cols-3 gap-1.5 sm:gap-2">
          {slide.chips.map((chip, chipIndex) => (
            <span
              key={chip}
              className={`type-caption min-w-0 rounded-xs border px-1 py-1 text-center leading-tight sm:px-2 ${
                chipIndex <= slide.activeChip
                  ? "border-accent/40 bg-surface-accent text-fg-accent"
                  : "border-line text-fg-tertiary"
              }`}
            >
              {chip}
            </span>
          ))}
        </div>
      </div>
    </div>
  );
}

function HeroCylinder() {
  const desktop = useMinWidth(1024);
  const reduced = usePrefersReducedMotion();
  const [index, setIndex] = useState(0);
  const [paused, setPaused] = useState(false);

  useEffect(() => {
    if (desktop === false || paused || reduced) return;
    const id = window.setInterval(() => {
      setIndex((current) => current + 1);
    }, INTERVAL_MS);
    return () => window.clearInterval(id);
  }, [desktop, paused, reduced]);

  const cardTransform = (slideIndex: number, isActive: boolean, isNear: boolean) => {
    if (reduced) {
      if (slideIndex === 0) return "translateZ(0)";
      if (slideIndex === 1) return "translate3d(-16%, 6%, 0) rotate(-6deg) scale(0.92)";
      return "translateZ(0) scale(0.9)";
    }
    const depth = isActive ? 48 : isNear ? -22 : 0;
    const scale = isActive ? 1 : isNear ? 0.9 : 0.82;
    return `rotateY(${slideIndex * STEP_DEG}deg) translateZ(calc(var(--hero-cylinder-radius) + ${depth}px)) scale(${scale})`;
  };

  const active = ((index % SLIDES.length) + SLIDES.length) % SLIDES.length;
  const ringStyle = useMemo(
    () => ({
      transform: reduced ? undefined : `rotateY(${-index * STEP_DEG}deg)`,
    }),
    [index, reduced],
  );

  return (
    <div
      className={`hero-cylinder ${paused ? "is-paused" : ""}`}
      tabIndex={0}
      role="region"
      aria-label="Booking lifecycle photos"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onPointerEnter={() => setPaused(true)}
      onPointerLeave={() => setPaused(false)}
      onFocusCapture={() => setPaused(true)}
      onBlurCapture={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget as Node | null)) {
          setPaused(false);
        }
      }}
    >
      <div className="hero-cylinder-ring" style={ringStyle}>
        {SLIDES.map((slide, slideIndex) => {
          const offset = (slideIndex - active + SLIDES.length) % SLIDES.length;
          const isActive = offset === 0;
          const isNear = offset === 1 || offset === SLIDES.length - 1;
          return (
            <figure
              key={slide.kicker}
              className={`hero-cylinder-card ${isActive ? "is-active" : ""} ${isNear ? "is-near" : ""}`}
              style={{
                transform: cardTransform(slideIndex, isActive, isNear),
                opacity: reduced ? (slideIndex < 2 ? (slideIndex === 0 ? 1 : 0.92) : 0) : undefined,
              }}
              aria-hidden={!isActive}
            >
              <SlideCard
                slide={slide}
                slideIndex={slideIndex}
                active={isActive}
                photoClass="hero-cylinder-photo"
                copyClass="hero-cylinder-copy"
              />
            </figure>
          );
        })}
      </div>
      <p className="sr-only" aria-live="polite">
        {SLIDES[active]?.title}
      </p>
    </div>
  );
}

function HeroDeck() {
  const desktop = useMinWidth(1024);
  const reduced = usePrefersReducedMotion();
  const [index, setIndex] = useState(0);
  const [paused, setPaused] = useState(false);
  const [leaving, setLeaving] = useState<number | null>(null);
  const drag = useRef<{ x: number; y: number; id: number } | null>(null);
  const wipeTimer = useRef<number | null>(null);
  const resumeTimer = useRef<number | null>(null);

  const active = ((index % SLIDES.length) + SLIDES.length) % SLIDES.length;

  const clearTimers = () => {
    if (wipeTimer.current) window.clearTimeout(wipeTimer.current);
    if (resumeTimer.current) window.clearTimeout(resumeTimer.current);
    wipeTimer.current = null;
    resumeTimer.current = null;
  };

  const goTo = (next: number) => {
    const target = ((next % SLIDES.length) + SLIDES.length) % SLIDES.length;
    if (target === active || leaving !== null) return;
    if (reduced) {
      setIndex(target);
      return;
    }
    setLeaving(active);
    wipeTimer.current = window.setTimeout(() => {
      setIndex(target);
      setLeaving(null);
      wipeTimer.current = null;
    }, WIPE_MS);
  };

  useEffect(() => () => clearTimers(), []);

  useEffect(() => {
    if (desktop !== false || paused || reduced || leaving !== null) return;
    const id = window.setInterval(() => {
      goTo(active + 1);
    }, INTERVAL_MS);
    return () => window.clearInterval(id);
  }, [desktop, paused, reduced, leaving, active]);

  const hold = () => {
    if (resumeTimer.current) window.clearTimeout(resumeTimer.current);
    setPaused(true);
  };

  const releaseSoon = () => {
    if (resumeTimer.current) window.clearTimeout(resumeTimer.current);
    resumeTimer.current = window.setTimeout(() => setPaused(false), 1400);
  };

  return (
    <div
      className={`hero-deck ${paused ? "is-paused" : ""} ${leaving !== null ? "is-advancing" : ""}`}
      tabIndex={0}
      role="region"
      aria-roledescription="carousel"
      aria-label="Booking visit sequence"
      onPointerDown={(event) => {
        hold();
        drag.current = { x: event.clientX, y: event.clientY, id: event.pointerId };
      }}
      onPointerUp={(event) => {
        const start = drag.current;
        drag.current = null;
        if (start && start.id === event.pointerId) {
          const dx = event.clientX - start.x;
          const dy = event.clientY - start.y;
          if (Math.abs(dx) > SWIPE_PX && Math.abs(dx) > Math.abs(dy)) {
            goTo(active + (dx < 0 ? 1 : -1));
          }
        }
        releaseSoon();
      }}
      onPointerCancel={() => {
        drag.current = null;
        releaseSoon();
      }}
      onFocusCapture={hold}
      onBlurCapture={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget as Node | null)) {
          releaseSoon();
        }
      }}
      onKeyDown={(event) => {
        if (event.key === "ArrowRight") {
          event.preventDefault();
          goTo(active + 1);
        }
        if (event.key === "ArrowLeft") {
          event.preventDefault();
          goTo(active - 1);
        }
      }}
    >
      <div className="hero-deck-hud">
        <div className="flex items-center justify-between gap-3">
          <p className="type-readout-s text-fg-accent">Visit sequence</p>
          <p className="type-readout-s text-fg">
            {String(active + 1).padStart(2, "0")} / {String(SLIDES.length).padStart(2, "0")}
          </p>
        </div>
        <div className="hero-deck-meter" role="tablist" aria-label="Visit steps">
          {SLIDES.map((slide, slideIndex) => {
            const done = slideIndex < active;
            const current = slideIndex === active;
            return (
              <button
                key={slide.kicker}
                type="button"
                role="tab"
                aria-selected={current}
                aria-label={slide.title}
                className={`hero-deck-seg ${done ? "is-done" : ""} ${current ? "is-current" : ""}`}
                onClick={() => goTo(slideIndex)}
              >
                <span key={current ? `fill-${active}-${leaving ?? "idle"}` : "idle"} />
              </button>
            );
          })}
        </div>
      </div>

      <div className="hero-deck-stack">
        <span className="hero-deck-scan" aria-hidden="true" />
        {SLIDES.map((slide, slideIndex) => {
          const offset = (slideIndex - active + SLIDES.length) % SLIDES.length;
          const depth = offset > 2 ? "hidden" : String(offset);
          const isActive = offset === 0;
          return (
            <figure
              key={slide.kicker}
              className={`hero-deck-card ${isActive ? "is-active" : ""} ${leaving === slideIndex ? "is-leaving" : ""}`}
              data-depth={depth}
              aria-hidden={!isActive}
            >
              <SlideCard
                slide={slide}
                slideIndex={slideIndex}
                active={isActive}
                photoClass="hero-deck-photo"
                copyClass="hero-deck-copy"
              />
            </figure>
          );
        })}
      </div>
      <p className="sr-only" aria-live="polite">
        {SLIDES[active]?.title}
      </p>
    </div>
  );
}

export function HeroLifecycleCarousel() {
  return (
    <div className="hero-lifecycle absolute inset-0">
      <div className="hidden h-full lg:block">
        <HeroCylinder />
      </div>
      <div className="h-full lg:hidden">
        <HeroDeck />
      </div>
    </div>
  );
}
