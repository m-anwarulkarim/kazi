package importexport

import (
	"time"

	"github.com/google/uuid"
)

// column documents one import column; the UI shows it next to the uploader.
type column struct {
	Name     string `json:"name"`
	Required bool   `json:"required"`
	EnHelp   string `json:"help_en"`
	BnHelp   string `json:"help_bn"`
	Example  string `json:"example"`
}

// ImportDataset is what the UI lists for an importable dataset.
type ImportDataset struct {
	Key           string   `json:"key"`
	TitleEn       string   `json:"title_en"`
	TitleBn       string   `json:"title_bn"`
	NeedsMerchant bool     `json:"needs_merchant"` // admin must pick the target store
	Columns       []column `json:"columns"`
	admin         bool
	merchant      bool
	examples      [][]string
}

var importDatasets = []ImportDataset{
	{
		Key: "products", TitleEn: "Products", TitleBn: "পণ্য", NeedsMerchant: true, admin: true, merchant: true,
		Columns: []column{
			{"sku", true, "Unique code per store. Same SKU updates the product", "স্টোরে অনন্য কোড। একই SKU হলে পণ্যটি আপডেট হবে", "BRG-001"},
			{"name", true, "Product name (max 200)", "পণ্যের নাম (সর্বোচ্চ ২০০ অক্ষর)", "Beef Burger"},
			{"name_bn", false, "Bengali name", "বাংলা নাম", "বিফ বার্গার"},
			{"category", false, "Existing category name (import categories first)", "আগে থেকে থাকা ক্যাটাগরির নাম (আগে ক্যাটাগরি ইমপোর্ট করুন)", "Burgers"},
			{"price", true, "Selling price in taka", "বিক্রয়মূল্য (টাকায়)", "250"},
			{"compare_at_price", false, "Original price before discount (not below price)", "ছাড়ের আগের দাম (বিক্রয়মূল্যের কম নয়)", "300"},
			{"stock", false, "Quantity in stock (whole number)", "মজুদ সংখ্যা (পূর্ণসংখ্যা)", "40"},
			{"unit", false, "Unit, e.g. pcs, kg", "একক, যেমন pcs, kg", "pcs"},
			{"description", false, "Short description", "সংক্ষিপ্ত বিবরণ", "Juicy grilled patty"},
			{"is_available", false, "true/false (default true)", "true/false (ডিফল্ট true)", "true"},
			{"image_url", false, "Image URL uploaded to this platform", "এই প্ল্যাটফর্মে আপলোড করা ছবির লিংক", ""},
		},
		examples: [][]string{
			{"BRG-001", "Beef Burger", "বিফ বার্গার", "Burgers", "250", "300", "40", "pcs", "Juicy grilled patty", "true", ""},
			{"FRY-002", "French Fries", "ফ্রেঞ্চ ফ্রাই", "Sides", "120", "", "100", "pcs", "", "true", ""},
		},
	},
	{
		Key: "categories", TitleEn: "Categories", TitleBn: "ক্যাটাগরি", NeedsMerchant: true, admin: true, merchant: true,
		Columns: []column{
			{"name", true, "Category name. Same name updates it", "ক্যাটাগরির নাম। একই নাম হলে আপডেট হবে", "Burgers"},
			{"name_bn", false, "Bengali name", "বাংলা নাম", "বার্গার"},
			{"sort_order", false, "Display order (whole number)", "দেখানোর ক্রম (পূর্ণসংখ্যা)", "1"},
			{"is_active", false, "true/false (default true)", "true/false (ডিফল্ট true)", "true"},
		},
		examples: [][]string{{"Burgers", "বার্গার", "1", "true"}, {"Sides", "সাইডস", "2", "true"}},
	},
	{
		Key: "coupons", TitleEn: "Coupons", TitleBn: "কুপন", admin: true,
		Columns: []column{
			{"code", true, "Unique code, A-Z 0-9 _ - (3-50)", "অনন্য কোড, A-Z 0-9 _ - (৩-৫০)", "EID50"},
			{"title", true, "Title shown to customers", "গ্রাহককে দেখানো শিরোনাম", "Eid offer"},
			{"title_bn", false, "Bengali title", "বাংলা শিরোনাম", "ঈদ অফার"},
			{"description", false, "Description", "বিবরণ", ""},
			{"type", true, "percentage, fixed, free_delivery, bogo or cashback", "percentage, fixed, free_delivery, bogo বা cashback", "percentage"},
			{"value", true, "Percent (for percentage) or taka (others)", "শতাংশ (percentage হলে) বা টাকা (অন্যগুলোতে)", "10"},
			{"max_discount", false, "Maximum discount in taka", "সর্বোচ্চ ছাড় (টাকা)", "150"},
			{"min_order_amount", false, "Minimum order in taka", "ন্যূনতম অর্ডার (টাকা)", "300"},
			{"max_uses_total", false, "Total uses allowed", "মোট ব্যবহারের সীমা", "1000"},
			{"max_uses_per_user", false, "Uses per customer (default 1)", "প্রতি গ্রাহকে সীমা (ডিফল্ট ১)", "1"},
			{"applicable_to", false, "all, food, grocery or pharmacy (default all)", "all, food, grocery বা pharmacy (ডিফল্ট all)", "all"},
			{"starts_at", true, "Start date YYYY-MM-DD (Dhaka time)", "শুরুর তারিখ YYYY-MM-DD (ঢাকার সময়)", "2026-12-01"},
			{"expires_at", true, "End date YYYY-MM-DD (end of that day)", "শেষ তারিখ YYYY-MM-DD (ওই দিনের শেষ পর্যন্ত)", "2026-12-31"},
			{"is_active", false, "true/false (default true)", "true/false (ডিফল্ট true)", "true"},
		},
		examples: [][]string{
			{"EID50", "Eid offer", "ঈদ অফার", "", "percentage", "10", "150", "300", "1000", "1", "all", "2026-12-01", "2026-12-31", "true"},
		},
	},
}

