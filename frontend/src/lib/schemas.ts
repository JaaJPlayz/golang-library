import { z } from "zod";

const MAX_YEAR = new Date().getUTCFullYear() + 1;

/**
 * ISBN-10 or ISBN-13, optionally separated by spaces or hyphens.
 * The API remains the source of truth; this only catches obvious mistakes.
 */
const ISBN_PATTERN = /^(?:\d[ -]?){9}[\dXx]$|^(?:\d[ -]?){12}\d$/;

const ISBN_MESSAGE = "Enter a valid ISBN-10 or ISBN-13.";

export const bookSchema = z.object({
  title: z
    .string()
    .trim()
    .min(1, "Title is required.")
    .max(255, "Title must be 255 characters or fewer."),
  isbn: z
    .string()
    .trim()
    .min(1, "ISBN is required.")
    .max(32, "ISBN must be 32 characters or fewer.")
    .regex(ISBN_PATTERN, ISBN_MESSAGE),
  published_year: z.coerce
    .number({ error: "Published year is required." })
    .int("Published year must be a whole number.")
    .min(1000, "Published year must be 1000 or later.")
    .max(MAX_YEAR, `Published year must be ${MAX_YEAR} or earlier.`),
  total_copies: z.coerce
    .number({ error: "Total copies is required." })
    .int("Total copies must be a whole number.")
    .min(0, "Total copies cannot be negative.")
    .max(100_000, "Total copies is too large."),
  author_id: z.uuid("Select an author."),
});

export const authorSchema = z.object({
  name: z
    .string()
    .trim()
    .min(1, "Name is required.")
    .max(255, "Name must be 255 characters or fewer."),
  bio: z.preprocess(
    (value) =>
      typeof value === "string" && value.trim() === "" ? undefined : value,
    z.string().trim().max(2000, "Bio must be 2000 characters or fewer.").optional(),
  ),
});

const MEMBER_PHONE_MAX = 32;

export const memberSchema = z.object({
  name: z
    .string()
    .trim()
    .min(1, "Name is required.")
    .max(255, "Name must be 255 characters or fewer."),
  email: z
    .email("Enter a valid email address.")
    .max(255, "Email must be 255 characters or fewer."),
  phone: z.preprocess(
    (value) =>
      typeof value === "string" && value.trim() === "" ? undefined : value,
    z
      .string()
      .trim()
      .max(MEMBER_PHONE_MAX, `Phone must be ${MEMBER_PHONE_MAX} characters or fewer.`)
      .optional(),
  ),
});

export const borrowSchema = z.object({
  member_name: z
    .string()
    .trim()
    .min(1, "Member name is required.")
    .max(255, "Member name must be 255 characters or fewer."),
  member_email: z
    .email("Enter a valid email address.")
    .max(255, "Email must be 255 characters or fewer."),
  due_date: z
    .string()
    .regex(/^\d{4}-\d{2}-\d{2}$/, "Choose a due date.")
    .refine((value) => {
      const due = new Date(`${value}T00:00:00Z`);
      if (Number.isNaN(due.getTime())) {
        return false;
      }
      const today = new Date();
      const startOfToday = Date.UTC(
        today.getUTCFullYear(),
        today.getUTCMonth(),
        today.getUTCDate(),
      );
      return due.getTime() > startOfToday;
    }, "Due date must be in the future."),
});

export const listQuerySchema = z.object({
  page: z.coerce.number().int().min(1).catch(1),
  limit: z.coerce.number().int().min(1).max(100).catch(20),
  search: z.string().trim().max(200).optional().catch(undefined),
});

export type BookFormValues = z.infer<typeof bookSchema>;
export type AuthorFormValues = z.infer<typeof authorSchema>;
export type MemberFormValues = z.infer<typeof memberSchema>;
export type BorrowFormValues = z.infer<typeof borrowSchema>;
