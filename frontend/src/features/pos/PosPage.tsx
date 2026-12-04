import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, Button, Card, Input, PageHeader, QueryView, Select } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import { formatDateTime, formatMoney } from "../../lib/format";
import { listTicketTypes } from "../events/api";
import { TicketSelector, selectedItems, totalCents, type Quantities } from "../events/TicketSelector";
import { listAssignedEvents, listSales, sellTickets } from "./api";
import { SaleReceipt } from "./SaleReceipt";

export function PosPage() {
  const queryClient = useQueryClient();
  const [eventId, setEventId] = useState("");
  const [customer, setCustomer] = useState("");
  const [quantities, setQuantities] = useState<Quantities>({});

  const events = useQuery({ queryKey: ["staff-events"], queryFn: listAssignedEvents });
  const types = useQuery({
    queryKey: ["ticket-types", eventId],
    queryFn: () => listTicketTypes(eventId),
    enabled: eventId !== "",
  });
  const sales = useQuery({ queryKey: ["pos-sales"], queryFn: () => listSales(1) });

  const sale = useMutation({
    mutationFn: () => sellTickets({ event_id: eventId, items: selectedItems(quantities), customer_name: customer }),
    onSuccess: () => {
      setQuantities({});
      setCustomer("");
      void queryClient.invalidateQueries({ queryKey: ["ticket-types", eventId] });
      void queryClient.invalidateQueries({ queryKey: ["pos-sales"] });
    },
  });

  const chooseEvent = (id: string) => {
    setEventId(id);
    setQuantities({});
    sale.reset();
  };

  return (
    <>
      <PageHeader title="Point of sale" />
      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <QueryView query={events} empty={(d) => d.length === 0} emptyText="No events are assigned to you.">
            {(list) => (
              <div className="space-y-4">
                <Select label="Event" value={eventId} onChange={(e) => chooseEvent(e.target.value)}>
                  <option value="">Select an event</option>
                  {list.map((e) => (
                    <option key={e.id} value={e.id}>
                      {e.title}
                    </option>
                  ))}
                </Select>
                {eventId && (
                  <QueryView query={types} empty={(d) => d.length === 0} emptyText="This event has no ticket types.">
                    {(typeList) => (
                      <>
                        <TicketSelector types={typeList} quantities={quantities} onChange={setQuantities} />
                        <Input label="Customer name (optional)" value={customer} onChange={(e) => setCustomer(e.target.value)} />
                        <div className="flex items-center justify-between border-t border-slate-200 pt-4">
                          <span className="font-medium">Cash total</span>
                          <span className="text-lg font-semibold">{formatMoney(totalCents(typeList, quantities))}</span>
                        </div>
                        {sale.isError && <Alert tone="error">{errorMessage(sale.error)}</Alert>}
                        <Button
                          className="w-full"
                          loading={sale.isPending}
                          disabled={selectedItems(quantities).length === 0}
                          onClick={() => sale.mutate()}
                        >
                          Record cash sale
                        </Button>
                      </>
                    )}
                  </QueryView>
                )}
              </div>
            )}
          </QueryView>
        </Card>
        <div className="space-y-4">
          {sale.data && <SaleReceipt sale={sale.data} />}
          <Card>
            <h2 className="mb-2 font-semibold">Recent sales</h2>
            <QueryView query={sales} empty={(d) => d.items.length === 0} emptyText="No sales yet.">
              {(page) => (
                <ul className="divide-y divide-slate-100 text-sm">
                  {page.items.map((s) => (
                    <li key={s.id} className="flex justify-between py-2">
                      <span>
                        {s.reference} · {s.event_title}
                        <span className="block text-xs text-slate-500">{formatDateTime(s.created_at)}</span>
                      </span>
                      <span>{formatMoney(s.total_cents)}</span>
                    </li>
                  ))}
                </ul>
              )}
            </QueryView>
          </Card>
        </div>
      </div>
    </>
  );
}
