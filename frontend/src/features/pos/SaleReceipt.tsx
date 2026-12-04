import { useQuery } from "@tanstack/react-query";
import { Alert, Card, QueryView } from "../../components/ui";
import { formatMoney } from "../../lib/format";
import type { Booking } from "../../types/api";
import { listTickets } from "../tickets/api";
import { QrImage } from "../tickets/QrImage";

export function SaleReceipt({ sale }: { sale: Booking }) {
  const tickets = useQuery({ queryKey: ["tickets", "booking", sale.id], queryFn: () => listTickets(1, sale.id) });

  return (
    <div className="space-y-4">
      <Alert tone="success">
        Sale {sale.reference} recorded — {formatMoney(sale.total_cents)} cash.
      </Alert>
      <QueryView query={tickets}>
        {(page) => (
          <div className="grid gap-4 sm:grid-cols-2">
            {page.items.map((t) => (
              <Card key={t.id}>
                <p className="font-mono text-sm text-slate-500">{t.number}</p>
                <p className="mb-2 font-medium">{t.ticket_type_name}</p>
                <QrImage ticketId={t.id} filename={t.number} />
                {t.code && <p className="mt-2 text-center font-mono text-sm tracking-wider">{t.code}</p>}
              </Card>
            ))}
          </div>
        )}
      </QueryView>
    </div>
  );
}
