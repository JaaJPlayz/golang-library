/**
 * TypeScript mirror of the Go API DTOs.
 * Keep this file in sync with the Go response structs (contract-first).
 */

export interface Author {
  id: string;
  name: string;
  bio: string | null;
  created_at: string;
}

export interface Book {
  id: string;
  title: string;
  isbn: string;
  published_year: number;
  total_copies: number;
  available_copies: number;
  author_id: string;
  created_at: string;
  updated_at: string;
  /** Optional nested relation some endpoints may include. */
  author?: Author | null;
}

export interface Loan {
  id: string;
  book_id: string;
  member_name: string;
  member_email: string;
  borrowed_at: string;
  due_date: string;
  returned_at: string | null;
  /** Optional nested relation some endpoints may include. */
  book?: Book | null;
}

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

export interface BookInput {
  title: string;
  isbn: string;
  published_year: number;
  total_copies: number;
  author_id: string;
}

export interface AuthorInput {
  name: string;
  bio?: string;
}

export interface BorrowInput {
  member_name: string;
  member_email: string;
  due_date: string;
}

/** Error payload returned by every Go API error response. */
export interface ApiErrorBody {
  error: {
    code: string;
    message: string;
    details?: Record<string, string[]>;
  };
}
