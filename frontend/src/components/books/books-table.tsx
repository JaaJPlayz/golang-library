import Link from "next/link";
import {
  BookUpIcon,
  EyeIcon,
  PencilIcon,
  PlusIcon,
} from "lucide-react";
import type { Author, Book } from "@/types/api";
import { BookDialog } from "@/components/books/book-dialog";
import { BorrowDialog } from "@/components/books/borrow-dialog";
import { DeleteBookButton } from "@/components/books/delete-book-button";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

interface BooksTableProps {
  books: Book[];
  authors: Author[];
}

function availabilityBadge(book: Book) {
  if (book.available_copies <= 0) {
    return <Badge variant="destructive">Out of stock</Badge>;
  }
  if (book.available_copies <= Math.max(1, Math.floor(book.total_copies * 0.2))) {
    return <Badge variant="outline">{book.available_copies} left</Badge>;
  }
  return <Badge variant="secondary">{book.available_copies} available</Badge>;
}

export function BooksTable({ books, authors }: BooksTableProps) {
  const authorNames = new Map(authors.map((author) => [author.id, author.name]));

  return (
    <div className="rounded-xl border bg-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Book</TableHead>
            <TableHead>Author</TableHead>
            <TableHead>Year</TableHead>
            <TableHead>Availability</TableHead>
            <TableHead className="text-right">Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {books.map((book) => {
            const authorName =
              book.author?.name ?? authorNames.get(book.author_id) ?? "Unknown";

            return (
              <TableRow key={book.id}>
                <TableCell>
                  <div className="min-w-44 space-y-0.5">
                    <Link
                      href={`/books/${book.id}`}
                      className="font-medium text-foreground underline-offset-4 hover:underline"
                    >
                      {book.title}
                    </Link>
                    <p className="font-mono text-xs text-muted-foreground">
                      {book.isbn}
                    </p>
                  </div>
                </TableCell>
                <TableCell className="text-muted-foreground">{authorName}</TableCell>
                <TableCell className="tabular-nums text-muted-foreground">
                  {book.published_year}
                </TableCell>
                <TableCell>
                  <div className="flex items-center gap-2">
                    {availabilityBadge(book)}
                    <span className="text-xs text-muted-foreground tabular-nums">
                      {book.available_copies}/{book.total_copies}
                    </span>
                  </div>
                </TableCell>
                <TableCell>
                  <div className="flex items-center justify-end gap-1">
                    {book.available_copies > 0 ? (
                      <BorrowDialog
                        book={book}
                        trigger={
                          <Button variant="outline" size="sm">
                            <BookUpIcon />
                            Borrow
                          </Button>
                        }
                      />
                    ) : null}
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      render={
                        <Link
                          href={`/books/${book.id}`}
                          aria-label={`View ${book.title}`}
                        />
                      }
                    >
                      <EyeIcon />
                    </Button>
                    <BookDialog
                      authors={authors}
                      book={book}
                      trigger={
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          aria-label={`Edit ${book.title}`}
                        >
                          <PencilIcon />
                        </Button>
                      }
                    />
                    <DeleteBookButton book={book} />
                  </div>
                </TableCell>
              </TableRow>
            );
          })}
        </TableBody>
      </Table>
    </div>
  );
}

export function AddBookButton({ authors }: { authors: Author[] }) {
  return (
    <BookDialog
      authors={authors}
      trigger={
        <Button size="sm">
          <PlusIcon />
          Add book
        </Button>
      }
    />
  );
}
