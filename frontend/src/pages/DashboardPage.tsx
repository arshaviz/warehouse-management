import { Link } from "react-router-dom";
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { AlertTriangle, Boxes, Layers, MapPin, Plus } from "lucide-react";
import type { ReactNode } from "react";
import { useStats, useItems } from "@/hooks/useItems";
import { useTransactions } from "@/hooks/useTransactions";
import { useAuth } from "@/context/AuthContext";
import { Button, Card, Skeleton, StockStatus, TxBadge } from "@/components/ui";
import { timeAgo } from "@/lib/utils";
import type { TxType } from "@/types";

function StatCard({ label, value, icon, amber }: { label: string; value?: number; icon: ReactNode; amber?: boolean }) {
  return (
    <Card className="flex items-start justify-between p-5">
      <div>
        <p className="text-xs font-medium uppercase tracking-wide text-zinc-500">{label}</p>
        <p className={`tnum mt-2 font-mono text-3xl font-semibold ${amber ? "text-amber-600" : "text-zinc-900"}`}>
          {value ?? "—"}
        </p>
      </div>
      <span className={`grid h-9 w-9 place-items-center rounded-lg ${amber ? "bg-amber-50 text-amber-600" : "bg-indigo-50 text-brand"}`}>
        {icon}
      </span>
    </Card>
  );
}

const txTypes: TxType[] = ["RECEIVE", "TRANSFER_IN", "TRANSFER_OUT", "ADJUST"];

export default function DashboardPage() {
  const { user, isAdmin } = useAuth();
  const stats = useStats();
  const low = useItems({ low_stock: true, limit: 6, sort: "total_qty" });
  const tx = useTransactions({ limit: 30 });

  const chartData = txTypes.map((t) => ({
    type: t.replace("TRANSFER_", "TR_"),
    count: tx.data?.transactions.filter((x) => x.type === t).length ?? 0,
  }));

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <p className="text-sm text-zinc-500">Welcome back,</p>
          <h2 className="text-xl font-semibold text-zinc-900">{user?.username}</h2>
        </div>
        {isAdmin && (
          <Link to="/items/new">
            <Button>
              <Plus size={16} /> Add Item
            </Button>
          </Link>
        )}
      </div>

      {/* stat cards */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Total Items" value={stats.data?.total_items} icon={<Boxes size={18} />} />
        <StatCard label="Categories" value={stats.data?.categories} icon={<Layers size={18} />} />
        <StatCard label="Locations" value={stats.data?.locations} icon={<MapPin size={18} />} />
        <StatCard label="Low Stock" value={stats.data?.low_stock} icon={<AlertTriangle size={18} />} amber />
      </div>

      {/* low stock + chart */}
      <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <div className="border-b border-zinc-100 px-5 py-3.5">
            <h3 className="font-medium text-zinc-900">Low Stock Alert</h3>
          </div>
          <div className="p-2">
            {low.isLoading ? (
              <Skeleton className="m-3 h-40" />
            ) : low.data && low.data.items.length > 0 ? (
              <table className="w-full text-sm">
                <tbody>
                  {low.data.items.map((it) => (
                    <tr key={it.id} className="border-b border-zinc-50 last:border-0">
                      <td className="px-3 py-2.5">
                        <Link to={`/items/${it.id}`} className="font-medium text-zinc-800 hover:text-brand">
                          {it.name}
                        </Link>
                      </td>
                      <td className="px-3 py-2.5 font-mono text-xs text-zinc-500">{it.sku}</td>
                      <td className="tnum px-3 py-2.5 text-right font-mono text-zinc-600">
                        {it.total_qty}/{it.min_stock}
                      </td>
                      <td className="px-3 py-2.5 text-right">
                        <StockStatus qty={it.total_qty} min={it.min_stock} />
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            ) : (
              <p className="px-4 py-8 text-center text-sm text-zinc-500">All items are above their minimum.</p>
            )}
          </div>
        </Card>

        <Card>
          <div className="border-b border-zinc-100 px-5 py-3.5">
            <h3 className="font-medium text-zinc-900">Movement by Type</h3>
          </div>
          <div className="h-56 p-4">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={chartData}>
                <CartesianGrid strokeDasharray="3 3" stroke="#f4f4f5" vertical={false} />
                <XAxis dataKey="type" tick={{ fontSize: 11, fontFamily: "Geist Mono" }} stroke="#a1a1aa" />
                <YAxis allowDecimals={false} tick={{ fontSize: 11, fontFamily: "Geist Mono" }} stroke="#a1a1aa" width={24} />
                <Tooltip />
                <Bar dataKey="count" fill="#4F46E5" radius={[4, 4, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </Card>
      </div>

      {/* recent activity */}
      <Card>
        <div className="border-b border-zinc-100 px-5 py-3.5">
          <h3 className="font-medium text-zinc-900">Recent Activity</h3>
        </div>
        <div className="divide-y divide-zinc-50">
          {tx.isLoading ? (
            <Skeleton className="m-4 h-24" />
          ) : (
            tx.data?.transactions.slice(0, 6).map((t) => (
              <div key={t.id} className="flex items-center gap-4 px-5 py-3 text-sm">
                <TxBadge type={t.type} />
                <span className="flex-1 truncate text-zinc-800">{t.item_name}</span>
                <span className={`tnum font-mono ${t.qty_change >= 0 ? "text-emerald-600" : "text-red-600"}`}>
                  {t.qty_change >= 0 ? "+" : ""}
                  {t.qty_change}
                </span>
                <span className="hidden w-28 truncate text-zinc-500 sm:block">{t.user}</span>
                <span className="w-20 text-right text-xs text-zinc-400">{timeAgo(t.created_at)}</span>
              </div>
            ))
          )}
        </div>
      </Card>
    </div>
  );
}
