import { Navigate, Route, Routes } from "react-router-dom";
import { AppShell } from "@/components/layout/AppShell";
import { AdminRoute, ProtectedRoute } from "@/components/layout/guards";
import LoginPage from "@/pages/LoginPage";
import DashboardPage from "@/pages/DashboardPage";
import ItemsPage from "@/pages/ItemsPage";
import ItemFormPage from "@/pages/ItemFormPage";
import ItemDetailPage from "@/pages/ItemDetailPage";
import LocationsPage from "@/pages/LocationsPage";
import BranchesPage from "@/pages/BranchesPage";
import ActivityPage from "@/pages/ActivityPage";
import RequestsPage from "@/pages/RequestsPage";

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route element={<ProtectedRoute />}>
        <Route element={<AppShell />}>
          <Route path="/" element={<DashboardPage />} />
          <Route path="/items" element={<ItemsPage />} />
          <Route path="/items/:id" element={<ItemDetailPage />} />
          <Route path="/requests" element={<RequestsPage />} />
          <Route path="/activity" element={<ActivityPage />} />
          <Route element={<AdminRoute />}>
            <Route path="/items/new" element={<ItemFormPage />} />
            <Route path="/items/:id/edit" element={<ItemFormPage />} />
            <Route path="/warehouses" element={<BranchesPage />} />
            <Route path="/locations" element={<LocationsPage />} />
          </Route>
        </Route>
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
