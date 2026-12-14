import Link from "next/link";
import { BookXIcon } from "lucide-react";
import { Button } from "@/components/ui/button";

export default function NotFound() {
  return (
    <div className="flex min-h-[50vh] flex-col items-center justify-center gap-4 text-center">
      <div className="flex size-12 items-center justify-center rounded-full bg-muted">
        <BookXIcon className="size-6 text-muted-foreground" aria-hidden="true" />
      </div>
      <div className="space-y-1">
        <h1 className="text-xl font-semibold">Not found</h1>
        <p className="max-w-md text-sm text-muted-foreground">
          The page or record you are looking for does not exist.
        </p>
      </div>
      <div className="flex items-center gap-2">
        <Button render={<Link href="/books" />}>Browse books</Button>
        <Button variant="outline" render={<Link href="/" />}>
          Go home
        </Button>
      </div>
    </div>
  );
}
