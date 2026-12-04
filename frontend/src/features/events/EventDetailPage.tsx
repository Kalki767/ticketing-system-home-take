import { useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useAuth } from "../../auth/AuthProvider";
import { Alert, Badge, Button, Card, QueryView } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import { formatDateTime, formatMoney } from "../../lib/format";
import { createBooking } from "../bookings/api";
import { getEvent, listTicketTypes } from "./api";
import { TicketSelector, selectedItems, totalCents, type Quantities } from "./TicketSelector";

export function EventDetailPage() {
  const { id = "" } = useParams();
  const { user } = useAuth();
  const navigate = useNavigate();
  const [quantities, setQuantities] = useState<Quantities>({});

  const event = useQuery({ queryKey: ["event", id], queryFn: () => getEvent(id) });
  const types = useQuery({ queryKey: ["ticket-types", id], queryFn: () => listTicketTypes(id) });

  const booking = useMutation({
    mutationFn: () => createBooking({ event_id: id, items: selectedItems(quantities) }),
    onSuccess: (created) => navigate(`/bookings/${created.id}`),
  });

  return (
    <QueryView query={event}>
      {(e) => (
        <div className="grid gap-6 lg:grid-cols-3">
          <div className="lg:col-span-2">
            <div className="mb-2 flex items-center gap-2">
              <Badge status={e.category} />
              {e.status !== "published" && <Badge status={e.status} />}
            </div>
            <h1 className="text-3xl font-semibold text-slate-900">{e.title}</h1>
            <p className="mt-2 text-slate-600">
              {formatDateTime(e.starts_at)} — {formatDateTime(e.ends_at)}
            </p>
            <p className="text-slate-600">{e.venue}</p>
            {e.image_url && <img src={e.image_url} alt="" className="mt-4 max-h-72 w-full rounded-lg object-cover" />}
            <p className="mt-4 whitespace-pre-line text-slate-700">{e.description}</p>
          </div>
          <Card className="h-fit">
            <h2 className="mb-2 text-lg font-semibold">Tickets</h2>
            <QueryView query={types} empty={(d) => d.length === 0} emptyText="No tickets available yet.">
              {(list) => (
                <>
                  <TicketSelector types={list} quantities={quantities} onChange={setQuantities} />
                  <div className="mt-4 flex items-center justify-between border-t border-slate-200 pt-4">
                    <span className="font-medium">Total</span>
                    <span className="text-lg font-semibold">{formatMoney(totalCents(list, quantities))}</span>
                  </div>
                  {booking.isError && (
                    <div className="mt-3">
                      <Alert tone="error">{errorMessage(booking.error)}</Alert>
                    </div>
                  )}
                  {user?.role === "attendee" && e.status === "published" && (
                    <Button
                      className="mt-4 w-full"
                      loading={booking.isPending}
                      disabled={selectedItems(quantities).length === 0}
                      onClick={() => booking.mutate()}
                    >
                      Book tickets
                    </Button>
                  )}
                </>
              )}
            </QueryView>
          </Card>
        </div>
      )}
    </QueryView>
  );
}
