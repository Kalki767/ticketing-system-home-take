import { useState } from "react";
import { Link } from "react-router-dom";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Badge, Card, PageHeader, Pagination, QueryView } from "../../components/ui";
import { formatDateTime, formatMoney } from "../../lib/format";
import { listBookings } from "./api";

export function MyBookingsPage() {
  const [page, setPage] = useState(1);
  const query = useQuery({ queryKey: ["bookings", page], queryFn: () => listBookings(page), placeholderData: keepPreviousData });

  return (
    <>
      <PageHeader title="My bookings" />
      <QueryView query={query} empty={(d) => d.items.length === 0} emptyText="You have no bookings yet.">
        {(data) => (
          <>
            <div className="space-y-3">
              {data.items.map((b) => (
                <Link key={b.id} to={`/bookings/${b.id}`} className="block">
                  <Card className="flex items-center justify-between transition hover:border-indigo-300">
                    <div>
                      <p className="font-semibold text-slate-900">{b.event_title}</p>
                      <p className="text-sm text-slate-500">
                        {b.reference} · {formatDateTime(b.created_at)}
                      </p>
                    </div>
                    <div className="text-right">
                      <p className="font-medium">{formatMoney(b.total_cents)}</p>
                      <Badge status={b.status} />
                    </div>
                  </Card>
                </Link>
              ))}
            </div>
            <Pagination page={data.page} pageSize={data.page_size} total={data.total} onChange={setPage} />
          </>
        )}
      </QueryView>
    </>
  );
}
