import { Navigate, Route, Routes } from "react-router-dom";
import { RequireRole } from "./auth/RequireRole";
import { Layout } from "./components/Layout";
import { AdminFinancePage } from "./features/admin/AdminFinancePage";
import { OrganizersPage } from "./features/admin/OrganizersPage";
import { PayoutsAdminPage } from "./features/admin/PayoutsAdminPage";
import { LoginPage } from "./features/auth/LoginPage";
import { RegisterPage } from "./features/auth/RegisterPage";
import { BookingDetailPage } from "./features/bookings/BookingDetailPage";
import { MyBookingsPage } from "./features/bookings/MyBookingsPage";
import { DashboardPage } from "./features/dashboard/DashboardPage";
import { EventDetailPage } from "./features/events/EventDetailPage";
import { EventListPage } from "./features/events/EventListPage";
import { EditEventPage, NewEventPage } from "./features/organizer/EventEditorPage";
import { FinancePage } from "./features/organizer/FinancePage";
import { OrganizerEventsPage } from "./features/organizer/OrganizerEventsPage";
import { PayoutsPage } from "./features/organizer/PayoutsPage";
import { StaffPage } from "./features/organizer/StaffPage";
import { PosPage } from "./features/pos/PosPage";
import { ScannerPage } from "./features/scanner/ScannerPage";
import { MyTicketsPage } from "./features/tickets/MyTicketsPage";

export function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/register" element={<RegisterPage />} />

      <Route element={<RequireRole />}>
        <Route element={<Layout />}>
          <Route path="/dashboard" element={<DashboardPage />} />
          <Route path="/events" element={<EventListPage />} />
          <Route path="/events/:id" element={<EventDetailPage />} />

          <Route element={<RequireRole roles={["attendee"]} />}>
            <Route path="/bookings" element={<MyBookingsPage />} />
            <Route path="/bookings/:id" element={<BookingDetailPage />} />
            <Route path="/tickets" element={<MyTicketsPage />} />
          </Route>

          <Route element={<RequireRole roles={["organizer"]} />}>
            <Route path="/organizer/events" element={<OrganizerEventsPage />} />
            <Route path="/organizer/events/new" element={<NewEventPage />} />
            <Route path="/organizer/events/:id" element={<EditEventPage />} />
            <Route path="/organizer/staff" element={<StaffPage />} />
            <Route path="/organizer/finance" element={<FinancePage />} />
            <Route path="/organizer/payouts" element={<PayoutsPage />} />
          </Route>

          <Route element={<RequireRole roles={["pos"]} />}>
            <Route path="/pos" element={<PosPage />} />
          </Route>

          <Route element={<RequireRole roles={["scanner"]} />}>
            <Route path="/scanner" element={<ScannerPage />} />
          </Route>

          <Route element={<RequireRole roles={["admin"]} />}>
            <Route path="/admin/organizers" element={<OrganizersPage />} />
            <Route path="/admin/payouts" element={<PayoutsAdminPage />} />
            <Route path="/admin/finance" element={<AdminFinancePage />} />
          </Route>
        </Route>
      </Route>

      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  );
}
