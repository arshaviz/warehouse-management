import { useState } from "react";
import { useTransactions } from "@/hooks/useTransactions";
import { useWarehouses } from "@/hooks/useWarehouses";
import { Button, Card, Select, Skeleton, TxBadge } from "@/components/ui";
import { formatDateTime } from "@/lib/utils";

const TYPES = ["", "RECEIVE", "ISSUE", "TRANSFER_IN", "TRANSFER_OUT", "ADJUST"];

export default function ActivityPage() {
  const [type, setType] = useState("");
  const [warehouseId, setWarehouseId] = useState("");
  const [page, setPage] = useState(1);
  const limit = 15;
  const warehouses = useWarehouses();
  const { data, isLoading } = useTransactions({ type, warehouse_id: warehouseId, page, limit });
  const totalPages = data ? Math.max(1, Math.ceil(data.meta.total / limit)) : 1;

  return (
    <div className="space-y-4">
      <div>
        <h2 className="text-xl font-semibold text-zinc-900">Activity</h2>
        <p className="text-sm text-zinc-500">Global stock transaction audit trail</p>
      </div>

      <div className="flex flex-wrap gap-3">
        <Select
          className="w-56"
          value={type}
          onChange={(e) => {
            setType(e.target.value);
            setPage(1);
          }}
        >
          {TYPES.map((t) => (
            <option key={t} value={t}>
              {t || "All types"}
            </option>
          ))}
        </Select>
        <Select
          className="w-56"
          value={warehouseId}
          onChange={(e) => {
            setWarehouseId(e.target.value);
            setPage(1);
          }}
        >
          <option value="">All branches</option>
          {warehouses.data?.map((w) => (
            <option key={w.id} value={w.id}>
              {w.name}
            </option>
          ))}
        </Select>
      </div>

      <Card>
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-zinc-200 text-left text-xs uppercase tracking-wide text-zinc-500">
              <th className="px-5 py-3 font-medium">Time</th>
              <th className="px-5 py-3 font-medium">Type</th>
              <th className="px-5 py-3 font-medium">Item</th>
              <th className="px-5 py-3 font-medium">SKU</th>
              <th className="px-5 py-3 font-medium">Branch</th>
              <th className="px-5 py-3 font-medium">Location</th>
              <th className="px-5 py-3 text-right font-medium">Qty</th>
              <th className="px-5 py-3 font-medium">User</th>
            </tr>
          </thead>
          <tbody>
            {isLoading ? (
              <tr>
                <td colSpan={8} className="p-4">
                  <Skeleton className="h-40" />
                </td>
              </tr>
            ) : (
              data?.transactions.map((t) => (
                <tr key={t.id} className="border-b border-zinc-50 last:border-0 hover:bg-zinc-50">
                  <td className="tnum px-5 py-3 font-mono text-xs text-zinc-500">{formatDateTime(t.created_at)}</td>
                  <td className="px-5 py-3">
                    <TxBadge type={t.type} />
                  </td>
                  <td className="px-5 py-3 text-zinc-800">{t.item_name}</td>
                  <td className="px-5 py-3 font-mono text-xs text-zinc-500">{t.sku}</td>
                  <td className="px-5 py-3 text-zinc-600">{t.warehouse_name || "—"}</td>
                  <td className="px-5 py-3 font-mono text-xs text-zinc-500">{t.location_code}</td>
                  <td className={`tnum px-5 py-3 text-right font-mono ${t.qty_change >= 0 ? "text-emerald-600" : "text-red-600"}`}>
                    {t.qty_change >= 0 ? "+" : ""}
                    {t.qty_change}
                  </td>
                  <td className="px-5 py-3 text-zinc-600">{t.user}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </Card>

      <div className="flex items-center justify-between text-sm text-zinc-500">
        <span className="tnum font-mono">
          Page {page} of {totalPages} · {data?.meta.total ?? 0} entries
        </span>
        <div className="flex gap-2">
          <Button variant="secondary" disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>
            Previous
          </Button>
          <Button variant="secondary" disabled={page >= totalPages} onClick={() => setPage((p) => p + 1)}>
            Next
          </Button>
        </div>
      </div>
    </div>
  );
}
