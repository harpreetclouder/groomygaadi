import { describe, expect, it } from "vitest";
import { formatPaise } from "./money";
import { describeProblem, formatWait } from "./problem";
import { displayPhone, normalisePhone, safeNextPath } from "./phone";

describe("formatPaise", () => {
  it("formats whole rupees without decimals using Indian grouping", () => {
    expect(formatPaise(149900)).toBe("₹1,499");
    expect(formatPaise(100000000)).toBe("₹10,00,000");
    expect(formatPaise(0)).toBe("₹0");
  });

  it("shows two decimals when paise are present", () => {
    expect(formatPaise(14950)).toBe("₹149.50");
    expect(formatPaise(1)).toBe("₹0.01");
  });

  it("refuses non-integer amounts instead of rounding money", () => {
    expect(() => formatPaise(149.5)).toThrow(RangeError);
  });
});

describe("describeProblem", () => {
  it("tells the customer when to retry rate-limited requests", () => {
    expect(describeProblem({ code: "RATE_LIMITED", retry_after_seconds: 840 })).toBe(
      "Too many attempts. Try again in 14 minutes.",
    );
  });

  it("uses the server detail only for codes written for the user", () => {
    expect(describeProblem({ code: "VALIDATION_FAILED", detail: "Enter a valid pincode." })).toBe(
      "Enter a valid pincode.",
    );
    expect(describeProblem({ code: "INTERNAL", detail: "pq: relation missing" })).toBe(
      "Something went wrong on our side. Try again in a moment.",
    );
  });

  it("formats wait times without exposing raw seconds beyond one minute", () => {
    expect(formatWait(30)).toBe("30 seconds");
    expect(formatWait(61)).toBe("2 minutes");
    expect(formatWait(null)).toBe("a moment");
  });
});

describe("phone helpers", () => {
  it("accepts Indian mobiles with spacing, dashes or the +91 prefix", () => {
    expect(normalisePhone("98450 12345")).toBe("+919845012345");
    expect(normalisePhone("+91 98450-12345")).toBe("+919845012345");
    expect(normalisePhone("9123456789")).toBe("+919123456789");
  });

  it("rejects landlines, short numbers and numbers not starting 6 to 9", () => {
    expect(normalisePhone("12345")).toBeNull();
    expect(normalisePhone("5845012345")).toBeNull();
    expect(normalisePhone("+919845012")).toBeNull();
  });

  it("formats stored numbers for display", () => {
    expect(displayPhone("+919845012345")).toBe("+91 98450 12345");
  });
});

describe("safeNextPath", () => {
  it("keeps same-site relative paths", () => {
    expect(safeNextPath("/account/vehicles")).toBe("/account/vehicles");
  });

  it("refuses external and protocol-relative targets", () => {
    expect(safeNextPath("https://evil.example")).toBe("/account");
    expect(safeNextPath("//evil.example")).toBe("/account");
    expect(safeNextPath("/\\evil.example")).toBe("/account");
    expect(safeNextPath(undefined, "/")).toBe("/");
  });
});
