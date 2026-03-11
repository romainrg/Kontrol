package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/kontrol-sh/kontrol/internal/api/middleware"
	v1 "github.com/kontrol-sh/kontrol/internal/api/v1"
	"github.com/kontrol-sh/kontrol/internal/auth"
	"github.com/kontrol-sh/kontrol/internal/events"
	"github.com/kontrol-sh/kontrol/internal/store"
	"github.com/rs/zerolog"
)

func NewRouter(s store.Store, jwtService *auth.JWTService, eventBus events.Bus, logger zerolog.Logger) *chi.Mux {
	r := chi.NewRouter()

	// Global middleware chain
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(zerologMiddleware(logger))
	r.Use(chimiddleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"Link", "X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(middleware.RateLimit(100, 200))

	// Health check (unprotected)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Initialize auth dependencies
	localAuth := auth.NewLocalAuth(s)

	// Initialize handlers
	authHandler := v1.NewAuthHandler(s, jwtService, localAuth, logger)
	envHandler := v1.NewEnvironmentHandler(s, eventBus, logger)
	hostHandler := v1.NewHostHandler(s, eventBus, logger)
	regHandler := v1.NewRegistrationHandler(s, logger)
	stackHandler := v1.NewStackHandler(s, eventBus, logger)
	serviceHandler := v1.NewServiceHandler(s, eventBus, logger)
	containerHandler := v1.NewContainerHandler(s, eventBus, logger)
	volumeHandler := v1.NewVolumeHandler(s, logger)
	networkHandler := v1.NewNetworkHandler(s, logger)
	secretHandler := v1.NewSecretHandler(s, logger)
	registryHandler := v1.NewRegistryHandler(s, logger)
	eventHandler := v1.NewEventHandler(s, logger)
	catalogHandler := v1.NewCatalogHandler(s, logger)
	lbHandler := v1.NewLoadBalancerHandler(s, logger)

	r.Route("/v1", func(r chi.Router) {
		// --- Public routes ---

		// Auth (login is public)
		r.Post("/auth/login", authHandler.Login)

		// Agent registration (token-based, no JWT)
		r.Post("/register/{token}", regHandler.Register)

		// --- Protected routes ---
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(jwtService))

			// Auth
			r.Post("/auth/logout", authHandler.Logout)
			r.Get("/auth/me", authHandler.Me)

			// Environments
			r.Route("/environments", func(r chi.Router) {
				r.Get("/", envHandler.List)
				r.Post("/", envHandler.Create)

				r.Route("/{envID}", func(r chi.Router) {
					r.Get("/", envHandler.Get)
					r.Put("/", envHandler.Update)
					r.Delete("/", envHandler.Delete)

					// Members
					r.Get("/members", envHandler.ListMembers)
					r.Post("/members", envHandler.AddMember)
					r.Delete("/members/{userID}", envHandler.RemoveMember)

					// Hosts scoped to environment
					r.Get("/hosts", hostHandler.List)

					// Stacks scoped to environment
					r.Get("/stacks", stackHandler.List)

					// Services scoped to environment
					r.Get("/services", serviceHandler.List)

					// Containers scoped to environment
					r.Get("/containers", containerHandler.List)

					// Volumes scoped to environment
					r.Get("/volumes", volumeHandler.List)

					// Networks scoped to environment
					r.Get("/networks", networkHandler.List)

					// Secrets scoped to environment
					r.Get("/secrets", secretHandler.List)

					// Registries scoped to environment
					r.Get("/registries", registryHandler.List)

					// Load Balancers scoped to environment
					r.Get("/loadbalancers", lbHandler.List)

					// Events scoped to environment
					r.Get("/events", eventHandler.List)
				})
			})

			// Hosts
			r.Route("/hosts", func(r chi.Router) {
				r.Post("/", hostHandler.Create)

				r.Route("/{hostID}", func(r chi.Router) {
					r.Get("/", hostHandler.Get)
					r.Delete("/", hostHandler.Delete)
					r.Put("/labels", hostHandler.UpdateLabels)
					r.Post("/activate", hostHandler.Activate)
					r.Post("/deactivate", hostHandler.Deactivate)
					r.Get("/containers", containerHandler.ListByHost)
				})
			})

			// Stacks
			r.Route("/stacks", func(r chi.Router) {
				r.Post("/", stackHandler.Create)

				r.Route("/{stackID}", func(r chi.Router) {
					r.Get("/", stackHandler.Get)
					r.Put("/", stackHandler.Update)
					r.Delete("/", stackHandler.Delete)
					r.Post("/start", stackHandler.Start)
					r.Post("/stop", stackHandler.Stop)
					r.Get("/export", stackHandler.Export)
					r.Get("/services", serviceHandler.ListByStack)
				})
			})

			// Services
			r.Route("/services", func(r chi.Router) {
				r.Post("/", serviceHandler.Create)

				r.Route("/{serviceID}", func(r chi.Router) {
					r.Get("/", serviceHandler.Get)
					r.Put("/", serviceHandler.Update)
					r.Delete("/", serviceHandler.Delete)
					r.Post("/scale", serviceHandler.Scale)
					r.Post("/start", serviceHandler.Start)
					r.Post("/stop", serviceHandler.Stop)
					r.Post("/restart", serviceHandler.Restart)
					r.Post("/upgrade", serviceHandler.Upgrade)
					r.Post("/finishupgrade", serviceHandler.FinishUpgrade)
					r.Post("/rollback", serviceHandler.Rollback)
					r.Get("/containers", containerHandler.ListByService)
				})
			})

			// Containers
			r.Route("/containers", func(r chi.Router) {
				r.Post("/", containerHandler.Create)

				r.Route("/{containerID}", func(r chi.Router) {
					r.Get("/", containerHandler.Get)
					r.Delete("/", containerHandler.Delete)
					r.Post("/start", containerHandler.Start)
					r.Post("/stop", containerHandler.Stop)
					r.Post("/restart", containerHandler.Restart)
					r.Get("/logs", containerHandler.Logs)
					r.Post("/exec", containerHandler.Exec)
				})
			})

			// Volumes
			r.Route("/volumes", func(r chi.Router) {
				r.Post("/", volumeHandler.Create)

				r.Route("/{volumeID}", func(r chi.Router) {
					r.Get("/", volumeHandler.Get)
					r.Delete("/", volumeHandler.Delete)
				})
			})

			// Networks
			r.Route("/networks", func(r chi.Router) {
				r.Post("/", networkHandler.Create)

				r.Route("/{networkID}", func(r chi.Router) {
					r.Get("/", networkHandler.Get)
					r.Delete("/", networkHandler.Delete)
				})
			})

			// Secrets
			r.Route("/secrets", func(r chi.Router) {
				r.Post("/", secretHandler.Create)

				r.Route("/{secretID}", func(r chi.Router) {
					r.Get("/", secretHandler.Get)
					r.Put("/", secretHandler.Update)
					r.Delete("/", secretHandler.Delete)
				})
			})

			// Registries
			r.Route("/registries", func(r chi.Router) {
				r.Post("/", registryHandler.Create)

				r.Route("/{registryID}", func(r chi.Router) {
					r.Get("/", registryHandler.Get)
					r.Delete("/", registryHandler.Delete)
				})
			})

			// Load Balancers
			r.Route("/loadbalancers", func(r chi.Router) {
				r.Post("/", lbHandler.Create)

				r.Route("/{lbID}", func(r chi.Router) {
					r.Get("/", lbHandler.Get)
					r.Put("/", lbHandler.Update)
					r.Delete("/", lbHandler.Delete)
					r.Get("/stats", lbHandler.Stats)
				})
			})

			// Catalog
			r.Route("/catalog", func(r chi.Router) {
				r.Get("/", catalogHandler.List)
				r.Get("/{templateID}", catalogHandler.Get)
				r.Post("/sync", catalogHandler.Sync)
				r.Post("/deploy", catalogHandler.Deploy)
			})

			// WebSocket endpoints (stubs — actual implementation in websocket package)
			r.Get("/ws/connectbackend", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotImplemented)
				w.Write([]byte(`{"error":"websocket endpoint: use ws:// protocol"}`))
			})
			r.Get("/ws/subscribe", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotImplemented)
				w.Write([]byte(`{"error":"websocket endpoint: use ws:// protocol"}`))
			})
		})
	})

	return r
}

func zerologMiddleware(logger zerolog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)

			logger.Info().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Str("remote_addr", r.RemoteAddr).
				Str("request_id", chimiddleware.GetReqID(r.Context())).
				Msg("request started")

			next.ServeHTTP(ww, r)

			logger.Info().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Int("status", ww.Status()).
				Int("bytes", ww.BytesWritten()).
				Msg("request completed")
		})
	}
}
