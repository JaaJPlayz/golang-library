/**
 * TypeScript mirror of the Go API DTOs.
 *
 * Entity and input types are generated from `backend/openapi.yaml` into
 * `generated.ts`. Run `npm run generate:api-types` after changing the spec.
 */

import type { components } from "./generated";

type Schemas = components["schemas"];

export type Author = Schemas["Author"];
export type AuthorInput = Schemas["AuthorInput"];
export type Book = Schemas["Book"];
export type BookInput = Schemas["BookInput"];
export type Member = Schemas["Member"];
export type MemberInput = Schemas["MemberInput"];
export type Loan = Schemas["Loan"];
export type BorrowInput = Schemas["BorrowInput"];

export interface ListResponse<T> {
  data: T[];
  total: number;
  page: number;
  limit: number;
}

export interface ListQuery {
  page?: number;
  limit?: number;
  search?: string;
}

export interface LoanListQuery extends ListQuery {
  status?: "active" | "returned" | "overdue";
}

/** Error payload returned by every Go API error response. */
export interface ApiErrorBody {
  error: Schemas["ErrorEnvelope"]["error"] & {
    details?: Record<string, string[]>;
  };
}
