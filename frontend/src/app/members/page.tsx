import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { SearchIcon, UserRoundIcon } from "lucide-react";
import { listMembers } from "@/lib/api";
import { readPage, readString } from "@/lib/search-params";
import type { SearchParams } from "@/lib/search-params";
import { PageHeader } from "@/components/page-header";
import { ErrorState } from "@/components/error-state";
import { EmptyState } from "@/components/empty-state";
import { Pagination } from "@/components/pagination";
import { TableSkeleton } from "@/components/skeletons";
import { AddMemberButton, MembersTable } from "@/components/members/members-table";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export const metadata: Metadata = {
  title: "Members",
};

const PAGE_SIZE = 12;

export default function MembersPage({
  searchParams,
}: {
  searchParams: Promise<SearchParams>;
}) {
  return (
    <Suspense fallback={<TableSkeleton rows={5} />}>
      <MembersContent searchParams={searchParams} />
    </Suspense>
  );
}

async function MembersContent({
  searchParams,
}: {
  searchParams: Promise<SearchParams>;
}) {
  const params = await searchParams;
  const search = readString(params.search);
  const page = readPage(params.page);

  let members;
  try {
    members = await listMembers({ search, page, limit: PAGE_SIZE });
  } catch {
    return <ErrorState title="Could not load members" />;
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Members"
        description="Maintain the member directory used when lending books."
        actions={<AddMemberButton />}
      />

      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <form action="/members" className="flex w-full items-center gap-2 sm:max-w-md">
          <div className="relative flex-1">
            <SearchIcon
              className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
              aria-hidden="true"
            />
            <Input
              name="search"
              defaultValue={search}
              placeholder="Search by name, email or phone…"
              className="pl-8"
              aria-label="Search members"
            />
          </div>
          <Button type="submit" variant="outline">
            Search
          </Button>
          {search ? (
            <Button variant="ghost" render={<Link href="/members" />}>
              Clear
            </Button>
          ) : null}
        </form>
        <p className="text-xs text-muted-foreground">
          {members.total} {members.total === 1 ? "member" : "members"}
        </p>
      </div>

      {members.data.length === 0 ? (
        <EmptyState
          icon={UserRoundIcon}
          title={search ? "No members match your search" : "No members yet"}
          description={
            search
              ? "Try a different name, email or phone number."
              : "Add members to keep contact details in one place."
          }
          action={
            search ? (
              <Button variant="outline" render={<Link href="/members" />}>
                Clear search
              </Button>
            ) : undefined
          }
        />
      ) : (
        <>
          <MembersTable members={members.data} />
          <Pagination
            page={members.page}
            limit={members.limit || PAGE_SIZE}
            total={members.total}
            basePath="/members"
            searchParams={{ search: search || undefined }}
          />
        </>
      )}
    </div>
  );
}
