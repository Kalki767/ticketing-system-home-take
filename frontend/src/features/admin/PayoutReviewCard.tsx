import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Alert, Badge, Button, Card, Input } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import { formatDateTime, formatMoney } from "../../lib/format";
import type { Payout } from "../../types/api";
import { reviewPayout } from "./api";

export function PayoutReviewCard({ payout }: { payout: Payout }) {
  const queryClient = useQueryClient();
  const [notes, setNotes] = useState("");
  const review = useMutation({
    mutationFn: (action: "approve" | "reject") => reviewPayout(payout.id, action, notes),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["admin-payouts"] }),
  });

  return (
    <Card>
      <div className="flex items-start justify-between gap-4">
        <div>
          <p className="font-semibold">
            {formatMoney(payout.amount_cents)} · {payout.organization_name}
          </p>
          <p className="text-sm text-slate-500">
            {payout.bank_name} ****{payout.account_last4} · requested {formatDateTime(payout.created_at)}
          </p>
          {payout.admin_notes && <p className="mt-1 text-sm text-slate-600">Note: {payout.admin_notes}</p>}
        </div>
        <Badge status={payout.status} />
      </div>
      {payout.status === "pending" && (
        <div className="mt-4 space-y-3 border-t border-slate-100 pt-4">
          {review.isError && <Alert tone="error">{errorMessage(review.error)}</Alert>}
          <Input label="Notes (optional)" value={notes} onChange={(e) => setNotes(e.target.value)} />
          <div className="flex gap-2">
            <Button loading={review.isPending} onClick={() => review.mutate("approve")}>
              Approve
            </Button>
            <Button variant="danger" loading={review.isPending} onClick={() => review.mutate("reject")}>
              Reject
            </Button>
          </div>
        </div>
      )}
    </Card>
  );
}
