import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { ClipboardListIcon, SearchIcon } from "lucide-react";
import { listBooks, listLoans } from "@/lib/api";
import type { LoanListQuery } from "@/types/api";
import { getLoanStatus } from "@/lib/format";
import { readPage, readString } from "@/lib/search-params";
import type { SearchParams } from "@/lib/search-params";
import { PageHeader } from "@/components/page-header";
import { ErrorState } from "@/components/error-state";
import { EmptyState } from "@/components/empty-state";
import { Pagination } from "@/components/pagination";
import { TableSkeleton } from "@/components/skeletons";
import { LoansTable } from "@/components/loans/loans-table";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

export const metadata: Metadata = {
  title: "Loans",
};

const PAGE_SIZE = 20;

const STATUS_FILTERS = [
  { value: "", label: "All" },
  { value: "active", label: "Active" },
  { value: "overdue", label: "Overdue" },
  { value: "returned", label: "Returned" },
] as const;

type StatusFilter = (typeof STATUS_FILTERS)[number]["value"];

function readStatus(value: string | string[] | undefined): StatusFilter {
  const raw = readString(value);
  if (raw === "active" || raw === "overdue" || raw === "returned") {
    return raw;
  }
  return "";
}

export default function LoansPage({
  searchParams,
}: {
  searchParams: Promise<SearchParams>;
}) {
  return (
    <Suspense fallback={<TableSkeleton rows={6} />}>
      <LoansContent searchParams={searchParams} />
    </Suspense>
  );
}

async function LoansContent({
  searchParams,
}: {
  searchParams: Promise<SearchParams>;
}) {
  const params = await searchParams;
  const status = readStatus(params.status);
  const search = readString(params.search);
  const page = readPage(params.page);

  const loanQuery: LoanListQuery = {
    search,
    page,
    limit: PAGE_SIZE,
  };
  if (status) {
    loanQuery.status = status;
  }

  let loans;
  let books = { data: [] as Awaited<ReturnType<typeof listBooks>>["data"] };
  try {
    loans = await listLoans(loanQuery);
  } catch {
    return <ErrorState title="Could not load loans" />;
  }

  try {
    books = await listBooks({ limit: 100 });
  } catch {
    // Book titles may still be available as a nested relation on each loan.
  }

  const visibleLoans = status
    ? loans.data.filter((loan) => getLoanStatus(loan) === status)
    : loans.data;

  const filterHref = (value: StatusFilter) => {
    const query = new URLSearchParams();
    if (value) {
      query.set("status", value);
    }
    if (search) {
      query.set("search", search);
    }
    const serialized = query.toString();
    return serialized ? `/loans?${serialized}` : "/loans";
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Loans"
        description="Track checked-out copies, due dates and returns. Borrowing and returning run inside a transaction in the Go API."
      />

      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex flex-wrap items-center gap-1 rounded-lg border bg-card p-1">
          {STATUS_FILTERS.map((filter) => (
            <Link
              key={filter.value || "all"}
              href={filterHref(filter.value)}
              aria-current={status === filter.value ? "page" : undefined}
              className={cn(
                "rounded-md px-3 py-1.5 text-sm font-medium transition-colors",
                status === filter.value
                  ? "bg-primary text-primary-foreground"
                  : "text-muted-foreground hover:bg-muted hover:text-foreground",
              )}
            >
              {filter.label}
            </Link>
          ))}
        </div>

        <form action="/loans" className="flex w-full items-center gap-2 sm:max-w-sm">
          {status ? <input type="hidden" name="status" value={status} /> : null}
          <div className="relative flex-1">
            <SearchIcon
              className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
              aria-hidden="true"
            />
            <Input
              name="search"
              defaultValue={search}
              placeholder="Search member or book…"
              className="pl-8"
              aria-label="Search loans"
            />
          </div>
          <Button type="submit" variant="outline">
            Search
          </Button>
        </form>
      </div>

      {visibleLoans.length === 0 ? (
        <EmptyState
          icon={ClipboardListIcon}
          title={status || search ? "No loans match these filters" : "No loans yet"}
          description={
            status || search
              ? "Try clearing the filters or searching for a different member."
              : "Borrow a book from the catalog to start tracking circulation."
          }
          action={
            <Button variant="outline" render={<Link href="/books" />}>
              Browse books
            </Button>
          }
        />
      ) : (
        <>
          <LoansTable loans={visibleLoans} books={books.data} />
          <Pagination
            page={loans.page}
            limit={loans.limit || PAGE_SIZE}
            total={loans.total}
            basePath="/loans"
            searchParams={{
              status: status || undefined,
              search: search || undefined,
            }}
          />
        </>
      )}
    </div>
  );
}
