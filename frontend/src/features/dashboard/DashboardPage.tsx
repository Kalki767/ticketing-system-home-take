import { useQuery } from "@tanstack/react-query";
import { useAuth } from "../../auth/AuthProvider";
import { PageHeader, QueryView, Stat } from "../../components/ui";
import { api } from "../../lib/api";
import { formatMoney } from "../../lib/format";
import type { Balance, Dashboard, PayoutCounts } from "../../types/api";

function FinanceStats({ finance, payouts }: { finance: Balance; payouts: PayoutCounts }) {
  return (
    <>
      <Stat label="Gross sales" value={formatMoney(finance.gross_cents)} />
      <Stat label="Platform fees" value={formatMoney(finance.platform_fee_cents)} />
      <Stat label="Net earnings" value={formatMoney(finance.net_cents)} />
      <Stat label="Available balance" value={formatMoney(finance.available_cents)} />
      <Stat label="Pending payouts" value={payouts.pending} />
    </>
  );
}

function Stats({ data }: { data: Dashboard }) {
  if (data.organizer) {
    const o = data.organizer;
    return (
      <>
        <Stat label="Events" value={o.total_events} />
        <Stat label="Tickets sold" value={o.tickets_sold} />
        <FinanceStats finance={o.finance} payouts={o.payouts} />
      </>
    );
  }
  if (data.admin) {
    const a = data.admin;
    return (
      <>
        <Stat label="Organizers" value={a.total_organizers} />
        <Stat label="Events" value={a.total_events} />
        <Stat label="Tickets sold" value={a.tickets_sold} />
        <FinanceStats finance={a.finance} payouts={a.payouts} />
      </>
    );
  }
  if (data.attendee) {
    return (
      <>
        <Stat label="Bookings" value={data.attendee.bookings} />
        <Stat label="Tickets" value={data.attendee.tickets} />
      </>
    );
  }
  if (data.pos) {
    return (
      <>
        <Stat label="Sales" value={data.pos.sales} />
        <Stat label="Tickets sold" value={data.pos.tickets_sold} />
        <Stat label="Cash collected" value={formatMoney(data.pos.cash_cents)} />
      </>
    );
  }
  if (data.scanner) {
    return (
      <>
        <Stat label="Assigned events" value={data.scanner.assigned_events} />
        <Stat label="Tickets checked in" value={data.scanner.check_ins} />
      </>
    );
  }
  return null;
}

export function DashboardPage() {
  const { user } = useAuth();
  const query = useQuery({ queryKey: ["dashboard"], queryFn: () => api.get<Dashboard>("/api/dashboard/") });

  return (
    <>
      <PageHeader title={`Welcome, ${user?.full_name ?? ""}`} />
      <QueryView query={query}>
        {(data) => (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <Stats data={data} />
          </div>
        )}
      </QueryView>
    </>
  );
}
