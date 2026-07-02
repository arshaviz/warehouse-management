import { useState } from "react";
import { Link } from "react-router-dom";
import { Eye, Pencil, Plus, Search, Trash2 } from "lucide-react";
import { useDeleteItem, useItems } from "@/hooks/useItems";
import { useDebounce } from "@/hooks/useDebounce";
import { useAuth } from "@/context/AuthContext";
import { Button, Card, EmptyState, Input, Select, Skeleton, StockStatus } from "@/components/ui";

// Categories are the seed set; swap for a /categories endpoint if they become dynamic.
const CATEGORIES = ["Bahan Bangunan", "Cat", "Plumbing", "Elektrikal", "Keramik", "Peralatan"];

export default function ItemsPage() {
  const { isAdmin } = useAuth();
  const del = useDeleteItem();

  const [search, setSearch] = useState("");
  const [category, setCategory] = useState("");
  const [lowStock, setLowStock] = useState(false);
  const [sort, setSort] = useState("name");
  const [page, setPage] = useState(1);
  const limit = 10;

  const debouncedSearch = useDebounce(search);
  const { data, isLoading } = useItems({
    search: debouncedSearch,
    category,
    low_stock: lowStock,
    sort,
    page,
    limit,
  });

  const totalPages = data ? Math.max(1, Math.ceil(data.meta.total / limit)) : 1;

  function toggleSort(col: string) {
    setSort((s) => (s === col ? `-${col}` : col));
    setPage(1);
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-xl font-semibold text-zinc-900">Items</h2>
        {isAdmin && (
          <Link to="/items/new">
            <Button>
              <Plus size={16} /> Add Item
            </Button>
          </Link>
        )}
      </div>

      {/* toolbar */}
      <div className="flex flex-wrap items-center gap-3">
        <div className="relative flex-1 min-w-[220px]">
          <Search size={16} className="absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400" />
          <Input
            className="pl-9"
            placeholder="Search name or SKU..."
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              setPage(1);
            }}
          />
        </div>
        <Select
          className="w-48"
          value={category}
          onChange={(e) => {
            setCategory(e.target.value);
            setPage(1);
          }}
        >
          <option value="">All categories</option>
          {CATEGORIES.map((c) => (
            <option key={c} value={c}>
              {c}
            </option>
          ))}
        </Select>
        <label className="flex items-center gap-2 text-sm text-zinc-600">
          <input
            type="checkbox"
            checked={lowStock}
            onChange={(e) => {
              setLowStock(e.target.checked);
              setPage(1);
            }}
          />
          Low stock only
        </label>
      </div>

      <Card>
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-zinc-200 text-left text-xs uppercase tracking-wide text-zinc-500">
              <th className="px-4 py-3 font-medium">SKU</th>
              <th className="cursor-pointer px-4 py-3 font-medium" onClick={() => toggleSort("name")}>
                Name
              </th>
              <th className="px-4 py-3 font-medium">Category</th>
              <th className="px-4 py-3 font-medium">Unit</th>
              <th className="cursor-pointer px-4 py-3 text-right font-medium" onClick={() => toggleSort("total_qty")}>
                Total Qty
              </th>
              <th className="px-4 py-3 font-medium">Status</th>
              <th className="px-4 py-3 text-right font-medium">Actions</th>
            </tr>
          </thead>
          <tbody>
            {isLoading ? (
              Array.from({ length: 6 }).map((_, i) => (
                <tr key={i} className="border-b border-zinc-50">
                  <td colSpan={7} className="px-4 py-3">
                    <Skeleton className="h-5 w-full" />
                  </td>
                </tr>
              ))
            ) : data && data.items.length > 0 ? (
              data.items.map((it) => (
                <tr key={it.id} className="group border-b border-zinc-50 last:border-0 hover:bg-zinc-50">
                  <td className="px-4 py-3 font-mono text-xs text-zinc-500">{it.sku}</td>
                  <td className="px-4 py-3">
                    <Link to={`/items/${it.id}`} className="font-medium text-zinc-800 hover:text-brand">
                      {it.name}
                    </Link>
                  </td>
                  <td className="px-4 py-3 text-zinc-600">{it.category}</td>
                  <td className="px-4 py-3 text-zinc-600">{it.unit}</td>
                  <td className="tnum px-4 py-3 text-right font-mono text-zinc-800">{it.total_qty}</td>
                  <td className="px-4 py-3">
                    <StockStatus qty={it.total_qty} min={it.min_stock} />
                  </td>
                  <td className="px-4 py-3">
                    <div className="flex items-center justify-end gap-1 opacity-0 transition-opacity group-hover:opacity-100">
                      <Link to={`/items/${it.id}`} className="rounded p-1.5 text-zinc-400 hover:bg-zinc-200 hover:text-zinc-700" title="View">
                        <Eye size={16} />
                      </Link>
                      {isAdmin && (
                        <>
                          <Link
                            to={`/items/${it.id}/edit`}
                            className="rounded p-1.5 text-zinc-400 hover:bg-zinc-200 hover:text-zinc-700"
                            title="Edit"
                          >
                            <Pencil size={16} />
                          </Link>
                          <button
                            onClick={() => {
                              if (confirm(`Delete "${it.name}"?`)) del.mutate(it.id);
                            }}
                            className="rounded p-1.5 text-zinc-400 hover:bg-red-100 hover:text-red-600"
                            title="Delete"
                          >
                            <Trash2 size={16} />
                          </button>
                        </>
                      )}
                    </div>
                  </td>
                </tr>
              ))
            ) : (
              <tr>
                <td colSpan={7}>
                  <EmptyState title="No items found" hint="Try adjusting your search or filters." />
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </Card>

      {/* pagination */}
      <div className="flex items-center justify-between text-sm text-zinc-500">
        <span className="tnum font-mono">
          Page {page} of {totalPages} · {data?.meta.total ?? 0} items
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
