/** Enum values mirror packages/contracts/openapi/components/schemas/common.yaml. Labels are customer-facing copy. */

export const FUEL_TYPES = ["PETROL", "DIESEL", "CNG", "EV", "HYBRID", "LPG"] as const;
export type FuelType = (typeof FUEL_TYPES)[number];
export const FUEL_LABEL: Record<FuelType, string> = {
  PETROL: "Petrol",
  DIESEL: "Diesel",
  CNG: "CNG",
  EV: "Electric",
  HYBRID: "Hybrid",
  LPG: "LPG",
};

export const TRANSMISSIONS = ["MANUAL", "AUTOMATIC", "AMT", "CVT", "DCT", "IMT"] as const;
export type Transmission = (typeof TRANSMISSIONS)[number];
export const TRANSMISSION_LABEL: Record<Transmission, string> = {
  MANUAL: "Manual",
  AUTOMATIC: "Automatic",
  AMT: "AMT",
  CVT: "CVT",
  DCT: "DCT",
  IMT: "IMT",
};

export const SEGMENT_LABEL: Record<"HATCHBACK" | "SEDAN" | "SUV" | "MUV" | "LUXURY", string> = {
  HATCHBACK: "Hatchback",
  SEDAN: "Sedan",
  SUV: "SUV",
  MUV: "MUV",
  LUXURY: "Luxury",
};