func findImportDataset(key string, admin bool) (*ImportDataset, bool) {
	for i := range importDatasets {
		d := &importDatasets[i]
		if d.Key == key && ((admin && d.admin) || (!admin && d.merchant)) {
			return d, true
		}
	}
	return nil, false
}

func listImportDatasets(admin bool) []ImportDataset {
	out := []ImportDataset{}
	for _, d := range importDatasets {
		if (admin && d.admin) || (!admin && d.merchant) {
			out = append(out, d)
		}
	}
	return out
}

func (d *ImportDataset) headers() []string {
	h := make([]string, len(d.Columns))
	for i, c := range d.Columns {
		h[i] = c.Name
	}
	return h
}

// Normalised rows are stored (as JSON) in import_jobs.rows between preview and commit.

type productRow struct {
	Row         int        `json:"row"`
	SKU         string     `json:"sku"`
	Name        string     `json:"name"`
	NameBn      string     `json:"name_bn"`
	CategoryID  *uuid.UUID `json:"category_id"`
	Price       int64      `json:"price"`
	CompareAt   *int64     `json:"compare_at"`
	Stock       *int       `json:"stock"`
	Unit        string     `json:"unit"`
	Description string     `json:"description"`
	Available   bool       `json:"available"`
	ImageURL    string     `json:"image_url"`
}

type categoryRow struct {
	Row       int    `json:"row"`
	Name      string `json:"name"`
	NameBn    string `json:"name_bn"`
	SortOrder int    `json:"sort_order"`
	Active    bool   `json:"active"`
}

type couponRow struct {
	Row            int       `json:"row"`
	Code           string    `json:"code"`
	Title          string    `json:"title"`
	TitleBn        string    `json:"title_bn"`
	Description    string    `json:"description"`
	Type           string    `json:"type"`
	Value          int64     `json:"value"`
	MaxDiscount    *int64    `json:"max_discount"`
	MinOrder       *int64    `json:"min_order"`
	MaxUsesTotal   *int      `json:"max_uses_total"`
	MaxUsesPerUser int       `json:"max_uses_per_user"`
	ApplicableTo   string    `json:"applicable_to"`
	StartsAt       time.Time `json:"starts_at"`
	ExpiresAt      time.Time `json:"expires_at"`
	Active         bool      `json:"active"`
}
