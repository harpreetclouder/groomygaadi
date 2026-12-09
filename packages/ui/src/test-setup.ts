import { cleanup } from "@testing-library/react";
import { afterEach } from "vitest";

// Vitest runs without globals, so Testing Library's automatic cleanup is registered explicitly here.
afterEach(() => {
  cleanup();
});
