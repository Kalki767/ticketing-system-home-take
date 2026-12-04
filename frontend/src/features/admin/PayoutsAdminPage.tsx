import { useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { PageHeader, Pagination, QueryView, Select } from "../../components/ui";
import type { PayoutStatus } from "../../types/api";
import { listPayouts } from "./api";
import { PayoutReviewCard } from "./PayoutReviewCard";

export function PayoutsAdminPage() {
  const [status, setStatus] = useState<PayoutStatus | "">("pending");
  const [page, setPage] = useState(1);
  const query = useQuery({
    queryKey: ["admin-payouts", status, page],
    queryFn: () => listPayouts(status, page),
    placeholderData: keepPreviousData,
  });

  return (
    <>
      <PageHeader title="Payout requests" />
      <div className="mb-4 max-w-xs">
        <Select
          label="Status"
          value={status}
          onChange={(e) => {
            setStatus(e.target.value as PayoutStatus | "");
            setPage(1);
          }}
        >
          <option value="">All</option>
          <option value="pending">Pending</option>
          <option value="approved">Approved</option>
          <option value="rejected">Rejected</option>
        </Select>
      </div>
      <QueryView query={query} empty={(d) => d.items.length === 0} emptyText="No payout requests found.">
        {(data) => (
          <>
            <div className="space-y-3">
              {data.items.map((p) => (
                <PayoutReviewCard key={p.id} payout={p} />
              ))}
            </div>
            <Pagination page={data.page} pageSize={data.page_size} total={data.total} onChange={setPage} />
          </>
        )}
      </QueryView>
    </>
  );
}
