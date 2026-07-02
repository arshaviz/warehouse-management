import { useState } from "react";
import { Pencil, Plus, Trash2 } from "lucide-react";
import {
  useCreateWarehouse,
  useDeleteWarehouse,
  useUpdateWarehouse,
  useWarehouses,
} from "@/hooks/useWarehouses";
import { Button, Card, Field, Input, Skeleton } from "@/components/ui";
import { Modal } from "@/components/Modal";
import { CityInput } from "@/components/CityInput";
import type { Warehouse } from "@/types";
import type { WarehouseInput } from "@/services/warehouses";

const emptyForm: WarehouseInput = { code: "", name: "", city: "" };

export default function BranchesPage() {
  const warehouses = useWarehouses();
  const create = useCreateWarehouse();
  const update = useUpdateWarehouse();
  const del = useDeleteWarehouse();

  const [editing, setEditing] = useState<Warehouse | null>(null);
  const [open, setOpen] = useState(false);
  const [form, setForm] = useState<WarehouseInput>(emptyForm);

  function openCreate() {
    setEditing(null);
    setForm(emptyForm);
    setOpen(true);
  }
  function openEdit(w: Warehouse) {
    setEditing(w);
    setForm({ code: w.code, name: w.name, city: w.city });
    setOpen(true);
  }
  function submit(e: React.FormEvent) {
    e.preventDefault();
    const done = { onSuccess: () => setOpen(false) };
    if (editing) update.mutate([editing.id, form], done);
    else create.mutate([form], done);
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-xl font-semibold text-zinc-900">Branches</h2>
          <p className="text-sm text-zinc-500">Gudang / cabang. Lokasi rak dimiliki oleh sebuah branch.</p>
        </div>
        <Button onClick={openCreate}>
          <Plus size={16} /> Add Branch
        </Button>
      </div>

      <Card>
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-zinc-200 text-left text-xs uppercase tracking-wide text-zinc-500">
              <th className="px-5 py-3 font-medium">City</th>
              <th className="px-5 py-3 font-medium">Code</th>
              <th className="px-5 py-3 font-medium">Name</th>
              <th className="px-5 py-3 text-right font-medium">Actions</th>
            </tr>
          </thead>
          <tbody>
            {warehouses.isLoading ? (
              <tr>
                <td colSpan={4} className="p-4">
                  <Skeleton className="h-24" />
                </td>
              </tr>
            ) : (
              warehouses.data?.map((w) => (
                <tr key={w.id} className="group border-b border-zinc-50 last:border-0 hover:bg-zinc-50">
                  <td className="px-5 py-3 text-zinc-700">{w.city || "—"}</td>
                  <td className="px-5 py-3 font-mono text-zinc-700">{w.code}</td>
                  <td className="px-5 py-3 text-zinc-800">{w.name}</td>
                  <td className="px-5 py-3">
                    <div className="flex justify-end gap-1 opacity-0 transition-opacity group-hover:opacity-100">
                      <button onClick={() => openEdit(w)} className="rounded p-1.5 text-zinc-400 hover:bg-zinc-200 hover:text-zinc-700">
                        <Pencil size={16} />
                      </button>
                      <button
                        onClick={() => {
                          if (confirm(`Delete branch ${w.name}?`)) del.mutate([w.id]);
                        }}
                        className="rounded p-1.5 text-zinc-400 hover:bg-red-100 hover:text-red-600"
                      >
                        <Trash2 size={16} />
                      </button>
                    </div>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </Card>

      <Modal open={open} onClose={() => setOpen(false)} title={editing ? "Edit Branch" : "Add Branch"}>
        <form onSubmit={submit} className="space-y-4">
          <Field label="City">
            <CityInput value={form.city} onChange={(city) => setForm({ ...form, city })} />
          </Field>
          <Field label="Code">
            <Input value={form.code} onChange={(e) => setForm({ ...form, code: e.target.value })} placeholder="BDG-01" />
          </Field>
          <Field label="Name">
            <Input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="Gudang Bandung Kota" />
          </Field>
          <div className="flex justify-end gap-2 pt-1">
            <Button type="button" variant="secondary" onClick={() => setOpen(false)}>
              Cancel
            </Button>
            <Button type="submit" loading={create.isPending || update.isPending}>
              Save
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
