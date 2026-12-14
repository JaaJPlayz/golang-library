import type { Loan } from "@/types/api";

const dateFormatter = new Intl.DateTimeFormat("en-US", {
  dateStyle: "medium",
  timeZone: "UTC",
});

const dateTimeFormatter = new Intl.DateTimeFormat("en-US", {
  dateStyle: "medium",
  timeStyle: "short",
  timeZone: "UTC",
});

function parse(value: string | null | undefined): Date | null {
  if (!value) {
    return null;
  }
  const parsed = new Date(value);
  return Number.isNaN(parsed.getTime()) ? null : parsed;
}

export function formatDate(value: string | null | undefined): string {
  const parsed = parse(value);
  return parsed ? dateFormatter.format(parsed) : "—";
}

export function formatDateTime(value: string | null | undefined): string {
  const parsed = parse(value);
  return parsed ? dateTimeFormatter.format(parsed) : "—";
}

export function startOfTodayUtc(): number {
  const now = new Date();
  return Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate());
}

export type LoanStatus = "active" | "overdue" | "returned";

export function getLoanStatus(loan: Loan): LoanStatus {
  if (loan.returned_at) {
    return "returned";
  }

  const due = parse(loan.due_date);
  if (due && due.getTime() < startOfTodayUtc()) {
    return "overdue";
  }

  return "active";
}

export function isLoanOverdue(loan: Loan): boolean {
  return getLoanStatus(loan) === "overdue";
}

export function formatYear(value: number | null | undefined): string {
  return typeof value === "number" ? String(value) : "—";
}

export function initials(name: string): string {
  const parts = name.trim().split(/\s+/).slice(0, 2);
  return parts.map((part) => part.charAt(0).toUpperCase()).join("") || "?";
}
