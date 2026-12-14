"use server";

import { revalidatePath } from "next/cache";
import type { ActionState } from "@/lib/action-state";
import { fieldErrorsFrom, toErrorState } from "@/lib/action-state";
import { authorSchema } from "@/lib/schemas";
import {
  createAuthor,
  deleteAuthor,
  updateAuthor,
} from "@/lib/api";

function revalidateAuthorViews() {
  revalidatePath("/");
  revalidatePath("/authors");
  revalidatePath("/books");
}

export async function createAuthorAction(
  _previous: ActionState,
  formData: FormData,
): Promise<ActionState> {
  const parsed = authorSchema.safeParse(Object.fromEntries(formData));

  if (!parsed.success) {
    return {
      status: "error",
      message: "Please fix the highlighted fields.",
      fieldErrors: fieldErrorsFrom(parsed.error),
    };
  }

  try {
    await createAuthor(parsed.data);
    revalidateAuthorViews();
    return { status: "success", message: "Author created." };
  } catch (error) {
    return toErrorState(error);
  }
}

export async function updateAuthorAction(
  id: string,
  _previous: ActionState,
  formData: FormData,
): Promise<ActionState> {
  const parsed = authorSchema.safeParse(Object.fromEntries(formData));

  if (!parsed.success) {
    return {
      status: "error",
      message: "Please fix the highlighted fields.",
      fieldErrors: fieldErrorsFrom(parsed.error),
    };
  }

  try {
    await updateAuthor(id, parsed.data);
    revalidateAuthorViews();
    return { status: "success", message: "Author updated." };
  } catch (error) {
    return toErrorState(error);
  }
}

export async function deleteAuthorAction(id: string): Promise<ActionState> {
  try {
    await deleteAuthor(id);
    revalidateAuthorViews();
    return { status: "success", message: "Author deleted." };
  } catch (error) {
    return toErrorState(error);
  }
}
