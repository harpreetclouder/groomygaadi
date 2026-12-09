# GroomyGaadi — Redesign Plan

## Architecture & Shared Contracts
1. **Tokens (`packages/ui/src/tokens.css`):**
   - Restore CALIBRATED typography: `--gg-font-display` (Newsreader), `--gg-font-ui` (Archivo), `--gg-font-mono` (Chivo Mono, self-hosted).
   - Restore sharp geometry: `--gg-radius-xs: 2px`, `--gg-radius-s: 4px`.
   - Dual theme: `:root` (warm paper light) and `[data-theme="dark"], [data-surface="instrument"]` (precision graphite dark), plus `--gg-color-surface-raised`.
2. **Central Theme Architecture (`packages/ui/src/theme-provider.tsx`):**
   - `ThemeProvider` context: `mode: "light" | "dark" | "system"`, `resolved: "light" | "dark"`, `setMode(mode)`.
   - `THEME_INIT_SCRIPT` exported constant for zero-flash `<head>` injection in `apps/web` and `apps/ops`.
   - `ThemeToggle` component (Light / Dark / System segmented radio group).
3. **Scroll Storytelling (`apps/web/components/scroll-reveal-text.tsx`):**
   - `ScrollRevealText`: `mode: "char" | "word" | "line" | "number"`, `speedMs`, `delayMs`, `cursor`, `once`, `immediate`. Zero CLS (reserves exact text dimensions via invisible sizer + absolute overlay or inline span opacity).
   - `ImageMaskReveal`: controlled `clip-path` / mask entrance on scroll.
   - `DrawLine`: left-to-right animated hairline/dashed accent line with glowing marigold tip.
4. **Navigation (`apps/web/components/site-header.tsx`):**
   - Public nav: GroomyGaadi wordmark, Services, How it works, Why GroomyGaadi, Service areas, Sign in, Book a service, ThemeToggle + accessible mobile menu drawer with active route highlighting.
5. **Role-Specific Shells:**
   - `apps/mechanic`: Outdoor high-contrast (`data-contrast="high"`), 48px+ glove-friendly targets, minimal nav, no theatrical animations.
   - `apps/ops`: Compact operations control system (`data-density="compact"`), Light/Dark/System theme toggle, precision instrument aesthetic.

## Agent Ownership
- **Agent 0 (Orchestrator):** Audit, contracts, integration, builds, final QA, `REDESIGN_COMPLETION_REPORT.md`.
- **Agent 1 (Design System & Theming):** `packages/ui/src/tokens.css`, `packages/ui/src/theme-provider.tsx`, `apps/web/app/fonts.ts`, `apps/web/app/layout.tsx`, `apps/web/components/site-header.tsx`.
- **Agent 2 (Motion & Homepage):** `apps/web/components/scroll-reveal-text.tsx`, `apps/web/app/page.tsx`.
- **Agent 4 (Mechanic & Ops Shells):** `apps/mechanic/app/*`, `apps/ops/app/*`.
- **Agent 7 (Visual QA):** Responsive + Light/Dark visual regression gallery across all routes.
