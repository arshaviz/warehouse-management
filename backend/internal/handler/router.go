package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"warehouse/internal/cache"
	mw "warehouse/internal/middleware"
	"warehouse/internal/response"
	"warehouse/internal/service"
)

// Deps bundles everything the router needs.
type Deps struct {
	Auth      *service.AuthService
	Item      *ItemHandler
	Stock     *StockHandler
	Location  *LocationHandler
	Warehouse *WarehouseHandler
	Request   *RequestHandler
	AuthH     *AuthHandler
	Pool      *pgxpool.Pool
	Cache     *cache.Cache
	OpenAPI   []byte
}

func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RequestID, chimw.Recoverer, mw.Logger, cors)

	r.Get("/health", health(d.Pool, d.Cache))
	r.Get("/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(d.OpenAPI)
	})
	r.Get("/docs", swaggerUI)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/login", d.AuthH.Login)

		// authenticated (admin + staff)
		r.Group(func(r chi.Router) {
			r.Use(mw.Auth(d.Auth))
			r.Get("/auth/me", d.AuthH.Me)

			r.Get("/items", d.Item.List)
			r.Get("/items/stats", d.Item.Stats)
			r.Get("/items/{id}", d.Item.Get)

			r.Get("/stock/{item_id}", d.Stock.ByItem)
			r.Get("/stock/{item_id}/transactions", d.Stock.TransactionsByItem)
			r.Get("/transactions", d.Stock.Global)
			r.Post("/stock/receive", d.Stock.Receive)
			r.Post("/stock/transfer", d.Stock.Transfer)
			r.Post("/stock/issue", d.Stock.Issue)

			r.Get("/locations", d.Location.List)
			r.Get("/warehouses", d.Warehouse.List)

			// requisitions: anyone authenticated can submit and view
			r.Get("/requests", d.Request.List)
			r.Post("/requests", d.Request.Create)

			// admin-only: master data mutations + stock adjustment
			r.Group(func(r chi.Router) {
				r.Use(mw.RequireRole("admin"))
				r.Post("/items", d.Item.Create)
				r.Put("/items/{id}", d.Item.Update)
				r.Delete("/items/{id}", d.Item.Delete)

				r.Post("/stock/adjust", d.Stock.Adjust)

				r.Post("/locations", d.Location.Create)
				r.Put("/locations/{id}", d.Location.Update)
				r.Delete("/locations/{id}", d.Location.Delete)

				r.Post("/warehouses", d.Warehouse.Create)
				r.Put("/warehouses/{id}", d.Warehouse.Update)
				r.Delete("/warehouses/{id}", d.Warehouse.Delete)

				// only admin approves/rejects requisitions
				r.Post("/requests/{id}/approve", d.Request.Approve)
				r.Post("/requests/{id}/reject", d.Request.Reject)
			})
		})
	})

	return r
}

// health pings DB and Redis and reports per-dependency status.
func health(pool *pgxpool.Pool, c *cache.Cache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dbOK := pool.Ping(r.Context()) == nil
		redisOK := c.Ping(r.Context()) == nil
		data := map[string]any{"database": dbOK, "redis": redisOK, "cache_enabled": c.Enabled()}
		if !dbOK {
			response.Error(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		response.OK(w, http.StatusOK, "ok", data)
	}
}

// cors is a minimal permissive CORS layer for the SPA frontend (no extra dependency).
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// swaggerUI serves a minimal Swagger UI page (assets from CDN) pointed at /openapi.yaml.
func swaggerUI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	_, _ = w.Write([]byte(`<!doctype html><html><head><meta charset="utf-8">
<title>Warehouse API Docs</title>
<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"></head>
<body><div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
<script>window.onload=()=>SwaggerUIBundle({url:'/openapi.yaml',dom_id:'#swagger-ui'});</script>
</body></html>`))
}
