package restaurant

import (
	"encoding/json"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type MerchantMasterCatalogItem struct {
	models.MasterProduct
	CategoryName string `json:"category_name,omitempty"`
	AlreadyAdded bool   `json:"already_added"`
}

func mapSlugToMasterVertical(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "restaurant", "cafe", "cafe_tea", "bakery", "cloud_kitchen", "food", "dessert", "sweet_shop", "fast_food", "coffee":
		return "food"
	case "pharmacy", "medical", "healthcare", "medicine":
		return "pharmacy"
	case "grocery", "supermarket", "super_store", "superstore", "mart", "grocery_mart", "fresh_market", "meat_fish", "dark_store":
		return "grocery_mart"
	case "convenience", "convenience_store", "corner_shop", "retail", "retail_shop", "lifestyle", "pet_shop", "flowers_gifts":
		return "retail"
	case "fashion", "apparel", "clothing":
		return "fashion"
	case "electronics", "gadgets", "tech":
		return "electronics"
	default:
		return s
	}
}

func (h *RestaurantHandler) ListMerchantMasterCatalog(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}

	db := h.service.GetDB().WithContext(r.Context())
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	// Resolve ALL active verticals & service slugs for this merchant (primary business_type + merchant_services)
	var btype string
	_ = db.Table("merchants").Select("COALESCE(business_type, '')").Where("id = ?", mid).Scan(&btype).Error

	var serviceSlugs []string
	_ = db.Table("merchant_services ms").
		Select("LOWER(TRIM(s.slug))").
		Joins("JOIN services s ON s.id = ms.service_id").
		Where("ms.merchant_id = ?", mid).
		Scan(&serviceSlugs).Error

	verticalSet := map[string]bool{}
	slugSet := map[string]bool{}
	if bt := strings.ToLower(strings.TrimSpace(btype)); bt != "" {
		slugSet[bt] = true
		if v := mapSlugToMasterVertical(bt); v != "" {
			verticalSet[v] = true
		}
	}
	for _, sl := range serviceSlugs {
		if sl == "" {
			continue
		}
		slugSet[sl] = true
		if v := mapSlugToMasterVertical(sl); v != "" {
			verticalSet[v] = true
		}
	}

	// Expand grocery_mart <-> grocery alias compatibility
	if verticalSet["grocery_mart"] {
		verticalSet["grocery"] = true
		verticalSet["mart"] = true
	}

	verticalList := make([]string, 0, len(verticalSet))
	for v := range verticalSet {
		verticalList = append(verticalList, v)
	}
	slugList := make([]string, 0, len(slugSet))
	for s := range slugSet {
		slugList = append(slugList, s)
	}

	q := db.Table("master_products mp").
		Select(`mp.*,
			COALESCE(mc.name, '') AS category_name,
			EXISTS (
				SELECT 1 FROM products p
				WHERE p.merchant_id = ? AND p.master_product_id = mp.id AND p.deleted_at IS NULL AND p.archived_at IS NULL
			) AS already_added`, mid).
		Joins("LEFT JOIN merchant_categories mc ON mc.id = mp.master_category_id").
		Where("mp.is_active = true")

	// Strictly scope to the merchant's own vertical(s) / service slug(s); never leak unrelated verticals
	if len(verticalList) > 0 && len(slugList) > 0 {
		q = q.Where("LOWER(mp.vertical) IN ? OR LOWER(COALESCE(mp.service_slug, '')) IN ?", verticalList, slugList)
	} else if len(verticalList) > 0 {
		q = q.Where("LOWER(mp.vertical) IN ?", verticalList)
	} else if len(slugList) > 0 {
		q = q.Where("LOWER(COALESCE(mp.service_slug, '')) IN ?", slugList)
	} else {
		// Unconfigured store without any vertical gets an empty list instead of leaking all verticals
		response.Success(w, http.StatusOK, "Master catalog retrieved", []MerchantMasterCatalogItem{})
		return
	}

	if search != "" {
		like := "%" + search + "%"
		q = q.Where("(mp.name ILIKE ? OR mp.brand ILIKE ? OR mp.sku ILIKE ? OR mp.barcode ILIKE ?)", like, like, like, like)
	}

	var items []MerchantMasterCatalogItem
	if err := q.Order("already_added ASC, mp.created_at DESC").Limit(150).Scan(&items).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load master catalog: "+err.Error())
		return
	}
	if items == nil {
		items = []MerchantMasterCatalogItem{}
	}
	response.Success(w, http.StatusOK, "Master catalog retrieved", items)
}

