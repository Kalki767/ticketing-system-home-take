import { useState } from "react";
import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, Badge, Button, Card, PageHeader, Pagination, QueryView, Select } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import type { UserStatus } from "../../types/api";
import { approveOrganizer, listOrganizers, rejectOrganizer } from "./api";

export function OrganizersPage() {
  const queryClient = useQueryClient();
  const [status, setStatus] = useState<UserStatus | "">("pending");
  const [page, setPage] = useState(1);
  const query = useQuery({
    queryKey: ["admin-organizers", status, page],
    queryFn: () => listOrganizers(status, page),
    placeholderData: keepPreviousData,
  });

  const review = useMutation({
    mutationFn: ({ id, approve }: { id: string; approve: boolean }) =>
      approve ? approveOrganizer(id) : rejectOrganizer(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["admin-organizers"] }),
  });

  return (
    <>
      <PageHeader title="Organizers" />
      <div className="mb-4 max-w-xs">
        <Select
          label="Status"
          value={status}
          onChange={(e) => {
            setStatus(e.target.value as UserStatus | "");
            setPage(1);
          }}
        >
          <option value="">All</option>
          <option value="pending">Pending</option>
          <option value="active">Active</option>
          <option value="rejected">Rejected</option>
        </Select>
      </div>
      {review.isError && <Alert tone="error">{errorMessage(review.error)}</Alert>}
      <QueryView query={query} empty={(d) => d.items.length === 0} emptyText="No organizers found.">
        {(data) => (
          <>
            <div className="space-y-3">
              {data.items.map((o) => (
                <Card key={o.id} className="flex items-center justify-between gap-4">
                  <div>
                    <p className="font-semibold">{o.organization_name}</p>
                    <p className="text-sm text-slate-500">
                      {o.full_name} · {o.email}
                      {o.phone && ` · ${o.phone}`}
                    </p>
                  </div>
                  <div className="flex items-center gap-2">
                    <Badge status={o.status} />
                    {o.status === "pending" && (
                      <>
                        <Button loading={review.isPending} onClick={() => review.mutate({ id: o.id, approve: true })}>
                          Approve
                        </Button>
                        <Button
                          variant="danger"
                          loading={review.isPending}
                          onClick={() => review.mutate({ id: o.id, approve: false })}
                        >
                          Reject
                        </Button>
                      </>
                    )}
                  </div>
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
