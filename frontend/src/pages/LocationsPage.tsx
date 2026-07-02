import { useState } from "react";
import { Pencil, Plus, Trash2 } from "lucide-react";
import { useCreateLocation, useDeleteLocation, useLocations, useUpdateLocation } from "@/hooks/useLocations";
import { useWarehouses } from "@/hooks/useWarehouses";
import { Badge, Button, Card, Field, Input, Select, Skeleton } from "@/components/ui";
import { Modal } from "@/components/Modal";
import type { Location, LocationInput, Warehouse } from "@/types";

const TYPES = ["Storage", "Receiving", "Picking"];
const emptyForm: LocationInput = { code: "", zone: "", type: "Storage", warehouse_id: "" };

export default function LocationsPage() {
  const locations = useLocations();
  const warehouses = useWarehouses();
  const create = useCreateLocation();
  const update = useUpdateLocation();
  const del = useDeleteLocation();

  const [editing, setEditing] = useState<Location | null>(null);
  const [open, setOpen] = useState(false);
  const [form, setForm] = useState<LocationInput>(emptyForm);

  function openCreate() {
    setEditing(null);
    setForm(emptyForm);
    setOpen(true);
  }
  function openEdit(l: Location) {
    setEditing(l);
    setForm({ code: l.code, zone: l.zone, type: l.type, warehouse_id: l.warehouse_id ?? "" });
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
        <h2 className="text-xl font-semibold text-zinc-900">Locations</h2>
        <Button onClick={openCreate}>
          <Plus size={16} /> Add Location
        </Button>
      </div>

      <Card>
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-zinc-200 text-left text-xs uppercase tracking-wide text-zinc-500">
              <th className="px-5 py-3 font-medium">Branch</th>
              <th className="px-5 py-3 font-medium">Code</th>
              <th className="px-5 py-3 font-medium">Zone</th>
              <th className="px-5 py-3 font-medium">Type</th>
              <th className="px-5 py-3 text-right font-medium">Actions</th>
            </tr>
          </thead>
          <tbody>
            {locations.isLoading ? (
              <tr>
                <td colSpan={5} className="p-4">
                  <Skeleton className="h-24" />
                </td>
              </tr>
            ) : (
              locations.data?.map((l) => (
                <tr key={l.id} className="group border-b border-zinc-50 last:border-0 hover:bg-zinc-50">
                  <td className="px-5 py-3 text-zinc-700">{l.warehouse_name || "—"}</td>
                  <td className="px-5 py-3 font-mono text-zinc-700">{l.code}</td>
                  <td className="px-5 py-3 text-zinc-600">{l.zone}</td>
                  <td className="px-5 py-3">
                    <Badge tone="zinc">{l.type}</Badge>
                  </td>
                  <td className="px-5 py-3">
                    <div className="flex justify-end gap-1 opacity-0 transition-opacity group-hover:opacity-100">
                      <button onClick={() => openEdit(l)} className="rounded p-1.5 text-zinc-400 hover:bg-zinc-200 hover:text-zinc-700">
                        <Pencil size={16} />
                      </button>
                      <button
                        onClick={() => {
                          if (confirm(`Delete location ${l.code}?`)) del.mutate([l.id]);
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

      <Modal open={open} onClose={() => setOpen(false)} title={editing ? "Edit Location" : "Add Location"}>
        <form onSubmit={submit} className="space-y-4">
          <Field label="Branch">
            <Select
              value={form.warehouse_id ?? ""}
              onChange={(e) => setForm({ ...form, warehouse_id: e.target.value })}
            >
              <option value="">Unassigned</option>
              {Object.entries(
                (warehouses.data ?? []).reduce<Record<string, Warehouse[]>>((acc, w) => {
                  const city = w.city || "Lainnya";
                  (acc[city] ??= []).push(w);
                  return acc;
                }, {})
              ).map(([city, whs]) => (
                <optgroup key={city} label={city}>
                  {whs.map((w) => (
                    <option key={w.id} value={w.id}>
                      {w.name} ({w.code})
                    </option>
                  ))}
                </optgroup>
              ))}
            </Select>
          </Field>
          <Field label="Code">
            <Input value={form.code} onChange={(e) => setForm({ ...form, code: e.target.value })} placeholder="A1-R03" />
          </Field>
          <Field label="Zone">
            <Input value={form.zone} onChange={(e) => setForm({ ...form, zone: e.target.value })} placeholder="Zona A" />
          </Field>
          <Field label="Type">
            <Select value={form.type} onChange={(e) => setForm({ ...form, type: e.target.value })}>
              {TYPES.map((t) => (
                <option key={t} value={t}>
                  {t}
                </option>
              ))}
            </Select>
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
