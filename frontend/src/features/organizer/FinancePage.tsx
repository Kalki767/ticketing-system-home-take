import { useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { DownloadButton } from "../../components/DownloadButton";
import { Card, PageHeader, Pagination, QueryView, Stat } from "../../components/ui";
import { formatDateTime, formatMoney } from "../../lib/format";
import { getBalance, listTransactions } from "./api";

const typeLabel = { sale: "Sale", platform_fee: "Platform fee", payout: "Payout" } as const;

export function FinancePage() {
  const [page, setPage] = useState(1);
  const balance = useQuery({ queryKey: ["balance"], queryFn: getBalance });
  const transactions = useQuery({
    queryKey: ["transactions", page],
    queryFn: () => listTransactions(page),
    placeholderData: keepPreviousData,
  });

  return (
    <>
      <PageHeader title="Finance" />
      <QueryView query={balance}>
        {(b) => (
          <div className="mb-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <Stat label="Online sales" value={formatMoney(b.online_sales_cents)} />
            <Stat label="POS sales" value={formatMoney(b.pos_sales_cents)} />
            <Stat label="Platform fees" value={formatMoney(b.platform_fee_cents)} />
            <Stat label="Net earnings" value={formatMoney(b.net_cents)} />
            <Stat label="Paid out" value={formatMoney(b.paid_out_cents)} />
            <Stat label="Pending payouts" value={formatMoney(b.pending_payout_cents)} />
            <Stat label="Available" value={formatMoney(b.available_cents)} />
          </div>
        )}
      </QueryView>
      <Card>
        <div className="mb-3 flex items-center justify-between">
          <h2 className="font-semibold">Transactions</h2>
          <DownloadButton path="/api/organizer/transactions/export/" filename="transactions.csv">
            Export CSV
          </DownloadButton>
        </div>
        <QueryView query={transactions} empty={(d) => d.items.length === 0} emptyText="No transactions yet.">
          {(data) => (
            <>
              <table className="w-full text-left text-sm">
                <thead className="text-slate-500">
                  <tr>
                    <th className="py-2">Date</th>
                    <th>Type</th>
                    <th>Reference</th>
                    <th className="text-right">Amount</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {data.items.map((t) => (
                    <tr key={t.id}>
                      <td className="py-2">{formatDateTime(t.created_at)}</td>
                      <td>{typeLabel[t.type]}</td>
                      <td>{t.booking_reference ?? "—"}</td>
                      <td className={`text-right font-medium ${t.amount_cents < 0 ? "text-red-600" : "text-green-700"}`}>
                        {formatMoney(t.amount_cents)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
              <Pagination page={data.page} pageSize={data.page_size} total={data.total} onChange={setPage} />
            </>
          )}
        </QueryView>
      </Card>
    </>
  );
}
