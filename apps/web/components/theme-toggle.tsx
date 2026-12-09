"use client";

import { useEffect, useState } from "react";

type Theme = "light" | "dark";

const STORAGE_KEY = "gg-theme";

function readInitialTheme(): Theme {
  if (typeof document === "undefined") return "light";
  return document.documentElement.dataset.theme === "dark" ? "dark" : "light";
}

function applyTheme(next: Theme) {
  document.documentElement.dataset.theme = next;
  try {
    window.localStorage.setItem(STORAGE_KEY, next);
  } catch {
    // Ignore storage errors in restricted browsing modes.
  }
}

export function ThemeToggle() {
  const [theme, setTheme] = useState<Theme>("light");
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setTheme(readInitialTheme());
    setMounted(true);
  }, []);

  function select(next: Theme) {
    setTheme(next);
    applyTheme(next);
  }

  const active = mounted ? theme : "light";

  return (
    <div
      role="radiogroup"
      aria-label="Theme"
      className="inline-flex items-center rounded-full border border-line bg-surface p-0.5"
    >
      <button
        type="button"
        role="radio"
        aria-checked={active === "light"}
        aria-label="Light theme"
        title="Light theme"
        onClick={() => select("light")}
        className={`inline-flex h-7 w-7 cursor-pointer items-center justify-center rounded-full transition-colors focus-visible:focus-ring ${
          active === "light"
            ? "bg-surface-sunken text-fg-accent"
            : "text-fg-tertiary hover:text-fg"
        }`}
      >
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.75" className="h-3.5 w-3.5" aria-hidden="true">
          <circle cx="10" cy="10" r="3.5" />
          <path strokeLinecap="round" d="M10 2.5v1.75M10 15.75v1.75M2.5 10h1.75M15.75 10h1.75M4.7 4.7l1.25 1.25M14.05 14.05l1.25 1.25M15.3 4.7l-1.25 1.25M5.95 14.05l-1.25 1.25" />
        </svg>
      </button>
      <button
        type="button"
        role="radio"
        aria-checked={active === "dark"}
        aria-label="Dark theme"
        title="Dark theme"
        onClick={() => select("dark")}
        className={`inline-flex h-7 w-7 cursor-pointer items-center justify-center rounded-full transition-colors focus-visible:focus-ring ${
          active === "dark"
            ? "bg-surface-sunken text-fg-accent"
            : "text-fg-tertiary hover:text-fg"
        }`}
      >
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.75" className="h-3.5 w-3.5" aria-hidden="true">
          <path strokeLinecap="round" strokeLinejoin="round" d="M15.5 12.2A5.75 5.75 0 0 1 7.8 4.5a6.25 6.25 0 1 0 7.7 7.7Z" />
        </svg>
      </button>
    </div>
  );
}
