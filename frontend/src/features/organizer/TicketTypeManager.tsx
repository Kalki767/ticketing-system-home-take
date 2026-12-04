import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, Button, Card, Input, QueryView } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import { formatDateTime, formatMoney, fromInputDateTime, toCents } from "../../lib/format";
import { listTicketTypes } from "../events/api";
import { createTicketType } from "./api";

const emptyForm = { name: "", price: "", total_quantity: "100", max_per_purchase: "10", sale_starts_at: "", sale_ends_at: "" };

export function TicketTypeManager({ eventId }: { eventId: string }) {
  const queryClient = useQueryClient();
  const [form, setForm] = useState(emptyForm);
  const [formError, setFormError] = useState<string | null>(null);
  const types = useQuery({ queryKey: ["ticket-types", eventId], queryFn: () => listTicketTypes(eventId) });

  const create = useMutation({
    mutationFn: (input: Parameters<typeof createTicketType>[1]) => createTicketType(eventId, input),
    onSuccess: () => {
      setForm(emptyForm);
      void queryClient.invalidateQueries({ queryKey: ["ticket-types", eventId] });
    },
  });

  const set = (key: keyof typeof form) => (e: { target: { value: string } }) =>
    setForm((f) => ({ ...f, [key]: e.target.value }));

  const submit = (e: FormEvent) => {
    e.preventDefault();
    const price = toCents(form.price);
    if (price === null) {
      setFormError("Enter a valid price.");
      return;
    }
    setFormError(null);
    create.mutate({
      name: form.name,
      price_cents: price,
      total_quantity: Number(form.total_quantity),
      max_per_purchase: Number(form.max_per_purchase),
      sale_starts_at: fromInputDateTime(form.sale_starts_at),
      sale_ends_at: fromInputDateTime(form.sale_ends_at),
    });
  };

  return (
    <Card>
      <h2 className="mb-3 text-lg font-semibold">Ticket types</h2>
      <QueryView query={types} empty={(d) => d.length === 0} emptyText="No ticket types yet.">
        {(list) => (
          <ul className="mb-4 divide-y divide-slate-100 text-sm">
            {list.map((t) => (
              <li key={t.id} className="flex justify-between py-2">
                <span>
                  <span className="font-medium">{t.name}</span> · {formatMoney(t.price_cents)}
                  <span className="block text-xs text-slate-500">
                    Sale {formatDateTime(t.sale_starts_at)} → {formatDateTime(t.sale_ends_at)}
                  </span>
                </span>
                <span className="text-slate-600">
                  {t.sold_quantity}/{t.total_quantity} sold
                </span>
              </li>
            ))}
          </ul>
        )}
      </QueryView>
      <form onSubmit={submit} className="space-y-3 border-t border-slate-200 pt-4">
        {(formError ?? create.error) && <Alert tone="error">{formError ?? errorMessage(create.error)}</Alert>}
        <div className="grid gap-3 sm:grid-cols-2">
          <Input label="Name" required value={form.name} onChange={set("name")} />
          <Input label="Price" type="number" min="0" step="0.01" required value={form.price} onChange={set("price")} />
          <Input label="Quantity" type="number" min="1" required value={form.total_quantity} onChange={set("total_quantity")} />
          <Input label="Max per purchase" type="number" min="1" required value={form.max_per_purchase} onChange={set("max_per_purchase")} />
          <Input label="Sale starts" type="datetime-local" required value={form.sale_starts_at} onChange={set("sale_starts_at")} />
          <Input label="Sale ends" type="datetime-local" required value={form.sale_ends_at} onChange={set("sale_ends_at")} />
        </div>
        <Button type="submit" loading={create.isPending}>
          Add ticket type
        </Button>
      </form>
    </Card>
  );
}
