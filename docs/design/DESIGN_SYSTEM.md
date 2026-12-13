# GroomyGaadi Design System: "Calibrated"

Owner: **A1 (UI/UX, brand, design system)**. Status: **Sprint 0 · v0.1 · REVIEW** (needs product-owner approval, §14).
Sources: `docs/MASTER_BRIEF.md` §1–5, `ARCHITECTURE_DECISIONS.md` (ADR-003/008/011/012/014), `PRODUCT_REQUIREMENTS.md`.
Implementation: `packages/ui/src/tokens.css` (all tokens, `--gg-*`) and `packages/ui/src/theme.css` (Tailwind v4 `@theme inline`).
Visual reference: `docs/design/specimen.html`.

**Verification done for this spec:**
- **Fonts:** files pulled from the `google/fonts` repo. The script checked the licence directory, the ₹ U+20B9 glyph, the `tnum` feature and the variable axes. A rendering test showed that the Google Fonts API strips the `zero` (slashed-zero) feature, which drives the loading split in §4.2.
- **Contrast:** all 88 token pairs computed with the WCAG 2.x relative-luminance formula. No pair fails.
- **Tailwind:** `theme.css` was compiled with Tailwind 4.3.5. All semantic utilities resolve and the default colour, radius and shadow scales are removed.

---

## 1. Brand

### 1.1 Concept: "Calibrated"
A calibrated instrument is one you can trust: it has been checked against a known standard and the reading is written down. GroomyGaadi sells exactly that feeling. The mechanic is verified, the price is shown before you commit, every stage is time-stamped and every extra rupee is approved and recorded. The system borrows from the objects that make trust visible in a workshop: vernier scales, torque-wrench graduations, job cards, inspection sheets and instrument clusters. It sets them on warm paper with editorial typography, so the brand feels like premium vehicle ownership rather than a garage invoice. There is **one signal colour, marigold**. It means *"act here"* or *"moving right now"*, and nothing else.

### 1.2 Voice & tone
Plain, precise, calm. Say **what** happens, **when**, **who** does it and **how much** it costs.

| Do | Don't |
|---|---|
| "Ravi K. arrives in about 14 min" | "Your hero is zooming over!" |
| "₹1,499 incl. GST for a Swift VXi (petrol)" | "Unbeatable prices", "affordable" |
| "Verified by GroomyGaadi: ID, address, skills assessment" (only checks that ops actually performs) | "Certified experts", "trusted by thousands", "#1 in Bangalore" |
| "1-month warranty on eligible full-service packages. See terms." | "Everything guaranteed" |
| "Location last updated 3 min ago" | "Live" when the location isn't live |
| "We couldn't reserve this slot. Someone booked it a moment ago. Pick another time." | "Oops! Something went wrong 😅" |
| "Brake pads (the parts that press on the disc to stop the car) are at 2 mm" | Unexplained jargon such as "Pads below spec" |

Rules:
- Never show ratings, reviews, counts or claims that aren't real and verifiable (brief §3.1). No placeholder testimonials, not even in staging seed data that could leak.
- Numbers beat adjectives. Every time estimate states its basis ("about", "approx.", source).
- Errors give three things: what happened, what we're doing about it, and what you can do. Never blame the user, never joke.
- Indian English. Use ₹ with en-IN grouping (₹1,23,456), "pincode", dates like "Wed, 9 Dec", times like "10:30 am" for customers and 24-hour time in ops.
- Sentence case everywhere. UPPERCASE only for short technical labels (`type-label`, ≤ 4 words).
- "Gaadi" lives in the brand name only. No forced slang.

### 1.3 Wordmark & monogram (interim, typographic; final logo is PRD decision B12)
The wordmark puts the two halves of the system into the logo itself: **care** (editorial italic) and **engineering** (expanded technical caps), separated by a marigold **calibration tick**, the zero mark on a gauge.

```
  Groomy ▌GAADI
  └serif┘ │ └expanded grotesk caps┘
          └ marigold calibration tick
```

| Element | Spec (S = font-size of "Groomy") |
|---|---|
| "Groomy" | Newsreader Italic, wght 400, opsz 72, size S, tracking −0.01em, sentence case |
| Tick | Rectangle, width 0.05S, height 0.67S (= Newsreader cap height), sitting on the baseline. Gap 0.10S on each side |
| "GAADI" | Archivo, wdth 125, wght 640, size **0.62S**, tracking +0.08em, caps. Cap height 0.686 × 0.62S = 0.425S, which matches Newsreader's x-height (0.426em, read from the font's OS/2 table), so "GAADI" sits exactly on the x-height of "Groomy" |
| Colour | Graphite-900 text with marigold-500 tick on paper. Paper-100 text with marigold-500 tick on graphite. Single colour: all graphite or all paper |
| Clear space | 0.67S on all sides. Minimum width 96 px (digital), 24 mm (print) |
| Monogram / app icon | Graphite-900 square. Paper-100 Newsreader Italic "g" centred at 56% of icon height, with the marigold tick to its right. Three hairline graduation ticks along the bottom edge at 25/50/75%. No rounded corners in the artwork (the OS applies its own mask) |
| Build | Set in the fonts, convert to outlines, hand-kern "y│G", export optimised SVG (`currentColor` for the text, a fixed marigold for the tick). The OFL permits outlined logos |
| Don't | Gradients, metallic effects, shadows, a rotated or animated tick, the tick as a separator elsewhere, or substituting other fonts |

---

## 2. Brief principles → system rules

| Brief principle | Enforced by |
|---|---|
| 1 Function before decoration | Engineering grid and illustration only where §5.4 allows. Decoration never sits under body text |
| 2 Every interaction has a purpose | Motion budget (§9). No hover-only affordances |
| 3 Important info immediately understandable | Status tone system (§6.12). Readouts state value, unit, freshness and source (§6.14) |
| 4 Booking effortless | Twelve steps grouped into five phases, prefilled data, one primary action per screen (§6.10, §12.3) |
| 5 Pricing visible before commitment | Price breakdown appears before Confirm. A running estimate stays in the sticky bar (§6.11) |
| 6 Tracking obvious | Instrument surface, a map panel that never lies about its state, ETA readout (§6.13–6.15) |
| 7 Trust indicators integrated | Verification badge, approval audit notes and price snapshot notes sit inline, not in a "trust" section (§6.16, §6.22) |
| 8 Mobile is first-class | Mobile layouts are specified first. Targets ≥ 44 px (web) and ≥ 48 px (mechanic) |

---

## 3. Colour

### 3.1 Accent: Marigold `#EE9010`, and why
- **Cultural fit.** Marigold garlands are hung on new vehicles at *vahan puja*, and on every washed car and scooter in Karnataka at Ayudha Puja. It's the colour of a vehicle being looked after.
- **Functional fit.** It sits in the amber family that dashboards and workshops already use for "attend to this" (tell-tale lamps, hi-vis markings), so its meaning in the product feels native.
- **Distinctive.** It isn't the purple/blue AI gradient or generic teal, and it doesn't collide with red, which the system reserves for errors and destructive actions. Against graphite and paper it reads as a deliberate industrial signal.
- **Measured.** Graphite-950 on marigold-500 is 7.88:1 (AAA), so the primary button label is AAA. Marigold-400 on graphite-900 is 8.78:1, so readouts on the dark instrument surface are AAA. On light paper, marigold is used as a **fill** with a marigold-700 edge and never as small text. Text accents use marigold-700 (5.15:1).

### 3.2 Primitives
| Ramp | Steps (hex) |
|---|---|
| Graphite | 950 `#0E0F11` · 900 `#16181B` · 850 `#1C1F23` · 800 `#24282D` · 700 `#343940` · 600 `#4A5058` · 500 `#5F666E` · 400 `#8F959C` · 300 `#A8ADB2` · 200 `#C8CBCE` · 100 `#E1E3E4` |
| Paper (warm off-white) | 0 `#FCFBF8` · 50 `#F5F3EE` · 100 `#ECE9E2` · 200 `#E0DCD3` · 300 `#CDC8BD` · white `#FFFFFF` (high-contrast mode only) |
| Silver (metallic material) | 100 `#E4E6E8` · 200 `#CED2D5` · 300 `#B4B9BE` · 400 `#969CA2` |
| Marigold (accent) | 50 `#FEF5E4` · 100 `#FCE7BF` · 200 `#F9D08A` · 300 `#F6B955` · 400 `#F5A623` · **500 `#EE9010`** · 600 `#C47206` · 700 `#9A5504` · 800 `#723F07` · 900 `#3A2206` |
| Steel (scheduled only) | 50 `#EDF1F4` · 100 `#D9E2E9` · 300 `#9FB5C6` · 600 `#3B5870` · 700 `#2C4457` · 900 `#16222C` |
| Oxide green (success) | 50 `#E8F3EC` · 100 `#CFE7D7` · 300 `#7FC79A` · 600 `#237447` · 700 `#1A5A37` · 900 `#0F2419` |
| Signal red (critical) | 50 `#FCEDEA` · 100 `#F8D5CF` · 300 `#F29C90` · 600 `#BE3426` · 700 `#98281D` · 900 `#2E120E` |

Silver is a *material*, not a UI colour. Use it for illustration strokes on the instrument surface, spec plates and vehicle silhouettes, never for text.

### 3.3 Semantic tokens
Tailwind utility names drop the `--gg-` prefix: `bg-canvas`, `text-fg-secondary`, `border-line-strong`, `bg-status-attention-bg`.

| Token (`--gg-color-*`) | Light (default) | Instrument `[data-surface="instrument"]` | Outdoor `[data-contrast="high"]` |
|---|---|---|---|
| `canvas` | paper-50 | graphite-950 | white |
| `surface` (raised panels, inputs) | paper-0 | graphite-900 | white |
| `surface-sunken` (wells, table header, hover) | paper-100 | graphite-950 | paper-50 |
| `surface-overlay` (sheets, popovers) | paper-0 | graphite-800 | white |
| `surface-inverse` | graphite-900 | paper-100 | — |
| `surface-accent` (selected row/slot) | marigold-50 | graphite-800 (plus a 3px marigold bar) | — |
| `fg` | graphite-900 | paper-100 | graphite-950 |
| `fg-secondary` | graphite-600 | graphite-300 | graphite-700 |
| `fg-tertiary` (meta, timestamps) | graphite-500 | graphite-400 | graphite-700 |
| `fg-disabled` (exempt) | graphite-400 | graphite-500 | — |
| `fg-accent` | marigold-700 | marigold-400 | marigold-800 |
| `fg-on-accent` | graphite-950 | graphite-950 | — |
| `fg-critical` / `fg-success` / `fg-scheduled` | red-700 / green-700 / steel-700 | red-300 / green-300 / steel-300 | — |
| `line-subtle` (grid, decorative) | paper-200 | graphite-800 | — |
| `line` (dividers, decorative) | paper-300 | graphite-700 | graphite-500 |
| `line-strong` (control borders, ≥ 3:1) | graphite-500 | graphite-400 | graphite-900 (2px) |
| `line-emphasis` (selected, keylines) | graphite-900 | paper-100 | graphite-950 |
| `accent` / `-hover` / `-pressed` / `-edge` | marigold 500 / 400 / 600 / 700 | 500 / 400 / 600 / 500 | — |
| `focus` | marigold-700 | marigold-400 | graphite-950 (3px) |
| `live` (live dot) | marigold-400 | marigold-400 | — |
| `critical` / `-hover` / `-surface` | red-600 / red-700 / red-50 | red-600 / red-700 / red-900 | — |
| `success` / `-surface` | green-600 / green-50 | green-300 / green-900 | — |

