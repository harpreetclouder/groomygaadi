"use client";

import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";

const OBSERVER_OPTIONS: IntersectionObserverInit = {
  threshold: 0.05,
  rootMargin: "0px 0px -4% 0px",
};

function nodeIsInView(node: Element): boolean {
  const rect = node.getBoundingClientRect();
  const viewH = window.innerHeight || document.documentElement.clientHeight;
  const viewW = window.innerWidth || document.documentElement.clientWidth;
  if (rect.width <= 0 || rect.height <= 0) return false;
  const overlapY = Math.min(rect.bottom, viewH * 0.96) - Math.max(rect.top, 0);
  const overlapX = Math.min(rect.right, viewW) - Math.max(rect.left, 0);
  return overlapY >= Math.max(1, Math.min(rect.height * 0.05, 12)) && overlapX > 0;
}

const visibilityWatchers = new Set<() => void>();
let visibilityTimer: number | null = null;

function watchVisibility(sync: () => void): () => void {
  visibilityWatchers.add(sync);
  if (visibilityTimer == null) {
    visibilityTimer = window.setInterval(() => {
      for (const watcher of visibilityWatchers) watcher();
    }, 120);
  }
  return () => {
    visibilityWatchers.delete(sync);
    if (visibilityWatchers.size === 0 && visibilityTimer != null) {
      window.clearInterval(visibilityTimer);
      visibilityTimer = null;
    }
  };
}

function cadenceMs(mode: ScrollRevealTextProps["mode"], speedMs: number | undefined, token: string): number {
  const oldBase = mode === "char" ? 24 : mode === "word" ? 36 : 90;
  const base = mode === "char" ? 58 : mode === "word" ? 128 : 196;
  const scale = speedMs ? Math.min(1.15, Math.max(0.92, speedMs / oldBase)) : 1;
  const jitter = 0.78 + Math.random() * 0.48;
  let ms = base * scale * jitter;
  if (/^\s+$/.test(token)) ms += 64 + Math.random() * 56;
  if (/[.!?,;:]$/.test(token.trim())) ms += 170 + Math.random() * 150;
  return Math.round(ms);
}

