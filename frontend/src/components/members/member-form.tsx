"use client";

import { useEffect } from "react";
import { useActionState } from "react";
import type { Member } from "@/types/api";
import { initialActionState } from "@/lib/action-state";
import { createMemberAction, updateMemberAction } from "@/actions/members";
import { FieldError, FormError } from "@/components/form-feedback";
import { SubmitButton } from "@/components/submit-button";
import { DialogClose, DialogFooter } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

interface MemberFormProps {
  member?: Member;
  onSuccess?: () => void;
}

export function MemberForm({ member, onSuccess }: MemberFormProps) {
  const action = member
    ? updateMemberAction.bind(null, member.id)
    : createMemberAction;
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
        <Label htmlFor="member-name">Name</Label>
        <Input
          id="member-name"
          name="name"
          defaultValue={member?.name}
          placeholder="Ada Lovelace"
          required
          maxLength={255}
          aria-invalid={Boolean(errors?.name) || undefined}
        />
        <FieldError messages={errors?.name} />
      </div>

      <div className="grid gap-2">
        <Label htmlFor="member-email">Email</Label>
        <Input
          id="member-email"
          name="email"
          type="email"
          defaultValue={member?.email}
          placeholder="ada@example.com"
          required
          maxLength={255}
          aria-invalid={Boolean(errors?.email) || undefined}
        />
        <FieldError messages={errors?.email} />
      </div>

      <div className="grid gap-2">
        <Label htmlFor="member-phone">Phone (optional)</Label>
        <Input
          id="member-phone"
          name="phone"
          type="tel"
          defaultValue={member?.phone ?? ""}
          placeholder="+1 555 0100"
          maxLength={32}
          aria-invalid={Boolean(errors?.phone) || undefined}
        />
        <FieldError messages={errors?.phone} />
      </div>

      {state.status === "error" && state.message ? (
        <FormError>{state.message}</FormError>
      ) : null}

      <DialogFooter>
        <DialogClose render={<Button type="button" variant="outline" />}>
          Cancel
        </DialogClose>
        <SubmitButton
          label={member ? "Save changes" : "Create member"}
          pendingLabel={member ? "Saving…" : "Creating…"}
        />
      </DialogFooter>
    </form>
  );
}