func (h *RestaurantHandler) AdoptMasterProduct(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}

	var req struct {
		MasterProductID uuid.UUID  `json:"master_product_id"`
		Price           *float64   `json:"price"`
		StockQuantity   *int       `json:"stock_quantity"`
		IsAvailable     *bool      `json:"is_available"`
		CategoryID      *uuid.UUID `json:"category_id"`
		ShortName       *string    `json:"short_name"`
		CustomStoreName *string    `json:"custom_store_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.MasterProductID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "master_product_id is required")
		return
	}

	db := h.service.GetDB().WithContext(r.Context())
	var mp models.MasterProduct
	if err := db.First(&mp, "id = ? AND is_active = true", req.MasterProductID).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Master product not found")
		return
	}

	// Prevent duplicate adoption
	var existing int64
	_ = db.Table("products").
		Where("merchant_id = ? AND master_product_id = ? AND deleted_at IS NULL AND archived_at IS NULL", mid, mp.ID).
		Count(&existing).Error
	if existing > 0 {
		response.Error(w, http.StatusConflict, "This master product is already in your store catalog")
		return
	}

	pricePaisa := mp.DefaultPrice
	if req.Price != nil && *req.Price > 0 {
		pricePaisa = restoFixToPaisa(*req.Price)
	}
	stock := 50
	if req.StockQuantity != nil && *req.StockQuantity >= 0 {
		stock = *req.StockQuantity
	}
	isAvail := true
	if req.IsAvailable != nil {
		isAvail = *req.IsAvailable
	}

	var created models.Product
	now := time.Now().UTC()

	txErr := db.Transaction(func(tx *gorm.DB) error {
		catID := req.CategoryID
		if catID == nil && mp.MasterCategoryID != nil && *mp.MasterCategoryID != uuid.Nil {
			var found uuid.UUID
			if err := tx.Table("product_categories").Select("id").
				Where("merchant_id = ? AND master_category_id = ?", mid, *mp.MasterCategoryID).
				Limit(1).Scan(&found).Error; err != nil {
				return err
			}
			if found != uuid.Nil {
				catID = &found
			} else {
				var mc models.MerchantCategory
				mcErr := tx.First(&mc, "id = ?", *mp.MasterCategoryID).Error
				if mcErr == nil {
					var existingByName uuid.UUID
					if err := tx.Table("product_categories").Select("id").
						Where("merchant_id = ? AND LOWER(name) = LOWER(?)", mid, mc.Name).
						Limit(1).Scan(&existingByName).Error; err != nil {
						return err
					}
					if existingByName != uuid.Nil {
						catID = &existingByName
					} else {
						slugVal := mc.Slug + "-" + mid.String()[:6]
						newCat := models.ProductCategory{
							ID:               uuid.New(),
							MerchantID:       mid,
							MasterCategoryID: &mc.ID,
							Name:             mc.Name,
							NameBn:           mc.NameBn,
							Slug:             &slugVal,
							IsActive:         true,
							Translations:     models.JSON("{}"),
						}
						if cerr := tx.Create(&newCat).Error; cerr != nil {
							return cerr
						}
						catID = &newCat.ID
					}
				} else if mcErr != gorm.ErrRecordNotFound {
					return mcErr
				}
			}
		}

		var targetMerchant models.Merchant
		targetCurrency := mp.Currency
		if err := tx.Select("id", "country_id").First(&targetMerchant, "id = ?", mid).Error; err == nil {
			if c := strings.TrimSpace(targetMerchant.ResolveCurrency(tx)); c != "" {
				targetCurrency = strings.ToUpper(c)
			}
		} else if err != gorm.ErrRecordNotFound {
			return err
		}

		metaKW := mp.MetaKeywords
		if metaKW == nil {
			metaKW = models.StringArr{}
		}
		stockCopy := stock
		storeName := mp.Name
		if req.CustomStoreName != nil && strings.TrimSpace(*req.CustomStoreName) != "" {
			storeName = strings.TrimSpace(*req.CustomStoreName)
		}
		shortName := mp.ShortName
		if req.ShortName != nil && strings.TrimSpace(*req.ShortName) != "" {
			sn := strings.TrimSpace(*req.ShortName)
			shortName = &sn
		}
		created = models.Product{
			ID:              uuid.New(),
			MerchantID:      mid,
			CategoryID:      catID,
			MasterProductID: &mp.ID,
			Name:            storeName,
			NameBn:          mp.NameBn,
			ShortName:       shortName,
			Brand:           mp.Brand,
			BrandID:         mp.BrandID,
			SKU:             mp.SKU,
			Barcode:         mp.Barcode,
			Description:          mp.Description,
			AIDescription:        mp.AIDescription,
			SpiceLevel:           mp.SpiceLevel,
			ShelfLifeDays:        mp.ShelfLifeDays,
			RequiresPrescription: mp.RequiresPrescription,
			GenericName:          mp.GenericName,
			DosageStrength:       mp.DosageStrength,
			StorageType:          mp.StorageType,
			WarrantyText:         mp.WarrantyText,
			ImageURLs:            mp.Images,
			Price:           pricePaisa,
			Currency:        targetCurrency,
			Unit:            mp.Unit,
			UnitValue:       mp.UnitValue,
			StockQuantity:   &stockCopy,
			TrackStock:      true,
			IsAvailable:     isAvail,
			DietaryTags:     mp.DietaryTags,
			Allergens:       mp.Allergens,
			MetaTitle:       mp.MetaTitle,
			MetaDescription: mp.MetaDescription,
			MetaKeywords:    metaKW,
			Status:          "active",
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}
		if !isAvail {
			// Product.IsAvailable has gorm:"default:true", so GORM omits false on Create.
			if err := tx.Model(&created).Update("is_available", false).Error; err != nil {
				return err
			}
			created.IsAvailable = false
		}
		if catID != nil {
			if lErr := tx.Exec(`
				INSERT INTO product_category_links (product_id, category_id, is_primary)
				VALUES (?, ?, true) ON CONFLICT DO NOTHING`, created.ID, *catID).Error; lErr != nil {
				return lErr
			}
		}
		if mErr := materializeAdoptedMasterCustomizationsTx(tx, created.ID, &mp, targetCurrency); mErr != nil {
			return mErr
		}
		return nil
	})
	if txErr != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to adopt master product: "+txErr.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Product added to your store catalog", created)
}

func resolveMasterAdoptFXFactor(tx *gorm.DB, sourceCurrency, targetCurrency string) float64 {
	src := strings.ToUpper(strings.TrimSpace(sourceCurrency))
	if src == "" {
		src = "BDT"
	}
	dst := strings.ToUpper(strings.TrimSpace(targetCurrency))
	if dst == "" {
		dst = src
	}
	if src == dst {
		return 1.0
	}
	var srcRate, dstRate float64 = 1.0, 1.0
	if src != "BDT" {
		var r float64
		if err := tx.Raw(`SELECT rate_from_bdt FROM currency_rates WHERE currency = ? LIMIT 1`, src).Scan(&r).Error; err != nil || r <= 0 {
			return 1.0
		}
		srcRate = r
	}
	if dst != "BDT" {
		var r float64
		if err := tx.Raw(`SELECT rate_from_bdt FROM currency_rates WHERE currency = ? LIMIT 1`, dst).Scan(&r).Error; err != nil || r <= 0 {
			return 1.0
		}
		dstRate = r
	}
	return dstRate / srcRate
}

func materializeAdoptedMasterCustomizationsTx(tx *gorm.DB, productID uuid.UUID, mp *models.MasterProduct, targetCurrency string) error {
	now := time.Now().UTC()
	fxFactor := resolveMasterAdoptFXFactor(tx, mp.Currency, targetCurrency)

	if len(mp.DefaultModifierGroups) > 2 {
		var groups []ProductModifierGroupInput
		if err := json.Unmarshal(mp.DefaultModifierGroups, &groups); err == nil {
			for gi, g := range groups {
				name := strings.TrimSpace(g.Name)
				if name == "" {
					continue
				}
				selType := strings.ToLower(strings.TrimSpace(g.SelectionType))
				if selType != "multiple" {
					selType = "single"
				}
				minSel := g.MinSelect
				maxSel := g.MaxSelect
				if selType == "single" {
					maxSel = 1
					if g.IsMandatory && minSel < 1 {
						minSel = 1
					}
				} else if maxSel < 1 {
					maxSel = len(g.Options)
					if maxSel < 1 {
						maxSel = 1
					}
				}
				mg := models.ProductModifierGroup{
					ID:            uuid.New(),
					ProductID:     productID,
					Name:          name,
					IsMandatory:   g.IsMandatory,
					SelectionType: selType,
					MinSelect:     minSel,
					MaxSelect:     maxSel,
					SortOrder:     gi,
					CreatedAt:     now,
					UpdatedAt:     now,
				}
				if err := tx.Create(&mg).Error; err != nil {
					return err
				}
				for oi, opt := range g.Options {
					oname := strings.TrimSpace(opt.Name)
					if oname == "" {
						continue
					}
					optAvail := true
					if opt.IsAvailable != nil {
						optAvail = *opt.IsAvailable
					}
					convertedDelta := opt.PriceDelta
					if fxFactor != 1.0 && opt.PriceDelta > 0 {
						convertedDelta = int64(math.Round(float64(opt.PriceDelta) * fxFactor))
					}
					mo := models.ProductModifierOption{
						ID:          uuid.New(),
						GroupID:     mg.ID,
						Name:        oname,
						PriceDelta:  convertedDelta,
						IsDefault:   opt.IsDefault,
						IsAvailable: optAvail,
						SortOrder:   oi,
						Metadata:    models.JSON("{}"),
						CreatedAt:   now,
						UpdatedAt:   now,
					}
					if err := tx.Create(&mo).Error; err != nil {
						return err
					}
				}
			}
		}
	}

	if len(mp.DefaultAddons) > 2 {
		var addons []struct {
			Name        string  `json:"name"`
			NameBn      string  `json:"name_bn"`
			Price       float64 `json:"price"`
			IsAvailable bool    `json:"is_available"`
		}
		if err := json.Unmarshal(mp.DefaultAddons, &addons); err == nil {
			for ai, a := range addons {
				name := strings.TrimSpace(a.Name)
				if name == "" {
					continue
				}
				var nameBn *string
				if nb := strings.TrimSpace(a.NameBn); nb != "" {
					nameBn = &nb
				}
				addonPrice := a.Price
				if fxFactor != 1.0 && addonPrice > 0 {
					addonPrice = math.Round(addonPrice*fxFactor*100) / 100
				}
				row := models.ProductAddon{
					ID:          uuid.New(),
					ProductID:   productID,
					Name:        name,
					NameBn:      nameBn,
					Price:       restoFixToPaisa(addonPrice),
					IsAvailable: a.IsAvailable,
					SortOrder:   ai,
				}
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
			}
		}
	}

	if len(mp.DefaultSKUVariants) > 2 {
		var skus []ProductSKUVariantInput
		if err := json.Unmarshal(mp.DefaultSKUVariants, &skus); err == nil {
			for si, sv := range skus {
				name := strings.TrimSpace(sv.Name)
				if name == "" {
					continue
				}
				isAvail := true
				if sv.IsAvailable != nil {
					isAvail = *sv.IsAvailable
				}
				attrsJSON := models.JSON("{}")
				if len(sv.Attributes) > 0 {
					if raw, err := json.Marshal(sv.Attributes); err == nil {
						attrsJSON = models.JSON(raw)
					}
				}
				var skuPtr, bcPtr, imgPtr *string
				if v := strings.TrimSpace(sv.SKU); v != "" {
					skuPtr = &v
				}
				if v := strings.TrimSpace(sv.Barcode); v != "" {
					bcPtr = &v
				}
				if v := strings.TrimSpace(sv.ImageURL); v != "" {
					imgPtr = &v
				}
				row := models.ProductSKUVariant{
					ID:            uuid.New(),
					ProductID:     productID,
					Name:          name,
					Attributes:    attrsJSON,
					SKU:           skuPtr,
					Barcode:       bcPtr,
					Price:         restoFixToPaisa(sv.Price),
					StockQuantity: sv.StockQuantity,
					IsAvailable:   isAvail,
					ImageURL:      imgPtr,
					SortOrder:     si,
				}
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
			}
		}
	}

	return nil
}
