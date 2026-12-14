"use client";

import { useEffect } from "react";
import { useActionState } from "react";
import type { Author, Book } from "@/types/api";
import { initialActionState } from "@/lib/action-state";
import { createBookAction, updateBookAction } from "@/actions/books";
import { FieldError, FormError } from "@/components/form-feedback";
import { SubmitButton } from "@/components/submit-button";
import { DialogClose, DialogFooter } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

interface BookFormProps {
  authors: Author[];
  book?: Book;
  onSuccess?: () => void;
}

export function BookForm({ authors, book, onSuccess }: BookFormProps) {
  const action = book
    ? updateBookAction.bind(null, book.id)
    : createBookAction;
  const [state, formAction] = useActionState(action, initialActionState);

  useEffect(() => {
    if (state.status === "success") {
      onSuccess?.();
    }
  }, [state.status, onSuccess]);

  const errors = state.fieldErrors;

  return (
    <form action={formAction} className="grid gap-4">
      <div className="grid gap-2">
        <Label htmlFor="title">Title</Label>
        <Input
          id="title"
          name="title"
          defaultValue={book?.title}
          placeholder="The Left Hand of Darkness"
          required
          maxLength={255}
          aria-invalid={Boolean(errors?.title) || undefined}
        />
        <FieldError messages={errors?.title} />
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <div className="grid gap-2">
          <Label htmlFor="isbn">ISBN</Label>
          <Input
            id="isbn"
            name="isbn"
            defaultValue={book?.isbn}
            placeholder="978-0441478125"
            required
            maxLength={32}
            aria-invalid={Boolean(errors?.isbn) || undefined}
          />
          <FieldError messages={errors?.isbn} />
        </div>

        <div className="grid gap-2">
          <Label htmlFor="published_year">Published year</Label>
          <Input
            id="published_year"
            name="published_year"
            type="number"
            inputMode="numeric"
            defaultValue={book?.published_year}
            placeholder="1969"
            min={1000}
            max={new Date().getFullYear() + 1}
            required
            aria-invalid={Boolean(errors?.published_year) || undefined}
          />
          <FieldError messages={errors?.published_year} />
        </div>
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <div className="grid gap-2">
          <Label htmlFor="author_id">Author</Label>
          <Select name="author_id" defaultValue={book?.author_id}>
            <SelectTrigger
              id="author_id"
              className="w-full"
              aria-invalid={Boolean(errors?.author_id) || undefined}
            >
              <SelectValue placeholder="Select an author" />
            </SelectTrigger>
            <SelectContent>
              {authors.map((author) => (
                <SelectItem key={author.id} value={author.id}>
                  {author.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <FieldError messages={errors?.author_id} />
        </div>

        <div className="grid gap-2">
          <Label htmlFor="total_copies">Total copies</Label>
          <Input
            id="total_copies"
            name="total_copies"
            type="number"
            inputMode="numeric"
            defaultValue={book?.total_copies ?? 1}
            min={0}
            max={100000}
            required
            aria-invalid={Boolean(errors?.total_copies) || undefined}
          />
          <FieldError messages={errors?.total_copies} />
        </div>
      </div>

      {state.status === "error" && state.message ? (
        <FormError>{state.message}</FormError>
      ) : null}

      <DialogFooter>
        <DialogClose render={<Button type="button" variant="outline" />}>
          Cancel
        </DialogClose>
        <SubmitButton
          label={book ? "Save changes" : "Create book"}
          pendingLabel={book ? "Saving…" : "Creating…"}
        />
      </DialogFooter>
    </form>
  );
}
