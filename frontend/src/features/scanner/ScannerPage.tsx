import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, Button, Card, Input, PageHeader, QueryView } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import { formatDateTime } from "../../lib/format";
import { listCheckIns, validateTicket } from "./api";

export function ScannerPage() {
  const queryClient = useQueryClient();
  const [code, setCode] = useState("");
  const checkIns = useQuery({ queryKey: ["check-ins"], queryFn: () => listCheckIns(1) });

  const validation = useMutation({
    mutationFn: validateTicket,
    onSuccess: () => {
      setCode("");
      void queryClient.invalidateQueries({ queryKey: ["check-ins"] });
    },
  });

  const submit = (e: FormEvent) => {
    e.preventDefault();
    validation.mutate(code.trim());
  };

  return (
    <>
      <PageHeader title="Validate tickets" />
      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <form onSubmit={submit} className="space-y-4">
            <Input
              label="Ticket code"
              placeholder="Scan or type the code"
              autoFocus
              required
              value={code}
              onChange={(e) => setCode(e.target.value)}
            />
            <Button type="submit" loading={validation.isPending} className="w-full">
              Validate
            </Button>
          </form>
          <div className="mt-4" aria-live="polite">
            {validation.isError && <Alert tone="error">{errorMessage(validation.error)}</Alert>}
            {validation.data && (
              <Alert tone="success">
                Valid — {validation.data.ticket.ticket_type_name} for {validation.data.ticket.event_title} (
                {validation.data.ticket.number}) checked in at {formatDateTime(validation.data.checked_in_at)}.
              </Alert>
            )}
          </div>
        </Card>
        <Card>
          <h2 className="mb-2 font-semibold">Recent check-ins</h2>
          <QueryView query={checkIns} empty={(d) => d.items.length === 0} emptyText="No tickets checked in yet.">
            {(page) => (
              <ul className="divide-y divide-slate-100 text-sm">
                {page.items.map((c) => (
                  <li key={c.id} className="flex justify-between py-2">
                    <span>
                      {c.ticket_number} · {c.ticket_type_name}
                      <span className="block text-xs text-slate-500">by {c.scanner_name}</span>
                    </span>
                    <span className="text-slate-500">{formatDateTime(c.checked_in_at)}</span>
                  </li>
                ))}
              </ul>
            )}
          </QueryView>
        </Card>
      </div>
    </>
  );
}
