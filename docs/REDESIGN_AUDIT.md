# GroomyGaadi — Redesign Audit (Sprint 0)

**Date:** 2026-12-10
**Branch:** `sprint-2/booking`
**Reference:** OrderBlock (`https://order-block.com/`, `https://order-block.com/app/orderblock`)
**Brand foundation:** CALIBRATED (`docs/design/DESIGN_SYSTEM.md`)

## 1. Current Repository Inventory
- **Framework:** Next.js 16.5.1 (App Router), React 19, Tailwind CSS v4 (`@tailwindcss/postcss`), TypeScript, pnpm workspaces.
- **Animation libraries:** None installed (zero-dependency `IntersectionObserver` + CSS transitions/keyframes). Keeping zero extra animation libraries avoids bundle bloat and keeps LCP/INP fast.
- **Apps:**
  - `apps/web` (Customer): `/`, `/services`, `/services/[slug]`, `/login`, `/account`, `/account/vehicles`, `/account/addresses`. (Booking/tracking/estimates APIs are Sprint 2–3; no fake data.)
  - `apps/mechanic` (Mechanic PWA): Placeholder shell only (`app/page.tsx`, `app/layout.tsx`).
  - `apps/ops` (Ops & Workshop): Placeholder shell only (`app/page.tsx`, `app/layout.tsx`).
- **Shared UI (`packages/ui`):** `tokens.css`, `theme.css`, `Button`, `TextField`, `SelectField`, `OtpInput`, `StatusChip`, `Notice`, `Skeleton` (10 Vitest unit tests).
- **Theme state:** `tokens.css` defines Light (`:root` paper) and Dark (`[data-surface="instrument"], [data-theme="dark"]` graphite). `apps/web` has a 2-state Light/Dark toggle (`theme-toggle.tsx`), missing `system` mode, missing a central `ThemeProvider`, and not yet wired into `apps/ops` or `apps/mechanic`.

## 2. Existing Design Problems
1. **Brand drift in recent experiment:** `apps/web/app/fonts.ts` and `tokens.css` were temporarily switched to `Inter Tight` + `JetBrains Mono` and `8px`/`14px` radii. Per Redesign §3, we must restore CALIBRATED's **Newsreader** (editorial display), **Archivo** (functional UI), and self-hosted **Chivo Mono** (slashed-zero numerical readouts), plus sharp 2px/4px geometry.
2. **Uniform typewriter animation:** Current `TypewriterText` animates headings, bullets, and descriptions identically (character-by-character). Per Redesign §5 & 2A, we need a differentiated hierarchy:
   - Headlines → character reveal (`mode="char"`)
   - Section headings → line reveal (`mode="line"`)
   - Descriptions → word-by-word reveal (`mode="word"`)
   - Technical readouts → numerical reveal (`mode="number"`)
   - Images → controlled clip/mask entrance (`ImageMaskReveal`)
3. **Theme architecture:** Needs a central `ThemeProvider` supporting `light | dark | system`, zero-flash boot script across `apps/web` and `apps/ops`, and outdoor high-contrast (`data-contrast="high"`) for `apps/mechanic`.
4. **Navigation:** `apps/web` header lacks `How it works`, `Why GroomyGaadi`, `Service areas`, `Sign in`, `Book a service`, active route states, and a responsive mobile menu.
5. **Mechanic & Ops shells:** Currently bare placeholders without role-specific navigation, high-contrast outdoor mode (`apps/mechanic`), or compact ops control chrome (`apps/ops`).

## 3. Component Disposition
- **Retain:** `Button`, `TextField`, `SelectField`, `OtpInput`, `StatusChip`, `Notice`, `Skeleton`, `HeroElevation`, `Wordmark`, `DraftPricingNotice`, `CatalogueVehiclePicker`, `MakeModelSelect`, `VehicleForm`, `AddressForm`, `ProfileForm`, `LoginForm`.
- **Rebuild / Upgrade:**
  - `packages/ui/src/tokens.css` (restore Newsreader/Archivo/Chivo Mono, 2px/4px radii, add `--gg-color-surface-raised`, smooth theme transitions).
  - `apps/web/app/fonts.ts` (restore Newsreader + Archivo + self-hosted Chivo Mono).
  - `apps/web/components/theme-toggle.tsx` → central `ThemeProvider` + 3-way `light | dark | system` `ThemeToggle`.
  - `apps/web/components/motion-reveal.tsx` → `ScrollRevealText` (`char | word | line | number`), `ImageMaskReveal`, `DrawLine`, `ScrollReveal`.
  - `apps/web/components/site-header.tsx` → full public nav with active states, mobile menu drawer, and theme selector.
  - `apps/web/app/page.tsx` → OrderBlock-inspired storytelling composition with CALIBRATED brand DNA ("Car care, without the garage visit.").
  - `apps/mechanic/app/layout.tsx` & `page.tsx` → outdoor high-contrast mechanic shell (`data-contrast="high"`), large 48px+ targets.
  - `apps/ops/app/layout.tsx` & `page.tsx` → compact precision operations control shell (`data-density="compact"`) with Light/Dark/System theme toggle.
- **Remove:** None (all existing forms and API integrations stay intact).

## 4. Performance Risks
- Hero LCP must never be blocked by JS animations or lazy-loading (`priority` on above-the-fold imagery, immediate hero visibility).
- Avoid layout shift (CLS ≤ 0.1) during `ScrollRevealText` by reserving full text layout space (`invisible` placeholder or `sr-only` + fixed container) so text never reflows surrounding elements while revealing.
- Disconnect `IntersectionObserver` immediately after trigger (when `once={true}`) to prevent observer leaks.
