import { useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { DownloadButton } from "../../components/DownloadButton";
import { Card, PageHeader, Pagination, QueryView } from "../../components/ui";
import { formatMoney } from "../../lib/format";
import { listBalances } from "./api";
import { FeeSettingsForm } from "./FeeSettingsForm";

export function AdminFinancePage() {
  const [page, setPage] = useState(1);
  const query = useQuery({ queryKey: ["admin-balances", page], queryFn: () => listBalances(page), placeholderData: keepPreviousData });

  return (
    <>
      <PageHeader title="Finance" />
      <div className="grid gap-6 lg:grid-cols-3">
        <Card className="h-fit">
          <h2 className="mb-3 font-semibold">Platform fee</h2>
          <FeeSettingsForm />
        </Card>
        <Card className="lg:col-span-2">
          <div className="mb-3 flex items-center justify-between">
            <h2 className="font-semibold">Organizer balances</h2>
            <DownloadButton path="/api/admin/balances/export/" filename="organizer-balances.csv">
              Export CSV
            </DownloadButton>
          </div>
          <QueryView query={query} empty={(d) => d.items.length === 0} emptyText="No organizers yet.">
            {(data) => (
              <>
                <div className="overflow-x-auto">
                  <table className="w-full text-left text-sm">
                    <thead className="text-slate-500">
                      <tr>
                        <th className="py-2">Organizer</th>
                        <th className="text-right">Gross</th>
                        <th className="text-right">Fees</th>
                        <th className="text-right">Paid out</th>
                        <th className="text-right">Available</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                      {data.items.map((b) => (
                        <tr key={b.organizer_id}>
                          <td className="py-2">{b.organization_name}</td>
                          <td className="text-right">{formatMoney(b.gross_cents)}</td>
                          <td className="text-right">{formatMoney(b.platform_fee_cents)}</td>
                          <td className="text-right">{formatMoney(b.paid_out_cents)}</td>
                          <td className="text-right font-medium">{formatMoney(b.available_cents)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                <Pagination page={data.page} pageSize={data.page_size} total={data.total} onChange={setPage} />
              </>
            )}
          </QueryView>
        </Card>
      </div>
    </>
  );
}
