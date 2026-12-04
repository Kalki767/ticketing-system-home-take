import { NavLink, Outlet } from "react-router-dom";
import { useAuth } from "../auth/AuthProvider";
import type { Role } from "../types/api";

interface NavItem {
  to: string;
  label: string;
}

const navByRole: Record<Role, NavItem[]> = {
  attendee: [
    { to: "/dashboard", label: "Dashboard" },
    { to: "/events", label: "Events" },
    { to: "/bookings", label: "My bookings" },
    { to: "/tickets", label: "My tickets" },
  ],
  organizer: [
    { to: "/dashboard", label: "Dashboard" },
    { to: "/events", label: "Browse" },
    { to: "/organizer/events", label: "My events" },
    { to: "/organizer/staff", label: "Staff" },
    { to: "/organizer/finance", label: "Finance" },
    { to: "/organizer/payouts", label: "Payouts" },
  ],
  pos: [
    { to: "/dashboard", label: "Dashboard" },
    { to: "/pos", label: "Sell tickets" },
  ],
  scanner: [
    { to: "/dashboard", label: "Dashboard" },
    { to: "/scanner", label: "Scan tickets" },
  ],
  admin: [
    { to: "/dashboard", label: "Dashboard" },
    { to: "/admin/organizers", label: "Organizers" },
    { to: "/admin/payouts", label: "Payouts" },
    { to: "/admin/finance", label: "Finance" },
  ],
};

const linkStyle = ({ isActive }: { isActive: boolean }) =>
  `rounded-md px-3 py-2 text-sm font-medium ${isActive ? "bg-indigo-50 text-indigo-700" : "text-slate-600 hover:text-slate-900"}`;

export function Layout() {
  const { user, signOut } = useAuth();
  if (!user) return null;

  return (
    <div className="min-h-screen bg-slate-50">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3">
          <div className="flex flex-wrap items-center gap-1">
            <span className="mr-4 text-lg font-bold text-indigo-600">Ticketing</span>
            <nav className="flex flex-wrap gap-1">
              {navByRole[user.role].map((item) => (
                <NavLink key={item.to} to={item.to} className={linkStyle}>
                  {item.label}
                </NavLink>
              ))}
            </nav>
          </div>
          <div className="flex items-center gap-3 text-sm text-slate-600">
            <span>
              {user.full_name} <span className="text-slate-400">({user.role})</span>
            </span>
            <button onClick={signOut} className="font-medium text-indigo-600 hover:text-indigo-800">
              Sign out
            </button>
          </div>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-8">
        <Outlet />
      </main>
    </div>
  );
}
