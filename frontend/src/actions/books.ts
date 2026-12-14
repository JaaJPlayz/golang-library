"use server";

import { revalidatePath } from "next/cache";
import type { ActionState } from "@/lib/action-state";
import { fieldErrorsFrom, toErrorState } from "@/lib/action-state";
import { bookSchema } from "@/lib/schemas";
import {
  createBook,
  deleteBook,
  updateBook,
} from "@/lib/api";

function revalidateBookViews(id?: string) {
  revalidatePath("/");
  revalidatePath("/books");
  revalidatePath("/loans");
  revalidatePath("/authors");
  if (id) {
    revalidatePath(`/books/${id}`);
  }
}

export async function createBookAction(
  _previous: ActionState,
  formData: FormData,
): Promise<ActionState> {
  const parsed = bookSchema.safeParse(Object.fromEntries(formData));

  if (!parsed.success) {
    return {
      status: "error",
      message: "Please fix the highlighted fields.",
      fieldErrors: fieldErrorsFrom(parsed.error),
    };
  }

  try {
    await createBook(parsed.data);
    revalidateBookViews();
    return { status: "success", message: "Book created." };
  } catch (error) {
    return toErrorState(error);
  }
}

export async function updateBookAction(
  id: string,
  _previous: ActionState,
  formData: FormData,
): Promise<ActionState> {
  const parsed = bookSchema.safeParse(Object.fromEntries(formData));

  if (!parsed.success) {
    return {
      status: "error",
      message: "Please fix the highlighted fields.",
      fieldErrors: fieldErrorsFrom(parsed.error),
    };
  }

  try {
    await updateBook(id, parsed.data);
    revalidateBookViews(id);
    return { status: "success", message: "Book updated." };
  } catch (error) {
    return toErrorState(error);
  }
}

export async function deleteBookAction(id: string): Promise<ActionState> {
  try {
    await deleteBook(id);
    revalidateBookViews();
    return { status: "success", message: "Book deleted." };
  } catch (error) {
    return toErrorState(error);
  }
}
