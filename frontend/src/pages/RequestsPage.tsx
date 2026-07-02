import { useState } from "react";
import { Check, Plus, X } from "lucide-react";
import { useCreateRequest, useApproveRequest, useRejectRequest, useRequests } from "@/hooks/useRequests";
import { useLocations } from "@/hooks/useLocations";
import { useAuth } from "@/context/AuthContext";
import { Badge, Button, Card, Field, Input, Select, Skeleton } from "@/components/ui";
import { ItemPicker } from "@/components/ItemPicker";
import { Modal } from "@/components/Modal";
import { formatDateTime } from "@/lib/utils";
import type { Location, RequestInput, RequestStatus, RequestType } from "@/types";

const STATUSES = ["", "PENDING", "APPROVED", "REJECTED"];
const statusTone: Record<RequestStatus, "amber" | "emerald" | "red"> = {
  PENDING: "amber",
  APPROVED: "emerald",
  REJECTED: "red",
};
const typeLabel: Record<RequestType, string> = {
  INBOUND: "Restock",
  OUTBOUND: "Barang Keluar",
  NEW_ITEM: "Barang Baru",
};

export default function RequestsPage() {
  const { isAdmin } = useAuth();
  const [status, setStatus] = useState("");
  const [open, setOpen] = useState(false);
  const { data, isLoading } = useRequests(status);
  const approve = useApproveRequest();
  const reject = useRejectRequest();

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-xl font-semibold text-zinc-900">Requests</h2>
          <p className="text-sm text-zinc-500">Pengajuan restock, barang keluar, & barang baru</p>
        </div>
        <Button onClick={() => setOpen(true)}>
          <Plus size={16} /> New Request
        </Button>
      </div>

      <Select className="w-48" value={status} onChange={(e) => setStatus(e.target.value)}>
        {STATUSES.map((s) => (
          <option key={s} value={s}>
            {s || "All statuses"}
          </option>
        ))}
      </Select>

      <Card>
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-zinc-200 text-left text-xs uppercase tracking-wide text-zinc-500">
              <th className="px-5 py-3 font-medium">Type</th>
              <th className="px-5 py-3 font-medium">Item</th>
              <th className="px-5 py-3 text-right font-medium">Qty</th>
              <th className="px-5 py-3 font-medium">Requested by</th>
              <th className="px-5 py-3 font-medium">Status</th>
              <th className="px-5 py-3 font-medium">Date</th>
              {isAdmin && <th className="px-5 py-3 text-right font-medium">Actions</th>}
            </tr>
          </thead>
          <tbody>
            {isLoading ? (
              <tr>
                <td colSpan={7} className="p-4">
                  <Skeleton className="h-32" />
                </td>
              </tr>
            ) : data && data.requests.length > 0 ? (
              data.requests.map((r) => (
                <tr key={r.id} className="border-b border-zinc-50 last:border-0 hover:bg-zinc-50">
                  <td className="px-5 py-3">
                    <Badge tone={r.type === "OUTBOUND" ? "red" : r.type === "NEW_ITEM" ? "indigo" : "emerald"}>
                      {typeLabel[r.type]}
                    </Badge>
                  </td>
                  <td className="px-5 py-3 text-zinc-800">
                    {r.item_name || r.sku}
                    {r.location_code && (
                      <span className="ml-1 font-mono text-xs text-zinc-400">
                        @ {r.warehouse_code ? `${r.warehouse_code} · ` : ""}
                        {r.location_code}
                      </span>
                    )}
                  </td>
                  <td className="tnum px-5 py-3 text-right font-mono text-zinc-700">{r.qty || "—"}</td>
                  <td className="px-5 py-3 text-zinc-600">{r.requested_by}</td>
                  <td className="px-5 py-3">
                    <Badge tone={statusTone[r.status]}>{r.status}</Badge>
                  </td>
                  <td className="px-5 py-3 text-xs text-zinc-400">{formatDateTime(r.created_at)}</td>
                  {isAdmin && (
                    <td className="px-5 py-3">
                      {r.status === "PENDING" ? (
                        <div className="flex justify-end gap-1">
                          <button
                            onClick={() => approve.mutate(r.id)}
                            className="rounded p-1.5 text-emerald-600 hover:bg-emerald-50"
                            title="Approve"
                          >
                            <Check size={16} />
                          </button>
                          <button
                            onClick={() => reject.mutate(r.id)}
                            className="rounded p-1.5 text-red-600 hover:bg-red-50"
                            title="Reject"
                          >
                            <X size={16} />
                          </button>
                        </div>
                      ) : (
                        <p className="text-right text-xs text-zinc-400">by {r.reviewed_by}</p>
                      )}
                    </td>
                  )}
                </tr>
              ))
            ) : (
              <tr>
                <td colSpan={7} className="px-5 py-10 text-center text-sm text-zinc-500">
                  No requests yet.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </Card>

      <RequestModal open={open} onClose={() => setOpen(false)} />
    </div>
  );
}

function RequestModal({ open, onClose }: { open: boolean; onClose: () => void }) {
  const create = useCreateRequest();
  const locations = useLocations();
  const [form, setForm] = useState<RequestInput>({ type: "INBOUND", qty: 0 });

  function set<K extends keyof RequestInput>(k: K, v: RequestInput[K]) {
    setForm((f) => ({ ...f, [k]: v }));
  }
  function submit(e: React.FormEvent) {
    e.preventDefault();
    create.mutate(form, { onSuccess: onClose });
  }

  const isStockReq = form.type === "INBOUND" || form.type === "OUTBOUND";

  return (
    <Modal open={open} onClose={onClose} title="New Request">
      <form onSubmit={submit} className="space-y-4">
        <Field label="Type">
          <Select value={form.type} onChange={(e) => set("type", e.target.value as RequestType)}>
            <option value="INBOUND">Restock (barang masuk)</option>
            <option value="OUTBOUND">Barang keluar</option>
            <option value="NEW_ITEM">Barang baru</option>
          </Select>
        </Field>

        {isStockReq ? (
          <>
            <Field label="Item">
              <ItemPicker value={form.item_id} onChange={(id) => set("item_id", id)} />
            </Field>
            <Field label="Location (branch)">
              <Select value={form.location_id ?? ""} onChange={(e) => set("location_id", e.target.value)} required>
                <option value="">Select location</option>
                {Object.entries(
                  (locations.data ?? []).reduce<Record<string, Location[]>>((acc, l) => {
                    const b = l.warehouse_name || "Unassigned";
                    (acc[b] ??= []).push(l);
                    return acc;
                  }, {})
                ).map(([branch, locs]) => (
                  <optgroup key={branch} label={branch}>
                    {locs.map((l) => (
                      <option key={l.id} value={l.id}>
                        {l.code} — {l.zone}
                      </option>
                    ))}
                  </optgroup>
                ))}
              </Select>
            </Field>
            <Field label="Quantity">
              <Input type="number" min={1} value={form.qty ?? 0} onChange={(e) => set("qty", Number(e.target.value))} />
            </Field>
          </>
        ) : (
          <>
            <Field label="SKU">
              <Input value={form.sku ?? ""} onChange={(e) => set("sku", e.target.value)} placeholder="SKU-XXX-0001" />
            </Field>
            <Field label="Item name">
              <Input value={form.item_name ?? ""} onChange={(e) => set("item_name", e.target.value)} />
            </Field>
            <Field label="Category">
              <Input value={form.category ?? ""} onChange={(e) => set("category", e.target.value)} />
            </Field>
            <Field label="Unit">
              <Input value={form.unit ?? ""} onChange={(e) => set("unit", e.target.value)} />
            </Field>
          </>
        )}

        <Field label="Note (optional)">
          <Input value={form.note ?? ""} onChange={(e) => set("note", e.target.value)} />
        </Field>

        <div className="flex justify-end gap-2 pt-1">
          <Button type="button" variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" loading={create.isPending}>
            Submit
          </Button>
        </div>
      </form>
    </Modal>
  );
}
