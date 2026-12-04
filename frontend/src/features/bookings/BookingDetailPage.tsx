import { Link, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, Badge, Button, Card, QueryView } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import { formatDateTime, formatMoney } from "../../lib/format";
import type { Booking } from "../../types/api";
import { cancelBooking, getBooking, initiatePayment, simulatePayment } from "./api";

function PaymentActions({ booking }: { booking: Booking }) {
  const queryClient = useQueryClient();
  const refresh = (updated?: Booking) => {
    if (updated) queryClient.setQueryData(["booking", booking.id], updated);
    void queryClient.invalidateQueries({ queryKey: ["booking", booking.id] });
    void queryClient.invalidateQueries({ queryKey: ["bookings"] });
  };

  const start = useMutation({ mutationFn: () => initiatePayment(booking.id), onSuccess: () => refresh() });
  const settle = useMutation({
    mutationFn: (result: "success" | "failure") => simulatePayment(booking.payment?.id ?? "", result),
    onSuccess: refresh,
  });
  const cancel = useMutation({ mutationFn: () => cancelBooking(booking.id), onSuccess: refresh });

  const error = start.error ?? settle.error ?? cancel.error;
  const payment = booking.payment;
  const awaitingResult = payment?.status === "pending";

  return (
    <div className="space-y-3">
      {error && <Alert tone="error">{errorMessage(error)}</Alert>}
      {awaitingResult ? (
        <div className="flex flex-wrap gap-2">
          <Button loading={settle.isPending} onClick={() => settle.mutate("success")}>
            Simulate successful payment
          </Button>
          <Button variant="secondary" loading={settle.isPending} onClick={() => settle.mutate("failure")}>
            Simulate failed payment
          </Button>
        </div>
      ) : (
        <Button loading={start.isPending} onClick={() => start.mutate()}>
          Pay {formatMoney(booking.total_cents)}
        </Button>
      )}
      <Button variant="danger" loading={cancel.isPending} onClick={() => cancel.mutate()}>
        Cancel booking
      </Button>
    </div>
  );
}

export function BookingDetailPage() {
  const { id = "" } = useParams();
  const query = useQuery({ queryKey: ["booking", id], queryFn: () => getBooking(id) });

  return (
    <QueryView query={query}>
      {(b) => (
        <div className="mx-auto max-w-2xl space-y-4">
          <Card>
            <div className="flex items-start justify-between">
              <div>
                <h1 className="text-xl font-semibold text-slate-900">{b.event_title}</h1>
                <p className="text-sm text-slate-500">
                  {b.reference} · {formatDateTime(b.created_at)}
                </p>
              </div>
              <Badge status={b.status} />
            </div>
            <ul className="mt-4 divide-y divide-slate-100 text-sm">
              {b.items.map((item) => (
                <li key={item.ticket_type_id} className="flex justify-between py-2">
                  <span>
                    {item.quantity} × {item.ticket_type_name}
                  </span>
                  <span>{formatMoney(item.subtotal_cents)}</span>
                </li>
              ))}
            </ul>
            <p className="mt-3 flex justify-between border-t border-slate-200 pt-3 font-semibold">
              <span>Total</span>
              <span>{formatMoney(b.total_cents)}</span>
            </p>
          </Card>
          {b.status === "pending" && (
            <Card>
              <PaymentActions booking={b} />
            </Card>
          )}
          {b.status === "confirmed" && (
            <Alert tone="success">
              Payment received. Your tickets are ready:{" "}
              <Link to="/tickets" className="font-medium underline">
                view my tickets
              </Link>
            </Alert>
          )}
          {b.status === "cancelled" && (
            <Alert tone="error">
              {b.payment?.status === "failed"
                ? "The payment failed, so the booking was cancelled and the tickets were released."
                : "This booking was cancelled."}
            </Alert>
          )}
        </div>
      )}
    </QueryView>
  );
}
