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
  className?: string;
  /** Render immediately without waiting for intersection (e.g. above-the-fold hero). */
  immediate?: boolean;
};

/**
 * Lazy scroll-triggered typewriter effect.
 * Keeps the full text in an sr-only span for SEO and screen readers, while
 * typing characters visually once the element scrolls into view.
 */
export function TypewriterText({ text, speedMs = 28, className, immediate = false }: TypewriterProps) {
  const ref = useRef<HTMLSpanElement | null>(null);
  const [started, setStarted] = useState(immediate);
  const [count, setCount] = useState(0);
  const [done, setDone] = useState(false);

  useEffect(() => {
    if (prefersReducedMotion()) {
      setCount(text.length);
      setDone(true);
      setStarted(true);
      return;
    }
    if (immediate) {
      setStarted(true);
      return;
    }
    const el = ref.current;
    if (!el || typeof IntersectionObserver === "undefined") {
      setStarted(true);
      return;
    }
    const io = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting)) {
          setStarted(true);
          io.disconnect();
        }
      },
      { threshold: 0.2 },
    );
    io.observe(el);
    return () => io.disconnect();
  }, [immediate, text.length]);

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
        {!done ? (
          <span className="ml-0.5 inline-block h-[0.85em] w-[0.08em] translate-y-[0.08em] animate-pulse bg-accent align-baseline" />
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
      { threshold: 0.12, rootMargin: "0px 0px -40px 0px" },
    );
    io.observe(el);
    return () => io.disconnect();
  }, []);

  return (
    <div
      ref={ref}
      style={{ transitionDelay: `${delayMs}ms` }}
      className={`transition-all duration-500 ease-out motion-reduce:transition-none ${
        visible ? "translate-y-0 opacity-100" : "translate-y-4 opacity-0"
      } ${className}`}
    >
      {children}
    </div>
  );
}
