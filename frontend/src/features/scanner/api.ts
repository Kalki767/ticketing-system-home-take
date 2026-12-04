import { api } from "../../lib/api";
import type { CheckIn, Page, Validation } from "../../types/api";

export const validateTicket = (code: string) => api.post<Validation>("/api/tickets/validate/", { code });
export const listCheckIns = (page: number) => api.get<Page<CheckIn>>("/api/check-ins/", { page, page_size: 10 });
