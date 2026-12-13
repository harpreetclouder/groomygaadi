"use client";

import { useEffect, useState, type ReactNode } from "react";
import type {
  DrawLineProps,
  ImageMaskRevealProps,
  ScrollRevealProps,
  ScrollRevealTextProps,
} from "@/components/scroll-reveal-text";

type MotionModule = typeof import("@/components/scroll-reveal-text");
type HomeMotionModule = typeof import("@/components/home-motion");

function scheduleIdle(run: () => void): () => void {
  if (typeof window === "undefined") return () => undefined;
  if ("requestIdleCallback" in window) {
    const id = window.requestIdleCallback(run, { timeout: 900 });
    return () => window.cancelIdleCallback(id);
  }
  const id = globalThis.setTimeout(run, 1);
  return () => globalThis.clearTimeout(id);
}

function useIdleModule<T>(loader: () => Promise<T>): T | null {
  const [mod, setMod] = useState<T | null>(null);

  useEffect(() => {
    let cancelled = false;
    const cancel = scheduleIdle(() => {
      void loader().then((loaded) => {
        if (!cancelled) setMod(loaded);
      });
    });
    return () => {
      cancelled = true;
      cancel();
    };
  }, [loader]);

  return mod;
}

const loadMotion = () => import("@/components/scroll-reveal-text");
const loadHomeMotion = () => import("@/components/home-motion");

/** Full text stays on the current load. Typewriter attaches after idle and runs once. */
export function LazyRevealText(props: ScrollRevealTextProps) {
  const motion = useIdleModule<MotionModule>(loadMotion);
  if (!motion) {
    return <span className={props.className}>{props.text}</span>;
  }
  const ScrollRevealText = motion.ScrollRevealText;
  return <ScrollRevealText once {...props} />;
}

export function LazyDrawLine(props: DrawLineProps) {
  const motion = useIdleModule<MotionModule>(loadMotion);
  if (!motion) {
    return (
      <div aria-hidden="true" className={`relative flex items-center ${props.className ?? ""}`}>
        <div
          className={`h-px w-full ${
            props.dashed ? "border-t border-dashed border-accent/70" : "bg-gradient-to-r from-accent via-accent/60 to-line"
          }`}
        />
        {props.withDot ? <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-accent" /> : null}
      </div>
    );
  }
  const DrawLine = motion.DrawLine;
  return <DrawLine {...props} />;
}

export function LazyScrollReveal({ children, className = "", delayMs }: ScrollRevealProps) {
  const motion = useIdleModule<MotionModule>(loadMotion);
  if (!motion) return <div className={className}>{children}</div>;
  const ScrollReveal = motion.ScrollReveal;
  return (
    <ScrollReveal className={className} delayMs={delayMs} once>
      {children}
    </ScrollReveal>
  );
}

export function LazyImageMaskReveal({ children, className = "" }: ImageMaskRevealProps) {
  const motion = useIdleModule<MotionModule>(loadMotion);
  if (!motion) return <div className={className}>{children}</div>;
  const ImageMaskReveal = motion.ImageMaskReveal;
  return (
    <ImageMaskReveal className={className} once>
      {children}
    </ImageMaskReveal>
  );
}

export function LazyHomeParallax({
  children,
  className = "",
  speed,
}: {
  children: ReactNode;
  className?: string;
  speed?: number;
}) {
  const motion = useIdleModule<HomeMotionModule>(loadHomeMotion);
  if (!motion) return <div className={className}>{children}</div>;
  const HomeParallax = motion.HomeParallax;
  return (
    <HomeParallax className={className} speed={speed}>
      {children}
    </HomeParallax>
  );
}

export function LazyHomeStage({ children, className = "" }: { children: ReactNode; className?: string }) {
  const motion = useIdleModule<HomeMotionModule>(loadHomeMotion);
  if (!motion) return <div className={className}>{children}</div>;
  const HomeStage = motion.HomeStage;
  return <HomeStage className={className}>{children}</HomeStage>;
}

