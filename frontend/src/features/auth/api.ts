import { api } from "../../lib/api";
import type { Organizer, Session } from "../../types/api";

export interface RegisterInput {
  email: string;
  password: string;
  full_name: string;
}

export interface RegisterOrganizerInput extends RegisterInput {
  organization_name: string;
  phone: string;
}

export const login = (input: { email: string; password: string }) => api.post<Session>("/api/auth/login/", input);
export const register = (input: RegisterInput) => api.post<Session>("/api/auth/register/", input);
export const registerOrganizer = (input: RegisterOrganizerInput) =>
  api.post<Organizer>("/api/auth/register-organizer/", input);
