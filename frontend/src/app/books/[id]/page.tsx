import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import {
  ArrowLeftIcon,
  BookUpIcon,
  CalendarIcon,
  LibraryBigIcon,
  PencilIcon,
  UserIcon,
} from "lucide-react";
import { ApiError, getBook, listAuthors } from "@/lib/api";
import { formatDateTime } from "@/lib/format";
import { ErrorState } from "@/components/error-state";
import { BookDialog } from "@/components/books/book-dialog";
import { BorrowDialog } from "@/components/books/borrow-dialog";
import { DeleteBookButton } from "@/components/books/delete-book-button";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";

export const instant = false;

export const metadata: Metadata = {
  title: "Book details",
};

export default async function BookDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;

  let book;
  let authors;
  try {
    [book, authors] = await Promise.all([getBook(id), listAuthors({ limit: 100 })]);
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) {
      notFound();
    }
    return <ErrorState title="Could not load this book" />;
  }

  const author =
    book.author ?? authors.data.find((item) => item.id === book.author_id) ?? null;
  const outOfStock = book.available_copies <= 0;

  return (
    <div className="space-y-6">
      <Button variant="ghost" size="sm" render={<Link href="/books" />}>
        <ArrowLeftIcon />
        Back to books
      </Button>

      <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div className="space-y-2">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant={outOfStock ? "destructive" : "secondary"}>
              {outOfStock ? "Out of stock" : "Available"}
            </Badge>
            <span className="text-xs text-muted-foreground">
              {book.available_copies} of {book.total_copies} copies available
            </span>
          </div>
          <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">
            {book.title}
          </h1>
          <p className="text-sm text-muted-foreground">
            By {author?.name ?? "Unknown author"} · {book.published_year}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {!outOfStock ? (
            <BorrowDialog
              book={book}
              trigger={
                <Button size="sm">
                  <BookUpIcon />
                  Borrow
                </Button>
              }
            />
          ) : null}
          <BookDialog
            authors={authors.data}
            book={book}
            trigger={
              <Button variant="outline" size="sm">
                <PencilIcon />
                Edit
              </Button>
            }
          />
          <DeleteBookButton book={book} redirectTo="/books" />
        </div>
      </div>

      <div className="grid gap-6 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <CardHeader>
            <CardTitle>Catalog details</CardTitle>
            <CardDescription>
              Identifiers and inventory for this title.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <dl className="grid gap-4 sm:grid-cols-2">
              <Detail label="ISBN" value={book.isbn} mono />
              <Detail label="Published year" value={String(book.published_year)} />
              <Detail
                label="Available copies"
                value={`${book.available_copies} / ${book.total_copies}`}
              />
              <Detail label="Author" value={author?.name ?? "Unknown"} />
              <Detail label="Added" value={formatDateTime(book.created_at)} />
              <Detail label="Last updated" value={formatDateTime(book.updated_at)} />
            </dl>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <UserIcon className="size-4 text-muted-foreground" />
              Author
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-2">
            <p className="font-medium">{author?.name ?? "Unknown author"}</p>
            <p className="text-sm text-muted-foreground">
              {author?.bio || "No biography on record."}
            </p>
          </CardContent>
        </Card>
      </div>

      <div className="flex flex-wrap gap-3 text-xs text-muted-foreground">
        <span className="inline-flex items-center gap-1.5">
          <LibraryBigIcon className="size-3.5" />
          ID: <code className="font-mono">{book.id}</code>
        </span>
        <span className="inline-flex items-center gap-1.5">
          <CalendarIcon className="size-3.5" />
          Cataloged {formatDateTime(book.created_at)}
        </span>
      </div>
    </div>
  );
}

function Detail({
  label,
  value,
  mono = false,
}: {
  label: string;
  value: string;
  mono?: boolean;
}) {
  return (
    <div className="space-y-0.5">
      <dt className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
        {label}
      </dt>
      <dd className={mono ? "font-mono text-sm" : "text-sm"}>{value}</dd>
    </div>
  );
}