function useReducedMotion(): boolean {
  const [reduced, setReduced] = useState(false);

  useEffect(() => {
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    setReduced(mq.matches);
    const onChange = (event: MediaQueryListEvent) => setReduced(event.matches);
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, []);

  return reduced;
}

function useInViewTrigger(
  ref: React.RefObject<Element | null>,
  {
    immediate = false,
    once = false,
    reducedMotion = false,
    startActive = true,
  }: { immediate?: boolean; once?: boolean; reducedMotion?: boolean; startActive?: boolean },
): boolean {
  // Current load stays visible; intersection then drives the later motion pass.
  const [active, setActive] = useState(immediate || reducedMotion || startActive);

  useEffect(() => {
    if (immediate || reducedMotion) {
      setActive(true);
      return;
    }

    const node = ref.current;
    if (!node) return;

    let frame = 0;
    let stopped = false;
    const stop = () => {
      if (stopped) return;
      stopped = true;
      if (frame) cancelAnimationFrame(frame);
      window.removeEventListener("scroll", schedule, true);
      window.removeEventListener("resize", schedule);
      observer.disconnect();
    };
    const sync = () => {
      frame = 0;
      if (stopped) return;
      const visible = nodeIsInView(node);
      if (visible) {
        setActive(true);
        if (once) stop();
      } else if (!once) {
        setActive(false);
      }
    };
    const schedule = () => {
      if (stopped || frame) return;
      frame = requestAnimationFrame(sync);
    };

    // Layout rect is the source of truth. Some browsers never deliver IntersectionObserver
    // callbacks when the page uses overflow clipping, which would freeze the typewriter.
    const observer = new IntersectionObserver(() => schedule(), OBSERVER_OPTIONS);
    observer.observe(node);
    sync();
    window.addEventListener("scroll", schedule, { passive: true, capture: true });
    window.addEventListener("resize", schedule);
    const unwatch = watchVisibility(sync);
    return () => {
      unwatch();
      stop();
    };
  }, [ref, immediate, once, reducedMotion]);

  return active;
}

export interface ScrollRevealTextProps {
  text: string;
  mode: "char" | "word" | "line" | "number";
  speedMs?: number;
  delayMs?: number;
  cursor?: boolean;
  once?: boolean;
  immediate?: boolean;
  className?: string;
}

export function ScrollRevealText({
  text,
  mode,
  speedMs,
  delayMs = 0,
  cursor,
  once = true,
  immediate = false,
  className = "",
}: ScrollRevealTextProps) {
  const rootRef = useRef<HTMLSpanElement>(null);
  const reducedMotion = useReducedMotion();
  // Keep observing after the first pass so leaving the viewport can pause the caret in place.
  // Observe even for immediate hero lines so scrolling away can pause the pass.
  const inView = useInViewTrigger(rootRef, { immediate: false, once: false, reducedMotion, startActive: immediate });
  const startedRef = useRef(false);
  const pausedRef = useRef(false);
  void once;
  const timersRef = useRef<{
    timer?: ReturnType<typeof setTimeout>;
    interval?: ReturnType<typeof setInterval>;
    rafId?: number;
  }>({});

  const tokens = useMemo(() => {
    if (mode === "char") return Array.from(text);
    if (mode === "word") return text.split(/(\s+)/);
    if (mode === "line") return text.split("\n");
    return [text];
  }, [text, mode]);

  const parsedNumber = useMemo(() => {
    if (mode !== "number") return null;
    const match = text.match(/^(.*?)(\d+)(.*)$/);
    if (!match) return null;
    return {
      prefix: match[1] ?? "",
      digits: match[2] ?? "0",
      target: Number.parseInt(match[2] ?? "0", 10),
      suffix: match[3] ?? "",
    };
  }, [text, mode]);

  // Keep the current load instance: first paint shows the full string, then the typewriter runs.
  const [step, setStep] = useState<number>(Number.MAX_SAFE_INTEGER);
  const [done, setDone] = useState(true);
  const [armed, setArmed] = useState(false);
  const [paused, setPaused] = useState(false);

  useEffect(() => {
    setArmed(true);
  }, []);

  useEffect(() => {
    const nextPaused = startedRef.current && !done && !reducedMotion && !inView;
    pausedRef.current = nextPaused;
    setPaused(nextPaused);
  }, [done, inView, reducedMotion, step]);

  useEffect(() => {
    return () => {
      const timers = timersRef.current;
      if (timers.timer) clearTimeout(timers.timer);
      if (timers.interval) clearInterval(timers.interval);
      if (timers.rafId) cancelAnimationFrame(timers.rafId);
    };
  }, []);

  useEffect(() => {
    if (!armed) return;

    if (reducedMotion) {
      setStep(Number.MAX_SAFE_INTEGER);
      setDone(true);
      return;
    }

    // Start once. Leaving the viewport pauses in place; returning resumes the same pass.
    if (startedRef.current) return;
    if (!immediate && !inView) return;

    startedRef.current = true;
    setStep(0);
    setDone(false);

    const wait = (fn: () => void, ms: number) => {
      timersRef.current.timer = setTimeout(() => {
        if (pausedRef.current) {
          wait(fn, 90);
          return;
        }
        fn();
      }, ms);
    };

    if (mode === "number") {
      if (!parsedNumber || parsedNumber.target === 0) {
        wait(() => {
          setStep(0);
          setDone(true);
        }, delayMs);
        return;
      }

      const duration = Math.max(860, (speedMs ?? 520) * 1.7);
      wait(() => {
        let elapsed = 0;
        let last = performance.now();
        const tick = (now: number) => {
          if (!pausedRef.current) elapsed += now - last;
          last = now;
          const progress = Math.min(1, elapsed / duration);
          const eased = 1 - Math.pow(1 - progress, 3);
          const current = Math.round(eased * parsedNumber.target);
          setStep(current);
          if (progress < 1) {
            timersRef.current.rafId = requestAnimationFrame(tick);
          } else {
            setDone(true);
          }
        };
        timersRef.current.rafId = requestAnimationFrame(tick);
      }, delayMs);
      return;
    }

    const total = tokens.length;
    let current = 0;
    const stepOnce = () => {
      current += 1;
      setStep(current);
      if (current >= total) {
        setDone(true);
        return;
      }
      wait(stepOnce, cadenceMs(mode, speedMs, tokens[current - 1] ?? ""));
    };
    wait(stepOnce, delayMs);
  }, [armed, delayMs, immediate, inView, mode, parsedNumber, reducedMotion, speedMs, tokens]);

  const renderedVisual = () => {
    if (!armed || reducedMotion || !startedRef.current) return text;

    if (mode === "number") {
      if (!parsedNumber) return text;
      const value = Math.min(step, parsedNumber.target);
      const formatted = String(value).padStart(parsedNumber.digits.length, "0");
      return `${parsedNumber.prefix}${formatted}${parsedNumber.suffix}`;
    }

    if (mode === "line") {
      return tokens.map((line, index) => {
        const visible = index < step;
        return (
          <span
            key={index}
            className="block transition-[opacity,transform] duration-500 ease-out"
            style={{
              opacity: visible ? 1 : 0,
              transform: visible ? "translateY(0)" : "translateY(8px)",
            }}
          >
            {line}
          </span>
        );
      });
    }

    const visibleText = tokens.slice(0, step).join("");
    const showCaret =
      !done && (mode === "char" || mode === "word") && (cursor !== false || paused);
    return (
      <>
        {visibleText}
        {showCaret ? <span aria-hidden="true" className="gg-type-caret" /> : null}
      </>
    );
  };

  return (
    <span ref={rootRef} className={`relative inline-block ${className}`}>
      <span className="sr-only">{text}</span>
      <span aria-hidden="true" className="invisible select-none">
        {text}
      </span>
      <span aria-hidden="true" className="absolute inset-0">
        {renderedVisual()}
      </span>
    </span>
  );
}

export interface ImageMaskRevealProps {
  children: ReactNode;
  delayMs?: number;
  once?: boolean;
  className?: string;
}

export function ImageMaskReveal({
  children,
  delayMs = 0,
  once = false,
  className = "",
}: ImageMaskRevealProps) {
  const ref = useRef<HTMLDivElement>(null);
  const reducedMotion = useReducedMotion();
  const visible = useInViewTrigger(ref, { once, reducedMotion });

  return (
    <div ref={ref} className={className}>
      <div
        style={
          reducedMotion
            ? undefined
            : {
                clipPath: visible ? "inset(0 0 0% 0)" : "inset(0 0 100% 0)",
                transition: `clip-path 780ms cubic-bezier(0.22, 1, 0.36, 1) ${delayMs}ms`,
                willChange: "clip-path",
              }
        }
      >
        {children}
      </div>
    </div>
  );
}

export interface DrawLineProps {
  className?: string;
  delayMs?: number;
  immediate?: boolean;
  dashed?: boolean;
  withDot?: boolean;
}

export function DrawLine({
  className = "",
  delayMs = 0,
  immediate = false,
  dashed = false,
  withDot = false,
}: DrawLineProps) {
  const ref = useRef<HTMLDivElement>(null);
  const reducedMotion = useReducedMotion();
  const active = useInViewTrigger(ref, { immediate, once: false, reducedMotion });

  return (
    <div ref={ref} aria-hidden="true" className={`relative flex items-center ${className}`}>
      <div
        className={`h-px w-full origin-left transition-[transform,opacity] duration-700 ease-out ${
          dashed ? "border-t border-dashed border-accent/70" : "bg-gradient-to-r from-accent via-accent/60 to-line"
        }`}
        style={{
          transform: active ? "scaleX(1)" : "scaleX(0)",
          opacity: active ? 1 : 0,
          transitionDelay: reducedMotion ? "0ms" : `${delayMs}ms`,
        }}
      />
      {withDot ? (
        <span
          className="h-1.5 w-1.5 shrink-0 rounded-full bg-accent shadow-[0_0_10px_2px_var(--gg-color-accent)] transition-opacity duration-500"
          style={{
            opacity: active ? 1 : 0,
            transitionDelay: reducedMotion ? "0ms" : `${delayMs + 420}ms`,
          }}
        />
      ) : null}
    </div>
  );
}

export interface ScrollRevealProps {
  children: ReactNode;
  delayMs?: number;
  once?: boolean;
  className?: string;
}

export function ScrollReveal({
  children,
  delayMs = 0,
  once = false,
  className = "",
}: ScrollRevealProps) {
  const ref = useRef<HTMLDivElement>(null);
  const reducedMotion = useReducedMotion();
  const visible = useInViewTrigger(ref, { once, reducedMotion });

  return (
    <div
      ref={ref}
      className={className}
      style={
        reducedMotion
          ? undefined
          : {
              opacity: visible ? 1 : 0,
              transform: visible ? "translateY(0)" : "translateY(14px)",
              transition: `opacity 540ms cubic-bezier(0.22, 1, 0.36, 1) ${delayMs}ms, transform 540ms cubic-bezier(0.22, 1, 0.36, 1) ${delayMs}ms`,
            }
      }
    >
      {children}
    </div>
  );
}
