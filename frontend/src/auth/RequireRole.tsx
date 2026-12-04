import { Navigate, Outlet } from "react-router-dom";
import { Spinner } from "../components/ui";
import type { Role } from "../types/api";
import { useAuth } from "./AuthProvider";

export function RequireRole({ roles }: { roles?: Role[] }) {
  const { user, loading } = useAuth();
  if (loading) {
    return (
      <div className="flex justify-center py-20 text-indigo-600">
        <Spinner />
      </div>
    );
  }
  if (!user) return <Navigate to="/login" replace />;
  if (roles && !roles.includes(user.role)) return <Navigate to="/dashboard" replace />;
  return <Outlet />;
}