Status tone tokens `--gg-status-{neutral|scheduled|active|attention|success|critical}-{bg|fg|border|glyph}` are listed in `tokens.css` and mapped to stages in §6.12.

### 3.4 Usage rules
- **Accent budget:** at most **one marigold focal point per viewport**: the primary CTA *or* the item that needs the user. If two compete, the secondary one becomes `strong` (graphite) or neutral. Exempt from the budget: small status signals (the ≤ 8 px live dot, the current-stage ring in a timeline) and the wordmark tick.
- Surface ratio: paper is about 80% of the light UI. Graphite carries type and lines. Silver appears only in illustration and plates.
- Status colour never stands alone. Every tone carries a glyph and a text label (WCAG 1.4.1).
- Discounts use a "−" sign and plain foreground colour, never green "savings" theatrics. Errors use red; prices never do.
- The instrument surface is **scoped**, not a global dark mode. It's used for live tracking, the ops overview, the dispatch board and readout panels. Forms and reading-heavy screens stay on paper.
- No gradients as decoration. The only gradients allowed are functional: line patterns in the `engineering-grid` and `hatch` utilities, and image scrims (≤ 48% graphite) under captions on photos.

### 3.5 Contrast table (computed; WCAG AA = 4.5:1 text, 3:1 large text and UI parts)
Method: WCAG 2.x relative luminance, `(L1 + 0.05) / (L2 + 0.05)`. Script run on 2026-12-09. **88 pairs, 0 failures.** "Decorative/exempt" rows are listed for transparency and are never used to carry information.

**Light**

| Usage | Foreground | Background | Ratio | Result |
|---|---|---|---|---|
| Body text | `graphite-900` #16181B | `paper-50` #F5F3EE | 16.04:1 | AAA |
| Body text on raised surface | `graphite-900` #16181B | `paper-0` #FCFBF8 | 17.19:1 | AAA |
| Body text on sunken surface | `graphite-900` #16181B | `paper-100` #ECE9E2 | 14.67:1 | AAA |
| Secondary text | `graphite-600` #4A5058 | `paper-50` #F5F3EE | 7.34:1 | AAA |
| Secondary text on raised | `graphite-600` #4A5058 | `paper-0` #FCFBF8 | 7.87:1 | AAA |
| Secondary text on sunken | `graphite-600` #4A5058 | `paper-100` #ECE9E2 | 6.71:1 | AA |
| Tertiary text (meta, timestamps) | `graphite-500` #5F666E | `paper-50` #F5F3EE | 5.24:1 | AA |
| Tertiary text on raised | `graphite-500` #5F666E | `paper-0` #FCFBF8 | 5.62:1 | AA |
| Tertiary text on sunken | `graphite-500` #5F666E | `paper-100` #ECE9E2 | 4.79:1 | AA |
| Accent text / overline | `marigold-700` #9A5504 | `paper-50` #F5F3EE | 5.15:1 | AA |
| Accent text on raised | `marigold-700` #9A5504 | `paper-0` #FCFBF8 | 5.52:1 | AA |
| Accent text on accent-tint | `marigold-800` #723F07 | `marigold-50` #FEF5E4 | 7.98:1 | AAA |
| Primary button label | `graphite-950` #0E0F11 | `marigold-500` #EE9010 | 7.88:1 | AAA |
| Primary button label (hover) | `graphite-950` #0E0F11 | `marigold-400` #F5A623 | 9.46:1 | AAA |
| Primary button label (pressed) | `graphite-950` #0E0F11 | `marigold-600` #C47206 | 5.26:1 | AA |
| Primary button fill vs canvas (label carries identity) | `marigold-500` #EE9010 | `paper-50` #F5F3EE | 2.19:1 | decorative/exempt |
| Primary button 1px border vs canvas | `marigold-700` #9A5504 | `paper-50` #F5F3EE | 5.15:1 | AA (≥3:1) |
| Secondary button label/border | `graphite-900` #16181B | `paper-50` #F5F3EE | 16.04:1 | AAA |
| Strong (graphite) button label | `paper-50` #F5F3EE | `graphite-900` #16181B | 16.04:1 | AAA |
| Secondary button label (pressed) | `graphite-900` #16181B | `paper-200` #E0DCD3 | 13.00:1 | AAA |
| Strong button label (hover) | `paper-50` #F5F3EE | `graphite-700` #343940 | 10.49:1 | AAA |
| Strong button label (pressed) | `paper-50` #F5F3EE | `graphite-950` #0E0F11 | 17.29:1 | AAA |
| Destructive button label | `paper-0` #FCFBF8 | `red-600` #BE3426 | 5.47:1 | AA |
| Destructive button label (hover) | `paper-0` #FCFBF8 | `red-700` #98281D | 7.64:1 | AAA |
| Inverse surface text | `paper-50` #F5F3EE | `graphite-900` #16181B | 16.04:1 | AAA |
| Input border vs field bg | `graphite-500` #5F666E | `paper-0` #FCFBF8 | 5.62:1 | AA (≥3:1) |
| Input border vs canvas | `graphite-500` #5F666E | `paper-50` #F5F3EE | 5.24:1 | AA (≥3:1) |
| Focus ring vs canvas | `marigold-700` #9A5504 | `paper-50` #F5F3EE | 5.15:1 | AA (≥3:1) |
| Focus ring vs raised | `marigold-700` #9A5504 | `paper-0` #FCFBF8 | 5.52:1 | AA (≥3:1) |
| Selected control fill vs canvas | `graphite-900` #16181B | `paper-50` #F5F3EE | 16.04:1 | AA (≥3:1) |
| Error text | `red-700` #98281D | `paper-50` #F5F3EE | 7.13:1 | AAA |
| Error text on raised | `red-700` #98281D | `paper-0` #FCFBF8 | 7.64:1 | AAA |
| Error border vs field | `red-600` #BE3426 | `paper-0` #FCFBF8 | 5.47:1 | AA (≥3:1) |
| Success text | `green-700` #1A5A37 | `paper-50` #F5F3EE | 7.39:1 | AAA |
| Divider hairline (decorative) | `paper-300` #CDC8BD | `paper-50` #F5F3EE | 1.50:1 | decorative/exempt |
| Engineering grid line (decorative) | `paper-200` #E0DCD3 | `paper-50` #F5F3EE | 1.23:1 | decorative/exempt |
| Disabled label (exempt) | `graphite-400` #8F959C | `paper-100` #ECE9E2 | 2.49:1 | decorative/exempt |
| Selected row / slot text on accent-tint | `graphite-900` #16181B | `marigold-50` #FEF5E4 | 16.43:1 | AAA |
| Secondary text on accent-tint | `graphite-600` #4A5058 | `marigold-50` #FEF5E4 | 7.52:1 | AAA |
| Scheduled text (no fill) | `steel-700` #2C4457 | `paper-50` #F5F3EE | 9.14:1 | AAA |
| Link underline marigold-600 (text is graphite-900) | `marigold-600` #C47206 | `paper-50` #F5F3EE | 3.29:1 | decorative/exempt |

**Instrument (dark)**

| Usage | Foreground | Background | Ratio | Result |
|---|---|---|---|---|
| Primary text on canvas | `paper-100` #ECE9E2 | `graphite-950` #0E0F11 | 15.82:1 | AAA |
| Primary text on surface | `paper-100` #ECE9E2 | `graphite-900` #16181B | 14.67:1 | AAA |
| Primary text on raised | `paper-100` #ECE9E2 | `graphite-850` #1C1F23 | 13.64:1 | AAA |
| Secondary text on canvas | `graphite-300` #A8ADB2 | `graphite-950` #0E0F11 | 8.48:1 | AAA |
| Secondary text on surface | `graphite-300` #A8ADB2 | `graphite-900` #16181B | 7.86:1 | AAA |
| Secondary text on raised | `graphite-300` #A8ADB2 | `graphite-850` #1C1F23 | 7.31:1 | AAA |
| Tertiary text on canvas | `graphite-400` #8F959C | `graphite-950` #0E0F11 | 6.34:1 | AA |
| Tertiary text on surface | `graphite-400` #8F959C | `graphite-900` #16181B | 5.88:1 | AA |
| Tertiary text on raised | `graphite-400` #8F959C | `graphite-850` #1C1F23 | 5.47:1 | AA |
| Accent readout text | `marigold-400` #F5A623 | `graphite-900` #16181B | 8.78:1 | AAA |
| Accent readout on raised | `marigold-400` #F5A623 | `graphite-850` #1C1F23 | 8.16:1 | AAA |
| Primary button label | `graphite-950` #0E0F11 | `marigold-500` #EE9010 | 7.88:1 | AAA |
| Primary button edge vs surface | `marigold-500` #EE9010 | `graphite-900` #16181B | 7.31:1 | AA (≥3:1) |
| Secondary button border/label | `paper-100` #ECE9E2 | `graphite-900` #16181B | 14.67:1 | AAA |
| Input border vs surface | `graphite-400` #8F959C | `graphite-900` #16181B | 5.88:1 | AA (≥3:1) |
| Input border vs raised | `graphite-400` #8F959C | `graphite-850` #1C1F23 | 5.47:1 | AA (≥3:1) |
| Focus ring vs surface | `marigold-400` #F5A623 | `graphite-900` #16181B | 8.78:1 | AA (≥3:1) |
| Error text | `red-300` #F29C90 | `graphite-900` #16181B | 8.41:1 | AAA |
| Success text | `green-300` #7FC79A | `graphite-900` #16181B | 8.93:1 | AAA |
| Hairline (decorative) | `graphite-700` #343940 | `graphite-900` #16181B | 1.53:1 | decorative/exempt |
| Primary text on overlay | `paper-100` #ECE9E2 | `graphite-800` #24282D | 12.23:1 | AAA |
| Secondary text on overlay | `graphite-300` #A8ADB2 | `graphite-800` #24282D | 6.56:1 | AA |
| Tertiary text on overlay | `graphite-400` #8F959C | `graphite-800` #24282D | 4.90:1 | AA |
| Engineering grid line (decorative) | `graphite-800` #24282D | `graphite-900` #16181B | 1.20:1 | decorative/exempt |

**Status · light**

| Usage | Foreground | Background | Ratio | Result |
|---|---|---|---|---|
| neutral chip | `graphite-700` #343940 | `paper-100` #ECE9E2 | 9.59:1 | AAA |
| scheduled chip | `steel-700` #2C4457 | `steel-50` #EDF1F4 | 8.93:1 | AAA |
| scheduled chip border vs canvas | `steel-600` #3B5870 | `paper-50` #F5F3EE | 6.73:1 | AA (≥3:1) |
| active chip | `paper-50` #F5F3EE | `graphite-900` #16181B | 16.04:1 | AAA |
| active live-dot vs chip | `marigold-400` #F5A623 | `graphite-900` #16181B | 8.78:1 | AA (≥3:1) |
| attention chip | `graphite-950` #0E0F11 | `marigold-500` #EE9010 | 7.88:1 | AAA |
| success chip | `green-700` #1A5A37 | `green-50` #E8F3EC | 7.21:1 | AAA |
| success glyph vs canvas | `green-600` #237447 | `paper-50` #F5F3EE | 5.17:1 | AA (≥3:1) |
| critical chip | `red-700` #98281D | `red-50` #FCEDEA | 6.94:1 | AA |
| critical glyph vs canvas | `red-600` #BE3426 | `paper-50` #F5F3EE | 5.11:1 | AA (≥3:1) |

