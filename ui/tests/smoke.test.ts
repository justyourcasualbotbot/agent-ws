import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { createElement } from "react";
import { afterEach, describe, expect, it } from "vitest";
import { err, isErr, isOk, makeError, ok } from "ws-error-typescript";

afterEach(() => {
  cleanup();
});

describe("ui scaffold smoke", () => {
  it("imports and executes ws-error-typescript Result primitives", () => {
    const success = ok({ ready: true });
    expect(isOk(success)).toBe(true);
    expect(isErr(success)).toBe(false);
    if (isOk(success)) {
      expect(success.value.ready).toBe(true);
    }

    const failure = err(
      makeError("UI_SMOKE_ERR", "smoke error message", "smoke.test.ts"),
    );
    expect(isErr(failure)).toBe(true);
    expect(isOk(failure)).toBe(false);
    if (isErr(failure)) {
      expect(failure.error.code).toBe("UI_SMOKE_ERR");
      expect(failure.error.message).toBe("smoke error message");
      expect(failure.error.source).toBe("smoke.test.ts");
    }
  });

  it("renders React elements in jsdom", () => {
    render(
      createElement("section", { "data-testid": "smoke-root" }, "agent-ws"),
    );
    expect(screen.getByTestId("smoke-root")).toHaveTextContent("agent-ws");
  });
});
