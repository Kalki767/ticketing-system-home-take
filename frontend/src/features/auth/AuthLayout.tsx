import type { ReactNode } from "react";
import { Card } from "../../components/ui";

export function AuthLayout({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-10">
      <div className="w-full max-w-md">
        <p className="mb-6 text-center text-xl font-bold text-indigo-600">Ticketing</p>
        <Card>
          <h1 className="mb-4 text-xl font-semibold text-slate-900">{title}</h1>
          {children}
        </Card>
      </div>
    </div>
  );
}
