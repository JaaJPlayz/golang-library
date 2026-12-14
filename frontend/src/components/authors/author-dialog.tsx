"use client";

import { useState } from "react";
import type { ReactElement } from "react";
import type { Author } from "@/types/api";
import { AuthorForm } from "@/components/authors/author-form";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";

interface AuthorDialogProps {
  author?: Author;
  trigger: ReactElement;
}

export function AuthorDialog({ author, trigger }: AuthorDialogProps) {
  const [open, setOpen] = useState(false);

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger render={trigger} />
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{author ? "Edit author" : "Add an author"}</DialogTitle>
          <DialogDescription>
            {author
              ? "Update this author’s profile."
              : "Authors can be assigned to any book in the catalog."}
          </DialogDescription>
        </DialogHeader>
        <AuthorForm author={author} onSuccess={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
