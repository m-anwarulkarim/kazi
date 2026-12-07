package admin

import (
	"github.com/go-chi/chi/v5"
	"github.com/kazi/delivery-platform/internal/email"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/storage"
	"net/http"

	"gorm.io/gorm"
)

type AdminHandler struct {
	service  AdminService
	s3Client *storage.S3Client
	mailer   email.Mailer
}

func NewAdminHandler(service AdminService, s3Client *storage.S3Client) *AdminHandler {
	return &AdminHandler{service: service, s3Client: s3Client}
}

func (h *AdminHandler) SetMailer(mailer email.Mailer) {
	h.mailer = mailer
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

		r.Get("/overview", h.GetOverview)

		r.Get("/orders", h.GetOrders)
		r.Get("/orders/{id}", h.GetOrderDetail)
		r.Put("/orders/{id}/status", h.UpdateOrderStatus)
		r.Put("/orders/{id}/payment-status", h.UpdatePaymentStatus)
		r.Put("/orders/{id}/call-status", h.UpdateCallStatus)
		r.Put("/orders/{id}/field", h.UpdateOrderField)
		r.Put("/orders/{id}/items/{itemId}", h.UpdateOrderItemQuantity)
		r.Delete("/orders/{id}/items/{itemId}", h.RemoveOrderItem)

		r.Get("/reviews", h.ListReviews)
		r.Put("/reviews/{id}/flag", h.SetReviewFlag)
		r.Delete("/reviews/{id}", h.DeleteReview)
		r.Post("/orders/{id}/book-courier", h.BookCourier)

		r.Get("/courier/consignments", h.GetConsignments)
		r.Put("/courier/consignments/{id}/status", h.UpdateConsignmentStatus)
		r.Get("/courier/eligible-orders", h.GetEligibleCourierOrders)
		r.Post("/courier/sync", h.SyncConsignments)
		r.Post("/courier/test", h.TestCourierConnection)
		r.Get("/courier/settings", h.GetCourierSettings)
		r.Put("/courier/settings", h.SaveCourierSettings)

		r.Get("/email/settings", h.GetEmailSettings)
		r.Put("/email/settings", h.SaveEmailSettings)

		r.Get("/ride-penalty/settings", h.GetRidePenaltySettings)
		r.Put("/ride-penalty/settings", h.SaveRidePenaltySettings)
		r.Get("/ride-penalty/penalties", h.ListDriverPenalties)
		r.Get("/ride-penalty/offer-logs", h.ListRideOfferLogs)
		r.Post("/email/test", h.SendTestEmail)

		r.Get("/catalog/products", h.GetProducts)
		r.Get("/catalog/products/{id}", h.GetProductByID)
		r.Post("/catalog/products", h.CreateProduct)
		r.Put("/catalog/products/{id}", h.UpdateProduct)
		r.Put("/catalog/products/{id}/availability", h.ToggleProductAvailability)
		r.Delete("/catalog/products/{id}", h.DeleteProduct)

		r.Get("/catalog/categories", h.GetCategories)
		r.Put("/catalog/categories/reorder", h.ReorderStoreCategories)
		r.Get("/catalog/categories/{id}", h.GetCategoryByID)
		r.Post("/catalog/categories", h.CreateCategory)
		r.Put("/catalog/categories/{id}", h.UpdateCategory)
		r.Put("/catalog/categories/{id}/status", h.ToggleCategoryStatus)
		r.Put("/catalog/categories/{id}/lock", h.ToggleStoreCategoryLock)
		r.Delete("/catalog/categories/{id}", h.DeleteCategory)

		r.Get("/catalog/category-governance", h.GetCategoryGovernance)
		r.Put("/catalog/category-governance", h.UpdateCategoryGovernance)
		r.Put("/catalog/category-governance/merchants/{merchantId}", h.UpdateMerchantCategoryOverride)
		r.Post("/catalog/category-governance/push-roots", h.PushRootCategoriesToStores)

		r.Get("/catalog/global-categories", h.GetGlobalCategories)
		r.Post("/catalog/global-categories", h.CreateGlobalCategory)
		r.Put("/catalog/global-categories/{id}", h.UpdateGlobalCategory)
		r.Put("/catalog/global-categories/{id}/status", h.ToggleGlobalCategoryStatus)
		r.Delete("/catalog/global-categories/{id}", h.DeleteGlobalCategory)

		// Dedicated Cuisines API (enhanced merchant_categories)
		r.Get("/cuisines", h.GetGlobalCategories)
		r.Post("/cuisines", h.CreateGlobalCategory)
		r.Get("/cuisines/settings", h.GetCuisineSettings)
		r.Put("/cuisines/settings", h.UpdateCuisineSettings)
		r.Put("/cuisines/reorder", h.ReorderGlobalCategories)
		r.Put("/cuisines/{id}", h.UpdateGlobalCategory)
		r.Patch("/cuisines/{id}/featured", h.ToggleGlobalCategoryFeatured)
		r.Delete("/cuisines/{id}", h.DeleteGlobalCategory)
		r.Get("/cuisines/{id}/products", h.GetCuisineProducts)
		r.Put("/cuisines/{id}/products", h.UpdateCuisineProducts)
		r.Get("/catalog/products/{id}/cuisines", h.GetAdminProductCuisines)
		r.Put("/catalog/products/{id}/cuisines", h.UpdateAdminProductCuisines)

		// Discovery & Merchandising Control (Pins, Premium Picks, Badges)
		r.Get("/discovery", h.GetDiscoveryControl)
		r.Put("/discovery/settings", h.UpdateDiscoverySettings)
		r.Post("/discovery/pins", h.UpsertDiscoveryPin)
		r.Delete("/discovery/pins/{id}", h.DeleteDiscoveryPin)

		r.Get("/security/blocked-ips", h.GetBlockedIPs)
		r.Get("/security/stats", h.GetSecurityStats)
		r.Get("/security/check-ip", h.CheckIPStatus)
		r.Get("/security/suspicious-ips", h.GetSuspiciousIPs)
		r.Post("/security/blocked-ips", h.AddBlockedIP)
		r.Delete("/security/blocked-ips/by-ip", h.RemoveBlockedIPByAddress)
		r.Delete("/security/blocked-ips/{id}", h.RemoveBlockedIP)

		r.Get("/activities", h.GetActivities)
		r.Get("/leaderboard", h.GetLeaderboard)

		r.Get("/visitors/stats", h.GetVisitorStats)
		r.Get("/visitors/logs", h.GetVisitorLogs)
		r.Get("/visitors/events", h.GetVisitorEvents)

		r.Get("/bots/stats", h.GetBotMetrics)
		r.Get("/bots/logs", h.GetBotLogs)
		r.Get("/bots/policies", h.GetBotPolicies)
		r.Put("/bots/policies/{key}", h.UpdateBotPolicy)
		r.Post("/bots/clear", h.ClearBotLogs)

		r.Get("/fleet/drivers", h.GetLiveDrivers)
		r.Post("/fleet/drivers/{id}/release", h.ReleaseDriver)
		r.Put("/fleet/drivers/{id}/status", h.UpdateDriverStatus)
		r.Delete("/fleet/drivers/{id}", h.DeleteDriver)
		r.Get("/stores", h.GetStores)
		r.Post("/stores", h.CreateStore)
		r.Put("/stores/{id}", h.UpdateStore)
		r.Put("/stores/{id}/status", h.UpdateStoreStatus)
		r.Delete("/stores/{id}", h.DeleteStore)
		r.Post("/merchants/{id}/reset-password", h.ResetMerchantPassword)
		r.Put("/merchants/{id}/location", h.UpdateMerchantLocation)
		r.Post("/users/{id}/reset-password", h.ResetUserPassword)
		r.Get("/document-requirements", h.GetDocumentRequirements)
		r.Put("/document-requirements", h.SaveDocumentRequirements)
		r.Get("/vertical-visibility", h.GetVerticalVisibility)
		r.Put("/vertical-visibility", h.SaveVerticalVisibility)
		r.Get("/pharmacy/prescription-logs", h.ListAllPrescriptionLogs)
		r.Get("/customers", h.GetCustomers)

		r.Get("/gallery", h.GetGalleryMedia)
		r.Get("/gallery/stats", h.GetGalleryStats)
		r.Post("/gallery/upload", h.UploadGalleryMedia)
		r.Post("/gallery/sync", h.SyncExistingMedia)
		r.Delete("/gallery/{id}", h.DeleteGalleryMedia)
	})
}

// db returns the underlying *gorm.DB for admin-only handlers that need raw SQL.
func (h *AdminHandler) db() *gorm.DB { return h.service.GetDB() }
