"use client";

import { useEffect } from "react";
import { useActionState } from "react";
import type { Author } from "@/types/api";
import { initialActionState } from "@/lib/action-state";
import { createAuthorAction, updateAuthorAction } from "@/actions/authors";
import { FieldError, FormError } from "@/components/form-feedback";
import { SubmitButton } from "@/components/submit-button";
import { DialogClose, DialogFooter } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";

interface AuthorFormProps {
  author?: Author;
  onSuccess?: () => void;
}

export function AuthorForm({ author, onSuccess }: AuthorFormProps) {
  const action = author
    ? updateAuthorAction.bind(null, author.id)
    : createAuthorAction;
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
        <Label htmlFor="name">Name</Label>
        <Input
          id="name"
          name="name"
          defaultValue={author?.name}
          placeholder="Ursula K. Le Guin"
          required
          maxLength={255}
          aria-invalid={Boolean(errors?.name) || undefined}
        />
        <FieldError messages={errors?.name} />
      </div>

      <div className="grid gap-2">
        <Label htmlFor="bio">Bio</Label>
        <Textarea
          id="bio"
          name="bio"
          defaultValue={author?.bio ?? ""}
          placeholder="A short biography of the author."
          rows={4}
          maxLength={2000}
          aria-invalid={Boolean(errors?.bio) || undefined}
        />
        <FieldError messages={errors?.bio} />
      </div>

      {state.status === "error" && state.message ? (
        <FormError>{state.message}</FormError>
      ) : null}

      <DialogFooter>
        <DialogClose render={<Button type="button" variant="outline" />}>
          Cancel
        </DialogClose>
        <SubmitButton
          label={author ? "Save changes" : "Create author"}
          pendingLabel={author ? "Saving…" : "Creating…"}
        />
      </DialogFooter>
    </form>
  );
}