**Status · instrument**

| Usage | Foreground | Background | Ratio | Result |
|---|---|---|---|---|
| neutral chip | `graphite-200` #C8CBCE | `graphite-800` #24282D | 9.10:1 | AAA |
| scheduled chip | `steel-300` #9FB5C6 | `steel-900` #16222C | 7.62:1 | AAA |
| scheduled border vs surface | `steel-300` #9FB5C6 | `graphite-900` #16181B | 8.38:1 | AA (≥3:1) |
| active chip | `paper-100` #ECE9E2 | `graphite-700` #343940 | 9.59:1 | AAA |
| active live-dot vs chip | `marigold-400` #F5A623 | `graphite-700` #343940 | 5.74:1 | AA (≥3:1) |
| attention chip | `graphite-950` #0E0F11 | `marigold-500` #EE9010 | 7.88:1 | AAA |
| success chip | `green-300` #7FC79A | `green-900` #0F2419 | 8.19:1 | AAA |
| critical chip | `red-300` #F29C90 | `red-900` #2E120E | 8.22:1 | AAA |

**Outdoor high-contrast (mechanic)**

| Usage | Foreground | Background | Ratio | Result |
|---|---|---|---|---|
| Body text | `graphite-950` #0E0F11 | `white` #FFFFFF | 19.18:1 | AAA |
| Secondary text | `graphite-700` #343940 | `white` #FFFFFF | 11.63:1 | AAA |
| Control border (2px) | `graphite-900` #16181B | `white` #FFFFFF | 17.79:1 | AA (≥3:1) |
| Accent text | `marigold-800` #723F07 | `white` #FFFFFF | 8.64:1 | AAA |
| Primary button label | `graphite-950` #0E0F11 | `marigold-500` #EE9010 | 7.88:1 | AAA |

**Never use:** marigold-500/400 as text on paper (2.19:1 or lower). Graphite-400 as informational text on paper. Tertiary text below 12 px.

---

## 4. Typography

### 4.1 Families (all on Google Fonts, all SIL OFL 1.1, all self-hosted; loading in §4.2)
| Role | Family | Why | Verified in font file |
|---|---|---|---|
| Editorial display | **Newsreader** (Production Type) | Optical-size axis gives an elegant, high-contrast display cut at 72 pt and a sturdy text cut. True italics. A magazine voice, not a SaaS voice | OFL · axes `opsz 6–72`, `wght 200–800` · ₹ yes · `tnum` yes |
| Technical UI grotesk | **Archivo** (Omnibus-Type) | A grotesque designed for high-performance print and screen use. Its **width axis (62–125)** lets one family produce condensed instrument labels, normal UI text and the expanded wordmark | OFL · axes `wght 100–900`, `wdth 62–125` · ₹ yes · `tnum`, `zero`, `case`, `frac` |
| Mono for data and readouts | **Chivo Mono** (Omnibus-Type) | Same foundry DNA as Archivo, a variable weight range for light large readouts, and a slashed zero for booking references and registration numbers | OFL · axis `wght 100–900` · ₹ yes · `zero`, `tnum` (`zero` is present in the repo file but **stripped by the Google Fonts API**: tested in the browser) |

Rejected after checking the font files: Martian Mono, JetBrains Mono, Azeret Mono, Red Hat Mono, Spline Sans Mono, Instrument Sans and Barlow all **lack the ₹ glyph**. Geist Mono passes but is the Next.js default and would read as generic. Inter, Poppins, Space Grotesk and Montserrat are excluded by the brief.

