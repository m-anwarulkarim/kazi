package admin

import (
	"github.com/go-chi/chi/v5"
	"github.com/kazi/delivery-platform/internal/email"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/sourcing"
	"github.com/kazi/delivery-platform/internal/storage"
	"net/http"

	"gorm.io/gorm"
)

type AdminHandler struct {
	service        AdminService
	s3Client       *storage.S3Client
	mailer         email.Mailer
	sourcingEngine *sourcing.Engine
}

func NewAdminHandler(service AdminService, s3Client *storage.S3Client) *AdminHandler {
	return &AdminHandler{service: service, s3Client: s3Client}
}

func (h *AdminHandler) SetMailer(mailer email.Mailer) {
	h.mailer = mailer
}

func (h *AdminHandler) SetSourcingEngine(eng *sourcing.Engine) {
	h.sourcingEngine = eng
}

func (h *AdminHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(middleware.RequireRole("admin", "super_admin"))
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				ctx := WithClientIP(req.Context(), middleware.ExtractClientIP(req))
				next.ServeHTTP(w, req.WithContext(ctx))
			})
		})

		r.With(h.requirePerm("dashboard.view")).Get("/overview", h.GetOverview)
		r.Get("/search", h.GlobalSearch)

		r.With(h.requirePerm("orders.view")).Get("/orders", h.GetOrders)
		r.With(h.requirePerm("orders.view")).Get("/orders/{id}", h.GetOrderDetail)
		r.With(h.requirePerm("orders.edit")).Put("/orders/{id}/status", h.UpdateOrderStatus)
		r.With(h.requirePerm("orders.edit")).Put("/orders/{id}/payment-status", h.UpdatePaymentStatus)
		r.With(h.requirePerm("orders.edit")).Put("/orders/{id}/call-status", h.UpdateCallStatus)
		r.With(h.requirePerm("orders.edit")).Put("/orders/{id}/field", h.UpdateOrderField)
		r.With(h.requirePerm("orders.edit")).Put("/orders/{id}/items/{itemId}", h.UpdateOrderItemQuantity)
		r.With(h.requirePerm("orders.delete")).Delete("/orders/{id}/items/{itemId}", h.RemoveOrderItem)

		r.With(h.requirePerm("merchants.view")).Get("/reviews", h.ListReviews)
		r.With(h.requirePerm("merchants.edit")).Put("/reviews/{id}/flag", h.SetReviewFlag)
		r.With(h.requirePerm("merchants.delete")).Delete("/reviews/{id}", h.DeleteReview)
		r.With(h.requirePerm("operations.edit")).Post("/orders/{id}/book-courier", h.BookCourier)

		r.With(h.requirePerm("operations.view")).Get("/courier/consignments", h.GetConsignments)
		r.With(h.requirePerm("operations.edit")).Put("/courier/consignments/{id}/status", h.UpdateConsignmentStatus)
		r.With(h.requirePerm("operations.view")).Get("/courier/eligible-orders", h.GetEligibleCourierOrders)
		r.With(h.requirePerm("operations.edit")).Post("/courier/sync", h.SyncConsignments)
		r.With(h.requirePerm("settings.edit")).Post("/courier/test", h.TestCourierConnection)
		r.With(h.requirePerm("settings.view")).Get("/courier/settings", h.GetCourierSettings)
		r.With(h.requirePerm("settings.edit")).Put("/courier/settings", h.SaveCourierSettings)

		r.With(h.requirePerm("settings.view")).Get("/email/settings", h.GetEmailSettings)
		r.With(h.requirePerm("settings.edit")).Put("/email/settings", h.SaveEmailSettings)

		// 3-Tier Zero-Miss Sourcing & Concierge Engine Control Center
		r.With(h.requirePerm("settings.view")).Get("/sourcing/health", h.GetSourcingHealth)
		r.With(h.requirePerm("settings.view")).Get("/sourcing/settings", h.GetSourcingSettings)
		r.With(h.requirePerm("settings.edit")).Put("/sourcing/settings", h.UpsertSourcingSettings)
		r.With(h.requirePerm("settings.edit")).Delete("/sourcing/settings/{id}", h.DeleteSourcingSettingsOverride)
		r.With(h.requirePerm("settings.view")).Post("/sourcing/test-search", h.TestSourcingSearch)
		r.With(h.requirePerm("settings.edit")).Post("/sourcing/block-domain", h.BlockSourcingDomain)
		r.With(h.requirePerm("settings.view")).Get("/sourcing/imports", h.ListMerchantSourcingImportsHydrated)
		r.With(h.requirePerm("settings.edit")).Post("/sourcing/imports/{id}/negotiation", h.EnsureMerchantImportNegotiation)
		r.With(h.requirePerm("settings.edit")).Put("/sourcing/imports/{id}/source-url", h.UpdateMerchantImportSourceURL)
		r.With(h.requirePerm("settings.edit")).Post("/sourcing/imports/{id}/approve", h.ApproveMerchantSourcingImport)
		r.With(h.requirePerm("settings.edit")).Post("/sourcing/imports/{id}/reject", h.RejectMerchantSourcingImport)
		r.With(h.requirePerm("settings.view")).Get("/sourcing/orders", h.ListAdminConciergeOrders)
		r.With(h.requirePerm("settings.edit")).Patch("/sourcing/orders/{id}/status", h.UpdateAdminConciergeOrderStatus)
		r.With(h.requirePerm("settings.edit")).Post("/sourcing/orders/{id}/override-price", h.OverrideAdminConciergeOrderPrice)
		r.With(h.requirePerm("settings.edit")).Post("/sourcing/orders/{id}/assign-rider", h.AssignAdminConciergeOrderRider)
		r.With(h.requirePerm("settings.view")).Get("/sourcing/partner-sources", h.ListPartnerAPISources)
		r.With(h.requirePerm("settings.edit")).Post("/sourcing/partner-sources", h.CreatePartnerAPISource)
		r.With(h.requirePerm("settings.edit")).Put("/sourcing/partner-sources/{id}", h.UpdatePartnerAPISource)
		r.With(h.requirePerm("settings.edit")).Patch("/sourcing/partner-sources/{id}/toggle", h.TogglePartnerAPISource)
		r.With(h.requirePerm("settings.edit")).Delete("/sourcing/partner-sources/{id}", h.DeletePartnerAPISource)
		r.With(h.requirePerm("settings.view")).Get("/sourcing/serpapi/status", h.GetSerpApiStatus)
		r.With(h.requirePerm("settings.edit")).Put("/sourcing/serpapi", h.SaveSerpApiSettings)
		r.With(h.requirePerm("settings.edit")).Post("/sourcing/serpapi/test", h.TestSerpApiConnection)

		r.With(h.requirePerm("riders.view")).Get("/ride-penalty/settings", h.GetRidePenaltySettings)
		r.With(h.requirePerm("riders.edit")).Put("/ride-penalty/settings", h.SaveRidePenaltySettings)
		r.With(h.requirePerm("riders.view")).Get("/ride-penalty/penalties", h.ListDriverPenalties)
		r.With(h.requirePerm("riders.view")).Get("/ride-penalty/offer-logs", h.ListRideOfferLogs)
		r.With(h.requirePerm("settings.edit")).Post("/email/test", h.SendTestEmail)

		r.With(h.requirePerm("catalog.view")).Get("/catalog/products", h.GetProducts)
		r.With(h.requirePerm("catalog.view")).Get("/catalog/products/{id}", h.GetProductByID)
		r.With(h.requirePerm("catalog.create")).Post("/catalog/products", h.CreateProduct)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/products/{id}", h.UpdateProduct)
		r.With(h.requirePerm("catalog.edit")).Post("/catalog/products/{id}/assign", h.AssignProductToStores)
		r.With(h.requirePerm("catalog.edit")).Delete("/catalog/products/{id}/stores/{merchantId}", h.UnassignProductFromStore)
		r.With(h.requirePerm("catalog.edit")).Post("/catalog/products/{id}/move-to-master", h.MoveProductToMasterCatalog)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/products/{id}/availability", h.ToggleProductAvailability)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/products/{id}/featured", h.ToggleProductFeatured)
		r.With(h.requirePerm("catalog.delete")).Delete("/catalog/products/{id}", h.DeleteProduct)
		r.With(h.requirePerm("catalog.view")).Get("/catalog/brands", h.ListBrands)
		r.With(h.requirePerm("catalog.view")).Get("/catalog/brands/{id}", h.GetBrandByID)
		r.With(h.requirePerm("catalog.view")).Get("/catalog/brands/{id}/assignments", h.GetBrandAssignments)
		r.With(h.requirePerm("catalog.create")).Post("/catalog/brands", h.CreateBrand)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/brands/{id}", h.UpdateBrand)
		r.With(h.requirePerm("catalog.edit")).Post("/catalog/brands/{id}/assign", h.BulkAssignBrand)
		r.With(h.requirePerm("catalog.edit")).Patch("/catalog/brands/{id}/status", h.UpdateBrandStatus)
		r.With(h.requirePerm("catalog.delete")).Delete("/catalog/brands/{id}", h.DeleteBrand)

		// Global Master Catalog (store-independent templates + multi-store assignment)
		r.With(h.requirePerm("catalog.view")).Get("/catalog/master-products", h.ListMasterProducts)
		r.With(h.requirePerm("catalog.view")).Get("/catalog/master-products/{id}", h.GetMasterProduct)
		r.With(h.requirePerm("catalog.create")).Post("/catalog/master-products", h.CreateMasterProduct)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/master-products/{id}", h.UpdateMasterProduct)
		r.With(h.requirePerm("catalog.delete")).Delete("/catalog/master-products/{id}", h.DeleteMasterProduct)
		r.With(h.requirePerm("catalog.edit")).Post("/catalog/master-products/bulk-assign", h.BulkAssignMasterProductsToStores)
		r.With(h.requirePerm("catalog.edit")).Post("/catalog/master-products/{id}/assign", h.AssignMasterProductToStores)
		r.With(h.requirePerm("catalog.edit")).Delete("/catalog/master-products/{id}/stores/{merchantId}", h.UnassignMasterProductFromStore)

		r.With(h.requirePerm("catalog.view")).Get("/catalog/categories", h.GetCategories)
		r.With(h.requirePerm("catalog.view")).Get("/catalog/categories/tree", h.GetCategoriesTree)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/categories/reorder", h.ReorderStoreCategories)
		r.With(h.requirePerm("catalog.view")).Get("/catalog/categories/{id}", h.GetCategoryByID)
		r.With(h.requirePerm("catalog.create")).Post("/catalog/categories", h.CreateCategory)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/categories/{id}", h.UpdateCategory)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/categories/{id}/status", h.ToggleCategoryStatus)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/categories/{id}/lock", h.ToggleStoreCategoryLock)
		r.With(h.requirePerm("catalog.delete")).Delete("/catalog/categories/{id}", h.DeleteCategory)

		r.With(h.requirePerm("catalog.view")).Get("/catalog/category-governance", h.GetCategoryGovernance)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/category-governance", h.UpdateCategoryGovernance)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/category-governance/merchants/{merchantId}", h.UpdateMerchantCategoryOverride)
		r.With(h.requirePerm("catalog.edit")).Post("/catalog/category-governance/push-roots", h.PushRootCategoriesToStores)

		r.With(h.requirePerm("catalog.view")).Get("/catalog/global-categories", h.GetGlobalCategories)
		r.With(h.requirePerm("catalog.create")).Post("/catalog/global-categories", h.CreateGlobalCategory)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/global-categories/reorder", h.ReorderGlobalCategories)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/global-categories/{id}", h.UpdateGlobalCategory)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/global-categories/{id}/status", h.ToggleGlobalCategoryStatus)
		r.With(h.requirePerm("catalog.delete")).Delete("/catalog/global-categories/{id}", h.DeleteGlobalCategory)

		// Dedicated Cuisines API (taxonomy_type = 'cuisine')
		r.With(h.requirePerm("catalog.view")).Get("/cuisines", h.GetCuisines)
		r.With(h.requirePerm("catalog.create")).Post("/cuisines", h.CreateCuisine)
		r.With(h.requirePerm("catalog.view")).Get("/cuisines/settings", h.GetCuisineSettings)
		r.With(h.requirePerm("catalog.edit")).Put("/cuisines/settings", h.UpdateCuisineSettings)
		r.With(h.requirePerm("catalog.edit")).Put("/cuisines/reorder", h.ReorderGlobalCategories)
		r.With(h.requirePerm("catalog.edit")).Put("/cuisines/{id}", h.UpdateCuisine)
		r.With(h.requirePerm("catalog.edit")).Put("/cuisines/{id}/status", h.ToggleGlobalCategoryStatus)
		r.With(h.requirePerm("catalog.edit")).Patch("/cuisines/{id}/featured", h.ToggleGlobalCategoryFeatured)
		r.With(h.requirePerm("catalog.delete")).Delete("/cuisines/{id}", h.DeleteGlobalCategory)
		r.With(h.requirePerm("catalog.view")).Get("/cuisines/{id}/products", h.GetCuisineProducts)
		r.With(h.requirePerm("catalog.edit")).Put("/cuisines/{id}/products", h.UpdateCuisineProducts)
		r.With(h.requirePerm("catalog.view")).Get("/catalog/products/{id}/cuisines", h.GetAdminProductCuisines)
		r.With(h.requirePerm("catalog.edit")).Put("/catalog/products/{id}/cuisines", h.UpdateAdminProductCuisines)

		// Discovery & Merchandising Control (Pins, Premium Picks, Badges)
		r.With(h.requirePerm("catalog.view")).Get("/discovery", h.GetDiscoveryControl)
		r.With(h.requirePerm("catalog.edit")).Put("/discovery/settings", h.UpdateDiscoverySettings)
		r.With(h.requirePerm("catalog.edit")).Post("/discovery/pins", h.UpsertDiscoveryPin)
		r.With(h.requirePerm("catalog.delete")).Delete("/discovery/pins/{id}", h.DeleteDiscoveryPin)

		r.With(h.requirePerm("security.view")).Get("/security/blocked-ips", h.GetBlockedIPs)
		r.With(h.requirePerm("security.view")).Get("/security/stats", h.GetSecurityStats)
		r.With(h.requirePerm("security.view")).Get("/security/check-ip", h.CheckIPStatus)
		r.With(h.requirePerm("security.view")).Get("/security/suspicious-ips", h.GetSuspiciousIPs)
		r.With(h.requirePerm("security.create")).Post("/security/blocked-ips", h.AddBlockedIP)
		r.With(h.requirePerm("security.delete")).Delete("/security/blocked-ips/by-ip", h.RemoveBlockedIPByAddress)
		r.With(h.requirePerm("security.delete")).Delete("/security/blocked-ips/{id}", h.RemoveBlockedIP)

		r.With(h.requirePerm("dashboard.view")).Get("/activities", h.GetActivities)
		r.With(h.requirePerm("dashboard.view")).Get("/leaderboard", h.GetLeaderboard)

		r.With(h.requirePerm("dashboard.view")).Get("/visitors/stats", h.GetVisitorStats)
		r.With(h.requirePerm("dashboard.view")).Get("/visitors/logs", h.GetVisitorLogs)
		r.With(h.requirePerm("dashboard.view")).Get("/visitors/events", h.GetVisitorEvents)

		r.With(h.requirePerm("dashboard.view")).Get("/bots/stats", h.GetBotMetrics)
		r.With(h.requirePerm("dashboard.view")).Get("/bots/logs", h.GetBotLogs)
		r.With(h.requirePerm("security.view")).Get("/bots/policies", h.GetBotPolicies)
		r.With(h.requirePerm("security.edit")).Put("/bots/policies/{key}", h.UpdateBotPolicy)
		r.With(h.requirePerm("security.delete")).Post("/bots/clear", h.ClearBotLogs)

		r.With(h.requirePerm("riders.view")).Get("/fleet/drivers", h.GetLiveDrivers)
		r.With(h.requirePerm("riders.create")).Post("/fleet/drivers", h.CreateDriver)
		r.With(h.requirePerm("riders.view")).Get("/fleet/drivers/{id}", h.GetDriverByID)
		r.With(h.requirePerm("riders.edit")).Put("/fleet/drivers/{id}", h.UpdateDriver)
		r.With(h.requirePerm("riders.edit")).Patch("/fleet/drivers/{id}", h.UpdateDriver)
		r.With(h.requirePerm("riders.edit")).Post("/fleet/drivers/{id}/release", h.ReleaseDriver)
		r.With(h.requirePerm("riders.edit")).Put("/fleet/drivers/{id}/status", h.UpdateDriverStatus)
		r.With(h.requirePerm("riders.edit")).Put("/fleet/drivers/{id}/zones", h.UpdateDriverZones)
		r.With(h.requirePerm("riders.edit")).Post("/fleet/drivers/{id}/waypoints", h.AddDriverWaypoint)
		r.With(h.requirePerm("riders.edit")).Delete("/fleet/drivers/{id}/waypoints/{waypointId}", h.DeleteDriverWaypoint)
		r.With(h.requirePerm("riders.edit")).Put("/fleet/drivers/{id}/waypoints/reorder", h.ReorderDriverWaypoints)
		r.With(h.requirePerm("riders.delete")).Delete("/fleet/drivers/{id}", h.DeleteDriver)
		r.With(h.requirePerm("merchants.view")).Get("/stores", h.GetStores)
		r.With(h.requirePerm("merchants.view")).Get("/stores/{id}", h.GetStoreByID)
		r.With(h.requirePerm("merchants.view")).Get("/stores/{id}/kyc-documents", h.GetStoreKYCDocuments)
		r.With(h.requirePerm("merchants.edit")).Put("/stores/{id}/kyc-documents", h.UpsertStoreKYCDocuments)
		r.With(h.requirePerm("merchants.create")).Post("/stores", h.CreateStore)
		r.With(h.requirePerm("merchants.edit")).Put("/stores/{id}", h.UpdateStore)
		r.With(h.requirePerm("merchants.edit")).Put("/stores/{id}/status", h.UpdateStoreStatus)
		r.With(h.requirePerm("merchants.edit")).Put("/stores/{id}/zone", h.ReassignStoreZone)
		r.With(h.requirePerm("merchants.delete")).Delete("/stores/{id}", h.DeleteStore)
		r.With(h.requirePerm("platform.view")).Get("/kyc-templates", h.ListKYCTemplates)
		r.With(h.requirePerm("platform.view")).Get("/kyc-templates/{id}", h.GetKYCTemplate)
		r.With(h.requirePerm("platform.edit")).Post("/kyc-templates", h.CreateKYCTemplate)
		r.With(h.requirePerm("platform.edit")).Put("/kyc-templates/{id}", h.UpdateKYCTemplate)
		r.With(h.requirePerm("platform.edit")).Delete("/kyc-templates/{id}", h.DeleteKYCTemplate)
		r.With(h.requirePerm("merchants.edit")).Post("/merchants/{id}/reset-password", h.ResetMerchantPassword)
		r.With(h.requirePerm("merchants.edit")).Post("/merchants/{id}/assign-owner", h.AssignMerchantOwner)
		r.With(h.requirePerm("merchants.edit")).Put("/merchants/{id}/location", h.UpdateMerchantLocation)
		r.With(h.requirePerm("users.edit")).Post("/users/{id}/reset-password", h.ResetUserPassword)
		r.With(h.requirePerm("platform.view")).Get("/document-requirements", h.GetDocumentRequirements)
		r.With(h.requirePerm("platform.edit")).Put("/document-requirements", h.SaveDocumentRequirements)
		r.With(h.requirePerm("platform.view")).Get("/vertical-visibility", h.GetVerticalVisibility)
		r.With(h.requirePerm("platform.edit")).Put("/vertical-visibility", h.SaveVerticalVisibility)
		r.With(h.requirePerm("merchants.view")).Get("/pharmacy/prescription-logs", h.ListAllPrescriptionLogs)
		r.With(h.requirePerm("users.view")).Get("/customers", h.GetCustomers)
		r.With(h.requirePerm("users.view")).Get("/customers/{id}", h.GetCustomerDetail)
		r.With(h.requirePerm("users.edit")).Put("/customers/{id}", h.UpdateCustomer)
		r.With(h.requirePerm("users.edit")).Post("/customers/{id}/addresses", h.AddCustomerAddress)
		r.With(h.requirePerm("users.edit")).Put("/customers/{id}/addresses/{addressId}", h.UpdateCustomerAddress)
		r.With(h.requirePerm("users.edit")).Delete("/customers/{id}/addresses/{addressId}", h.DeleteCustomerAddress)

		r.With(h.requirePerm("marketing.view")).Get("/gallery", h.GetGalleryMedia)
		r.With(h.requirePerm("marketing.view")).Get("/gallery/stats", h.GetGalleryStats)
		r.With(h.requirePerm("marketing.create")).Post("/gallery/upload", h.UploadGalleryMedia)
		r.With(h.requirePerm("marketing.edit")).Post("/gallery/sync", h.SyncExistingMedia)
		r.With(h.requirePerm("marketing.delete")).Delete("/gallery/{id}", h.DeleteGalleryMedia)

		// Watchlist (Pending Docs Follow-Up, Defaulters, Open Complaints) & Staff Promotion Credits
		r.With(h.requirePerm("merchants.view")).Get("/watchlist", h.GetAdminWatchlist)
		r.With(h.requirePerm("merchants.edit")).Post("/watchlist/pending-docs/{merchantId}/claim", h.ClaimPendingDocsStore)
		r.With(h.requirePerm("merchants.edit")).Post("/watchlist/pending-docs/{merchantId}/log-call", h.LogPendingDocsCall)
		r.With(h.requirePerm("merchants.edit")).Post("/watchlist/pending-docs/{merchantId}/resolve", h.ResolvePendingDocsStore)
		r.With(h.requirePerm("merchants.view")).Get("/staff-credits", h.GetStaffCreditsLeaderboard)
		r.With(h.requirePerm("merchants.edit")).Post("/staff-credits/award", h.AwardManualStaffCredit)
	})
}

// db returns the underlying *gorm.DB for admin-only handlers that need raw SQL.
func (h *AdminHandler) db() *gorm.DB { return h.service.GetDB() }
