import Link from "next/link";
import type { Book, Loan } from "@/types/api";
import { LoanStatusBadge } from "@/components/loans/loan-status-badge";
import { ReturnLoanButton } from "@/components/loans/return-loan-button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { formatDate, isLoanOverdue } from "@/lib/format";

export function LoansTable({
  loans,
  books,
}: {
  loans: Loan[];
  books: Book[];
}) {
  const titles = new Map(books.map((book) => [book.id, book.title]));

  return (
    <div className="rounded-xl border bg-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Book</TableHead>
            <TableHead>Member</TableHead>
            <TableHead>Borrowed</TableHead>
            <TableHead>Due</TableHead>
            <TableHead>Status</TableHead>
            <TableHead className="text-right">Actions</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {loans.map((loan) => {
            const title =
              loan.book?.title ?? titles.get(loan.book_id) ?? "Unknown title";
            const overdue = isLoanOverdue(loan);

            return (
              <TableRow key={loan.id}>
                <TableCell>
                  <Link
                    href={`/books/${loan.book_id}`}
                    className="font-medium underline-offset-4 hover:underline"
                  >
                    {title}
                  </Link>
                </TableCell>
                <TableCell>
                  <div className="space-y-0.5">
                    <p className="font-medium">{loan.member_name}</p>
                    <p className="text-xs text-muted-foreground">
                      {loan.member_email}
                    </p>
                  </div>
                </TableCell>
                <TableCell className="whitespace-nowrap text-muted-foreground">
                  {formatDate(loan.borrowed_at)}
                </TableCell>
                <TableCell
                  className={
                    overdue
                      ? "whitespace-nowrap font-medium text-destructive"
                      : "whitespace-nowrap text-muted-foreground"
                  }
                >
                  {formatDate(loan.due_date)}
                </TableCell>
                <TableCell>
                  <LoanStatusBadge loan={loan} />
                </TableCell>
                <TableCell>
                  <div className="flex items-center justify-end">
                    {loan.returned_at ? (
                      <span className="text-xs text-muted-foreground">
                        {formatDate(loan.returned_at)}
                      </span>
                    ) : (
                      <ReturnLoanButton loan={loan} bookTitle={title} />
                    )}
                  </div>
                </TableCell>
              </TableRow>
            );
          })}
        </TableBody>
      </Table>
    </div>
  );
}
