"use client";

import { useEffect, useRef, useState, type ReactNode } from "react";

function prefersReducedMotion(): boolean {
  if (typeof window === "undefined") return false;
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

type TypewriterProps = {
  text: string;
  /** Milliseconds per character. */
  speedMs?: number;
  /** Delay before typing begins once in view. */
  delayMs?: number;
  className?: string;
  /** Render immediately without waiting for intersection (e.g. above-the-fold hero). */
  immediate?: boolean;
  /** Show blinking cursor while typing. */
  cursor?: boolean;
};

/**
 * Lazy scroll-triggered typewriter effect.
 * Keeps the full text in an sr-only span for SEO and screen readers, while
 * typing characters visually once the element scrolls into view.
 */
export function TypewriterText({
  text,
  speedMs = 22,
  delayMs = 0,
  className,
  immediate = false,
  cursor = true,
}: TypewriterProps) {
  const ref = useRef<HTMLSpanElement | null>(null);
  const [inView, setInView] = useState(immediate);
  const [started, setStarted] = useState(false);
  const [count, setCount] = useState(0);
  const [done, setDone] = useState(false);

  useEffect(() => {
    if (prefersReducedMotion()) {
      setCount(text.length);
      setDone(true);
      setInView(true);
      setStarted(true);
      return;
    }
    if (immediate) {
      setInView(true);
      return;
    }
    const el = ref.current;
    if (!el || typeof IntersectionObserver === "undefined") {
      setInView(true);
      return;
    }
    const io = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting)) {
          setInView(true);
          io.disconnect();
        }
      },
      { threshold: 0.25, rootMargin: "0px 0px -12% 0px" },
    );
    io.observe(el);
    return () => io.disconnect();
  }, [immediate, text.length]);

  useEffect(() => {
    if (!inView || started) return;
    if (delayMs <= 0) {
      setStarted(true);
      return;
    }
    const id = window.setTimeout(() => setStarted(true), delayMs);
    return () => window.clearTimeout(id);
  }, [inView, started, delayMs]);

  useEffect(() => {
    if (!started || done) return;
    if (count >= text.length) {
      setDone(true);
      return;
    }
    const id = window.setTimeout(() => setCount((c) => c + 1), speedMs);
    return () => window.clearTimeout(id);
  }, [started, count, done, speedMs, text.length]);

  return (
    <span ref={ref} className={className}>
      <span className="sr-only">{text}</span>
      <span aria-hidden="true">
        {text.slice(0, count)}
        {cursor && started && !done ? (
          <span className="ml-0.5 inline-block h-[0.85em] w-[0.09em] translate-y-[0.08em] animate-pulse bg-accent align-baseline" />
        ) : null}
      </span>
    </span>
  );
}

type ScrollRevealProps = {
  children: ReactNode;
  className?: string;
  delayMs?: number;
};

/**
 * Lazy scroll-reveal container: fades and slides content in once it enters the viewport.
 */
export function ScrollReveal({ children, className = "", delayMs = 0 }: ScrollRevealProps) {
  const ref = useRef<HTMLDivElement | null>(null);
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    if (prefersReducedMotion()) {
      setVisible(true);
      return;
    }
    const el = ref.current;
    if (!el || typeof IntersectionObserver === "undefined") {
      setVisible(true);
      return;
    }
    const io = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting)) {
          setVisible(true);
          io.disconnect();
        }
      },
      { threshold: 0.2, rootMargin: "0px 0px -12% 0px" },
    );
    io.observe(el);
    return () => io.disconnect();
  }, []);

  return (
    <div
      ref={ref}
      style={{ transitionDelay: `${delayMs}ms` }}
      className={`transition-all duration-700 ease-out motion-reduce:transition-none ${
        visible ? "translate-y-0 opacity-100" : "translate-y-6 opacity-0"
      } ${className}`}
    >
      {children}
    </div>
  );
}

type DrawLineProps = {
  className?: string;
  dashed?: boolean;
  withDot?: boolean;
  delayMs?: number;
  immediate?: boolean;
};

/**
 * OrderBlock-inspired animated horizontal line that draws left-to-right on scroll,
 * with an optional glowing accent dot at the leading tip.
 */
export function DrawLine({
  className = "",
  dashed = false,
  withDot = true,
  delayMs = 0,
  immediate = false,
}: DrawLineProps) {
  const ref = useRef<HTMLDivElement | null>(null);
  const [visible, setVisible] = useState(immediate);

  useEffect(() => {
    if (prefersReducedMotion() || immediate) {
      setVisible(true);
      return;
    }
    const el = ref.current;
    if (!el || typeof IntersectionObserver === "undefined") {
      setVisible(true);
      return;
    }
    const io = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting)) {
          setVisible(true);
          io.disconnect();
        }
      },
      { threshold: 0.2, rootMargin: "0px 0px -10% 0px" },
    );
    io.observe(el);
    return () => io.disconnect();
  }, [immediate]);

  return (
    <div ref={ref} aria-hidden="true" className={`relative flex items-center ${className}`}>
      <span
        style={{ transitionDelay: `${delayMs}ms` }}
        className={`block w-full origin-left transition-transform duration-700 ease-out motion-reduce:transition-none ${
          dashed ? "border-b-2 border-dashed border-accent/85" : "h-px bg-gradient-to-r from-accent via-line-emphasis to-line"
        } ${visible ? "scale-x-100" : "scale-x-0"}`}
      />
      {withDot ? (
        <span
          style={{ transitionDelay: `${delayMs + 450}ms` }}
          className={`h-2 w-2 shrink-0 rounded-full bg-accent shadow-[0_0_12px_2px_var(--gg-color-accent)] transition-opacity duration-300 ${
            visible ? "opacity-100" : "opacity-0"
          }`}
        />
      ) : null}
    </div>
  );
}
