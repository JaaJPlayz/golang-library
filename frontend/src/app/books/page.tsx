import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { BookOpenIcon, SearchIcon } from "lucide-react";
import { listAuthors, listBooks } from "@/lib/api";
import { readPage, readString } from "@/lib/search-params";
import type { SearchParams } from "@/lib/search-params";
import { PageHeader } from "@/components/page-header";
import { ErrorState } from "@/components/error-state";
import { EmptyState } from "@/components/empty-state";
import { Pagination } from "@/components/pagination";
import { TableSkeleton } from "@/components/skeletons";
import { AddBookButton, BooksTable } from "@/components/books/books-table";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export const metadata: Metadata = {
  title: "Books",
};

const PAGE_SIZE = 12;

export default function BooksPage({
  searchParams,
}: {
  searchParams: Promise<SearchParams>;
}) {
  return (
    <Suspense fallback={<TableSkeleton rows={6} />}>
      <BooksContent searchParams={searchParams} />
    </Suspense>
  );
}

async function BooksContent({
  searchParams,
}: {
  searchParams: Promise<SearchParams>;
}) {
  const params = await searchParams;
  const search = readString(params.search);
  const page = readPage(params.page);

  let books;
  let authors;
  try {
    [books, authors] = await Promise.all([
      listBooks({ search, page, limit: PAGE_SIZE }),
      listAuthors({ limit: 100 }),
    ]);
  } catch {
    return <ErrorState title="Could not load books" />;
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Books"
        description="Search the catalog, manage copies and lend titles to members."
        actions={<AddBookButton authors={authors.data} />}
      />

      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <form action="/books" className="flex w-full items-center gap-2 sm:max-w-md">
          <div className="relative flex-1">
            <SearchIcon
              className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
              aria-hidden="true"
            />
            <Input
              name="search"
              defaultValue={search}
              placeholder="Search by title, ISBN or author…"
              className="pl-8"
              aria-label="Search books"
            />
          </div>
          <Button type="submit" variant="outline">
            Search
          </Button>
          {search ? (
            <Button variant="ghost" render={<Link href="/books" />}>
              Clear
            </Button>
          ) : null}
        </form>
        <p className="text-xs text-muted-foreground">
          {books.total} {books.total === 1 ? "title" : "titles"}
          {search ? " matching your search" : " in the catalog"}
        </p>
      </div>

      {books.data.length === 0 ? (
        <EmptyState
          icon={BookOpenIcon}
          title={search ? "No books match your search" : "No books yet"}
          description={
            search
              ? "Try a different title, ISBN or author name."
              : "Add your first author and book to start building the catalog."
          }
          action={
            search ? (
              <Button variant="outline" render={<Link href="/books" />}>
                Clear search
              </Button>
            ) : undefined
          }
        />
      ) : (
        <>
          <BooksTable books={books.data} authors={authors.data} />
          <Pagination
            page={books.page}
            limit={books.limit || PAGE_SIZE}
            total={books.total}
            basePath="/books"
            searchParams={{ search: search || undefined }}
          />
        </>
      )}
    </div>
  );
}
