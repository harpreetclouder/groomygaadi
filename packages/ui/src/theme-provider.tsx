"use client";

import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";

export type ThemeMode = "light" | "dark" | "system";
export type ResolvedTheme = "light" | "dark";

const STORAGE_KEY = "gg-theme";

/**
 * Inline script to run in <head> before first paint so there is zero flash of the wrong theme.
 */
export const THEME_INIT_SCRIPT = `(function(){try{var m=localStorage.getItem("${STORAGE_KEY}");if(m!=="light"&&m!=="dark"&&m!=="system"){m="system";}var r=m==="system"?(window.matchMedia("(prefers-color-scheme: dark)").matches?"dark":"light"):m;document.documentElement.dataset.theme=r;document.documentElement.dataset.themeMode=m;}catch(e){}})();`;

type ThemeContextValue = {
  mode: ThemeMode;
  resolved: ResolvedTheme;
  setMode: (next: ThemeMode) => void;
};

const ThemeContext = createContext<ThemeContextValue | null>(null);

function resolveMode(mode: ThemeMode): ResolvedTheme {
  if (mode === "light" || mode === "dark") return mode;
  if (typeof window !== "undefined" && window.matchMedia("(prefers-color-scheme: dark)").matches) {
    return "dark";
  }
  return "light";
}

function applyToDom(mode: ThemeMode): ResolvedTheme {
  const resolved = resolveMode(mode);
  if (typeof document !== "undefined") {
    document.documentElement.dataset.theme = resolved;
    document.documentElement.dataset.themeMode = mode;
  }
  return resolved;
}

export function ThemeProvider({ children }: { children: ReactNode }) {
  const [mode, setModeState] = useState<ThemeMode>("system");
  const [resolved, setResolved] = useState<ResolvedTheme>("light");

  useEffect(() => {
    let initial: ThemeMode = "system";
    try {
      const saved = window.localStorage.getItem(STORAGE_KEY);
      if (saved === "light" || saved === "dark" || saved === "system") {
        initial = saved;
      }
    } catch {
      // Ignore storage errors.
    }
    setModeState(initial);
    setResolved(applyToDom(initial));
  }, []);

  useEffect(() => {
    if (mode !== "system" || typeof window === "undefined") return;
    const mq = window.matchMedia("(prefers-color-scheme: dark)");
    const onChange = () => setResolved(applyToDom("system"));
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, [mode]);

  const setMode = useCallback((next: ThemeMode) => {
    setModeState(next);
    setResolved(applyToDom(next));
    try {
      window.localStorage.setItem(STORAGE_KEY, next);
    } catch {
      // Ignore storage errors.
    }
  }, []);

  const value = useMemo(() => ({ mode, resolved, setMode }), [mode, resolved, setMode]);
  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme(): ThemeContextValue {
  const ctx = useContext(ThemeContext);
  if (!ctx) {
    throw new Error("useTheme must be used within a ThemeProvider");
  }
  return ctx;
}

export function ThemeToggle({ className = "" }: { className?: string }) {
  const { mode, setMode } = useTheme();
  const [mounted, setMounted] = useState(false);

  useEffect(() => setMounted(true), []);
  const active: ThemeMode = mounted ? mode : "system";

  const btn = (selected: boolean) =>
    `inline-flex h-7 w-7 cursor-pointer items-center justify-center rounded-xs transition-colors focus-visible:focus-ring ${
      selected ? "bg-surface-sunken text-fg-accent" : "text-fg-tertiary hover:text-fg"
    }`;

  return (
    <div
      role="radiogroup"
      aria-label="Theme"
      className={`inline-flex items-center rounded-xs border border-line bg-surface p-0.5 ${className}`}
    >
      <button
        type="button"
        role="radio"
        aria-checked={active === "light"}
        aria-label="Light theme"
        title="Light theme"
        onClick={() => setMode("light")}
        className={btn(active === "light")}
      >
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.75" className="h-3.5 w-3.5" aria-hidden="true">
          <circle cx="10" cy="10" r="3.5" />
          <path strokeLinecap="round" d="M10 2.5v1.75M10 15.75v1.75M2.5 10h1.75M15.75 10h1.75M4.7 4.7l1.25 1.25M14.05 14.05l1.25 1.25M15.3 4.7l-1.25 1.25M5.95 14.05l-1.25 1.25" />
        </svg>
      </button>
      <button
        type="button"
        role="radio"
        aria-checked={active === "system"}
        aria-label="System theme"
        title="System theme"
        onClick={() => setMode("system")}
        className={btn(active === "system")}
      >
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.75" className="h-3.5 w-3.5" aria-hidden="true">
          <rect x="3" y="4" width="14" height="10" rx="1.5" />
          <path strokeLinecap="round" d="M7.5 16.5h5" />
        </svg>
      </button>
      <button
        type="button"
        role="radio"
        aria-checked={active === "dark"}
        aria-label="Dark theme"
        title="Dark theme"
        onClick={() => setMode("dark")}
        className={btn(active === "dark")}
      >
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.75" className="h-3.5 w-3.5" aria-hidden="true">
          <path strokeLinecap="round" strokeLinejoin="round" d="M15.5 12.2A5.75 5.75 0 0 1 7.8 4.5a6.25 6.25 0 1 0 7.7 7.7Z" />
        </svg>
      </button>
    </div>
  );
}
