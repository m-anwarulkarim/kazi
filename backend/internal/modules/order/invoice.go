package order

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// canViewOrder reports whether the caller may read a specific order: its customer,
// an admin/super_admin, staff of the owning merchant, or the assigned driver.
func (h *OrderHandler) canViewOrder(r *http.Request, userID uuid.UUID, o *models.Order) bool {
	role := middleware.GetUserRole(r)
	if o.UserID == userID || role == "admin" || role == "super_admin" ||
		h.service.CanAccessMerchant(r.Context(), userID, role, o.MerchantID) {
		return true
	}
	if o.DriverID != nil && h.db != nil {
		var matches int64
		if err := h.db.WithContext(r.Context()).Raw(
			`SELECT COUNT(*) FROM drivers WHERE id = ? AND user_id = ?`, *o.DriverID, userID,
		).Scan(&matches).Error; err == nil && matches > 0 {
			return true
		}
	}
	return false
}

type InvoiceLineItem struct {
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
	Total     float64 `json:"total"`
}

type InvoiceSettings struct {
	CompanyLegalName string `json:"company_legal_name"`
	CompanyAddress   string `json:"company_address"`
	SupportPhone     string `json:"support_phone"`
	BinVatNumber     string `json:"bin_vat_number"`
	InvoicePrefix    string `json:"invoice_prefix"`
	PrinterWidth     string `json:"printer_width"`
	ShowQRCode       bool   `json:"show_qr_code"`
	ShowVATBreakdown bool   `json:"show_vat_breakdown"`
	FooterNote       string `json:"footer_note"`
}

type InvoiceResponse struct {
	InvoiceNumber   string            `json:"invoice_number"`
	OrderID         string            `json:"order_id"`
	OrderNumber     string            `json:"order_number"`
	IssuedAt        string            `json:"issued_at"`
	CustomerName    string            `json:"customer_name"`
	CustomerPhone   string            `json:"customer_phone"`
	DeliveryAddress string            `json:"delivery_address"`
	MerchantName    string            `json:"merchant_name"`
	MerchantAddress string            `json:"merchant_address"`
	PaymentMethod   string            `json:"payment_method"`
	PaymentStatus   string            `json:"payment_status"`
	Items           []InvoiceLineItem `json:"items"`
	Subtotal        float64           `json:"subtotal"`
	DeliveryFee     float64           `json:"delivery_fee"`
	ServiceFee      float64           `json:"service_fee"`
	Discount        float64           `json:"discount"`
	Tip             float64           `json:"tip"`
	VATPercent      float64           `json:"vat_percent"`
	VATAmount       float64           `json:"vat_amount"`
	VATEstimated    bool              `json:"vat_estimated"`
	GrandTotal      float64           `json:"grand_total"`
	QRLink          string            `json:"qr_link"`
	Settings        InvoiceSettings   `json:"settings"`
}

// loadInvoiceSettings reads the "invoices" settings group (plus the VAT percent
// from "currency") from system_settings, falling back to the schema defaults.
func (h *OrderHandler) loadInvoiceSettings(r *http.Request) (InvoiceSettings, float64) {
	s := InvoiceSettings{
		CompanyLegalName: "KAZI Technologies Ltd.",
		CompanyAddress:   "",
		SupportPhone:     "",
		BinVatNumber:     "",
		InvoicePrefix:    "INV-KZ",
		PrinterWidth:     "80mm",
		ShowQRCode:       true,
		ShowVATBreakdown: true,
		FooterNote:       "Thank you for choosing KAZI SuperApp!",
	}
	vatPercent := 5.0

	// Apply country-specific invoice config overrides from GeoContext when present.
	if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal && gc.Country != nil {
		if len(gc.Country.Config) > 0 {
			var cfg struct {
				CompanyLegalName string `json:"company_legal_name"`
				CompanyAddress   string `json:"company_address"`
				SupportPhone     string `json:"support_phone"`
				BinVatNumber     string `json:"bin_vat_number"`
			}
			if err := json.Unmarshal(gc.Country.Config, &cfg); err == nil {
				if strings.TrimSpace(cfg.CompanyLegalName) != "" {
					s.CompanyLegalName = strings.TrimSpace(cfg.CompanyLegalName)
				}
				if strings.TrimSpace(cfg.CompanyAddress) != "" {
					s.CompanyAddress = strings.TrimSpace(cfg.CompanyAddress)
				}
				if strings.TrimSpace(cfg.SupportPhone) != "" {
					s.SupportPhone = strings.TrimSpace(cfg.SupportPhone)
				}
				if strings.TrimSpace(cfg.BinVatNumber) != "" {
					s.BinVatNumber = strings.TrimSpace(cfg.BinVatNumber)
				}
			}
		}
		if len(gc.Country.TaxRules) > 0 {
			var tr struct {
				VatPct *float64 `json:"vat_pct"`
			}
			if err := json.Unmarshal(gc.Country.TaxRules, &tr); err == nil && tr.VatPct != nil && *tr.VatPct >= 0 {
				vatPercent = *tr.VatPct
			}
		}
	}

	if h.db == nil {
		return s, vatPercent
	}
	var rows []struct {
		Key   string
		Value string
	}
	_ = h.db.WithContext(r.Context()).Raw(
		`SELECT key, value FROM system_settings WHERE key LIKE 'invoices.%' OR key = 'currency.vat_percent'`,
	).Scan(&rows)

	for _, row := range rows {
		var v interface{}
		if err := json.Unmarshal([]byte(row.Value), &v); err != nil {
			v = row.Value
		}
		str, _ := v.(string)
		boolean, _ := v.(bool)
		switch row.Key {
		case "invoices.company_legal_name":
			if strings.TrimSpace(str) != "" {
				s.CompanyLegalName = str
			}
		case "invoices.company_address":
			if strings.TrimSpace(str) != "" {
				s.CompanyAddress = str
			}
		case "invoices.support_phone":
			if strings.TrimSpace(str) != "" {
				s.SupportPhone = str
			}
		case "invoices.bin_vat_number":
			if strings.TrimSpace(str) != "" {
				s.BinVatNumber = str
			}
		case "invoices.invoice_prefix":
			if strings.TrimSpace(str) != "" {
				s.InvoicePrefix = str
			}
		case "invoices.printer_width":
			if str == "80mm" || str == "58mm" || str == "a4" {
				s.PrinterWidth = str
			}
		case "invoices.footer_note":
			if strings.TrimSpace(str) != "" {
				s.FooterNote = str
			}
		case "invoices.show_qr_code":
			s.ShowQRCode = boolean
		case "invoices.show_vat_breakdown":
			s.ShowVATBreakdown = boolean
		case "currency.vat_percent":
			if f, ok := v.(float64); ok && f >= 0 {
				vatPercent = f
			}
		}
	}
	return s, vatPercent
}

