const money = new Intl.NumberFormat("en-US", { style: "currency", currency: "ETB" });

export const formatMoney = (cents: number): string => money.format(cents / 100);

export function toCents(input: string): number | null {
  const value = Number(input);
  return input.trim() !== "" && Number.isFinite(value) && value >= 0 ? Math.round(value * 100) : null;
}

export const formatDateTime = (iso: string): string =>
  new Date(iso).toLocaleString("en-GB", { dateStyle: "medium", timeStyle: "short" });

export const formatDate = (iso: string): string => new Date(iso).toLocaleDateString("en-GB", { dateStyle: "medium" });

export const toInputDateTime = (iso: string): string => {
  const d = new Date(iso);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
};

export const fromInputDateTime = (value: string): string => new Date(value).toISOString();
