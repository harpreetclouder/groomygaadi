# Homepage carousel + responsive plan

## Goal
Make the hero lifecycle cylinder readable on phones, tablets, and desktops. Neighboring cards may peek. They must not cover the front card caption. No new carousel library.

## Cause
A 6-card ring rotates 60°. The front card is scaled up by perspective, while the radius stays too small. Side cards then sit on top of the caption. Measured overlap at 1440 is about 70px per side, enough to wash out the title, body, and chips.

## Approach
Keep the CSS 3D cylinder. Fix geometry, stacking, and fluid sizing.

1. **Cylinder geometry**
   - Narrow the cards with a percentage ring inset.
   - Raise `--hero-cylinder-radius` so 60° neighbors project outside the caption.
   - Lift the active card farther on Z and keep far cards invisible.
   - Give the active caption a solid surface so any remaining tuck cannot erase letters.

2. **Responsive stage**
   - Fluid stage height/width with `clamp`.
   - Stacked hero below `lg`; two columns from `lg`.
   - Clip cylinder overflow inside the stage.
   - `overflow-x: clip` on the page as a safety net.

3. **Header and sections**
   - Fluid wordmark width so the header stays on one row.
   - Action rail, compare, and service bands keep existing snap/stack behavior and get a mobile pass.

4. **QA**
   - 320, 360, 390, 414, 768, 834, 1024, 1280, 1440, plus one landscape phone.
   - Dark and light. Caption text fully readable. Header unclipped. No horizontal page scroll.

## Files
- `apps/web/app/globals.css`
- `apps/web/components/hero-lifecycle-carousel.tsx`
- `apps/web/components/home-hero.tsx`
- `apps/web/components/site-header.tsx`
- `WORK_PROGRESS.md`