// GetOrderInvoice returns real order data merged with the admin-configured
// invoice settings so the frontend can render a printable receipt.
// Access: the order's customer, an admin/super_admin, or staff of the owning merchant.
func (h *OrderHandler) GetOrderInvoice(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	rawID := chi.URLParam(r, "id")
	var o *models.Order
	if id, err := uuid.Parse(rawID); err == nil {
		o, _ = h.service.GetOrderByID(r.Context(), id)
	} else if h.db != nil {
		var found models.Order
		if err := h.db.WithContext(r.Context()).Where("order_number = ?", rawID).First(&found).Error; err == nil {
			o, _ = h.service.GetOrderByID(r.Context(), found.ID)
		}
	}
	if o == nil {
		response.Error(w, http.StatusNotFound, "Order not found")
		return
	}

	if !h.canViewOrder(r, userID, o) {
		response.Error(w, http.StatusForbidden, "Access denied: you cannot view this invoice")
		return
	}

	settings, vatPercent := h.loadInvoiceSettings(r)

	inv := &InvoiceResponse{
		InvoiceNumber:   settings.InvoicePrefix + "-" + o.OrderNumber,
		OrderID:         o.ID.String(),
		OrderNumber:     o.OrderNumber,
		IssuedAt:        o.CreatedAt.Format(time.RFC3339),
		DeliveryAddress: DerefStr(o.DeliveryAddress),
		PaymentMethod:   DerefStr(o.PaymentMethod),
		PaymentStatus:   o.PaymentStatus,
		Subtotal:        FromPaisa(o.Subtotal),
		DeliveryFee:     FromPaisa(o.DeliveryFee),
		ServiceFee:      FromPaisa(o.ServiceFee),
		Discount:        FromPaisa(o.DiscountAmount),
		Tip:             FromPaisa(o.TipAmount),
		GrandTotal:      FromPaisa(o.TotalAmount),
		VATPercent:      vatPercent,
		QRLink:          "/orders/track/" + o.ID.String(),
		Settings:        settings,
		Items:           make([]InvoiceLineItem, 0, len(o.Items)),
	}
	if o.User != nil {
		inv.CustomerName = o.User.FullName
		inv.CustomerPhone = o.User.Phone
	}
	if o.Merchant != nil {
		inv.MerchantName = o.Merchant.BusinessName
		inv.MerchantAddress = DerefStr(o.Merchant.FullAddress)
	}
	for _, it := range o.Items {
		inv.Items = append(inv.Items, InvoiceLineItem{
			Name:      it.ProductName,
			Quantity:  it.Quantity,
			UnitPrice: FromPaisa(it.UnitPrice),
			Total:     FromPaisa(it.TotalPrice),
		})
	}

	// Use the recorded tax if present; otherwise estimate a tax-inclusive VAT.
	if o.TaxAmount > 0 {
		inv.VATAmount = FromPaisa(o.TaxAmount)
	} else if vatPercent > 0 {
		inv.VATAmount = float64(int64((inv.Subtotal*vatPercent/(100+vatPercent))*100+0.5)) / 100
		inv.VATEstimated = true
	}

	response.Success(w, http.StatusOK, "Invoice", inv)
}
