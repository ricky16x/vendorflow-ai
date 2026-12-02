export class ApiConfigError extends Error {
  code = "CONFIG_ERROR";

  constructor(message: string) {
    super(message);
    this.name = "ApiConfigError";
  }
}

/**
 * Resolves and validates NEXT_PUBLIC_API_BASE_URL without any localhost fallback.
 * Ensures the returned URL ends with `/api/v1` and has no trailing slash.
 */
export function resolveApiBaseUrl(
  rawEnv: string | undefined = process.env.NEXT_PUBLIC_API_BASE_URL,
  nodeEnv: string | undefined = process.env.NODE_ENV
): string {
  const trimmed = rawEnv?.trim();
  if (!trimmed) {
    throw new ApiConfigError(
      "NEXT_PUBLIC_API_BASE_URL is not configured. Set it to your backend API base URL (e.g. https://vendorflow-ai-occz.onrender.com/api/v1)."
    );
  }

  let parsed: URL;
  try {
    parsed = new URL(trimmed);
  } catch {
    throw new ApiConfigError(
      `NEXT_PUBLIC_API_BASE_URL is not a valid URL: "${trimmed}".`
    );
  }

  if (nodeEnv === "production" && parsed.protocol !== "https:") {
    throw new ApiConfigError(
      `NEXT_PUBLIC_API_BASE_URL must use HTTPS in production (got "${parsed.protocol}").`
    );
  }

  if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
    throw new ApiConfigError(
      `NEXT_PUBLIC_API_BASE_URL must use http or https (got "${parsed.protocol}").`
    );
  }

  const normalized = parsed.toString().replace(/\/+$/, "");
  if (normalized.endsWith("/api/v1")) {
    return normalized;
  }
  return `${normalized}/api/v1`;
}
