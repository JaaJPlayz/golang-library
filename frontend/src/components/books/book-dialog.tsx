"use client";

import { useState } from "react";
import type { ReactElement } from "react";
import type { Author, Book } from "@/types/api";
import { BookForm } from "@/components/books/book-form";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";

interface BookDialogProps {
  authors: Author[];
  book?: Book;
  trigger: ReactElement;
}

export function BookDialog({ authors, book, trigger }: BookDialogProps) {
  const [open, setOpen] = useState(false);

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger render={trigger} />
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{book ? "Edit book" : "Add a book"}</DialogTitle>
          <DialogDescription>
            {book
              ? "Update the catalog details for this title."
              : "Add a new title to the library catalog."}
          </DialogDescription>
        </DialogHeader>
        {authors.length === 0 ? (
          <p className="rounded-lg border border-dashed bg-muted/30 px-3 py-4 text-sm text-muted-foreground">
            Create an author first — every book needs an author.
          </p>
        ) : (
          <BookForm
            authors={authors}
            book={book}
            onSuccess={() => setOpen(false)}
          />
        )}
      </DialogContent>
    </Dialog>
  );
}
