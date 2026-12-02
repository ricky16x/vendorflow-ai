import test from "node:test";
import assert from "node:assert/strict";
import { ApiConfigError, resolveApiBaseUrl } from "./apiConfig.ts";

test("missing NEXT_PUBLIC_API_BASE_URL throws ApiConfigError and never falls back to localhost", () => {
  assert.throws(
    () => resolveApiBaseUrl(undefined, "production"),
    (err) =>
      err instanceof ApiConfigError &&
      err.code === "CONFIG_ERROR" &&
      err.message.includes("NEXT_PUBLIC_API_BASE_URL")
  );
  assert.throws(
    () => resolveApiBaseUrl("   ", "development"),
    (err) => err instanceof ApiConfigError
  );
});

test("rejects invalid URL and non-HTTPS URL in production", () => {
  assert.throws(
    () => resolveApiBaseUrl("not-a-url", "production"),
    (err) => err instanceof ApiConfigError
  );
  assert.throws(
    () => resolveApiBaseUrl("http://vendorflow-ai-occz.onrender.com/api/v1", "production"),
    (err) =>
      err instanceof ApiConfigError && err.message.includes("HTTPS")
  );
});

test("normalizes trailing slashes and avoids duplicate or missing /api/v1", () => {
  assert.equal(
    resolveApiBaseUrl("https://vendorflow-ai-occz.onrender.com/api/v1/", "production"),
    "https://vendorflow-ai-occz.onrender.com/api/v1"
  );
  assert.equal(
    resolveApiBaseUrl("https://vendorflow-ai-occz.onrender.com/", "production"),
    "https://vendorflow-ai-occz.onrender.com/api/v1"
  );
});

test("allows explicit local http URL in development only", () => {
  assert.equal(
    resolveApiBaseUrl("http://localhost:8080/api/v1", "development"),
    "http://localhost:8080/api/v1"
  );
});
