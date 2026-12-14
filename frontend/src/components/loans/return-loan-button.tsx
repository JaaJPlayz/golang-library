"use client";

import { useState, useTransition } from "react";
import { Undo2Icon } from "lucide-react";
import type { Loan } from "@/types/api";
import { initialActionState } from "@/lib/action-state";
import type { ActionState } from "@/lib/action-state";
import { returnLoanAction } from "@/actions/loans";
import { FormError } from "@/components/form-feedback";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";

export function ReturnLoanButton({
  loan,
  bookTitle,
}: {
  loan: Loan;
  bookTitle: string;
}) {
  const [open, setOpen] = useState(false);
  const [state, setState] = useState<ActionState>(initialActionState);
  const [pending, startTransition] = useTransition();

  function handleOpenChange(nextOpen: boolean) {
    setOpen(nextOpen);
    if (!nextOpen) {
      setState(initialActionState);
    }
  }

  function handleReturn() {
    startTransition(async () => {
      const result = await returnLoanAction(loan.id);
      if (result.status === "error") {
        setState(result);
        return;
      }
      setOpen(false);
    });
  }

  return (
    <AlertDialog open={open} onOpenChange={handleOpenChange}>
      <AlertDialogTrigger
        render={
          <Button variant="outline" size="sm" aria-label={`Return ${bookTitle}`} />
        }
      >
        <Undo2Icon />
        Return
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Return this book?</AlertDialogTitle>
          <AlertDialogDescription>
            “{bookTitle}” borrowed by {loan.member_name} will be marked as
            returned and its copy will be available again.
          </AlertDialogDescription>
        </AlertDialogHeader>
        {state.status === "error" && state.message ? (
          <FormError>{state.message}</FormError>
        ) : null}
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction
            disabled={pending}
            onClick={(event) => {
              event.preventDefault();
              handleReturn();
            }}
          >
            {pending ? "Returning…" : "Return book"}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