**₹ (U+20B9) ships in the `latin-ext` subset** (Google's range `U+20AD-20C4`). Every app must load `latin` and `latin-ext`.

### 4.2 `next/font` setup (S1-06 / app layouts)
Newsreader and Archivo load through `next/font/google`. **Chivo Mono loads through `next/font/local`**, because the Google Fonts API drops its `zero` feature. Without that feature, `0` and `O` are nearly identical in Chivo Mono, and registration numbers can contain both.
```ts
import { Newsreader, Archivo } from "next/font/google";
import localFont from "next/font/local";
export const newsreader = Newsreader({ subsets: ["latin", "latin-ext"], axes: ["opsz"], style: ["normal", "italic"], variable: "--font-newsreader", display: "swap" });
export const archivo = Archivo({ subsets: ["latin", "latin-ext"], axes: ["wdth"], variable: "--font-archivo", display: "swap" });
export const chivoMono = localFont({ src: "./fonts/ChivoMono-wght.woff2", weight: "100 900", variable: "--font-chivo-mono", display: "swap" });
// <html className={`${newsreader.variable} ${archivo.variable} ${chivoMono.variable}`}>  ← on <html>, not <body>
```
- **Chivo Mono file:** start from the variable TTF in the `google/fonts` repo (`ofl/chivomono/`), which was tested to render the slashed zero. Subset it to WOFF2 with Latin, Latin-1 and ₹ U+20B9, and keep the features: `pyftsubset <ttf> --unicodes="U+0000-00FF,U+2000-206F,U+20B9,U+2212" --layout-features+=zero,tnum --flavor=woff2`. Commit `OFL.txt` next to the file. The path and filename above are placeholders, to be settled in S1-06.
- `--gg-font-*` in `tokens.css` resolve these variables at `:root`, which is why they must be set on `<html>`. The `axes` option names come from the Google Fonts metadata above. Confirm the build output in S1-06.
- Archivo also loses `zero` via the API. That is acceptable, because Archivo numerals are never used for identifiers (§4.4).
The mechanic app may drop Newsreader entirely, saving one font download.

### 4.3 Type scale (fluid between 360 px and 1280 px viewports; px values are mobile → desktop)
| Role (`type-*` utility) | Family · weight | Size | Line height | Tracking | Use |
|---|---|---|---|---|---|
| `display-xl` | Newsreader 380 | 44 → 88 | 1.0 | −0.025em | Homepage hero only |
| `display-l` | Newsreader 380 | 38 → 64 | 1.04 | −0.02em | Section openers (web) |
| `display-m` | Newsreader 380 | 32 → 48 | 1.08 | −0.015em | Page titles (web), confirmation |
| `display-s` | Newsreader 400 | 26 → 34 | 1.15 | −0.01em | Sub-section titles, editorial pull lines |
| `title-l` | Archivo 600 | 22 → 28 | 1.2 | −0.01em | Screen titles (mechanic, ops), sheet titles |
| `title-m` | Archivo 600 | 19 → 22 | 1.27 | −0.005em | Card and panel titles |
| `title-s` | Archivo 600 | 17 | 1.41 | 0 | List item titles, line items |
| `body-l` | Archivo 400 | 18 | 1.556 (28) | 0 | Intro paragraphs |
| `body` | Archivo 400 | 16 | 1.5 (24) | 0 | Default text, form inputs (never below 16 px on mobile, to avoid iOS zoom) |
| `body-s` | Archivo 400 | 14 | 1.43 (20) | 0 | Helper text, table cells, meta |
| `label` | Archivo 600, wdth 87.5, UPPERCASE | 12 | 1.333 (16) | +0.08em | Technical labels, overlines, readout labels |
| `caption` | Archivo 400 | 12 | 1.333 | 0 | Figure captions, legal |
| `readout-xl` | Chivo Mono 300 | 48 → 72 | 1.0 | −0.03em | ETA, booking reference on confirmation |
| `readout-l` | Chivo Mono 300 | 32 → 40 | 1.0 | −0.02em | KPI values, totals |
| `readout-m` | Chivo Mono 400 | 20 → 24 | 1.1 | −0.01em | OTP digits, slot times, odometer |
| `readout-s` | Chivo Mono 400 | 13 | 1.385 (18) | 0 | IDs, timestamps, registration numbers, codes |

Mechanic app: `body` becomes 17 px and `body-s` becomes 15 px (set by the app, §11). Ops: tables use `body-s` (14), compact density uses 13 px.

### 4.4 Rules
- **Numerals:** every number that changes or aligns (prices, totals, times, counts, durations) uses tabular figures: `numeric` (Archivo `tnum lnum`) or mono. Mono (`slashed-zero`) is used for booking refs (`GG-7K3QH2`), registration numbers, OTP, timestamps, error codes and coordinates.
- **Money:** format with `Intl.NumberFormat("en-IN", { style: "currency", currency: "INR" })` from integer paise (ADR-004). UI drops ".00" when the paise value is zero. Invoices always show 2 decimals. Always show "₹" and never "Rs.". Always state the tax basis: "incl. GST" or "+ GST".
- **Units:** put a narrow no-break space (U+202F) between value and unit in readouts ("14 min", "42,180 km"). Unit text is a step smaller and uses `fg-secondary`.
- **Time:** customers see "10:30 am" and "Wed, 9 Dec". Ops sees "10:30" in 24-hour time with the date in ISO-like "09 Dec". Freshness is relative up to 59 min ("12 s ago", "3 min ago"), then absolute.
- **Measure:** paragraphs max `68ch` (`max-w-measure`). Headlines use `text-wrap: balance`.
- **Display serif** never appears in forms, tables, buttons or numbers. Newsreader is for *voice*; Archivo is for *function*.
- **Italics** (Newsreader) are for one emphasised phrase per headline at most.
- **Localisation readiness:** if Kannada or Hindi is added later, append `Noto Sans Kannada` / `Noto Sans Devanagari` (OFL) to `--gg-font-ui`. Layouts must tolerate 30% text expansion.

---

## 5. Space, grid & shape

### 5.1 Spacing (4/8 base). Tailwind: `p-1` = 4 px … `p-32` = 128 px
`0 · 1px · 2 · 4 · 8 · 12 · 16 · 20 · 24 · 32 · 40 · 48 · 64 · 80 · 96 · 128` (`--gg-space-*`).
Component internals use 4–24. Layout uses 16–128. 2 px is reserved for hairline gaps (chip glyph and label, tick marks). Named sizes: `gutter`, `margin`, `section`, `control-s|m|l|xl`, `target`, `target-glove`, `row`, `header`, `bottom-bar`.

### 5.2 Breakpoints & grid
| Name | Min width | Columns | Gutter | Margin | Notes |
|---|---|---|---|---|---|
| base | 0 | 4 | 16 | 16 | Designed at 360 and 390 px |
| `sm` | 480 (30rem) | 4 | 16 | 24 | Large phones, landscape |
| `md` | 768 (48rem) | 8 | 24 | 32 | Tablet. Booking becomes two-column |
| `lg` | 1024 (64rem) | 12 | 24 | 40 | Laptop. Ops minimum supported width |
| `xl` | 1280 (80rem) | 12 | 32 | 48 | Web content max 1280 (`max-w-content`) |
| `2xl` | 1536 (96rem) | 12 (ops: shell panes) | 32 | auto | Ops shell up to 1920 (`max-w-ops`) |

`--gg-grid-columns`, `--gg-grid-gutter` and `--gg-grid-margin` update per breakpoint in `tokens.css`, so layouts can use `grid-template-columns: repeat(var(--gg-grid-columns), 1fr)`.

### 5.3 Rhythm
- 8 px baseline. Section gap is 64 px (mobile), 96 px (`md`) and 128 px (`lg`) via `--gg-section-gap`.
- Every section opens with a **section keyline**: a 1 px `line-emphasis` rule with a mono index ("02") and a `type-label` name on the left. This is the editorial "chapter" device and replaces cards as the grouping mechanism.
- Group with rules and whitespace first, and with a surface change second. Avoid boxes around boxes.

### 5.4 Engineering-grid motif (`engineering-grid`, `hatch` utilities)
Allowed: the homepage hero visual area, technical illustrations, empty and error state art, instrument panel backgrounds, the dispatch board time axis.
Rules:
- Minor pitch 16 px, major pitch 64 px. Lines are `grid-minor` and `grid-major`, both decorative at about 1.2:1 contrast.
- Never behind paragraphs longer than 2 lines, never behind form fields, never behind tables.
- Optional **registration marks**: 12 px L-shaped corner ticks in `line-strong` at the corners of a drawing area, plus a **ground ruler** (ticks every 16 px, long ticks every 64 px) under vehicle elevations.
- **Dimension lines** (thin line, end ticks, centred mono label) annotate real quantities only: a service duration from the API, a measured tread depth. Never invented specs.
- `hatch` (45°, 6 px pitch) marks unavailable slots, travel time on dispatch lanes and "not applicable" timeline stages.

### 5.5 Radius & borders: machined, not soft
| Token | Value | Use |
|---|---|---|
| `radius-0` | 0 | Default for layout, panels, images, tables |
| `rounded-xs` | 2 px | Buttons, inputs, chips, checkboxes, slots. A "broken edge" like a machined part, which also renders crisply on low-DPI Android |
| `rounded-sm` | 4 px | Sheets (top corners), dialogs, media frames |
| `rounded-pill` | full | Status dots, avatars, live pulse, radio. Nothing else |
| Chamfer (`--gg-chamfer` 10 px, `clip-path`) | — | Decorative plates only (hero spec plate, image frames). **Never on focusable elements**, because `clip-path` clips the focus outline |

Why sharp: precision instruments, job cards and inspection sheets are rectilinear. Large radii read as consumer-soft and generic, which the brief bans. Hairlines say "measured".
Borders: hairline `1px`. Controls use `--gg-border-control` (1 px, or 2 px in high contrast). Strong rules are 2 px. Decorative dividers use `line`, control boundaries `line-strong`, and selected or active states `line-emphasis`.

### 5.6 Elevation (minimal)
| Level | Token / utility | Use |
|---|---|---|
| 0 | none (hairline border if needed) | Everything by default |
| 1 | `shadow-raised` | Sticky header, sticky bottom action bar |
| 2 | `shadow-overlay` | Sheets, dialogs, popovers, toasts |
On the instrument surface, depth comes from surface steps (950 → 900 → 850 → 800), not shadows.

### 5.7 Focus
`focus-visible:focus-ring` draws a 2 px solid outline with a 2 px offset in `--gg-color-focus`: marigold-700 on paper (5.15:1) and marigold-400 on instrument (8.78:1). In high contrast it becomes 3 px graphite-950. Never remove the outline without replacing it.
WCAG 2.4.11 *Focus Not Obscured*: set `scroll-padding-top: var(--gg-header-h)` and `scroll-padding-bottom: var(--gg-bottom-bar-h)` on scroll containers that have sticky bars.

---

## 6. Components
Every interactive component has a visible label, a ≥ 24 px target (WCAG 2.5.8; our own minimum is 44 px on web and 48 px on mechanic), keyboard operation, and `focus-visible` states. Loading, empty and error states are specified, never improvised. Sizes: **S 32** (ops only) · **M 40** (desktop default) · **L 48** (mobile default) · **XL 56** (mechanic primary).

### 6.1 Button
Anatomy: `[icon?] Label [→?]`. Archivo 600, sentence case, tracking +0.01em. Label 14/15/16/17 px for S/M/L/XL. Horizontal padding 12/16/20/24. Icon 16/20/20/24 px with an 8 px gap. Corners `rounded-xs`.

| Variant | Rest | Hover | Pressed | Use |
|---|---|---|---|---|
| **Primary** | `accent` fill, `fg-on-accent` label, 1 px `accent-edge` border | `accent-hover` | `accent-pressed`, translateY(1px) | The single most important action (accent budget) |
| **Secondary** | transparent, 1 px `line-emphasis` border, `fg` label | `surface-sunken` fill | `line-subtle` fill | Alternatives ("Explore services") |
| **Ghost** | no border, `fg` label | underline (1 px, offset 4) | `surface-sunken` | Tertiary actions, toolbars |
| **Destructive** | `critical` fill, paper-0 label | `critical-hover` | `critical-hover` + translate | Cancel booking, decline all, suspend |
| **Strong** | `surface-inverse` fill, `fg-inverse` label | graphite-700 fill | graphite-950 | A second emphasised action when marigold is already used, or on attention panels |

States, for every variant:
- **Focus-visible:** `focus-ring`.
- **Disabled:** `surface-sunken` fill, `fg-disabled` label, dashed `line` border, `aria-disabled`. Prefer an enabled button that explains what's missing on press, with text next to it.
- **Loading:** label stays and width is locked. A 2 px `animate-tick-progress` bar runs along the bottom edge (tick pattern). `aria-busy="true"`, further presses ignored, and a polite live region announces the action ("Confirming booking…"). The server stays idempotent (ADR-009); the UI only prevents accidental doubles.
- Primary actions are full width on mobile. A forward arrow "→" is used only for navigation forward.

### 6.2 Link
Inline: `fg` text with a 1 px `marigold-600` underline (decorative) at a 3 px offset. Hover thickens it to 2 px. Visited looks the same. Standalone ("View all services →") is Archivo 600. External links append ↗ plus visually hidden "(opens in new tab)". Links never look like buttons and buttons never look like links.

### 6.3 Text field / textarea
Anatomy: label (`body-s` 600) → optional "(optional)" marker → input → helper or error.
- Input: height L 48 (mobile) / M 40 (desktop), `surface` fill, `--gg-border-control` `line-strong`, `rounded-xs`, padding 12/14, text `body` 16 px.
- Placeholder only as a format example ("e.g. KA 05 MN 1234"), never as the label.
- Focus: `focus-ring` and `line-emphasis` border.
- Error: 2 px `critical` border, a ✕ glyph and message in `fg-critical` below, `aria-invalid` and `aria-describedby`. Validate on blur and submit, not per keystroke.
- Disabled: `surface-sunken`. Read-only: no border, `surface-sunken`, still selectable.
- Textarea (problem description): auto-grow up to 8 lines, mono counter "120 / 1000".
- WCAG 3.3.7: prefill known data (saved address, vehicle). Never ask twice in one journey.

### 6.4 Phone field (India only, MVP)
`[ +91 │ 98450 12345 ]`. The prefix is a fixed `surface-sunken` segment in `readout-s` mono, separated by a hairline and not editable. Input attributes: `type="tel"`, `inputmode="numeric"`, `autocomplete="tel-national"`. Display groups 5+5. Paste is normalised (`+91 98450-12345` → `9845012345`). Client hint: 10 digits starting 6–9. The server validates authoritatively. Errors are plain ("Enter a 10-digit mobile number").

### 6.5 OTP input
- **One** `<input>` with `autocomplete="one-time-code"`, `inputmode="numeric"`, `pattern="\d{6}"`, `maxlength="6"`, drawn as 6 visual cells (48×56 mobile, `readout-m` digits). Six separate inputs break paste, SMS autofill and screen readers.
- Cells: hairline `line-strong` boxes. The active cell has a 2 px marigold bottom bar acting as the caret. Filled cells get a `line-emphasis` border.
- Above the input: "Sent to +91 98450 12345 · Change".
- Below: "Resend code in 00:24" (mono countdown), then "Resend by SMS" and, if enabled, "Send on WhatsApp".
- **States:**
  - Error: cells get a `critical` border, message "That code didn't work. 3 attempts left." The attempt count comes from the API.
  - Expired: "Code expired. Request a new one."
  - Rate-limited: "Too many attempts. Try again in 14:52."
  - Verifying: button loading.
- WCAG 3.3.8: paste and autofill allowed, no cognitive test. Auto-submit when 6 digits arrive, with the Verify button kept as well. Android WebOTP is an optional enhancement.

### 6.6 Select / Combobox
- Native `<select>` for short static lists (≤ 7). For 2–5 options, use the Segmented control (§6.7).
- **Combobox** (ARIA 1.2 editable combobox + listbox) for brand → model → variant (catalogue API), area or pincode, and the ops mechanic picker.
- Options 48 px (mobile) / 36 px (desktop). The highlighted option gets `surface-sunken` and a 2 px left `line-emphasis` bar. The selected option gets a ✓ glyph. Type-ahead, Esc closes.
- States: loading row, "No match", and an allowed "Can't find it? Enter manually" for vehicle models.
- Popover: `shadow-overlay`, `rounded-xs`. On mobile it opens as a full-height sheet with the search field pinned at the top.

### 6.7 Segmented control
`role="radiogroup"`, 2–5 equal segments, 1 px `line-strong` outline with hairline dividers, heights 40/48. Selected: `surface-inverse` fill and `fg-inverse` label. Arrow keys move the selection. Uses: fuel type (Petrol · Diesel · CNG · Electric · Hybrid, values from the catalogue API), transmission, Doorstep/Workshop filter, ops view switch.

### 6.8 Checkbox · Radio · Switch
- **Checkbox:** 20 px square, `rounded-xs`, `line-strong` border. Checked: `surface-inverse` fill with a paper ✓. Indeterminate: a dash. The whole row (≥ 44 px) is the target.
- **Radio:** 20 px circle (a familiar convention, kept for recognisability). Selected shows an 8 px graphite dot.
- **Switch:** a rectangular 44×24 track (`rounded-xs`) with an 18 px square thumb.
  - Off: `surface-sunken` track with a `line-strong` border.
  - On: `surface-inverse` track, paper thumb carrying a 2 px marigold tick.
  - Semantics: `role="switch"`, `aria-checked`. A switch takes effect immediately. Inside forms that have a submit button, use a checkbox instead.
  - Mechanic app shows the state text next to it ("On duty" / "Off duty").

### 6.9 Date strip + time-slot grid
- **Date strip:** horizontally scrollable, today plus the bookable window from the API.
  - Each cell (min 64×72) shows weekday (`label`), date (`readout-m`) and an availability meter: 4 hairline ticks filled in proportion to slots left. Only shown when the API provides counts; otherwise "Open" / "Full".
  - Holidays: hatched cell labelled "Closed". Selected cell: `surface-inverse`.
  - Semantics: `role="radiogroup"`, arrow keys, the scroll snaps to cells.
- **Slot grid:** grouped Morning / Afternoon / Evening (`label` headers). 2 columns on mobile, 4 on desktop. Cells are 48 px tall with the time in `readout-m` ("10:00 am").

| Slot state | Visual | Semantics |
|---|---|---|
| Available | `surface`, `line-strong` hairline | radio |
| Selected / held | `surface-accent` + 2 px `line-emphasis` border + 3 px marigold top bar | `aria-checked` |
| Limited | "2 left" in `fg-tertiary`, only if the API returns counts | — |
| Unavailable | `hatch`, `fg-tertiary` "Full" | `aria-disabled`, reason announced |
| Hold expiring | Summary readout "Held for 01:58" turns `fg-critical` under 2 min | polite live announcements at 2 min and 0 |

Selecting a slot creates the 10-minute hold (ADR-005). If the hold fails (409 `SLOT_UNAVAILABLE`), the cell becomes unavailable and an inline message offers the nearest alternatives. Availability is advisory; Confirm re-validates on the server.

### 6.10 Booking stepper: 12 steps in 5 visible phases
| Phase | Label | Brief steps (§3.5) | Notes |
|---|---|---|---|
| 01 | Vehicle | 1 Select vehicle | Add vehicle inline. Registration lookup only if a provider is configured, never mandatory |
| 02 | Service | 2 Category · 3 Service/package · 4 Describe problem · 5 Photos/videos | Steps 4–5 are optional for packages and prompted for diagnostics/repairs (per service config) |
| 03 | Location | 6 Select location · 7 Serviceability check | Step 7 runs automatically. Outside the area: clear message plus "Notify me" (consented) |
| 04 | Slot | 8 Dates/slots · 9 Select slot | Selecting a slot starts the hold countdown |
| 05 | Review | 10 Cost breakdown · 11 Confirm | Confirm is idempotent. No confirmation screen without a committed booking |
| — | (Confirmation page) | 12 Notifications | System step: shows the real per-channel delivery status from the API |

- Visual: a 5-segment **tachometer bar**. Each segment carries a mono index and a label. Done segments are a graphite fill and can be tapped to edit. The current segment gets a 2 px marigold underline and a bold label. Future segments are hairline.
- Mobile shows "Phase 2 of 5 · Service" plus the 5-tick bar and the inner step title.
- Semantics: `<nav aria-label="Booking progress"><ol>`, `aria-current="step"`. The draft autosaves (resumable, US-BK-1).

### 6.11 Price breakdown table
- Rows in this order:
  1. Service/package lines.
  2. Parts, labour and consumables, each itemised.
  3. Travel charge.
  4. Discount, written as "− ₹200".
  5. **Subtotal**.
  6. Tax lines exactly as returned by the API (e.g. CGST/SGST or IGST with rates).
  7. **Total**, in `readout-l` mono.
- Amounts right-aligned with `numeric`. Labels left in `body-s`, qualifiers in `fg-tertiary`.
- A header tag says **"Estimate"** (pre-inspection) or **"Final"** (invoice).
- Footnote: "Price locked at 10:02 am, 9 Dec. You'll approve any extra work before it starts."
- When `is_draft_business_data` is true (ADR-014), show a diagonal `type-label` watermark: "DRAFT PRICING — NOT FOR LAUNCH".
- Never computed in the frontend. Values come from the price snapshot API (ADR-014). Semantics: `<table>` with `<caption>`, `<th scope>`.

### 6.12 Status chip & stage → tone map
Anatomy: `[glyph] Label`. Heights S 20 (tables), M 24 (default), L 32 (tracking header). Archivo 600, wdth 87.5, 13 px (S: 12 px), sentence case, `rounded-xs`, padding 8/10. Glyphs are SVG shapes, not font characters.

| Tone | Glyph | Light (bg / fg) | Meaning |
|---|---|---|---|
| neutral | — bar | paper-100 / graphite-700 | Informational, waiting on someone else |
| scheduled | ○ ring | steel-50 / steel-700 + steel-600 border | Planned, queued, confirmed for later |
| active | ● dot (pulses **only** when data is live) | graphite-900 / paper-50, marigold dot | Work or movement happening now |
| attention | ◆ diamond | marigold-500 / graphite-950 | **The viewer must act next** |
| success | ✓ check | green-50 / green-700 | Completed milestone |
| critical | ✕ cross | red-50 / red-700 | Failed, blocked, overdue, disputed |

Tone is **audience-relative**: attention means *the person looking at it* must act. The pulse appears only on D3, W2 and W10, and only while realtime is connected and location sharing is on.

| # | Stage (enum, brief §3.6) | Customer label | Customer tone | Ops / mechanic tone |
|---|---|---|---|---|
| D1 | `BOOKING_CONFIRMED` | Booking confirmed | scheduled | **attention** for the dispatcher until assigned |
| D2 | `MECHANIC_ASSIGNED` | Mechanic assigned | scheduled | scheduled |
| D3 | `MECHANIC_ON_THE_WAY` | Mechanic on the way | active ● (live) | active ● (live) |
| D4 | `MECHANIC_ARRIVED` | Mechanic has arrived | active | active |
| D5 | `VEHICLE_INSPECTION` | Inspecting your car | active | active |
| D6 | `ESTIMATE_GENERATED` | Preparing your estimate | active | active |
| D7 | `AWAITING_APPROVAL` | Needs your approval | **attention** | neutral (waiting on customer); critical once the response SLA is exceeded |
| D8 | `SERVICE_IN_PROGRESS` | Service in progress | active | active |
| D9 | `QUALITY_CHECK` | Quality check | active | active |
| D10 | `SERVICE_COMPLETED` | Service completed | success | success |
| D11 | `PAYMENT_PENDING` | Payment due | **attention** | neutral (finance: critical when overdue) |
| D12 | `PAYMENT_COMPLETED` | Paid | success | success |
| W1 | `PICKUP_SCHEDULED` | Pickup scheduled | scheduled | scheduled |
| W2 | `VEHICLE_PICKED_UP` | Picked up, heading to workshop | active ● (live on pickup leg) | active ● |
| W3 | `VEHICLE_AT_WORKSHOP` | At the workshop | active | active |
| W4 | `DIAGNOSTICS_IN_PROGRESS` | Diagnostics in progress | active | active |
| W5 | `REPAIR_ESTIMATE_READY` | Repair estimate: needs your approval | **attention** | neutral (waiting on customer) |
| W6 | `REPAIR_APPROVED` | Repair approved | scheduled | scheduled |
| W7 | `REPAIR_IN_PROGRESS` | Repair in progress | active | active |
| W8 | `QUALITY_INSPECTION` | Final quality inspection | active | active |
| W9 | `READY_FOR_DELIVERY` | Ready for delivery | success | **attention** for the dispatcher (schedule delivery) |
| W10 | `OUT_FOR_DELIVERY` | Out for delivery | active ● (live on delivery leg) | active ● |
| W11 | `VEHICLE_DELIVERED` | Delivered | success | success |

**Exception overlays** are shown *next to* the stage chip, not instead of it. These names are proposals to be aligned with A3's `docs/architecture/DOMAIN_MODEL.md`.

| Overlay | Customer | Ops |
|---|---|---|
| Running late (new ETA) | neutral + new time | critical |
| Rescheduled | scheduled | scheduled |
| Cancelled | neutral | neutral |
| Waiting for parts | neutral + explanation | attention |
| Estimate declined | neutral | neutral |
| Payment failed | critical (retry) | critical |
| Escalated / disputed | neutral (support contact) | critical |
| Not synced (mechanic, local) | — | scheduled ↻ / critical when failed |

Customer labels are draft copy and need product-owner approval (§14).

### 6.13 Service timeline (doorstep and workshop tracks)
- **Layout:** vertical rail on mobile and in side panels. On wide tracking and ops detail screens it can become horizontal (≥ `lg`).
- **Node shapes:**
  - Done: 8 px filled square (`fg`).
  - Current: 12 px square with a 2 px marigold ring, or solid marigold when the tone is attention.
  - Upcoming: 8 px hollow hairline square.
  - Not applicable: dash with `hatch`.
  - Exception: red ✕.
- **Rail:** 2 px. Solid `line-emphasis` up to the current node, 1 px dashed `line-strong` after it.
- **Each node shows:** label (`title-s` for current, `body-s` otherwise), timestamp (`readout-s`, "10:12 am"), actor ("Ravi K., mechanic"), and an evidence link ("3 photos") when available. Done nodes older than the last 3 collapse into "Show 5 earlier steps".
- **Track switch:** when a doorstep job is transferred to the workshop, the doorstep rail ends at the transfer node and a 45° chamfered branch starts the **workshop track** at `PICKUP_SCHEDULED`. The remaining doorstep nodes show as "Not applicable (moved to workshop)". Exact transition rules belong to A3's state machine.
- **Data:** fed by domain events (ADR-007). Never show a future timestamp as fact; planned times read "Planned 10:30 am".
- **Semantics:** `<ol>`, current item `aria-current="step"`. A polite live region announces stage changes once.

### 6.14 Instrument readout (ETA, odometer, KPIs)
Anatomy, on the instrument or paper surface:
```
LABEL (type-label, fg-tertiary)          [status chip?]
14 min                ← readout-xl value + unit (fg-secondary, one step smaller)
Arrives about 10:42 am                   ← body-s, fg-secondary
● Live · updated 8 s ago · Google Maps   ← readout-s qualifier: freshness + source
├┼┼┼┼┼┼┼┼┼┤                               ← optional tick scale (progress, capacity)
```
| State | Rule |
|---|---|
| Live | Last update ≤ 30 s. Live dot pulses (motion-safe) |
| Stale | 30 s – 5 min. The value turns `fg-secondary` and the qualifier reads "Last updated 3 min ago". No pulse |
| Unavailable | Value is "—" with the reason: "ETA unavailable · mechanic not sharing location" |
| Approximate | Sandbox or haversine ETA (ADR-012): qualifier "Approximate (straight-line estimate)" |
| Loading | Mono placeholders "-- min". `aria-busy` |

- Values are never extrapolated or animated toward a guess. A numeric change rolls over `--gg-dur-readout`, or is instant under reduced motion.
- KPI readouts (ops) show the period ("Today, 00:00–now"). A delta appears only when the comparison is real.
- Thresholds (30 s / 5 min) are proposals, to be confirmed with A3 (ADR-008 polls every 15 s).

### 6.15 Map panel
- Provider: Google Maps (ADR-012), using a custom instrument style: graphite land, hairline paper roads, a marigold route line.
- The mechanic marker is a square with a heading chevron. The destination marker is a home glyph pin. Map attribution always stays visible.

| State | Visual | Copy |
|---|---|---|
| **Live** | Solid marker, accuracy ring, marigold route, "Live" chip | "Updated 8 s ago" |
| **Last known** | Hollow marker labelled with its timestamp, hatched overlay strip | "Last known location · 10:31 am (6 min ago). Connection to the mechanic's phone was lost." |
| **Not sharing** | Destination only, no mechanic marker | Before the journey: "You'll see the mechanic here once they start the journey and share location." After arrival: "Location sharing ended when the mechanic arrived." |
| **Reconnecting** | Top banner, marker frozen | "Reconnecting… checking every 15 s" (ADR-008 polling) |
| **Map unavailable** | No map tiles. Address card plus ETA readout | "Map couldn't load. Tracking details are still updating below." |
| **Sandbox** | Corner tag "TEST MODE · approximate" | — |

Never interpolate or animate a marker between real points beyond the actual received positions (ADR-008).

### 6.16 Estimate line item (approve / decline)
```
┌──────────────────────────────────────────────────────────┐
│ ▲ SAFETY-CRITICAL                       PART + LABOUR    │  type-label row
│ Front brake pads: replace                     ₹2,840     │  title-s + numeric
│ Pads measured at 2 mm. Replace below 3 mm.               │  body-s observation
│ [▣][▣][▶]  2 photos · 1 video                            │  evidence thumbnails (open viewer)
│ Parts ₹2,200 · Labour ₹640 · GST in total below          │  readout-s breakdown
│ ┌───────────────┬────────────────┐                       │
│ │   Decline     │   ✓ Approve    │  ← radiogroup, 48 px, no default
│ └───────────────┴────────────────┘   Ask a question      │
└──────────────────────────────────────────────────────────┘
```
- **Item states:** undecided (hairline border), approved (`line-emphasis` left bar, ✓), declined (`fg-secondary` text, struck price only in the summary), revised ("v2", previous price shown struck with "Revised 11:58 am").
- The safety-critical flag is an *outline* chip in the critical tone with the safety-critical triangle glyph (§7). No fear copy.
- **Sticky footer:** "Approving ₹3,480 of ₹6,120 · 3 of 5 items" plus primary **"Review decision"**.
- **Confirmation sheet:** lists every line as Approved or Not approved. Undecided lines count as not approved and are listed explicitly. If a safety-critical line is declined, the sheet notes "You've declined a safety-critical item. The mechanic will record this." Submitting calls the idempotent decision API.
- After submitting: "Decision recorded at 12:04 pm. A copy has been sent to you." (US-ES-1 audit).
- Toggles never auto-submit. "Ask a question" opens a sheet with a text field and puts the estimate into clarification.

### 6.17 Sheet & dialog
- **Bottom sheet (mobile):**
  - Top corners `rounded-sm`, 32×4 hairline drag handle, snap points (tracking 30 / 60 / 92%), `max-height: 92dvh`.
  - A Close button is always present: dragging is optional (WCAG 2.5.7).
  - Scrim is graphite-950 at 48%. Background `inert`, focus trapped, Esc closes, focus returns to the trigger.
- **Dialog (≥ `md`):** centred, max-width 560, `rounded-sm`, `shadow-overlay`, `title-m` title. Actions right-aligned with the primary rightmost. Destructive confirmations use explicit verbs ("Cancel booking"), never "OK".
- **Side panel (ops):** 480 px from the right, non-modal by default (keeps the board interactive), modal for edits.

### 6.18 Toast
- Anatomy: glyph + one-line message + optional action + close. Position: mobile bottom, above the action bar; desktop bottom-left.
- One visible at a time, queued.
- Info and success: 6 s, paused on hover/focus. Toasts with an action, and all errors, persist until dismissed (WCAG 2.2.1).
- `role="status"` for info, `role="alert"` for errors.
- Never the only place important information appears. Booking confirmation, payment results and estimate decisions get pages or inline states.

### 6.19 Skeleton
- Blocks in `surface-sunken` with a hairline `line` outline. `animate-skeleton` opacity pulse, static under reduced motion. Shapes match the final layout; readouts show "--".
- The region carries `aria-busy="true"`. After 10 s, swap in: "Still loading. Check your connection." plus Retry.

### 6.20 Empty & error states
- **Anatomy:** a small technical line illustration (≤ 120 px, silver or graphite strokes, optional grid), `title-m`, one sentence, one primary action, and optionally a secondary link.
- **Errors** add a reference line in `readout-s`: "Ref: SLOT_UNAVAILABLE · 10:42:13". This is the RFC 9457 `code` from ADR-009, so support can trace it.
- **Required cases:**
  - No vehicles.
  - No bookings.
  - No slots: show the next available date when the API returns one.
  - Outside service area: notify-me.
  - Offline.
  - Payment failed: state only what the system knows, e.g. "If money was deducted, it will be refunded automatically" only when policy and API confirm it.
  - 404.
  - Permission denied (location, camera).
  - Session expired.

### 6.21 Data table (ops)
- Rows: default 44 px, `data-density="compact"` 36 px. The header is sticky, uses `type-label` and sits on `surface-sunken`.
- Columns: IDs, refs and times in `readout-s` (left). Money right-aligned with `numeric`. Status as an S chip. Text left, truncated with the full text on focus/tooltip.
- Attention and critical rows get a 3 px left tone stripe in addition to the chip.
- Sortable headers are buttons with `aria-sort`.
- Selection: checkbox column, shift-click range, plus a bulk action bar.
- Row actions appear on hover **and** focus, never hover-only. Keyboard follows the grid pattern: arrows, Enter opens, Space selects.
- Live updates: new or changed rows get `surface-accent` for 2 s, or a static "Updated" tag under reduced motion. The header shows "Realtime: connected · 10:42:07".
- States: skeleton rows, empty (with active filters listed and "Clear filters"), error with ref. Cursor pagination ("Load more", ADR-009) or virtualised rows for large lists.

### 6.22 Mechanic verification badge
- **Customer-facing (only `VERIFIED` mechanics can be assigned, US-MC-1):** a custom shield-check glyph plus "Verified mechanic" in the success tone. Tap opens a sheet titled **"What GroomyGaadi verified"**: the checks actually configured by ops (e.g. government ID, address, skills assessment) with a "Verified on 12 Nov 2026" date.
- **The badge copy must never list a check ops doesn't perform** (§14).
- Ops variants: Documents pending (neutral) · Under review (scheduled) · Verified (success) · Document expiring (attention) · Suspended (critical).

---

## 7. Iconography
- **Base set: Lucide** (ISC licence), via `lucide-react` with `strokeWidth={1.5}` and `absoluteStrokeWidth` so strokes stay 1.5 px at every size. 24 px grid with a 2 px live-area padding. Rendered at 16 / 20 / 24 px. Colour is `currentColor`.
- Only icons from the approved list in `packages/ui/icons` may be used (curated in S1-06). No mixing of icon sets.
- **Custom automotive glyphs**, drawn on the same 24 px grid with 1.5 px stroke and round caps and joins to match Lucide.
  - Service categories (12): periodic service (spanner + calendar tick), inspection (clipboard + car), oil & filter (oil can + filter), battery (12 V battery), brakes (disc + caliper), AC (vent + fan), wheels & tyres (tyre tread), diagnostics (OBD port), breakdown (warning triangle + car), wash & detailing (droplet + polish), minor repairs (spanner + screwdriver), pre-purchase inspection (magnifier + car).
  - Domain glyphs: hatchback/sedan/SUV/MUV side views, odometer, fuel types (petrol nozzle, diesel nozzle with "D", CNG cylinder, EV plug), transmission (H-pattern, P-R-N-D), workshop lift, flatbed pickup, doorstep pin (house), workshop pin, evidence camera, safety-critical (triangle + spanner), verified shield-check, location sharing on/off, sync states (queued ○, syncing ↻, synced ✓, failed ✕).
- Status glyphs (§6.12) are geometric shapes, not icons.
- Icons always sit next to a text label, except universally understood controls (close, back, search), which carry `aria-label`.

## 8. Illustration & photography
**Technical illustration (primary visual language):**
- Orthographic elevations (side, top, front) of *generic* archetypes: hatchback, sedan, compact SUV, MUV. No identifiable manufacturer design.
- 1.5 px strokes in graphite-900 on paper or silver-300 on instrument. Glass gets a silver-100 fill. Shading is hatch only, no gradients.
- **Callouts:** 4 px nodes, thin leader lines, mono index ("03") and a `type-label` caption. The focus node is filled `fg`. It turns marigold only when the illustration itself is the screen's focal point (e.g. an inspection report highlighting the faulty part).
- **Inspection diagram:** a top-down car divided into zones (FL tyre, bonnet, windscreen…) with tap targets of at least 48 px. The same SVG is reused by the mechanic app for pickup condition marking (dent ●, scratch ─, crack ✕) and by customer inspection reports.
- Delivered as optimised inline SVG. The homepage hero uses an SVG elevation instead of a photo, keeping LCP on text (NFR LCP < 2.5 s on 4G).

**Photography art direction:**
- Real, documentary, unposed.
- South Bangalore context: apartment basements, gated layouts, tree-lined residential streets, morning light.
- Hands, tools and vehicles over faces. Uniforms in plain graphite with at most one marigold detail.
- Grading: muted saturation, lifted shadows, warm off-white highlights. Shallow depth of field on details.
- **No** visible brand logos, number plates, staged thumbs-up, handshakes, or "team" claims.
- Frames are sharp, with a hairline border and an optional editorial caption in `caption` style ("Fig. 02, tyre tread check").
- Text is never placed over busy image areas. Use a ≤ 48% graphite scrim only under short captions.
- **AI-generated interim images (B12) must never be presented as real staff or customers.** Captions describe the activity, not a person, and every file is tracked for replacement (§13).

## 9. Motion
| Token | Duration | Easing | Animates |
|---|---|---|---|
| `--gg-dur-micro` | 90 ms | standard | Button press, checkbox, switch thumb |
| `--gg-dur-fast` | 140 ms | standard | Hover/focus colour, underline (Tailwind default transition) |
| `--gg-dur-base` | 220 ms | standard | Expand/collapse, chip tone change, tab indicator |
| `--gg-dur-slow` | 360 ms | enter (in) / exit (out, ×0.75) | Sheet, dialog, side panel, route-level fade |
| `--gg-dur-readout` | 600 ms | instrument (needle settle) | Numeric roll, gauge sweep, timeline progress fill |
| `--gg-dur-pulse` | 2000 ms loop | enter | Live dot only |

Easings: `standard` cubic-bezier(0.2,0,0,1) · `enter` (0,0,0.2,1) · `exit` (0.4,0,1,1) · `instrument` (0.3,1.25,0.6,1), a single slight overshoot used for gauges only.
Rules:
- Motion explains a change of state or place, never decoration. No parallax, no scroll-jacking, no looping hero animation, no confetti.
- Animate `transform` and `opacity` only (plus colour). One moving thing at a time per viewport.
- **`prefers-reduced-motion: reduce`:** all `--gg-dur-*` drop to 0 ms (tokens.css). The pulse becomes a static ring. Readouts update instantly. Sheets appear without sliding.
- Never animate a value toward a guess (ETA, map marker).

## 10. Accessibility: WCAG 2.2 AA checklist (applies to all apps)
| Criterion | Design system answer |
|---|---|
| 1.4.3 / 1.4.11 Contrast | §3.5 table. Control borders `line-strong` ≥ 3:1. Focus ring ≥ 5:1 |
| 1.4.1 Use of colour | Status = glyph + label + colour. Errors have an icon and text |
| 1.4.4 / 1.4.10 Resize & reflow | rem-based fluid type (max ≤ 2× min). Single column at 320 CSS px. No horizontal scroll except the date strip |
| 1.4.12 Text spacing | No fixed-height text containers |
| 2.1.1 Keyboard | Every component is operable by keyboard. Ops has shortcuts plus a `?` help sheet |
| 2.4.7 / 2.4.11 Focus visible, not obscured | `focus-ring`. Scroll padding for sticky bars |
| 2.5.7 Dragging movements | Sheet drag, dispatch drag-and-drop and map pan all have button alternatives |
| 2.5.8 Target size | ≥ 24 px everywhere. Product minimum 44 px (web), 48 px (mechanic) |
| 3.2.6 Consistent help | "Help & support" sits in the same place (header menu and footer, or job header in mechanic) on every screen |
| 3.3.1 / 3.3.3 Errors | Inline, specific, with a suggestion |
| 3.3.7 Redundant entry | Prefill vehicle and address. Never re-ask in the same journey |
| 3.3.8 Accessible authentication | OTP paste and autofill allowed, no CAPTCHA puzzles |
| 4.1.3 Status messages | Polite live regions for stage changes, hold timer milestones and toasts |

## 11. Per-app adaptation
| | `apps/web` (customer) | `apps/mechanic` (PWA) | `apps/ops` (control centre) |
|---|---|---|---|
| Character | Editorial and calm. Paper surface, Newsreader voice | Tool-like, glove-friendly, outdoor-legible | Dense instrument panel, keyboard-first |
| Surface | Paper; instrument for tracking | Paper; `data-contrast="high"` toggle (auto-suggested on high ambient light where supported, otherwise manual) | Instrument for overview and dispatch; paper for forms and config (user toggle) |
| Type | Full scale | No Newsreader. `body` 17 / `body-s` 15. Titles `title-l` | No display serif except page title. Tables 14/13 px |
| Targets | ≥ 44 px, primary L 48 | ≥ 48 px, primary **XL 56**, 8 px min spacing between targets | ≥ 32 px (S) in tables, ≥ 40 px elsewhere |
| Layout | Mobile-first 4/8/12-col grid | One-hand: all primary actions in a **sticky bottom action bar** (thumb zone). Content scrolls above. Bottom tab bar: Today · Jobs · Alerts · Profile | App shell: 64 px icon rail + top bar (⌘K search, date, zone filter, realtime status) + panes |
| Specific | Sticky "Book a service" bar after the hero on mobile. Price always visible in booking | **Connectivity bar** (Online / Offline: changes saved on this phone / Syncing 3 of 5 / Sync failed: retry). **Per-item sync glyph** on every mutation (ADR-010). Never discard unsynced work. Camera capture with retry per file. Location-sharing state always visible while on a job | Shortcuts: `⌘K` palette, `/` filter, `j/k` move, `Enter` open, `a` assign, `r` reassign, `g d` dispatch, `g o` overview, `?` help. Sandbox badge on providers (ADR-012). Every mutation shows the audit actor and time |

## 12. Screen architecture
Conventions: wireframes are mobile (≈390 px) unless marked. `[Primary]` is the marigold button, `[Secondary]` outline, `▢` a hairline region.

### 12.1 Homepage (`apps/web` `/`)
**Section order:**
1. Header.
2. **Hero.**
3. Establishing photo band.
4. Service index.
5. How doorstep servicing works (+ workshop branch).
6. Transparent pricing.
7. Mechanic verification.
8. Warranty promise.
9. Customer reviews (honest launch state).
10. Coverage in South Bangalore.
11. FAQs.
12. Contact & support.
13. Footer.

```
┌──────────────────────────────────┐
│ Groomy▌GAADI            Menu ≡   │ header 56, hairline
├──────────────────────────────────┤
│ SOUTH BANGALORE · DOORSTEP CAR   │ type-label, fg-accent
│ SERVICE                          │
│ Your car.                        │ display-xl
│ Your doorstep.                   │
│ Complete peace of mind.          │ (italic)
│ A verified mechanic services     │ body-l, 3 lines max
│ your car at home. See the price  │
│ first; approve every extra rupee.│
│ [ Book a service             → ] │ Primary L, full width
│ [ Explore services             ] │ Secondary
│ Track a booking  [GG-______ ][→] │ inline field + ghost button
│ ┌ engineering grid ────────────┐ │
│ │  01 Oil ┐        02 AC ┐     │ │ SVG side elevation,
│ │   ╭─────┴──────────┴──╮      │ │ numbered callouts
│ │  ═(◉)═══════════════(○)═     │ │ focus node in fg
│ │ ├┼┼┼┼┼┼ ground ruler ┼┼┼┼┼┤  │ │
│ └──────────────────────────────┘ │
│ Now booking in JP Nagar, Jaya-   │ zone list from API
│ nagar, BTM Layout … See coverage │ ("proposed" until B6)
└──────────────────────────────────┘
```
Desktop (≥ `lg`): the hero splits into cols 1–6 (copy and CTAs) and cols 7–12 (elevation drawing on the engineering grid with registration marks). Under the drawing, aligned to the same columns (not floating), sits an instrument strip labelled **"EXAMPLE: how tracking looks"**: stage chip, ETA readout and a 5-node mini rail.
- **Establishing band:** `hero-doorstep-service` photo, 21:9 desktop / 4:5 mobile, captioned. It sits below the fold on mobile, so it never becomes the LCP element.
- **Service index:** a numbered **parts-catalogue index**, not cards. Ruled rows: `01` (mono) · name · Doorstep/Workshop marker · duration · "from ₹—" (API) · →. Two columns of 6 at `lg`, one column on mobile, plus a Doorstep/Workshop segmented filter.
- **How it works:** the actual timeline component drawn as a horizontal track: Book → Verified mechanic assigned → Arrives → Inspects & quotes → *You approve* (marigold node) → Work & quality check → Pay & warranty. The **workshop branch** splits off after "Inspects & quotes": Pickup → Workshop → Delivered to your door.
- **Pricing:** an "Illustrative example" price breakdown (component §6.11, sample data clearly labelled) beside three editorial rules: price before you book, no work without your approval, itemised GST invoice.
- **Verification:** a "Verification record" spec plate listing the configured checks, with the badge (§6.22). Content comes from ops (§14).
- **Warranty:** "1-month warranty on eligible full-service packages" as a two-column ledger (Covered | Not covered) from the policy API, with a link to terms (B3).
- **Reviews (honest launch state):** a section keyline "Customer reviews", a readout "Published reviews **0**", and the copy: *"We're new in South Bangalore. Reviews appear here only from customers with a completed, paid booking, shown unedited."* When real reviews exist, each shows first name and initial, area, service, date and a "Verified booking" tag. Never invent or seed reviews.
- **Coverage:** a schematic line map of South Bangalore (drawn, not Google tiles) with area labels and status (Live / Coming soon) from the zones API, plus a pincode checker.
- **FAQs:** `<details>` accordion with ruled rows. **Contact:** phone, WhatsApp, email and hours from config (3.2.6 consistent help). **Footer:** legal links (privacy, terms, warranty T&C marked "pending legal review" until B11), company and GSTIN from config.

### 12.2 Service catalogue & detail
```
CATALOGUE                             DETAIL (/services/[slug])
┌──────────────────────────┐          ┌──────────────────────────┐
│ Services        display-m│          │ 04 · BRAKES     type-label│
│ Prices for: Swift VXi ▾  │ vehicle  │ Brake inspection & repair│ display-m
│ [All|Doorstep|Workshop]  │ segmented│ ┌ spec plate (chamfer) ─┐│
│ ─────────────────────────│          │ │DURATION   45–60 min    ││ readouts
│ 01 Periodic service    → │ index    │ │WHERE      Doorstep     ││
│    Doorstep · 2–3 h      │ rows     │ │WARRANTY   Eligible     ││
│    ₹— incl. GST          │          │ │PRICE      from ₹—      ││
│ 02 General inspection  → │          │ └────────────────────────┘│
│ …                        │          │ What's included  ✓ list   │
└──────────────────────────┘          │ Parts & consumables table │
                                      │ How it works (mini rail)  │
                                      │ FAQs                      │
                                      │▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔│
                                      │ from ₹— [Book this    →] │ sticky bar
                                      └──────────────────────────┘
```
Desktop: the catalogue uses a 2-column index. Detail places content in cols 1–7 and a sticky "Job card" summary with the CTA in cols 9–12. Prices always come from the API: "from ₹X" without a vehicle, the segment price with one (US-CAT-1).

### 12.3 Booking journey (`/book`)
```
┌──────────────────────────────────┐
│ ← Phase 2 of 5 · Service    Help │
│ ▰▰▱▱▱  tachometer stepper        │
├──────────────────────────────────┤
│ Describe the problem   title-l   │
│ (optional for packages)          │
│ ▢ textarea  0/1000               │
│ Add photos or videos  ▢▢▢ +      │
│                                  │
│▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔│
│ Estimate ₹1,499  details ▴       │ sticky bar, shadow-raised
│ [ Continue                   → ] │
└──────────────────────────────────┘
```
- Desktop: step content in cols 1–7. Cols 9–12 hold a sticky **Job card**, a ruled summary that fills as you go (vehicle, service, location, slot, price) with mono values. Each row has an "Edit" ghost link back to its phase.
- Phase 4 shows the date strip and slot grid (§6.9). Phase 5 shows the price breakdown (§6.11) plus the cancellation policy summary and **[Confirm booking]**.
- Failure recovery: a 409 on confirm returns to the slot grid with alternatives and keeps every other answer. The draft resumes from "My bookings".

### 12.4 Booking confirmation (only after the API confirms the commit)
```
┌──────────────────────────────────┐
│ ✓ BOOKING CONFIRMED  success chip│
│ GG-7K3QH2 ⧉        readout-xl    │ copy button
│ Wed, 9 Dec · 10:00–11:00 am      │ readout-m
│ 12th Cross, JP Nagar 6th Phase   │
│ ─────────────────────────────────│
│ MECHANIC  Assigning now. We'll   │ honest pre-assignment state
│ notify you when confirmed.       │
│ ─────────────────────────────────│
│ CONFIRMATION SENT                │ step 12, real statuses:
│ WhatsApp ✓ Delivered 10:02       │ Queued / Sent / Delivered /
│ SMS      ○ Queued                │ Failed: retrying
│ ─────────────────────────────────│
│ Price breakdown (snapshot) ▾     │
│ What happens next  (mini rail)   │
│ [ Track booking              → ] │
│ Add to calendar · Reschedule or  │
│ cancel (free until 8:00 am)      │ policy from API (B4)
└──────────────────────────────────┘
```

### 12.5 Live tracking (`/bookings/[id]`), instrument surface
```
┌──────────────────────────────────┐
│ ← GG-7K3QH2      ● Live · 8 s    │
│ ┌ MAP PANEL (45vh) ────────────┐ │ §6.15 states
│ │      ■→ mechanic             │ │
│ │        ╲ marigold route      │ │
│ │         ⌂ your address       │ │
│ └──────────────────────────────┘ │
│ ═══ sheet (snap 30/60/92%) ═════ │
│ ● Mechanic on the way   chip L   │
│ ETA  14 min      readout-xl      │
│ Arrives about 10:42 am           │
│ ▢ Ravi K. ⛨ Verified mechanic    │ badge → sheet
│   Skills: periodic, brakes       │ ops-configured skills only
│ [ Call mechanic ] [ Support ]    │ masked number (ADR-011)
│ TIMELINE (§6.13) doorstep track  │
└──────────────────────────────────┘
```
- Desktop: map in cols 1–7, panel in cols 8–12 (readout, mechanic, contact, timeline).
- When the stage is attention (estimate ready), the sheet opens to 60% with **[Review estimate]** as the primary action.

### 12.6 Estimate approval (`/bookings/[id]/estimate`), paper surface (reading and deciding)
- Header: "Estimate v2 · from Ravi K. · sent 11:42 am".
- Summary readouts: Proposed total · Safety-critical items · Valid until (if configured).
- Evidence strip, then line items (§6.16), then the price breakdown (§6.11).
- Sticky footer: approval summary plus **[Review decision]**, which opens the confirmation sheet.
- Desktop: line items in cols 1–8, sticky decision summary in cols 9–12.

### 12.7 Mechanic: Today and Job
```
TODAY                                 JOB  /jobs/[id]
┌──────────────────────────┐          ┌──────────────────────────┐
│ Today · Wed 9 Dec        │          │ ← GG-7K3QH2  ◆ Approval  │
│ On duty [■□] ● Online    │ switch + │ Accept·Travel·Inspect·   │ 6-phase
│ ─────────────────────────│ sync bar │ Estimate·Work·Handover   │ stepper
│ NEXT  10:00–11:00        │          │ ─────────────────────────│
│ JP Nagar 6th Ph · 3.2 km │          │ Swift VXi · KA05MN1234   │ readout-s
│ Periodic service         │          │ Customer: Anil S. (shown │ masked
│ ○ Assigned               │          │ only while ACCEPTED)     │ ADR-011
│ ─────────────────────────│          │ Address ▸ [Navigate ↗]   │
│ LATER (2) ▾              │          │ CHECKLIST 12/20 ▰▰▰▱     │
│ DONE (1) ▾               │          │ ▢ Brake pads  ↻ syncing  │ per-item
│                          │          │ ▢ Tyres       ✓ synced   │ sync glyph
│▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔│          │▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔│
│ [   Start journey      ] │ XL 56    │ [ Add evidence ][Next →] │ XL 56
│ Today Jobs Alerts Profile│ tabs     │                          │
└──────────────────────────┘          └──────────────────────────┘
```
The 17 workflow steps from brief §4 map onto 6 phases:
- **Accept:** 1–2.
- **Travel:** 3–8 (view, navigate, start journey, share location, arrive).
- **Inspect:** 9–10.
- **Estimate:** 11–12.
- **Work:** 13–15.
- **Handover:** 16–17.

Workshop jobs add Transfer, Pickup condition (inspection diagram) and Handover. While waiting for approval, the Job screen shows a neutral "Waiting for customer · sent 11:42" readout, and the work actions for unapproved lines stay locked with the reason shown.

### 12.8 Ops: overview and dispatch board (≥ 1024 px, instrument surface)
```
OVERVIEW
┌────┬──────────────────────────────────────────────────────────────────────┐
│rail│ ⌘K Search…   Today 09 Dec ▾   Zone: All ▾   Realtime ● 10:42:07  Sandbox│
│ ⌂  ├──────────────────────────────────────────────────────────────────────┤
│ ▤  │ TODAY 38 │ ACTIVE 12 │ UNASSIGNED ◆4 │ DELAYED ✕2 │ WORKSHOP 5 │       │ KPI readouts
│ ◫  │ PENDING PAY ₹42,300 │ REVENUE ₹1,18,400 │ WARRANTY 1 │ COMPLAINTS 0   │ readout-l
│ ⚙  ├───────────────────────────────┬──────────────────────────────────────┤
│    │ NEEDS ACTION (sorted by risk) │ TODAY BY ZONE  08 ─ 12 ─ 16 ─ 19     │
│    │ ◆ GG-… unassigned · 10:00     │ JP Nagar  ■■□□■   (timeline lanes)   │
│    │ ✕ GG-… delayed 18 min         │ Jayanagar ■□■■                       │
│    │ ✕ WhatsApp failed → SMS sent  │ BTM       □■                         │
│    │ ◆ Estimate SLA 25 min         │ WORKSHOP BAYS  1■ 2■ 3□ 4■           │
└────┴───────────────────────────────┴──────────────────────────────────────┘
DISPATCH BOARD
┌──────────────┬──────────────────────────────────────────┬──────────────────┐
│ UNASSIGNED 4 │ MECHANIC  08    10    12    14    16   19│ GG-7K3QH2        │
│ ◆ 10:00 JP N │ Ravi K.   [▨▨|■■■■]  [▨|■■]              │ Periodic · JP Nag│
│   Periodic   │ Suresh M.      [▨|■■■■■■]                │ SUGGESTED        │
│ ◆ 11:00 BTM  │ Arjun P.  [■■]   ░░ off ░░   [▨|■■■]     │ 1 Ravi K. ✓zone  │
│   Brakes     │ ▨ travel  ■ job  ┆ buffer   │ now line     │  ✓skills ✓free   │
│ j/k · Enter  │                                          │  3.2 km approx   │
│              │                                          │ [Assign (a)]     │
└──────────────┴──────────────────────────────────────────┴──────────────────┘
```
- Lanes show the reserved window including travel (`hatch`) and buffer (dotted), matching ADR-005.
- Overlap attempts return a 409 and are shown inline: "Conflicts with GG-… 10:30–11:30".
- Drag-to-assign is optional. Keyboard and button assignment are always available (2.5.7).
- KPI values come from the analytics API only. The figures above are layout placeholders, not data.

---

## 13. Imagery brief: interim AI-generated images (B12, replace with commissioned photography)
Target directory: `apps/web/public/brand/`. Masters are JPG at ≥ 3200 px on the long edge, served via `next/image` (AVIF/WebP).
**Status (2026-12-13):** visit photos in `apps/web/public/brand/` are 819×1024 interim files, below the 3200 px master minimum. Wired: `booking-confirmed-app.png` as hero step 01; `visit-arrive.jpg`, `visit-inspect-brakes.jpg`, `visit-approve-estimate.jpg`, `visit-doorstep-oil.jpg`, `visit-bay-pickup.jpg`, and `visit-handover-keys.jpg` on the hero, action rail, and matching service pages. Hires masters are still outstanding.
Shared art direction (append to every prompt): *"Documentary photograph, photorealistic, natural light, muted low-saturation colour grade with warm off-white highlights and deep graphite shadows, at most one small marigold-orange accent, shot on a full-frame camera. No text, no logos, no brand badges on vehicles, no readable number plates, no watermarks."*
Shared negative prompt: *"CGI, 3D render, illustration, HDR, oversaturated, lens flare, neon, purple or blue colour cast, gradient background, smiling at camera, thumbs up, handshake, visible logos or badges, readable licence plate, text, watermark, distorted hands, extra fingers, cluttered background, crowd."*

| # | File | Ratio | Use | Prompt |
|---|---|---|---|---|
| 1 | `hero-doorstep-service.jpg` | 21:9 (keep a 4:5 safe area on the right third for the mobile crop) | Establishing band under the hero, OpenGraph image | Early morning on a quiet tree-lined residential lane in South Bangalore. A silver compact hatchback is parked on a clean concrete driveway in front of a gated two-storey house with potted plants. A mechanic in a plain graphite-grey work uniform kneels beside the front wheel using a torque wrench, seen from behind and the side, face turned away. A neat open hard-shell tool case on a dark rubber mat beside him, with a small marigold-orange handle. Soft overcast light, 35 mm lens, f/4, eye level, generous empty space on the left. |
| 2 | `mechanic-arrival.jpg` | 3:2 | How it works ("Arrives") | A mechanic in a graphite work uniform walking away from the camera along a shaded residential street in Jayanagar, Bangalore, carrying a hard-shell tool case, towards the gate of an apartment building. Morning light filters through rain trees, light dappled shadows on the road, parked scooters slightly out of focus. 50 mm lens, f/2.8, back view, no faces visible. |
| 3 | `inspection-tyre-tread.jpg` | 4:5 | Transparent inspection section, estimate evidence example | Close-up of a gloved hand holding a steel tread-depth gauge pressed into the tread of a car tyre. Silver alloy wheel edge in frame. Apartment basement parking with soft mixed daylight and cool fluorescent light. Shallow depth of field, 90 mm macro lens, f/3.5, crisp detail on the gauge scale with no readable numbers. |
| 4 | `engine-bay-check.jpg` | 1:1 | Service index / periodic service detail | Top-down view into the open bonnet of a modern compact car with a clean plain engine cover (no logos). A gloved hand pulls out the oil dipstick, and a folded graphite microfibre cloth rests on the radiator support. Even soft daylight, neutral tones, 35 mm lens, f/5.6, orderly composition. |
| 5 | `workshop-bay.jpg` | 3:2 | Workshop branch section, workshop service detail | A clean, well-lit modern car workshop in Bangalore. One silver hatchback raised on a two-post lift, epoxy grey floor with painted marigold-orange safety lines, a tidy tool trolley, linear LED ceiling lights, symmetrical composition. One technician in a graphite uniform in the far background, out of focus, no face visible. 24 mm lens, f/8. |
| 6 | `vehicle-pickup-flatbed.jpg` | 3:2 | Workshop transfer / pickup explanation | A silver compact hatchback secured on a flatbed tow truck parked on a residential street in South Bangalore in early morning light. Close-medium shot of gloved hands tightening a graphite-grey wheel strap over the front tyre. The truck has no markings, the background is softly blurred, 50 mm lens, f/4. |
| 7 | `delivery-key-handover.jpg` | 4:5 | Delivery / warranty section | Close-up of a car key being handed from a mechanic's gloved hand to a customer's open hand (customer in a plain cotton shirt sleeve), in front of the freshly cleaned door panel of a silver hatchback reflecting soft morning light. Only hands and forearms in frame, 85 mm lens, f/2.8, calm and precise. |

Alt-text pattern: describe the activity, never the person as an employee ("Mechanic checking tyre tread depth with a gauge").

---

## 14. Decisions needing product-owner approval
1. **Concept "Calibrated", marigold `#EE9010` accent and the type trio** (Newsreader / Archivo / Chivo Mono).
2. **Interim wordmark** (typographic, §1.3) until the real logo (B12). A trademark/clearance check for the name and wordmark is outside A1's scope.
3. **Honest reviews treatment** on the homepage (§12.1) and the eligibility rule: completed and paid bookings only, unedited.
4. **Mechanic verification checklist:** what ops actually verifies (ID, address, skills assessment, police verification?). The badge sheet and homepage copy depend on it.
5. **Customer-facing stage labels** (§6.12) and **exception overlay** names, to be aligned with A3's `DOMAIN_MODEL.md`.
6. **Tracking freshness thresholds:** live ≤ 30 s, stale ≤ 5 min (with A3, ADR-008).
7. **Ops default surface:** instrument (dark) for overview and dispatch, paper for forms.
8. **Support channels and hours** shown in the "consistent help" location (phone, WhatsApp, email).
9. **Interim AI imagery** (§13) is acceptable for staging and launch, with replacement tracked (B12).
10. Warranty copy depends on B3, coverage copy on B6, and legal footers on B11.
11. **Self-hosting one font file** (Chivo Mono WOFF2 plus `OFL.txt` committed to the repo, §4.2) instead of loading all three fonts via `next/font/google`. This is needed for the slashed zero on identifiers. The fallback is the API version with Crockford refs (no `O` in refs), accepting that `0` and `O` look alike on registration plates.

## 15. Changelog
| Version | Date | Change |
|---|---|---|
| 0.1 | 2026-12-09 | Sprint 0 initial system (A1). Fonts verified from the `google/fonts` sources, 88 contrast pairs computed (0 failures), `theme.css` compile-tested with Tailwind 4.3.5. Specimen checked in the browser: the Google Fonts API strips `zero`, so Chivo Mono is self-hosted (§4.2, §14 item 11). The illustration focus node changed to `fg` to respect the accent budget |
