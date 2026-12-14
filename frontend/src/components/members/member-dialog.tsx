"use client";

import { useState } from "react";
import type { ReactElement } from "react";
import type { Member } from "@/types/api";
import { MemberForm } from "@/components/members/member-form";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";

interface MemberDialogProps {
  member?: Member;
  trigger: ReactElement;
}

export function MemberDialog({ member, trigger }: MemberDialogProps) {
  const [open, setOpen] = useState(false);

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger render={trigger} />
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{member ? "Edit member" : "Add a member"}</DialogTitle>
          <DialogDescription>
            {member
              ? "Update this member’s contact details."
              : "Members can borrow titles from the catalog."}
          </DialogDescription>
        </DialogHeader>
        <MemberForm member={member} onSuccess={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
