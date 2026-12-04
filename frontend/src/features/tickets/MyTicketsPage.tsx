import { useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Badge, Card, PageHeader, Pagination, QueryView } from "../../components/ui";
import { formatDateTime } from "../../lib/format";
import { listTickets } from "./api";
import { QrImage } from "./QrImage";

export function MyTicketsPage() {
  const [page, setPage] = useState(1);
  const query = useQuery({ queryKey: ["tickets", page], queryFn: () => listTickets(page), placeholderData: keepPreviousData });

  return (
    <>
      <PageHeader title="My tickets" />
      <QueryView query={query} empty={(d) => d.items.length === 0} emptyText="You have no tickets yet.">
        {(data) => (
          <>
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {data.items.map((t) => (
                <Card key={t.id}>
                  <div className="mb-3 flex items-center justify-between">
                    <span className="font-mono text-sm text-slate-500">{t.number}</span>
                    <Badge status={t.status} />
                  </div>
                  <h2 className="font-semibold text-slate-900">{t.event_title}</h2>
                  <p className="text-sm text-slate-600">
                    {t.ticket_type_name} · {t.venue}
                  </p>
                  <p className="mb-3 text-sm text-slate-500">{formatDateTime(t.starts_at)}</p>
                  {t.status === "valid" && <QrImage ticketId={t.id} filename={t.number} />}
                  {t.code && <p className="mt-2 text-center font-mono text-sm tracking-wider">{t.code}</p>}
                </Card>
              ))}
            </div>
            <Pagination page={data.page} pageSize={data.page_size} total={data.total} onChange={setPage} />
          </>
        )}
      </QueryView>
    </>
  );
}
