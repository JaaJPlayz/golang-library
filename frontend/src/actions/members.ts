"use server";

import { revalidatePath } from "next/cache";
import type { ActionState } from "@/lib/action-state";
import { fieldErrorsFrom, toErrorState } from "@/lib/action-state";
import { memberSchema } from "@/lib/schemas";
import {
  createMember,
  deleteMember,
  updateMember,
} from "@/lib/api";

function revalidateMemberViews() {
  revalidatePath("/");
  revalidatePath("/members");
}

export async function createMemberAction(
  _previous: ActionState,
  formData: FormData,
): Promise<ActionState> {
  const parsed = memberSchema.safeParse(Object.fromEntries(formData));

  if (!parsed.success) {
    return {
      status: "error",
      message: "Please fix the highlighted fields.",
      fieldErrors: fieldErrorsFrom(parsed.error),
    };
  }

  try {
    await createMember(parsed.data);
    revalidateMemberViews();
    return { status: "success", message: "Member created." };
  } catch (error) {
    return toErrorState(error);
  }
}

export async function updateMemberAction(
  id: string,
  _previous: ActionState,
  formData: FormData,
): Promise<ActionState> {
  const parsed = memberSchema.safeParse(Object.fromEntries(formData));

  if (!parsed.success) {
    return {
      status: "error",
      message: "Please fix the highlighted fields.",
      fieldErrors: fieldErrorsFrom(parsed.error),
    };
  }

  try {
    await updateMember(id, parsed.data);
    revalidateMemberViews();
    return { status: "success", message: "Member updated." };
  } catch (error) {
    return toErrorState(error);
  }
}

export async function deleteMemberAction(id: string): Promise<ActionState> {
  try {
    await deleteMember(id);
    revalidateMemberViews();
    return { status: "success", message: "Member deleted." };
  } catch (error) {
    return toErrorState(error);
  }
}
