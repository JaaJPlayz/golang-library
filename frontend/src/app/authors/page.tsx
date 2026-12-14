import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { SearchIcon, UsersIcon } from "lucide-react";
import { listAuthors } from "@/lib/api";
import { readPage, readString } from "@/lib/search-params";
import type { SearchParams } from "@/lib/search-params";
import { PageHeader } from "@/components/page-header";
import { ErrorState } from "@/components/error-state";
import { EmptyState } from "@/components/empty-state";
import { Pagination } from "@/components/pagination";
import { TableSkeleton } from "@/components/skeletons";
import { AddAuthorButton, AuthorsTable } from "@/components/authors/authors-table";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export const metadata: Metadata = {
  title: "Authors",
};

const PAGE_SIZE = 12;

export default function AuthorsPage({
  searchParams,
}: {
  searchParams: Promise<SearchParams>;
}) {
  return (
    <Suspense fallback={<TableSkeleton rows={5} />}>
      <AuthorsContent searchParams={searchParams} />
    </Suspense>
  );
}

async function AuthorsContent({
  searchParams,
}: {
  searchParams: Promise<SearchParams>;
}) {
  const params = await searchParams;
  const search = readString(params.search);
  const page = readPage(params.page);

  let authors;
  try {
    authors = await listAuthors({ search, page, limit: PAGE_SIZE });
  } catch {
    return <ErrorState title="Could not load authors" />;
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Authors"
        description="Manage author profiles and keep every book attributed."
        actions={<AddAuthorButton />}
      />

      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <form action="/authors" className="flex w-full items-center gap-2 sm:max-w-md">
          <div className="relative flex-1">
            <SearchIcon
              className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
              aria-hidden="true"
            />
            <Input
              name="search"
              defaultValue={search}
              placeholder="Search authors by name…"
              className="pl-8"
              aria-label="Search authors"
            />
          </div>
          <Button type="submit" variant="outline">
            Search
          </Button>
          {search ? (
            <Button variant="ghost" render={<Link href="/authors" />}>
              Clear
            </Button>
          ) : null}
        </form>
        <p className="text-xs text-muted-foreground">
          {authors.total} {authors.total === 1 ? "author" : "authors"}
        </p>
      </div>

      {authors.data.length === 0 ? (
        <EmptyState
          icon={UsersIcon}
          title={search ? "No authors match your search" : "No authors yet"}
          description={
            search
              ? "Try a different name."
              : "Add an author before cataloging your first book."
          }
          action={
            search ? (
              <Button variant="outline" render={<Link href="/authors" />}>
                Clear search
              </Button>
            ) : undefined
          }
        />
      ) : (
        <>
          <AuthorsTable authors={authors.data} />
          <Pagination
            page={authors.page}
            limit={authors.limit || PAGE_SIZE}
            total={authors.total}
            basePath="/authors"
            searchParams={{ search: search || undefined }}
          />
        </>
      )}
    </div>
  );
}
