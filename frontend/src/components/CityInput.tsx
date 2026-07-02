import { useState } from "react";
import { Input } from "@/components/ui";
import { CITIES } from "@/data/cities";

// Filter the city list as you type. Free text is allowed for cities not in the list.
export function CityInput({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const [open, setOpen] = useState(false);
  const q = value.trim().toLowerCase();
  const matches = q.length === 0 ? [] : CITIES.filter((c) => c.toLowerCase().includes(q)).slice(0, 8);

  return (
    <div className="relative">
      <Input
        value={value}
        onChange={(e) => {
          onChange(e.target.value);
          setOpen(true);
        }}
        onFocus={() => setOpen(true)}
        onBlur={() => setTimeout(() => setOpen(false), 120)}
        placeholder="Ketik kota (mis. Kota Bandung)"
        autoComplete="off"
      />
      {open && matches.length > 0 && (
        <div className="absolute z-20 mt-1 max-h-64 w-full overflow-auto rounded-lg border border-zinc-200 bg-white shadow-md">
          {matches.map((c) => (
            <button
              type="button"
              key={c}
              onMouseDown={() => {
                onChange(c);
                setOpen(false);
              }}
              className="block w-full px-3 py-2 text-left text-sm text-zinc-800 hover:bg-zinc-50"
            >
              {c}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
