package http

import (
	"net/http"

	"bitwise/internal/auth"
	"bitwise/internal/middleware"
	"bitwise/internal/roles"
	"bitwise/internal/users"

	"github.com/go-chi/chi/v5"
)

func NewRouter(
	authHandler *auth.Handler,
	rolesHandler *roles.Handler,
	usersHandler *users.Handler,
	jwtSecret string,
) *chi.Mux {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger())
	r.Use(middleware.RequestID())

	// Public routes
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
	})

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(jwtSecret))

		// Roles routes
		r.Route("/roles", func(r chi.Router) {
			r.With(middleware.RequirePermission(auth.PERM_MANAGE_ROLES)).Post("/", rolesHandler.CreateRole)
			r.Get("/", rolesHandler.ListRoles)
			r.With(middleware.RequirePermission(auth.PERM_MANAGE_ROLES)).Put("/{id}/permissions", rolesHandler.UpdatePermissions)
		})

		// Users routes
		r.Route("/users", func(r chi.Router) {
			r.Get("/{id}", usersHandler.GetUser)
			r.With(middleware.RequirePermission(auth.PERM_EDIT_USER)).Put("/{id}/role", usersHandler.UpdateUserRole)
			r.With(middleware.RequirePermission(auth.PERM_EDIT_USER)).Put("/{id}/features", usersHandler.UpdateUserFeatures)
		})

		// Protected resource examples
		r.With(middleware.RequirePermission(auth.PERM_VIEW_REPORTS)).Get("/reports", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Reports data"))
		})

		r.With(middleware.RequirePermission(auth.PERM_DELETE_USER)).Delete("/users/{id}", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("User deleted"))
		})

		// Feature-gated endpoints
		r.With(middleware.RequireFeature(auth.FEATURE_BETA_DASHBOARD)).Get("/beta/dashboard", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Beta dashboard content"))
		})

		r.With(middleware.RequireFeature(auth.FEATURE_ADS_FREE)).Get("/content", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Ad-free content"))
		})
	})

	return r
}