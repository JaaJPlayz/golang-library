"use client";

import { useState } from "react";
import type { ReactElement } from "react";
import type { Book } from "@/types/api";
import { BorrowForm } from "@/components/books/borrow-form";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";

export function BorrowDialog({
  book,
  trigger,
}: {
  book: Book;
  trigger: ReactElement;
}) {
  const [open, setOpen] = useState(false);

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger render={trigger} />
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Borrow “{book.title}”</DialogTitle>
          <DialogDescription>
            {book.available_copies} of {book.total_copies} copies available.
          </DialogDescription>
        </DialogHeader>
        <BorrowForm book={book} onSuccess={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
