import type {
  ApiErrorBody,
  Author,
  AuthorInput,
  Book,
  BookInput,
  BorrowInput,
  ListQuery,
  ListResponse,
  Loan,
  LoanListQuery,
  Member,
  MemberInput,
} from "@/types/api";

const API_BASE_URL = (
  process.env.API_BASE_URL ?? "http://localhost:8080"
).replace(/\/+$/, "");

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly details?: Record<string, string[]>;

  constructor(
    status: number,
    code: string,
    message: string,
    details?: Record<string, string[]>,
  ) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function safeJsonParse(text: string): unknown {
  try {
    return JSON.parse(text) as unknown;
  } catch {
    return null;
  }
}

function toNumber(value: unknown, fallback: number): number {
  return typeof value === "number" && Number.isFinite(value) ? value : fallback;
}

/**
 * The list endpoints may return either a bare array or an envelope.
 * Normalize both shapes to a stable `ListResponse`.
 */
function normalizeList<T>(payload: unknown): ListResponse<T> {
  if (Array.isArray(payload)) {
    return {
      data: payload as T[],
      total: payload.length,
      page: 1,
      limit: payload.length,
    };
  }

  if (isRecord(payload)) {
    const candidates = [
      payload.data,
      payload.items,
      payload.results,
      payload.books,
      payload.authors,
      payload.loans,
    ];
    const data = candidates.find((candidate): candidate is T[] =>
      Array.isArray(candidate),
    );

    if (data) {
      return {
        data,
        total: toNumber(payload.total, data.length),
        page: toNumber(payload.page, 1),
        limit: toNumber(payload.limit, data.length),
      };
    }
  }

  throw new ApiError(
    502,
    "INVALID_RESPONSE",
    "The API returned an unexpected list response.",
  );
}

function buildQuery(query?: Record<string, string | number | undefined>): string {
  if (!query) {
    return "";
  }

  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(query)) {
    if (value === undefined || value === "") {
      continue;
    }
    params.set(key, String(value));
  }

  const serialized = params.toString();
  return serialized ? `?${serialized}` : "";
}

async function apiRequest<T>(path: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers);
  headers.set("Accept", "application/json");
  if (init?.body !== undefined) {
    headers.set("Content-Type", "application/json");
  }

  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      ...init,
      cache: "no-store",
      headers,
    });
  } catch {
    throw new ApiError(
      0,
      "NETWORK_ERROR",
      "Could not reach the library API. Make sure the Go backend is running.",
    );
  }

  const text = await response.text();
  const payload = text ? safeJsonParse(text) : null;

  if (!response.ok) {
    const body = isRecord(payload) ? (payload as Partial<ApiErrorBody>) : undefined;
    const error = isRecord(body?.error) ? body.error : undefined;
    const code =
      typeof error?.code === "string" ? error.code : `HTTP_${response.status}`;
    const message =
      typeof error?.message === "string"
        ? error.message
        : `The API request failed with status ${response.status}.`;
    const details = isRecord(error?.details)
      ? (error.details as Record<string, string[]>)
      : undefined;

    throw new ApiError(response.status, code, message, details);
  }

  return payload as T;
}

function jsonBody(value: unknown): string {
  return JSON.stringify(value);
}

/* -------------------------------------------------------------------------- */
/*                                    Books                                   */
/* -------------------------------------------------------------------------- */

export function listBooks(query?: ListQuery): Promise<ListResponse<Book>> {
  return apiRequest<unknown>(
    `/api/v1/books${buildQuery({
      search: query?.search,
      page: query?.page,
      limit: query?.limit,
    })}`,
  ).then((payload) => normalizeList<Book>(payload));
}

export function getBook(id: string): Promise<Book> {
  return apiRequest<Book>(`/api/v1/books/${encodeURIComponent(id)}`);
}

export function createBook(input: BookInput): Promise<Book> {
  return apiRequest<Book>("/api/v1/books", {
    method: "POST",
    body: jsonBody(input),
  });
}

export function updateBook(id: string, input: BookInput): Promise<Book> {
  return apiRequest<Book>(`/api/v1/books/${encodeURIComponent(id)}`, {
    method: "PUT",
    body: jsonBody(input),
  });
}

