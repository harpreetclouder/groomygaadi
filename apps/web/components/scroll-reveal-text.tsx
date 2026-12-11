"use client";

import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";

const OBSERVER_OPTIONS: IntersectionObserverInit = {
  threshold: 0.2,
  rootMargin: "0px 0px -10% 0px",
};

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
  { immediate = false, once = false, reducedMotion = false }: { immediate?: boolean; once?: boolean; reducedMotion?: boolean },
): boolean {
  const [active, setActive] = useState(immediate || reducedMotion);

  useEffect(() => {
    if (immediate || reducedMotion) {
      setActive(true);
      return;
    }

    const node = ref.current;
    if (!node) return;

    const observer = new IntersectionObserver((entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) {
          setActive(true);
          if (once) observer.unobserve(entry.target);
        } else if (!once) {
          setActive(false);
        }
      }
    }, OBSERVER_OPTIONS);

    observer.observe(node);
    return () => observer.disconnect();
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
  cursor = false,
  once = false,
  immediate = false,
  className = "",
}: ScrollRevealTextProps) {
  const rootRef = useRef<HTMLSpanElement>(null);
  const reducedMotion = useReducedMotion();
  const active = useInViewTrigger(rootRef, { immediate, once, reducedMotion });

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

  const [step, setStep] = useState<number>(() => (reducedMotion ? Number.MAX_SAFE_INTEGER : 0));
  const [done, setDone] = useState<boolean>(reducedMotion);

  useEffect(() => {
    if (reducedMotion) {
      setStep(Number.MAX_SAFE_INTEGER);
      setDone(true);
      return;
    }

    if (!active) {
      if (!once) {
        setStep(0);
        setDone(false);
      }
      return;
    }

    let timer: ReturnType<typeof setTimeout> | undefined;
    let interval: ReturnType<typeof setInterval> | undefined;
    let rafId: number | undefined;

    if (mode === "number") {
      if (!parsedNumber || parsedNumber.target === 0) {
        timer = setTimeout(() => {
          setStep(0);
          setDone(true);
        }, delayMs);
        return () => {
          if (timer) clearTimeout(timer);
        };
      }

      const duration = Math.max(240, speedMs ?? 520);
      timer = setTimeout(() => {
        const start = performance.now();
        const tick = (now: number) => {
          const progress = Math.min(1, (now - start) / duration);
          const eased = 1 - Math.pow(1 - progress, 3);
          const current = Math.round(eased * parsedNumber.target);
          setStep(current);
          if (progress < 1) {
            rafId = requestAnimationFrame(tick);
          } else {
            setDone(true);
          }
        };
        rafId = requestAnimationFrame(tick);
      }, delayMs);

      return () => {
        if (timer) clearTimeout(timer);
        if (rafId) cancelAnimationFrame(rafId);
      };
    }

    const total = tokens.length;
    const defaultSpeed = mode === "char" ? 24 : mode === "word" ? 36 : 90;
    const intervalMs = Math.max(8, speedMs ?? defaultSpeed);

    timer = setTimeout(() => {
      let current = 0;
      interval = setInterval(() => {
        current += 1;
        setStep(current);
        if (current >= total) {
          if (interval) clearInterval(interval);
          setDone(true);
        }
      }, intervalMs);
    }, delayMs);

    return () => {
      if (timer) clearTimeout(timer);
      if (interval) clearInterval(interval);
    };
  }, [active, delayMs, mode, once, parsedNumber, reducedMotion, speedMs, tokens.length]);

  const renderedVisual = () => {
    if (reducedMotion) return text;

    if (mode === "number") {
      if (!parsedNumber) return text;
      const value = active ? Math.min(step, parsedNumber.target) : 0;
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
    return (
      <>
        {visibleText}
        {cursor && !done ? (
          <span
            aria-hidden="true"
            className="ml-0.5 inline-block h-[0.85em] w-[2px] animate-pulse bg-accent align-middle"
          />
        ) : null}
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
    <div
      ref={ref}
      className={className}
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
