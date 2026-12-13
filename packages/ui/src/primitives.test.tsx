import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { Button } from "./button";
import { OtpInput } from "./otp-input";
import { Notice } from "./notice";
import { SelectField, TextAreaField, TextField } from "./field";
import { StatusChip } from "./status-chip";
import { checkEmail } from "./validate";

describe("Button", () => {
  it("renders its label and applies the primary variant", () => {
    render(<Button>Explore services</Button>);
    const button = screen.getByRole("button", { name: "Explore services" });
    expect(button.className).toContain("bg-accent");
  });

  it("does not fire onClick while disabled", () => {
    const onClick = vi.fn();
    render(<Button disabled onClick={onClick}>Save</Button>);
    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(onClick).not.toHaveBeenCalled();
  });

  it("while loading keeps the label, blocks presses and marks itself busy", () => {
    const onClick = vi.fn();
    const { container } = render(<Button loading onClick={onClick}>Confirm</Button>);
    const button = screen.getByRole("button", { name: "Confirm" });
    expect(button.getAttribute("aria-busy")).toBe("true");
    expect((button as HTMLButtonElement).disabled).toBe(true);
    expect(container.querySelector(".animate-tick-progress")).not.toBeNull();
    fireEvent.click(button);
    expect(onClick).not.toHaveBeenCalled();
  });
});

describe("TextField", () => {
  it("associates the visible label with the input", () => {
    render(<TextField label="Full name" />);
    const input = screen.getByLabelText("Full name");
    expect(input).toBeTruthy();
    expect(input.className).toContain("gg-field");
  });

  it("waits until blur to flag a bad email, then clears the message once it is fixed", () => {
    render(<TextField label="Email" check={(value) => checkEmail(value)} />);
    const input = screen.getByLabelText("Email");
    fireEvent.change(input, { target: { value: "not-an-email" } });
    expect(screen.queryByText("Enter a valid email address.")).toBeNull();
    fireEvent.blur(input);
    expect(input.getAttribute("aria-invalid")).toBe("true");
    expect(screen.getByText("Enter a valid email address.")).toBeTruthy();
    fireEvent.change(input, { target: { value: "asha@example.in" } });
    expect(input.getAttribute("aria-invalid")).toBeNull();
    expect(screen.queryByText("Enter a valid email address.")).toBeNull();
  });

  it("marks invalid input and links the error text, hiding the hint", () => {
    render(<TextField label="Pincode" hint="Six digits" error="Enter a valid pincode." />);
    const input = screen.getByLabelText("Pincode");
    expect(input.getAttribute("aria-invalid")).toBe("true");
    const describedBy = input.getAttribute("aria-describedby") ?? "";
    expect(describedBy).toMatch(/-error$/);
    expect(describedBy).not.toMatch(/-hint/);
    expect(screen.getByText("Enter a valid pincode.")).toBeTruthy();
    expect(screen.queryByText("Six digits")).toBeNull();
  });
});

describe("SelectField", () => {
  it("renders options inside a labelled native select", () => {
    render(
      <SelectField label="Fuel">
        <option value="PETROL">Petrol</option>
        <option value="DIESEL">Diesel</option>
      </SelectField>,
    );
    const select = screen.getByLabelText("Fuel") as HTMLSelectElement;
    expect(select.tagName).toBe("SELECT");
    expect(select.options.length).toBe(2);
  });
});

describe("TextAreaField", () => {
  it("flags a comment that is too long once the field is left", () => {
    render(
      <TextAreaField
        label="Review"
        check={(value) => (value.trim().length > 5 ? "Keep the review within 1000 characters." : undefined)}
      />,
    );
    const input = screen.getByLabelText("Review");
    fireEvent.change(input, { target: { value: "too long" } });
    expect(screen.queryByText("Keep the review within 1000 characters.")).toBeNull();
    fireEvent.blur(input);
    expect(screen.getByText("Keep the review within 1000 characters.")).toBeTruthy();
  });
});

describe("OtpInput", () => {
  it("keeps digits only, caps at six, and reports completion once", () => {
    const onChange = vi.fn();
    const onComplete = vi.fn();
    render(<OtpInput label="Code" value="" onChange={onChange} onComplete={onComplete} />);
    const input = screen.getByLabelText("Code");
    fireEvent.change(input, { target: { value: "12a34 5" } });
    expect(onChange).toHaveBeenLastCalledWith("12345");
    expect(onComplete).not.toHaveBeenCalled();
    fireEvent.change(input, { target: { value: "123456789" } });
    expect(onChange).toHaveBeenLastCalledWith("123456");
    expect(onComplete).toHaveBeenCalledWith("123456");
  });

  it("exposes the error to assistive tech", () => {
    render(<OtpInput label="Code" value="000000" onChange={() => {}} error="That code didn't work." />);
    expect(screen.getByLabelText("Code").getAttribute("aria-invalid")).toBe("true");
    expect(screen.getByText("That code didn't work.")).toBeTruthy();
  });
});

describe("StatusChip and Notice", () => {
  it("shows the text label next to a glyph that is hidden from assistive tech", () => {
    const { container } = render(<StatusChip tone="critical">Payment failed</StatusChip>);
    expect(screen.getByText("Payment failed")).toBeTruthy();
    expect(container.querySelector("svg")?.getAttribute("aria-hidden")).toBe("true");
    expect(container.firstElementChild?.className).toContain("text-status-critical-fg");
  });

  it("announces critical notices as alerts and others as status", () => {
    const { unmount } = render(<Notice tone="critical">Could not save.</Notice>);
    expect(screen.getByRole("alert").textContent).toBe("Could not save.");
    unmount();
    render(<Notice>Saved.</Notice>);
    expect(screen.getByRole("status").textContent).toBe("Saved.");
  });
});
