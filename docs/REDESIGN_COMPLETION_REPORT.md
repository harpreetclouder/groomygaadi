# GroomyGaadi — Redesign Completion Report

**Date:** 2026-12-10
**Branch:** `sprint-2/booking`
**Brand Foundation:** CALIBRATED (`Newsreader`, `Archivo`, self-hosted `Chivo Mono`, Graphite / Warm Paper / Silver / Marigold `#EE9010`, sharp `2px`/`4px` geometry)
**Visual Reference:** OrderBlock (`https://order-block.com/`, `https://order-block.com/app/orderblock`)

## 1. Delivered Scope
- **Design System & Theming (`packages/ui`):**
  - Restored CALIBRATED typography (`Newsreader`, `Archivo`, self-hosted `Chivo Mono`) and `2px`/`4px` geometry in `packages/ui/src/tokens.css` and `apps/web/app/fonts.ts`, while adding `--gg-color-surface-raised` and full dual-theme mappings (`:root` paper light, `[data-theme="dark"], [data-surface="instrument"]` graphite dark).
  - Created central `ThemeProvider`, `useTheme`, `ThemeToggle` (3-way `Light | System | Dark` segmented `radiogroup`), and zero-flash `THEME_INIT_SCRIPT` in `packages/ui/src/theme-provider.tsx`.
- **Navigation (`apps/web/components/site-header.tsx`):**
  - Upgraded public navigation with `Services`, `How it works`, `Why GroomyGaadi`, `Service areas`, `Account`, `Book a service`, 3-way `ThemeToggle`, active route states, and an accessible mobile menu drawer.
- **Scroll Storytelling & Motion (`apps/web/components/scroll-reveal-text.tsx`):**
  - `ScrollRevealText` with 4 differentiated modes: `char` (hero headline), `word` (descriptions), `line` (section headings), `number` (numeric readouts) — zero-CLS layout reservation, full DOM text for screen readers/SEO, `IntersectionObserver` cleanup, and `prefers-reduced-motion: reduce` support.
  - `ImageMaskReveal` (GPU `clip-path` entrance on scroll), `DrawLine` (left-to-right animated line with glowing marigold tip), and `ScrollReveal`.
- **Customer Homepage (`apps/web/app/page.tsx`):**
  - Redesigned with "Car care, without the garage visit.", architectural grid backdrop, boxed highlight + animated dashed underline, `<HeroElevation />`, masked establishing band, and sections `01`–`06` (`#how`, `#why`, `#services`, `#areas`, `#pricing`, `#reviews`) backed by live catalogue data.
- **Role-Specific Shells (`apps/mechanic`, `apps/ops`):**
  - `apps/mechanic`: outdoor high-contrast (`data-contrast="high"`) shell with 48px+ glove-friendly targets, zero animations, and honest Sprint 3 status.
  - `apps/ops`: compact (`data-density="compact"`) operations & workshop control shell with `ThemeProvider`, `THEME_INIT_SCRIPT`, and `ThemeToggle`, and honest Sprint 2/4 status.

## 2. Verification & QA Results
- **Typecheck:** `pnpm -r typecheck` — PASS (5/5 projects).
- **Unit tests:** `pnpm --filter @groomygaadi/ui test` — PASS (10/10 tests).
- **Production builds:** `apps/web` (8 routes), `apps/mechanic` (2 routes), `apps/ops` (2 routes) — ALL PASS.
- **Visual QA (`http://localhost:3000/`):**
  - Light theme (Desktop): verified — warm paper canvas, graphite type, marigold accents, 3-way toggle active.
  - Dark theme (Desktop): verified — precision graphite instrument canvas, marigold highlight box + glowing dashed underline, SVG car elevation grid.
  - Mobile (390 px): verified — `scrollWidth === innerWidth` (`390 === 390`), zero horizontal overflow.

## 3. Honest Outstanding Items
- **Booking, Tracking, Estimates, Workshop, and Dispatch flows:** Backend APIs and UI routes are scheduled for Sprints 2–4; no fake operational data was introduced.
- **Lighthouse audit:** Not yet executed in this session (requires running Lighthouse CLI against production build); all performance foundations (zero external animation libs, zero-CLS text reservation, `display: swap` fonts, `next/image` optimization) are in place.
- **Imagery spec gap:** Interim brand images remain 1024 px (3200 px masters still tracked in `DESIGN_SYSTEM.md` §13).
