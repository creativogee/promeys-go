package routes

import (
	"net/http"

	"github.com/promeys/promeys-go/internal/banking/sponsor"
	httputil "github.com/promeys/promeys-go/internal/platform/http"
)

// RegisterSponsorRoutes registers sponsor routes.
func RegisterSponsorRoutes(
	mux *http.ServeMux,
	handler *sponsor.Handler,
	protected httputil.Middleware,
	permChecker httputil.PermissionChecker,
) {
	// Admin sponsor routes (requires sponsor:* permissions)
	sponsorCreate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "sponsor", "create"))
	sponsorList := httputil.Chain(protected, httputil.RequirePermission(permChecker, "sponsor", "list"))
	sponsorGet := httputil.Chain(protected, httputil.RequirePermission(permChecker, "sponsor", "get"))
	sponsorUpdate := httputil.Chain(protected, httputil.RequirePermission(permChecker, "sponsor", "update"))

	// Sponsor routes
	mux.Handle("POST /api/v1/sponsors", sponsorCreate(http.HandlerFunc(handler.CreateSponsor)))
	mux.Handle("GET /api/v1/sponsors", sponsorList(http.HandlerFunc(handler.ListSponsors)))
	mux.Handle("GET /api/v1/sponsors/{id}", sponsorGet(http.HandlerFunc(handler.GetSponsor)))
	mux.Handle("PATCH /api/v1/sponsors/{id}", sponsorUpdate(http.HandlerFunc(handler.UpdateSponsor)))
	mux.Handle("POST /api/v1/sponsors/{id}/activate", sponsorUpdate(http.HandlerFunc(handler.ActivateSponsor)))
	mux.Handle("POST /api/v1/sponsors/{id}/deactivate", sponsorUpdate(http.HandlerFunc(handler.DeactivateSponsor)))

	// Nostro Account routes
	mux.Handle("POST /api/v1/sponsors/{id}/nostro-accounts", sponsorCreate(http.HandlerFunc(handler.CreateNostroAccount)))
	mux.Handle("GET /api/v1/sponsors/{id}/nostro-accounts", sponsorList(http.HandlerFunc(handler.ListNostroAccounts)))
	mux.Handle("GET /api/v1/nostro-accounts/{id}", sponsorGet(http.HandlerFunc(handler.GetNostroAccount)))
	mux.Handle("PATCH /api/v1/nostro-accounts/{id}", sponsorUpdate(http.HandlerFunc(handler.UpdateNostroAccount)))
	mux.Handle("POST /api/v1/nostro-accounts/{id}/set-primary", sponsorUpdate(http.HandlerFunc(handler.SetPrimaryNostroAccount)))

	// Instruction routes (read-only, instructions created by system)
	mux.Handle("GET /api/v1/instructions", sponsorList(http.HandlerFunc(handler.ListInstructions)))
	mux.Handle("GET /api/v1/instructions/{id}", sponsorGet(http.HandlerFunc(handler.GetInstruction)))
}
