import { PencilIcon, PlusIcon } from "lucide-react";
import type { Member } from "@/types/api";
import { MemberDialog } from "@/components/members/member-dialog";
import { DeleteMemberButton } from "@/components/members/delete-member-button";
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

export function AddMemberButton() {
  return (
    <MemberDialog
      trigger={
        <Button size="sm">
          <PlusIcon />
          Add member
        </Button>
      }
    />
  );
}

export function MembersTable({ members }: { members: Member[] }) {
  return (
    <div className="rounded-xl border bg-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Member</TableHead>
            <TableHead>Email</TableHead>
            <TableHead>Phone</TableHead>
            <TableHead>Joined</TableHead>
            <TableHead className="text-right">Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {members.map((member) => (
            <TableRow key={member.id}>
              <TableCell>
                <div className="flex items-center gap-3">
                  <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-muted text-xs font-medium text-muted-foreground">
                    {initials(member.name)}
                  </span>
                  <span className="font-medium">{member.name}</span>
                </div>
              </TableCell>
              <TableCell className="text-muted-foreground">
                <a
                  href={`mailto:${member.email}`}
                  className="underline-offset-4 hover:underline"
                >
                  {member.email}
                </a>
              </TableCell>
              <TableCell className="whitespace-nowrap text-muted-foreground">
                {member.phone || "—"}
              </TableCell>
              <TableCell className="whitespace-nowrap text-muted-foreground">
                {formatDate(member.created_at)}
              </TableCell>
              <TableCell>
                <div className="flex items-center justify-end gap-1">
                  <MemberDialog
                    member={member}
                    trigger={
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label={`Edit ${member.name}`}
                      >
                        <PencilIcon />
                      </Button>
                    }
                  />
                  <DeleteMemberButton member={member} />
                </div>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}
