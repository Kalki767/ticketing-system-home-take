import { useState } from "react";
import { Link } from "react-router-dom";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Badge, Card, PageHeader, Pagination, QueryView } from "../../components/ui";
import { formatDateTime } from "../../lib/format";
import { listOwnEvents } from "./api";

export function OrganizerEventsPage() {
  const [page, setPage] = useState(1);
  const query = useQuery({ queryKey: ["own-events", page], queryFn: () => listOwnEvents(page), placeholderData: keepPreviousData });

  return (
    <>
      <PageHeader
        title="My events"
        action={
          <Link to="/organizer/events/new" className="rounded-md bg-indigo-600 px-4 py-2 text-sm font-medium text-white">
            New event
          </Link>
        }
      />
      <QueryView query={query} empty={(d) => d.items.length === 0} emptyText="You have not created any events yet.">
        {(data) => (
          <>
            <div className="space-y-3">
              {data.items.map((e) => (
                <Link key={e.id} to={`/organizer/events/${e.id}`} className="block">
                  <Card className="flex items-center justify-between transition hover:border-indigo-300">
                    <div>
                      <p className="font-semibold text-slate-900">{e.title}</p>
                      <p className="text-sm text-slate-500">
                        {formatDateTime(e.starts_at)} · {e.venue}
                      </p>
                    </div>
                    <Badge status={e.status} />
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
