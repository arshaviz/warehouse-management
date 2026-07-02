import { NavLink, Outlet, useLocation } from "react-router-dom";
import { Activity, Boxes, Building2, ClipboardList, LayoutDashboard, LogOut, MapPin, Warehouse } from "lucide-react";
import { useAuth } from "@/context/AuthContext";
import { cn } from "@/lib/utils";

const nav = [
  { to: "/", label: "Dashboard", icon: LayoutDashboard, end: true },
  { to: "/items", label: "Items", icon: Boxes, end: false },
  { to: "/requests", label: "Requests", icon: ClipboardList, end: false },
  { to: "/warehouses", label: "Branches", icon: Building2, end: false, adminOnly: true },
  { to: "/locations", label: "Locations", icon: MapPin, end: false, adminOnly: true },
  { to: "/activity", label: "Activity", icon: Activity, end: false },
];

const titles: Record<string, string> = {
  "/": "Dashboard",
  "/items": "Items",
  "/requests": "Requests",
  "/warehouses": "Branches",
  "/locations": "Locations",
  "/activity": "Activity",
};

function Sidebar() {
  const { user, isAdmin, logout } = useAuth();
  const initials = (user?.username ?? "?").slice(0, 2).toUpperCase();
  return (
    <aside className="flex w-64 shrink-0 flex-col bg-rail text-zinc-400">
      <div className="flex items-center gap-2 px-5 py-5 text-white">
        <span className="grid h-8 w-8 place-items-center rounded-lg bg-brand">
          <Warehouse size={18} />
        </span>
        <span className="font-semibold tracking-tight">WAREHOUSE</span>
      </div>

      <nav className="flex-1 space-y-1 px-3">
        {nav
          .filter((n) => !n.adminOnly || isAdmin)
          .map(({ to, label, icon: Icon, end }) => (
            <NavLink
              key={to}
              to={to}
              end={end}
              className={({ isActive }) =>
                cn(
                  "relative flex h-10 items-center gap-3 rounded-lg px-3 text-sm transition-colors",
                  isActive ? "bg-zinc-800 text-white" : "hover:bg-zinc-800/60 hover:text-zinc-200"
                )
              }
            >
              {({ isActive }) => (
                <>
                  {isActive && <span className="absolute left-0 h-5 w-0.5 rounded-r bg-brand" />}
                  <Icon size={18} />
                  {label}
                </>
              )}
            </NavLink>
          ))}
      </nav>

      <div className="mt-auto flex items-center gap-3 border-t border-zinc-800 p-4">
        <span className="grid h-9 w-9 place-items-center rounded-full bg-brand text-sm font-semibold text-white">
          {initials}
        </span>
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-medium text-white">{user?.username}</p>
          <p className="text-xs capitalize text-zinc-500">{user?.role}</p>
        </div>
        <button onClick={logout} className="text-zinc-500 hover:text-white" aria-label="Logout">
          <LogOut size={18} />
        </button>
      </div>
    </aside>
  );
}

export function AppShell() {
  const { pathname } = useLocation();
  const title = titles[pathname] ?? (pathname.startsWith("/items") ? "Items" : "Warehouse");
  return (
    <div className="flex min-h-[100dvh]">
      <Sidebar />
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-10 flex h-14 items-center border-b border-zinc-200 bg-white px-6">
          <h1 className="text-lg font-semibold text-zinc-900">{title}</h1>
        </header>
        <main className="mx-auto w-full max-w-[1400px] flex-1 p-6">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
