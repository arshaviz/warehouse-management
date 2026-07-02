import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { ArrowLeft, Pencil, Plus } from "lucide-react";
import { useItem } from "@/hooks/useItems";
import { useAdjustStock, useIssueStock, useItemTransactions, useReceiveStock, useStock, useTransferStock } from "@/hooks/useStock";
import { useLocations } from "@/hooks/useLocations";
import { useAuth } from "@/context/AuthContext";
import { Button, Card, Field, Input, Select, Skeleton, StockStatus, TxBadge } from "@/components/ui";
import { Modal } from "@/components/Modal";
import { formatDateTime } from "@/lib/utils";

type Mode = "receive" | "transfer" | "issue" | "adjust";

export default function ItemDetailPage() {
  const { id = "" } = useParams();
  const { isAdmin } = useAuth();
  const item = useItem(id);
  const stock = useStock(id);
  const tx = useItemTransactions(id);
  const [mode, setMode] = useState<Mode | null>(null);

  if (item.isLoading) return <Skeleton className="h-64" />;
  if (!item.data) return <p className="text-zinc-500">Item not found.</p>;

  const it = item.data;

  return (
    <div className="space-y-5">
      <Link to="/items" className="flex items-center gap-1 text-sm text-zinc-500 hover:text-zinc-800">
        <ArrowLeft size={16} /> Items
      </Link>

      {/* header */}
      <Card className="flex items-start justify-between p-6">
        <div className="space-y-1">
          <div className="flex items-center gap-3">
            <h2 className="text-xl font-semibold text-zinc-900">{it.name}</h2>
            <StockStatus qty={it.total_qty} min={it.min_stock} />
          </div>
          <p className="font-mono text-sm text-zinc-500">{it.sku}</p>
          <p className="text-sm text-zinc-500">
            {it.category} · {it.unit} · min {it.min_stock}
          </p>
        </div>
        <div className="flex items-center gap-4">
          <div className="text-right">
            <p className="text-xs uppercase tracking-wide text-zinc-500">Total Qty</p>
            <p className={`tnum font-mono text-2xl font-semibold ${it.total_qty <= it.min_stock ? "text-amber-600" : "text-zinc-900"}`}>
              {it.total_qty}
            </p>
          </div>
          {isAdmin && (
            <Link to={`/items/${id}/edit`}>
              <Button variant="secondary">
                <Pencil size={16} /> Edit
              </Button>
            </Link>
          )}
        </div>
      </Card>

      {/* stock by location */}
      <Card>
        <div className="flex items-center justify-between border-b border-zinc-100 px-5 py-3.5">
          <h3 className="font-medium text-zinc-900">Stock by Location</h3>
          <div className="flex gap-2">
            <Button variant="secondary" onClick={() => setMode("issue")}>
              Issue
            </Button>
            <Button variant="secondary" onClick={() => setMode("transfer")}>
              Transfer
            </Button>
            <Button onClick={() => setMode("receive")}>
              <Plus size={16} /> Receive
            </Button>
          </div>
        </div>
        {/* qty per branch summary */}
        {stock.data && stock.data.length > 0 && (
          <div className="flex flex-wrap gap-2 px-5 py-3">
            {Object.entries(
              stock.data.reduce<Record<string, number>>((acc, s) => {
                const b = s.warehouse_name || "Unassigned";
                acc[b] = (acc[b] ?? 0) + s.qty;
                return acc;
              }, {})
            ).map(([branch, qty]) => (
              <span key={branch} className="inline-flex items-center gap-2 rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-1.5 text-sm">
                <span className="text-zinc-600">{branch}</span>
                <span className="tnum font-mono font-semibold text-zinc-900">{qty}</span>
              </span>
            ))}
          </div>
        )}
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-zinc-200 text-left text-xs uppercase tracking-wide text-zinc-500">
              <th className="px-5 py-3 font-medium">Branch</th>
              <th className="px-5 py-3 font-medium">Location</th>
              <th className="px-5 py-3 font-medium">Zone</th>
              <th className="px-5 py-3 text-right font-medium">Qty</th>
            </tr>
          </thead>
          <tbody>
            {stock.data && stock.data.length > 0 ? (
              stock.data.map((s) => (
                <tr key={s.location_id} className="border-b border-zinc-50 last:border-0">
                  <td className="px-5 py-3 text-zinc-700">{s.warehouse_name || "—"}</td>
                  <td className="px-5 py-3 font-mono text-zinc-700">{s.location_code}</td>
                  <td className="px-5 py-3 text-zinc-600">{s.zone}</td>
                  <td className="tnum px-5 py-3 text-right font-mono text-zinc-800">{s.qty}</td>
                </tr>
              ))
            ) : (
              <tr>
                <td colSpan={4} className="px-5 py-8 text-center text-sm text-zinc-500">
                  No stock yet. Use Receive to add.
                </td>
              </tr>
            )}
          </tbody>
        </table>
        {isAdmin && (
          <div className="border-t border-zinc-100 px-5 py-3">
            <Button variant="ghost" onClick={() => setMode("adjust")}>
              Adjust / stock opname
            </Button>
          </div>
        )}
      </Card>

      {/* transaction timeline */}
      <Card>
        <div className="border-b border-zinc-100 px-5 py-3.5">
          <h3 className="font-medium text-zinc-900">Transaction Timeline</h3>
        </div>
        <div className="divide-y divide-zinc-50">
          {tx.data && tx.data.length > 0 ? (
            tx.data.map((t) => (
              <div key={t.id} className="flex items-center gap-4 px-5 py-3 text-sm">
                <TxBadge type={t.type} />
                <span className={`tnum w-16 font-mono ${t.qty_change >= 0 ? "text-emerald-600" : "text-red-600"}`}>
                  {t.qty_change >= 0 ? "+" : ""}
                  {t.qty_change}
                </span>
                <span className="flex-1 font-mono text-xs text-zinc-500">{t.location_code}</span>
                <span className="hidden text-zinc-500 sm:block">{t.user}</span>
                <span className="w-36 text-right text-xs text-zinc-400">{formatDateTime(t.created_at)}</span>
              </div>
            ))
          ) : (
            <p className="px-5 py-8 text-center text-sm text-zinc-500">No transactions yet.</p>
          )}
        </div>
      </Card>

      {mode && <StockActionModal mode={mode} itemId={id} onClose={() => setMode(null)} />}
    </div>
  );
}

