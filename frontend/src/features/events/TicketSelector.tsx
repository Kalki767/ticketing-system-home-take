import { formatMoney } from "../../lib/format";
import type { TicketType } from "../../types/api";
import { maxSelectable, saleLabel, saleState } from "./saleState";

export type Quantities = Record<string, number>;

interface Props {
  types: TicketType[];
  quantities: Quantities;
  onChange: (next: Quantities) => void;
}

export function totalCents(types: TicketType[], quantities: Quantities): number {
  return types.reduce((sum, t) => sum + t.price_cents * (quantities[t.id] ?? 0), 0);
}

export function selectedItems(quantities: Quantities) {
  return Object.entries(quantities)
    .filter(([, quantity]) => quantity > 0)
    .map(([ticket_type_id, quantity]) => ({ ticket_type_id, quantity }));
}

export function TicketSelector({ types, quantities, onChange }: Props) {
  const set = (id: string, value: number) => onChange({ ...quantities, [id]: value });

  return (
    <ul className="divide-y divide-slate-200">
      {types.map((type) => {
        const state = saleState(type);
        const max = maxSelectable(type);
        const quantity = quantities[type.id] ?? 0;
        return (
          <li key={type.id} className="flex items-center justify-between gap-4 py-3">
            <div>
              <p className="font-medium text-slate-900">{type.name}</p>
              <p className="text-sm text-slate-600">
                {formatMoney(type.price_cents)}
                {state === "on_sale" && <span className="ml-2 text-slate-400">{type.available_quantity} left</span>}
              </p>
            </div>
            {state === "on_sale" ? (
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  aria-label={`Decrease ${type.name}`}
                  disabled={quantity <= 0}
                  onClick={() => set(type.id, quantity - 1)}
                  className="h-8 w-8 rounded-md border border-slate-300 disabled:opacity-40"
                >
                  −
                </button>
                <span aria-label={`${type.name} quantity`} className="w-6 text-center">
                  {quantity}
                </span>
                <button
                  type="button"
                  aria-label={`Increase ${type.name}`}
                  disabled={quantity >= max}
                  onClick={() => set(type.id, quantity + 1)}
                  className="h-8 w-8 rounded-md border border-slate-300 disabled:opacity-40"
                >
                  +
                </button>
              </div>
            ) : (
              <span className="text-sm font-medium text-slate-500">{saleLabel[state]}</span>
            )}
          </li>
        );
      })}
    </ul>
  );
}
