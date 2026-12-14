"use client";

import { useRouter } from "next/navigation";
import { RefreshCwIcon, TriangleAlertIcon } from "lucide-react";
import { Button } from "@/components/ui/button";

interface ErrorStateProps {
  title?: string;
  message?: string;
}

export function ErrorState({
  title = "Could not load this data",
  message = "The library API is unreachable. Make sure the Go backend is running and try again.",
}: ErrorStateProps) {
  const router = useRouter();

  return (
    <div className="flex flex-col items-center justify-center gap-4 rounded-xl border border-destructive/20 bg-destructive/5 px-6 py-12 text-center">
      <div className="flex size-11 items-center justify-center rounded-full bg-background ring-1 ring-destructive/20">
        <TriangleAlertIcon className="size-5 text-destructive" aria-hidden="true" />
      </div>
      <div className="space-y-1">
        <p className="font-medium text-foreground">{title}</p>
        <p className="max-w-md text-sm text-muted-foreground">{message}</p>
      </div>
      <Button variant="outline" size="sm" onClick={() => router.refresh()}>
        <RefreshCwIcon />
        Try again
      </Button>
    </div>
  );
}
