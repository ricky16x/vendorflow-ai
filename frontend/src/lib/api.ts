import type {
  DashboardMetrics,
  DocumentInput,
  RunDetailResponse,
  VendorListResponse,
  VendorSubmissionRequest,
  VendorSubmissionResponse,
} from "./types";

const API_BASE =
  process.env.NEXT_PUBLIC_API_BASE_URL?.replace(/\/$/, "") ||
  "http://localhost:8080/api/v1";

export class ApiError extends Error {
  status: number;
  code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...init,
    cache: "no-store",
  });

  const contentType = res.headers.get("content-type") || "";
  const isJson = contentType.includes("application/json");
  const body = isJson ? await res.json() : null;

  if (!res.ok) {
    const code = body?.error?.code || "API_ERROR";
    const msg = body?.error?.message || `Request failed with status ${res.status}`;
    throw new ApiError(res.status, code, msg);
  }

  return body as T;
}

export async function checkHealth(): Promise<{ status: string }> {
  return request<{ status: string }>("/health");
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
