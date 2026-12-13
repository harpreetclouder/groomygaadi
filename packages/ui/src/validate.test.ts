import { describe, expect, it } from "vitest";
import {
  checkCoupon,
  checkEmail,
  checkIndianMobile,
  checkOdometer,
  checkOtp,
  checkPincode,
  checkRegistration,
  checkUuid,
  checkYear,
  fieldErrors,
  indianMobileE164,
} from "./validate";

describe("field checks", () => {
  it("accepts a normal email and rejects a missing domain", () => {
    expect(checkEmail("  Asha@Example.in ")).toBeUndefined();
    expect(checkEmail("asha@example")).toBe("Enter a valid email address.");
    expect(checkEmail("", false)).toBeUndefined();
    expect(checkEmail("")).toBe("Enter a valid email address.");
  });

  it("normalises Indian mobiles and rejects landlines", () => {
    expect(indianMobileE164("+91 98450-12345")).toBe("+919845012345");
    expect(checkIndianMobile("9845012345")).toBeUndefined();
    expect(checkIndianMobile("5845012345")).toBe("Enter a valid 10-digit mobile number.");
    expect(checkIndianMobile("+91")).toBe("Enter a valid 10-digit mobile number.");
  });

  it("requires a 6-digit pincode that does not start with 0", () => {
    expect(checkPincode("560102")).toBeUndefined();
    expect(checkPincode("012345")).toBe("Enter a valid 6-digit pincode.");
    expect(checkPincode("", false)).toBeUndefined();
  });

  it("checks plates, years, odometers, coupons, codes and ids", () => {
    expect(checkRegistration("KA 05 MN 1234")).toBeUndefined();
    expect(checkRegistration("A1")).toBe("Enter 4 to 12 letters and digits.");
    expect(checkYear("")).toBeUndefined();
    expect(checkYear("1979")).toBe("Enter a year between 1980 and 2100.");
    expect(checkYear("2020")).toBeUndefined();
    expect(checkOdometer("2000001")).toBe("Enter a value between 0 and 2,000,000 km.");
    expect(checkCoupon("")).toBeUndefined();
    expect(checkCoupon("gg200-abc234")).toBeUndefined();
    expect(checkCoupon("SAVE200")).toBe("Enter a launch code like GG200-ABC234.");
    expect(checkOtp("12345")).toBeUndefined();
    expect(checkOtp("1234")).toBe("Enter the sign-in code.");
    expect(checkUuid("11111111-1111-4111-8111-111111111111")).toBeUndefined();
    expect(checkUuid("not-a-uuid")).toBe("Enter a valid id.");
  });

  it("keeps only fields that failed", () => {
    expect(fieldErrors({ email: undefined, phone: "Enter a valid 10-digit mobile number." })).toEqual({
      phone: "Enter a valid 10-digit mobile number.",
    });
  });
});
