/**
 * Technical elevation drawing for the hero (DESIGN_SYSTEM §8). An SVG keeps the largest paint on text, which protects LCP.
 * It is decorative: the numbered callouts are described by the figure label, not read out one by one.
 */
export function HeroElevation() {
  const minorTicks = Array.from({ length: 31 }, (_, i) => i * 16);
  return (
    <figure className="engineering-grid relative border border-line bg-surface p-4">
      <svg
        viewBox="0 0 480 220"
        className="h-auto w-full text-fg"
        role="img"
        aria-label="Side view of a hatchback with three numbered points: inspect, quote, and approve."
      >
        {/* ground and ruler */}
        <line x1="0" y1="176" x2="480" y2="176" stroke="currentColor" strokeWidth="1" />
        {minorTicks.map((x) => (
          <line
            key={x}
            x1={x}
            y1="176"
            x2={x}
            y2={x % 64 === 0 ? 184 : 180}
            stroke="currentColor"
            strokeOpacity="0.45"
            strokeWidth="1"
          />
        ))}
        {/* body and glazing */}
        <path
          d="M46 150 L46 122 Q48 112 66 108 L128 92 Q158 62 210 58 L302 58 Q344 62 374 92 L420 104 Q440 108 440 124 L440 150 Z"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.5"
          strokeLinejoin="round"
        />
        <path d="M160 92 Q182 70 212 68 L298 68 Q330 72 350 94 Z" fill="none" stroke="currentColor" strokeWidth="1.2" />
        <line x1="256" y1="68" x2="256" y2="94" stroke="currentColor" strokeWidth="1" />
        {/* wheels */}
        {[132, 354].map((cx) => (
          <g key={cx}>
            <circle cx={cx} cy="150" r="22" fill="var(--gg-color-surface)" stroke="currentColor" strokeWidth="1.5" />
            <circle cx={cx} cy="150" r="7" fill="none" stroke="currentColor" strokeWidth="1.2" />
          </g>
        ))}
        {/* callouts: leader line, node, mono label */}
        {[
          { n: "01", label: "Inspect", x: 190, y: 100, lx: 190, ly: 40, toLeft: false },
          { n: "02", label: "Quote", x: 300, y: 80, lx: 300, ly: 24, toLeft: false },
          { n: "03", label: "You approve", x: 412, y: 118, lx: 412, ly: 196, toLeft: true },
        ].map((c) => (
          <g key={c.n}>
            <line x1={c.x} y1={c.y} x2={c.lx} y2={c.ly} stroke="currentColor" strokeWidth="1" />
            <circle cx={c.x} cy={c.y} r="4" fill="currentColor" />
            <text
              x={c.toLeft ? c.lx - 6 : c.lx + 6}
              y={c.ly - 4}
              textAnchor={c.toLeft ? "end" : "start"}
              fill="currentColor"
              fontSize="11"
              className="font-mono"
            >
              {c.n} {c.label}
            </text>
          </g>
        ))}
      </svg>
      <figcaption className="type-caption mt-3 text-fg-tertiary">
        Fig. 01 · Inspection points on a generic hatchback. Illustration, not a specific vehicle.
      </figcaption>
    </figure>
  );
}