export function deleteBook(id: string): Promise<void> {
  return apiRequest<void>(`/api/v1/books/${encodeURIComponent(id)}`, {
    method: "DELETE",
  });
}

export function borrowBook(id: string, input: BorrowInput): Promise<Loan> {
  return apiRequest<Loan>(`/api/v1/books/${encodeURIComponent(id)}/borrow`, {
    method: "POST",
    body: jsonBody(input),
  });
}

/* -------------------------------------------------------------------------- */
/*                                  Authors                                   */
/* -------------------------------------------------------------------------- */

export function listAuthors(query?: ListQuery): Promise<ListResponse<Author>> {
  return apiRequest<unknown>(
    `/api/v1/authors${buildQuery({
      search: query?.search,
      page: query?.page,
      limit: query?.limit,
    })}`,
  ).then((payload) => normalizeList<Author>(payload));
}

/**
 * Fetch every author by walking the paginated list. The API caps `limit` at
 * 100, so forms that need the full author list must page through it.
 */
export async function listAllAuthors(): Promise<Author[]> {
  const pageSize = 100;
  const first = await listAuthors({ page: 1, limit: pageSize });
  const authors = [...first.data];
  const pageCount = Math.ceil(first.total / (first.limit || pageSize));

  for (let page = 2; page <= pageCount; page += 1) {
    const next = await listAuthors({ page, limit: pageSize });
    authors.push(...next.data);
  }

  return authors;
}

export function getAuthor(id: string): Promise<Author> {
  return apiRequest<Author>(`/api/v1/authors/${encodeURIComponent(id)}`);
}

export function createAuthor(input: AuthorInput): Promise<Author> {
  return apiRequest<Author>("/api/v1/authors", {
    method: "POST",
    body: jsonBody(input),
  });
}

export function updateAuthor(id: string, input: AuthorInput): Promise<Author> {
  return apiRequest<Author>(`/api/v1/authors/${encodeURIComponent(id)}`, {
    method: "PUT",
    body: jsonBody(input),
  });
}

export function deleteAuthor(id: string): Promise<void> {
  return apiRequest<void>(`/api/v1/authors/${encodeURIComponent(id)}`, {
    method: "DELETE",
  });
}

/* -------------------------------------------------------------------------- */
/*                                  Members                                   */
/* -------------------------------------------------------------------------- */

export function listMembers(query?: ListQuery): Promise<ListResponse<Member>> {
  return apiRequest<unknown>(
    `/api/v1/members${buildQuery({
      search: query?.search,
      page: query?.page,
      limit: query?.limit,
    })}`,
  ).then((payload) => normalizeList<Member>(payload));
}

export function getMember(id: string): Promise<Member> {
  return apiRequest<Member>(`/api/v1/members/${encodeURIComponent(id)}`);
}

export function createMember(input: MemberInput): Promise<Member> {
  return apiRequest<Member>("/api/v1/members", {
    method: "POST",
    body: jsonBody(input),
  });
}

export function updateMember(id: string, input: MemberInput): Promise<Member> {
  return apiRequest<Member>(`/api/v1/members/${encodeURIComponent(id)}`, {
    method: "PUT",
    body: jsonBody(input),
  });
}

export function deleteMember(id: string): Promise<void> {
  return apiRequest<void>(`/api/v1/members/${encodeURIComponent(id)}`, {
    method: "DELETE",
  });
}

/* -------------------------------------------------------------------------- */
/*                                   Loans                                    */
/* -------------------------------------------------------------------------- */

export function listLoans(query?: LoanListQuery): Promise<ListResponse<Loan>> {
  return apiRequest<unknown>(
    `/api/v1/loans${buildQuery({
      status: query?.status,
      search: query?.search,
      page: query?.page,
      limit: query?.limit,
    })}`,
  ).then((payload) => normalizeList<Loan>(payload));
}

export function returnLoan(id: string): Promise<Loan> {
  return apiRequest<Loan>(`/api/v1/loans/${encodeURIComponent(id)}/return`, {
    method: "POST",
  });
}

export { API_BASE_URL };
