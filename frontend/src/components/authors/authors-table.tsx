import { PencilIcon, PlusIcon } from "lucide-react";
import type { Author } from "@/types/api";
import { AuthorDialog } from "@/components/authors/author-dialog";
import { DeleteAuthorButton } from "@/components/authors/delete-author-button";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { formatDate, initials } from "@/lib/format";

export function AddAuthorButton() {
  return (
    <AuthorDialog
      trigger={
        <Button size="sm">
          <PlusIcon />
          Add author
        </Button>
      }
    />
  );
}

export function AuthorsTable({ authors }: { authors: Author[] }) {
  return (
    <div className="rounded-xl border bg-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Author</TableHead>
            <TableHead>Bio</TableHead>
            <TableHead>Added</TableHead>
            <TableHead className="text-right">Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {authors.map((author) => (
            <TableRow key={author.id}>
              <TableCell>
                <div className="flex items-center gap-3">
                  <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-muted text-xs font-medium text-muted-foreground">
                    {initials(author.name)}
                  </span>
                  <span className="font-medium">{author.name}</span>
                </div>
              </TableCell>
              <TableCell className="max-w-md">
                <p className="line-clamp-2 text-sm text-muted-foreground">
                  {author.bio || "—"}
                </p>
              </TableCell>
              <TableCell className="whitespace-nowrap text-muted-foreground">
                {formatDate(author.created_at)}
              </TableCell>
              <TableCell>
                <div className="flex items-center justify-end gap-1">
                  <AuthorDialog
                    author={author}
                    trigger={
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label={`Edit ${author.name}`}
                      >
                        <PencilIcon />
                      </Button>
                    }
                  />
                  <DeleteAuthorButton author={author} />
                </div>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}
