"use client";

import { useEffect } from "react";
import { useActionState } from "react";
import type { Book } from "@/types/api";
import { initialActionState } from "@/lib/action-state";
import { borrowBookAction } from "@/actions/loans";
import { FieldError, FormError } from "@/components/form-feedback";
import { SubmitButton } from "@/components/submit-button";
import { DialogClose, DialogFooter } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

function isoDate(offsetDays: number): string {
  const date = new Date();
  date.setUTCDate(date.getUTCDate() + offsetDays);
  return date.toISOString().slice(0, 10);
}

export function BorrowForm({
  book,
  onSuccess,
}: {
  book: Book;
  onSuccess?: () => void;
}) {
  const action = borrowBookAction.bind(null, book.id);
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
        <Label htmlFor="member_name">Member name</Label>
        <Input
          id="member_name"
          name="member_name"
          placeholder="Ada Lovelace"
          required
          maxLength={255}
          aria-invalid={Boolean(errors?.member_name) || undefined}
        />
        <FieldError messages={errors?.member_name} />
      </div>

      <div className="grid gap-2">
        <Label htmlFor="member_email">Member email</Label>
        <Input
          id="member_email"
          name="member_email"
          type="email"
          placeholder="ada@example.com"
          required
          maxLength={255}
          aria-invalid={Boolean(errors?.member_email) || undefined}
        />
        <FieldError messages={errors?.member_email} />
      </div>

      <div className="grid gap-2">
        <Label htmlFor="due_date">Due date</Label>
        <Input
          id="due_date"
          name="due_date"
          type="date"
          defaultValue={isoDate(14)}
          min={isoDate(1)}
          required
          aria-invalid={Boolean(errors?.due_date) || undefined}
        />
        <FieldError messages={errors?.due_date} />
      </div>

      {state.status === "error" && state.message ? (
        <FormError>{state.message}</FormError>
      ) : null}

      <DialogFooter>
        <DialogClose render={<Button type="button" variant="outline" />}>
          Cancel
        </DialogClose>
        <SubmitButton label="Borrow book" pendingLabel="Borrowing…" />
      </DialogFooter>
    </form>
  );
}
