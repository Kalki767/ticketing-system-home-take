import { useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Badge, Card, PageHeader, Pagination, QueryView } from "../../components/ui";
import { formatDateTime, formatMoney } from "../../lib/format";
import { listOwnPayouts, listPayoutAccounts } from "./api";
import { PayoutAccountForm } from "./PayoutAccountForm";
import { PayoutRequestForm } from "./PayoutRequestForm";

export function PayoutsPage() {
  const [page, setPage] = useState(1);
  const accounts = useQuery({ queryKey: ["payout-accounts"], queryFn: listPayoutAccounts });
  const payouts = useQuery({ queryKey: ["payouts", page], queryFn: () => listOwnPayouts(page), placeholderData: keepPreviousData });

  return (
    <>
      <PageHeader title="Payouts" />
      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <h2 className="mb-3 font-semibold">Request a payout</h2>
          <PayoutRequestForm />
        </Card>
        <Card>
          <h2 className="mb-3 font-semibold">Payout accounts</h2>
          <QueryView query={accounts} empty={(d) => d.length === 0} emptyText="No payout accounts yet.">
            {(list) => (
              <ul className="mb-4 divide-y divide-slate-100 text-sm">
                {list.map((a) => (
                  <li key={a.id} className="py-2">
                    {a.bank_name} · {a.account_name} · {a.account_number_masked}
                  </li>
                ))}
              </ul>
            )}
          </QueryView>
          <PayoutAccountForm />
        </Card>
      </div>
      <Card className="mt-6">
        <h2 className="mb-3 font-semibold">Payout history</h2>
        <QueryView query={payouts} empty={(d) => d.items.length === 0} emptyText="No payout requests yet.">
          {(data) => (
            <>
              <ul className="divide-y divide-slate-100 text-sm">
                {data.items.map((p) => (
                  <li key={p.id} className="flex items-center justify-between py-3">
                    <span>
                      {formatMoney(p.amount_cents)} to {p.bank_name} ****{p.account_last4}
                      <span className="block text-xs text-slate-500">
                        {formatDateTime(p.created_at)}
                        {p.admin_notes && ` · ${p.admin_notes}`}
                      </span>
                    </span>
                    <Badge status={p.status} />
                  </li>
                ))}
              </ul>
              <Pagination page={data.page} pageSize={data.page_size} total={data.total} onChange={setPage} />
            </>
          )}
        </QueryView>
      </Card>
    </>
  );
}
