"use server";

import { revalidatePath } from "next/cache";
import type { ActionState } from "@/lib/action-state";
import { fieldErrorsFrom, toErrorState } from "@/lib/action-state";
import { borrowSchema } from "@/lib/schemas";
import { borrowBook, returnLoan } from "@/lib/api";

function revalidateLoanViews(bookId?: string) {
  revalidatePath("/");
  revalidatePath("/books");
  revalidatePath("/loans");
  if (bookId) {
    revalidatePath(`/books/${bookId}`);
  }
}

export async function borrowBookAction(
  bookId: string,
  _previous: ActionState,
  formData: FormData,
): Promise<ActionState> {
  const parsed = borrowSchema.safeParse(Object.fromEntries(formData));

  if (!parsed.success) {
    return {
      status: "error",
      message: "Please fix the highlighted fields.",
      fieldErrors: fieldErrorsFrom(parsed.error),
    };
  }

  try {
    await borrowBook(bookId, parsed.data);
    revalidateLoanViews(bookId);
    return { status: "success", message: "Book borrowed." };
  } catch (error) {
    return toErrorState(error);
  }
}

export async function returnLoanAction(loanId: string): Promise<ActionState> {
  try {
    await returnLoan(loanId);
    revalidateLoanViews();
    return { status: "success", message: "Book returned." };
  } catch (error) {
    return toErrorState(error);
  }
}
