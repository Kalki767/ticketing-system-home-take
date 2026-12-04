import { useState } from "react";
import { Link } from "react-router-dom";
import { useQuery, keepPreviousData } from "@tanstack/react-query";
import { Badge, Card, Input, PageHeader, Pagination, QueryView, Select } from "../../components/ui";
import { formatDateTime } from "../../lib/format";
import type { EventCategory } from "../../types/api";
import { listEvents, type EventFilters } from "./api";
import { categories } from "./categories";

export function EventListPage() {
  const [filters, setFilters] = useState<EventFilters>({ q: "", category: "", from: "", to: "", page: 1 });
  const query = useQuery({
    queryKey: ["events", filters],
    queryFn: () => listEvents(filters),
    placeholderData: keepPreviousData,
  });

  const update = (patch: Partial<EventFilters>) => setFilters((f) => ({ ...f, ...patch, page: 1 }));

  return (
    <>
      <PageHeader title="Upcoming events" />
      <div className="mb-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <Input label="Search" placeholder="Event title" value={filters.q} onChange={(e) => update({ q: e.target.value })} />
        <Select
          label="Category"
          value={filters.category}
          onChange={(e) => update({ category: e.target.value as EventCategory | "" })}
        >
          <option value="">All categories</option>
          {categories.map((c) => (
            <option key={c} value={c}>
              {c}
            </option>
          ))}
        </Select>
        <Input label="From" type="date" value={filters.from} onChange={(e) => update({ from: e.target.value })} />
        <Input label="To" type="date" value={filters.to} onChange={(e) => update({ to: e.target.value })} />
      </div>
      <QueryView query={query} empty={(d) => d.items.length === 0} emptyText="No events match your filters.">
        {(data) => (
          <>
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {data.items.map((event) => (
                <Link key={event.id} to={`/events/${event.id}`}>
                  <Card className="h-full transition hover:border-indigo-300">
                    <div className="mb-2 flex items-center justify-between">
                      <Badge status={event.category} />
                      <span className="text-xs text-slate-500">{formatDateTime(event.starts_at)}</span>
                    </div>
                    <h2 className="text-lg font-semibold text-slate-900">{event.title}</h2>
                    <p className="mt-1 text-sm text-slate-600">{event.venue}</p>
                  </Card>
                </Link>
              ))}
            </div>
            <Pagination
              page={data.page}
              pageSize={data.page_size}
              total={data.total}
              onChange={(page) => setFilters((f) => ({ ...f, page }))}
            />
          </>
        )}
      </QueryView>
    </>
  );
}
