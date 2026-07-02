import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { ArrowLeft } from "lucide-react";
import { useCreateItem, useItem, useUpdateItem } from "@/hooks/useItems";
import { Button, Card, Field, Input } from "@/components/ui";
import type { ItemInput } from "@/types";

const CATEGORIES = ["Bahan Bangunan", "Cat", "Plumbing", "Elektrikal", "Keramik", "Peralatan"];
const empty: ItemInput = { sku: "", name: "", category: "", unit: "", min_stock: 0 };

export default function ItemFormPage() {
  const { id } = useParams();
  const isEdit = !!id;
  const navigate = useNavigate();
  const existing = useItem(id ?? "");
  const create = useCreateItem();
  const update = useUpdateItem();

  const [form, setForm] = useState<ItemInput>(empty);
  const [errors, setErrors] = useState<Record<string, string>>({});

  useEffect(() => {
    if (isEdit && existing.data) {
      const it = existing.data;
      setForm({ sku: it.sku, name: it.name, category: it.category, unit: it.unit, min_stock: it.min_stock });
    }
  }, [isEdit, existing.data]);

  function set<K extends keyof ItemInput>(key: K, value: ItemInput[K]) {
    setForm((f) => ({ ...f, [key]: value }));
  }

  function validate() {
    const e: Record<string, string> = {};
    if (!form.sku.trim()) e.sku = "SKU is required";
    if (!form.name.trim()) e.name = "Name is required";
    if (!form.category.trim()) e.category = "Category is required";
    if (!form.unit.trim()) e.unit = "Unit is required";
    if (form.min_stock < 0) e.min_stock = "Must be >= 0";
    setErrors(e);
    return Object.keys(e).length === 0;
  }

  function onSubmit(ev: React.FormEvent) {
    ev.preventDefault();
    if (!validate()) return;
    const done = () => navigate("/items");
    if (isEdit) update.mutate({ id: id!, input: form }, { onSuccess: done });
    else create.mutate(form, { onSuccess: done });
  }

  const loading = create.isPending || update.isPending;

  return (
    <div className="mx-auto max-w-lg space-y-4">
      <button onClick={() => navigate(-1)} className="flex items-center gap-1 text-sm text-zinc-500 hover:text-zinc-800">
        <ArrowLeft size={16} /> Back
      </button>
      <h2 className="text-xl font-semibold text-zinc-900">{isEdit ? "Edit Item" : "Add Item"}</h2>

      <Card className="p-6">
        <form onSubmit={onSubmit} className="space-y-4">
          <Field label="SKU" error={errors.sku}>
            <Input value={form.sku} onChange={(e) => set("sku", e.target.value)} placeholder="SKU-BLD-0111" />
          </Field>
          <Field label="Name" error={errors.name}>
            <Input value={form.name} onChange={(e) => set("name", e.target.value)} placeholder="Semen Tiga Roda 50kg" />
          </Field>
          <Field label="Category" error={errors.category}>
            <Input
              list="categories"
              value={form.category}
              onChange={(e) => set("category", e.target.value)}
              placeholder="Bahan Bangunan"
            />
            <datalist id="categories">
              {CATEGORIES.map((c) => (
                <option key={c} value={c} />
              ))}
            </datalist>
          </Field>
          <Field label="Unit" error={errors.unit}>
            <Input value={form.unit} onChange={(e) => set("unit", e.target.value)} placeholder="Sak" />
          </Field>
          <Field label="Minimum Stock" error={errors.min_stock}>
            <Input
              type="number"
              value={form.min_stock}
              onChange={(e) => set("min_stock", Number(e.target.value))}
            />
          </Field>
          <div className="flex justify-end gap-2 pt-2">
            <Button type="button" variant="secondary" onClick={() => navigate("/items")}>
              Cancel
            </Button>
            <Button type="submit" loading={loading}>
              {isEdit ? "Save changes" : "Create item"}
            </Button>
          </div>
        </form>
      </Card>
    </div>
  );
}
