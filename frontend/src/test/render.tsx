import { render } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { App } from "../App";
import { AuthProvider } from "../auth/AuthProvider";
import { tokenStore } from "../lib/api";
import type { Role, User } from "../types/api";

export function userFor(role: Role): User {
  return { id: `${role}-id`, email: `${role}@example.com`, full_name: `Test ${role}`, role, status: "active" };
}

export function renderApp(path: string, role?: Role) {
  if (role) tokenStore.set("test-token");

  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <AuthProvider>
          <App />
        </AuthProvider>
      </MemoryRouter>
    </QueryClientProvider>,
  );
}
