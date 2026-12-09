/** Brand and domain settings. The public domain is configuration, not code (decision: keep domain as a config variable). */
export const site = {
  name: "GroomyGaadi",
  url: process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000",
  area: "South Bangalore",
  description: "Doorstep car servicing and workshop repairs in South Bangalore. See the price first. Approve every extra rupee.",
} as const;
