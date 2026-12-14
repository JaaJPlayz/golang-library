import type { Metadata } from "next";
import Link from "next/link";
import {
  ArrowRightIcon,
  BookOpenIcon,
  CalendarClockIcon,
  CircleAlertIcon,
  LibraryBigIcon,
  UserRoundIcon,
  UsersIcon,
} from "lucide-react";
import { Suspense } from "react";
import type { ReactNode } from "react";
import { listAuthors, listBooks, listLoans, listMembers } from "@/lib/api";
import { CardsSkeleton, StatsSkeleton } from "@/components/skeletons";
import { StatCard } from "@/components/stat-card";
import { ErrorState } from "@/components/error-state";
import { EmptyState } from "@/components/empty-state";
import { LoanStatusBadge } from "@/components/loans/loan-status-badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";

export const metadata: Metadata = {
  title: "Dashboard",
};

export default function DashboardPage() {
  return (
    <div className="space-y-8">
      <section className="space-y-2">
        <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">
          Library overview
        </h1>
        <p className="max-w-2xl text-sm text-muted-foreground">
          Keep the catalog, authors and circulation in one place. Data is served
          by the Go API at <code className="font-mono text-xs">/api/v1</code>.
        </p>
      </section>

      <Suspense fallback={<StatsSkeleton />}>
        <DashboardStats />
      </Suspense>

      <Suspense fallback={<CardsSkeleton />}>
        <DashboardLists />
      </Suspense>

      <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <QuickLink
          href="/books"
          title="Books"
          description="Search the catalog, add titles and check availability."
          icon={<BookOpenIcon className="size-4" />}
        />
        <QuickLink
          href="/authors"
          title="Authors"
          description="Maintain author profiles and keep books attributed."
          icon={<UsersIcon className="size-4" />}
        />
        <QuickLink
          href="/members"
          title="Members"
          description="Keep member contact details in one directory."
          icon={<UserRoundIcon className="size-4" />}
        />
        <QuickLink
          href="/loans"
          title="Loans"
          description="Track borrowed copies, due dates and returns."
          icon={<CalendarClockIcon className="size-4" />}
        />
      </section>
    </div>
  );
}

async function DashboardStats() {
  const [books, authors, members, activeLoans, overdueLoans] =
    await Promise.allSettled([
      listBooks({ limit: 1 }),
      listAuthors({ limit: 1 }),
      listMembers({ limit: 1 }),
      listLoans({ status: "active", limit: 1 }),
      listLoans({ status: "overdue", limit: 1 }),
    ]);

  const results = [books, authors, members, activeLoans, overdueLoans];
  if (results.every((result) => result.status === "rejected")) {
    return (
      <ErrorState
        title="The dashboard is offline"
        message="Could not reach the library API. Start the Go backend and refresh."
      />
    );
  }

  const total = (result: PromiseSettledResult<{ total: number }>) =>
    result.status === "fulfilled" ? result.value.total : "—";

  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
      <StatCard
        label="Books"
        value={total(books)}
        hint="Titles in the catalog"
        icon={LibraryBigIcon}
      />
      <StatCard
        label="Authors"
        value={total(authors)}
        hint="Profiles on record"
        icon={UsersIcon}
      />
      <StatCard
        label="Members"
        value={total(members)}
        hint="Registered borrowers"
        icon={UserRoundIcon}
      />
      <StatCard
        label="Active loans"
        value={total(activeLoans)}
        hint="Currently checked out"
        icon={CalendarClockIcon}
        tone="positive"
      />
      <StatCard
        label="Overdue"
        value={total(overdueLoans)}
        hint="Past their due date"
        icon={CircleAlertIcon}
        tone="warning"
      />
    </div>
  );
}

async function DashboardLists() {
  const [loansResult, booksResult] = await Promise.allSettled([
    listLoans({ limit: 5 }),
    listBooks({ limit: 5 }),
  ]);

  return (
    <div className="grid gap-6 lg:grid-cols-2">
      <Card>
        <CardHeader className="flex-row items-center justify-between">
          <CardTitle>Recent loans</CardTitle>
          <Button
            variant="ghost"
            size="sm"
            render={<Link href="/loans" aria-label="View all loans" />}
          >
            View all
            <ArrowRightIcon />
          </Button>
        </CardHeader>
        <CardContent>
          {loansResult.status === "rejected" ? (
            <p className="py-6 text-center text-sm text-muted-foreground">
              Loans could not be loaded.
            </p>
          ) : loansResult.value.data.length === 0 ? (
            <EmptyState
              icon={CalendarClockIcon}
              title="No loans yet"
              description="Borrow a book from the catalog to see it here."
            />
          ) : (
            <ul className="divide-y">
              {loansResult.value.data.map((loan) => (
                <li
                  key={loan.id}
                  className="flex items-center justify-between gap-3 py-3 first:pt-0 last:pb-0"
                >
                  <div className="min-w-0 space-y-0.5">
                    <p className="truncate text-sm font-medium">
                      {loan.book?.title ?? "Book"}
                    </p>
                    <p className="truncate text-xs text-muted-foreground">
                      {loan.member_name} · due {loan.due_date.slice(0, 10)}
                    </p>
                  </div>
                  <LoanStatusBadge loan={loan} />
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="flex-row items-center justify-between">
          <CardTitle>Recently cataloged</CardTitle>
          <Button
            variant="ghost"
            size="sm"
            render={<Link href="/books" aria-label="View all books" />}
          >
            View all
            <ArrowRightIcon />
          </Button>
        </CardHeader>
        <CardContent>
          {booksResult.status === "rejected" ? (
            <p className="py-6 text-center text-sm text-muted-foreground">
              Books could not be loaded.
            </p>
          ) : booksResult.value.data.length === 0 ? (
            <EmptyState
              icon={BookOpenIcon}
              title="The catalog is empty"
              description="Add an author and a first book to get started."
              action={
                <Button size="sm" render={<Link href="/books" />}>
                  Go to books
                </Button>
              }
            />
          ) : (
            <ul className="divide-y">
              {booksResult.value.data.map((book) => (
                <li
                  key={book.id}
                  className="flex items-center justify-between gap-3 py-3 first:pt-0 last:pb-0"
                >
                  <div className="min-w-0 space-y-0.5">
                    <Link
                      href={`/books/${book.id}`}
                      className="block truncate text-sm font-medium underline-offset-4 hover:underline"
                    >
                      {book.title}
                    </Link>
                    <p className="truncate text-xs text-muted-foreground">
                      {book.author?.name ?? "Unknown author"} · {book.published_year}
                    </p>
                  </div>
                  <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
                    {book.available_copies}/{book.total_copies}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

function QuickLink({
  href,
  title,
  description,
  icon,
}: {
  href: string;
  title: string;
  description: string;
  icon: ReactNode;
}) {
  return (
    <Link
      href={href}
      className="group rounded-xl border bg-card p-4 transition-colors hover:bg-muted/40"
    >
      <div className="mb-2 flex items-center gap-2 font-medium">
        <span className="flex size-7 items-center justify-center rounded-md bg-muted text-muted-foreground group-hover:text-foreground">
          {icon}
        </span>
        {title}
        <ArrowRightIcon className="ml-auto size-4 text-muted-foreground transition-transform group-hover:translate-x-0.5" />
      </div>
      <p className="text-sm text-muted-foreground">{description}</p>
    </Link>
  );
}
