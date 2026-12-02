import { ApiConfigError, resolveApiBaseUrl } from "./apiConfig";
import type {
  DashboardMetrics,
  DocumentInput,
  RunDetailResponse,
  VendorListResponse,
  VendorSubmissionRequest,
  VendorSubmissionResponse,
} from "./types";

export { ApiConfigError, resolveApiBaseUrl };

export class ApiError extends Error {
  status: number;
  code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

function getApiBase(): string {
  try {
    return resolveApiBaseUrl();
  } catch (err) {
    if (err instanceof ApiConfigError) {
      throw new ApiError(0, err.code, err.message);
    }
    throw err;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const apiBase = getApiBase();
  const normalizedPath = path.startsWith("/") ? path : `/${path}`;
  const url = `${apiBase}${normalizedPath}`;

  let res: Response;
  try {
    res = await fetch(url, {
      ...init,
      cache: "no-store",
    });
  } catch (err) {
    const detail = err instanceof Error ? err.message : "Network request failed";
    throw new ApiError(
      0,
      "NETWORK_OR_CORS_ERROR",
      `Failed to reach ${apiBase} (${detail}). Verify the backend is running and CORS ALLOWED_ORIGINS includes this origin.`
    );
  }

  const contentType = res.headers.get("content-type") || "";
  const isJson = contentType.includes("application/json");

  let body: Record<string, unknown> | null = null;
  if (isJson) {
    try {
      body = (await res.json()) as Record<string, unknown>;
    } catch {
      throw new ApiError(
        res.status,
        "INVALID_RESPONSE",
        `Backend returned malformed JSON (HTTP ${res.status}).`
      );
    }
  }

  if (!res.ok) {
    const errObj = body?.error as { code?: string; message?: string } | undefined;
    const code = errObj?.code || `HTTP_${res.status}`;
    const msg = errObj?.message || `Request failed with HTTP ${res.status}`;
    throw new ApiError(res.status, code, msg);
  }

  if (!isJson || body === null) {
    throw new ApiError(
      res.status,
      "INVALID_RESPONSE",
      "Backend returned a non-JSON response."
    );
  }

  return body as T;
}

export async function checkHealth(): Promise<{ status: string }> {
  const data = await request<{ status?: string }>("/health");
  if (data.status !== "ok") {
    throw new ApiError(
      200,
      "INVALID_HEALTH_RESPONSE",
      `Unexpected health status: ${String(data.status)}`
    );
  }
  return { status: "ok" };
}

export async function uploadDocument(
  file: File,
  documentType: "company_registration" | "tax_certificate"
): Promise<DocumentInput> {
  const form = new FormData();
  form.append("file", file);
  form.append("document_type", documentType);

  return request<DocumentInput>("/documents/upload", {
    method: "POST",
    body: form,
  });
}

export async function submitVendor(
  payload: VendorSubmissionRequest
): Promise<VendorSubmissionResponse> {
  return request<VendorSubmissionResponse>("/vendors", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
}

export async function listVendors(params: {
  status?: string;
  search?: string;
  page?: number;
  pageSize?: number;
}): Promise<VendorListResponse> {
  const qs = new URLSearchParams();
  if (params.status) qs.set("status", params.status);
  if (params.search) qs.set("search", params.search);
  if (params.page) qs.set("page", String(params.page));
  if (params.pageSize) qs.set("page_size", String(params.pageSize));
  const query = qs.toString();
  return request<VendorListResponse>(`/vendors${query ? `?${query}` : ""}`);
}

export async function getDashboardMetrics(): Promise<DashboardMetrics> {
  return request<DashboardMetrics>("/dashboard/metrics");
}

export async function getRunDetail(runId: string): Promise<RunDetailResponse> {
  return request<RunDetailResponse>(`/runs/${encodeURIComponent(runId)}`);
}
