import { z } from "zod";
import { ApiError } from "@/lib/api";

export interface ActionState {
  status: "idle" | "success" | "error";
  message?: string;
  fieldErrors?: Record<string, string[]>;
}

export const initialActionState: ActionState = { status: "idle" };

export function fieldErrorsFrom(error: z.ZodError): Record<string, string[]> {
  const { fieldErrors } = z.flattenError(error) as unknown as {
    fieldErrors: Record<string, string[] | undefined>;
  };
  const result: Record<string, string[]> = {};

  for (const [field, messages] of Object.entries(fieldErrors)) {
    if (messages && messages.length > 0) {
      result[field] = messages;
    }
  }

  return result;
}

export function toErrorState(error: unknown): ActionState {
  if (error instanceof ApiError) {
    return {
      status: "error",
      message: error.message,
      fieldErrors: error.details,
    };
  }

  if (error instanceof Error && error.message) {
    return { status: "error", message: error.message };
  }

  return {
    status: "error",
    message: "Something went wrong. Please try again.",
  };
}
