import { describe, expect, it } from "vitest";
import { agentNote, apiLinks } from "./apiLinks";

describe("apiLinks", () => {
  it("uses the API origin when there is one", () => {
    expect(apiLinks("https://api.example.com", "https://app.example.com")).toEqual({
      endpoint: "https://api.example.com/web/api",
      docs: "https://api.example.com/web/api/openapi.json",
    });
  });

  it("falls back to the page origin in development", () => {
    expect(apiLinks("", "http://localhost:5174").endpoint).toBe("http://localhost:5174/web/api");
  });

  it("does not double the slash", () => {
    expect(apiLinks("https://api.example.com/", "").docs).toBe("https://api.example.com/web/api/openapi.json");
  });
});

describe("agentNote", () => {
  it("has both links and no key", () => {
    const note = agentNote(apiLinks("https://api.example.com", ""));
    expect(note).toContain("Endpoint: https://api.example.com/web/api");
    expect(note).toContain("Docs (OpenAPI): https://api.example.com/web/api/openapi.json");
    expect(note).not.toContain("pago_");
  });
});
