import { Badge } from "@/components/ui/badge";
import type { Loan } from "@/types/api";
import { getLoanStatus } from "@/lib/format";

export function LoanStatusBadge({ loan }: { loan: Loan }) {
  const status = getLoanStatus(loan);

  if (status === "returned") {
    return <Badge variant="secondary">Returned</Badge>;
  }
  if (status === "overdue") {
    return <Badge variant="destructive">Overdue</Badge>;
  }
  return <Badge variant="outline">Active</Badge>;
}
