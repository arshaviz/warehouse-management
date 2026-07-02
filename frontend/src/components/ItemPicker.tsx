import { useEffect, useState } from "react";
import { useItems } from "@/hooks/useItems";
import { useDebounce } from "@/hooks/useDebounce";
import { Input } from "@/components/ui";

// Searchable item picker backed by /items?search= (debounced) so the list stays small.
export function ItemPicker({ value, onChange }: { value?: string; onChange: (id: string) => void }) {
  const [query, setQuery] = useState("");
  const [label, setLabel] = useState("");
  const [open, setOpen] = useState(false);
  const debounced = useDebounce(query, 300);
  const { data, isFetching } = useItems({ search: debounced, limit: 20, sort: "name" });

  // reset label when the form clears
  useEffect(() => {
    if (!value) setLabel("");
  }, [value]);

  return (
    <div className="relative">
      <Input
        value={open ? query : label}
        placeholder="Search item by name or SKU..."
        onFocus={() => setOpen(true)}
        onChange={(e) => {
          setQuery(e.target.value);
          setOpen(true);
        }}
        onBlur={() => setTimeout(() => setOpen(false), 120)}
      />
      {open && (
        <div className="absolute z-20 mt-1 max-h-64 w-full overflow-auto rounded-lg border border-zinc-200 bg-white shadow-md">
          {isFetching && <div className="px-3 py-2 text-sm text-zinc-400">Searching…</div>}
          {data?.items.map((i) => (
            <button
              type="button"
              key={i.id}
              onMouseDown={() => {
                onChange(i.id);
                setLabel(`${i.name} (${i.sku})`);
                setQuery("");
                setOpen(false);
              }}
              className="flex w-full items-center justify-between gap-3 px-3 py-2 text-left text-sm hover:bg-zinc-50"
            >
              <span className="truncate text-zinc-800">{i.name}</span>
              <span className="shrink-0 font-mono text-xs text-zinc-400">{i.sku}</span>
            </button>
          ))}
          {data && data.items.length === 0 && !isFetching && (
            <div className="px-3 py-2 text-sm text-zinc-400">No items found</div>
          )}
        </div>
      )}
    </div>
  );
}