function StockActionModal({ mode, itemId, onClose }: { mode: Mode; itemId: string; onClose: () => void }) {
  const locations = useLocations();
  const stock = useStock(itemId);
  const receive = useReceiveStock();
  const transfer = useTransferStock();
  const adjust = useAdjustStock();
  const issue = useIssueStock();

  const [locationId, setLocationId] = useState("");
  const [toLocationId, setToLocationId] = useState("");
  const [qty, setQty] = useState(0);

  const busy = receive.isPending || transfer.isPending || adjust.isPending || issue.isPending;
  const titles: Record<Mode, string> = {
    receive: "Receive Stock",
    transfer: "Transfer Stock",
    issue: "Issue Stock (Barang Keluar)",
    adjust: "Adjust Stock",
  };

  function submit(e: React.FormEvent) {
    e.preventDefault();
    const done = { onSuccess: onClose };
    if (mode === "receive") receive.mutate({ item_id: itemId, location_id: locationId, qty }, done);
    else if (mode === "transfer")
      transfer.mutate({ item_id: itemId, from_location_id: locationId, to_location_id: toLocationId, qty }, done);
    else if (mode === "issue") issue.mutate({ item_id: itemId, location_id: locationId, qty }, done);
    else adjust.mutate({ item_id: itemId, location_id: locationId, new_qty: qty }, done);
  }

  // Transfer/issue sources are locations that already hold stock.
  const sources = stock.data ?? [];
  const fromStock = mode === "transfer" || mode === "issue";

  return (
    <Modal open onClose={onClose} title={titles[mode]}>
      <form onSubmit={submit} className="space-y-4">
        <Field label={fromStock ? "From location" : "Location"}>
          <Select value={locationId} onChange={(e) => setLocationId(e.target.value)} required>
            <option value="">Select location</option>
            {(fromStock ? sources.map((s) => ({ id: s.location_id, code: s.location_code })) : locations.data ?? []).map(
              (l) => (
                <option key={l.id} value={l.id}>
                  {l.code}
                </option>
              )
            )}
          </Select>
        </Field>

        {mode === "transfer" && (
          <Field label="To location">
            <Select value={toLocationId} onChange={(e) => setToLocationId(e.target.value)} required>
              <option value="">Select destination</option>
              {(locations.data ?? [])
                .filter((l) => l.id !== locationId)
                .map((l) => (
                  <option key={l.id} value={l.id}>
                    {l.code}
                  </option>
                ))}
            </Select>
          </Field>
        )}

        <Field label={mode === "adjust" ? "New quantity" : "Quantity"}>
          <Input type="number" value={qty} onChange={(e) => setQty(Number(e.target.value))} min={mode === "adjust" ? 0 : 1} />
        </Field>

        <div className="flex justify-end gap-2 pt-1">
          <Button type="button" variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" loading={busy}>
            Confirm
          </Button>
        </div>
      </form>
    </Modal>
  );
}
