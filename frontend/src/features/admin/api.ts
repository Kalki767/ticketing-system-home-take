import { api } from "../../lib/api";
import type { Organizer, OrganizerBalance, Page, Payout, PayoutStatus, Settings, UserStatus } from "../../types/api";

export const listOrganizers = (status: UserStatus | "", page: number) =>
  api.get<Page<Organizer>>("/api/admin/organizers/", { status, page, page_size: 10 });
export const approveOrganizer = (id: string) => api.post<void>(`/api/admin/organizers/${id}/approve/`);
export const rejectOrganizer = (id: string) => api.post<void>(`/api/admin/organizers/${id}/reject/`);

export const listPayouts = (status: PayoutStatus | "", page: number) =>
  api.get<Page<Payout>>("/api/admin/payouts/", { status, page, page_size: 10 });
export const reviewPayout = (id: string, action: "approve" | "reject", notes: string) =>
  api.post<Payout>(`/api/admin/payouts/${id}/${action}/`, { notes });

export const listBalances = (page: number) =>
  api.get<Page<OrganizerBalance>>("/api/admin/balances/", { page, page_size: 10 });
export const getSettings = () => api.get<Settings>("/api/admin/settings/");
export const updateSettings = (feeBasisPoints: number) =>
  api.put<Settings>("/api/admin/settings/", { fee_basis_points: feeBasisPoints });
