package producthttp

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dujiao-next/internal/constants"
	productcontract "github.com/dujiao-next/internal/modules/catalog/product/contract"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	productpresenter "github.com/dujiao-next/internal/modules/catalog/product/transport/presenter"

	reseller "github.com/dujiao-next/internal/modules/reseller/contract"
	"github.com/dujiao-next/internal/platform/http/response"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

type stubResellerDisplayPricer struct {
	result *reseller.DisplayPriceResult
	err    error
}

func (s stubResellerDisplayPricer) LoadDisplayPricingBatch(tenant reseller.TenantContext, products []productdomain.Product) (*reseller.DisplayPricingBatch, error) {
	return &reseller.DisplayPricingBatch{Tenant: tenant}, nil
}

func (s stubResellerDisplayPricer) ResolveDisplayPrices(tenant reseller.TenantContext, product *productdomain.Product, batch *reseller.DisplayPricingBatch) (*reseller.DisplayPriceResult, error) {
	return s.result, s.err
}

func TestDecoratePublicProductDisplayPricePrefersFirstActiveSKU(t *testing.T) {
	h := &PublicHandler{}
	product := &productdomain.Product{
		ID:          1,
		PriceAmount: money.FromDecimal(decimal.RequireFromString("59.90")),
		SKUs: []productdomain.ProductSKU{
			{
				ID:          11,
				IsActive:    true,
				SortOrder:   100,
				PriceAmount: money.FromDecimal(decimal.RequireFromString("89.90")),
			},
			{
				ID:          12,
				IsActive:    true,
				SortOrder:   10,
				PriceAmount: money.FromDecimal(decimal.RequireFromString("49.90")),
			},
		},
	}

	item, err := h.decoratePublicProduct(product, nil)
	if err != nil {
		t.Fatalf("decoratePublicProduct failed: %v", err)
	}
	expected := decimal.RequireFromString("89.90")
	if !item.PriceAmount.Decimal.Equal(expected) {
		t.Fatalf("expected display price %s, got: %s", expected.String(), item.PriceAmount.String())
	}
}

func TestDecoratePublicProductForTenantUsesResellerPricesAndHidesMainDiscounts(t *testing.T) {
	product := &productdomain.Product{
		ID:          1,
		Slug:        "reseller-display",
		PriceAmount: money.FromDecimal(decimal.NewFromInt(100)),
		WholesalePrices: productdomain.WholesalePriceTiers{
			{MinQuantity: 5, UnitPrice: money.FromDecimal(decimal.NewFromInt(80))},
		},
		SKUs: []productdomain.ProductSKU{
			{
				ID:          11,
				ProductID:   1,
				SKUCode:     "VISIBLE",
				IsActive:    true,
				SortOrder:   100,
				PriceAmount: money.FromDecimal(decimal.NewFromInt(100)),
			},
			{
				ID:          12,
				ProductID:   1,
				SKUCode:     "HIDDEN",
				IsActive:    true,
				SortOrder:   10,
				PriceAmount: money.FromDecimal(decimal.NewFromInt(90)),
			},
		},
	}
	h := &PublicHandler{pricer: stubResellerDisplayPricer{result: &reseller.DisplayPriceResult{
		Visible:      true,
		ProductID:    1,
		DisplaySKUID: 11,
		DisplayPrice: money.FromDecimal(decimal.NewFromInt(130)),
		SKUPrices: map[uint]money.Amount{
			11: money.FromDecimal(decimal.NewFromInt(130)),
		},
		HiddenSKUIDs: map[uint]bool{12: true},
	}}}
	tenant := reseller.ResellerTenantContext("shop.example.test", 10, 99, "shop.example.test")

	item, err := h.decoratePublicProductForTenant(product, nil, tenant, &reseller.DisplayPricingBatch{})
	if err != nil {
		t.Fatalf("decoratePublicProductForTenant failed: %v", err)
	}
	if !item.PriceAmount.Decimal.Equal(decimal.NewFromInt(130)) {
		t.Fatalf("expected reseller product price 130, got %s", item.PriceAmount.String())
	}
	if len(item.SKUs) != 1 || item.SKUs[0].ID != 11 {
		t.Fatalf("expected only visible sku 11, got %+v", item.SKUs)
	}
	if !item.SKUs[0].PriceAmount.Decimal.Equal(decimal.NewFromInt(130)) {
		t.Fatalf("expected reseller sku price 130, got %s", item.SKUs[0].PriceAmount.String())
	}
	if item.PromotionPriceAmount != nil || item.PromotionID != nil || len(item.PromotionRules) > 0 {
		t.Fatalf("reseller display must not expose main promotion fields: %+v", item)
	}
	if len(item.WholesalePrices) > 0 {
		t.Fatalf("reseller display must not expose main wholesale prices: %+v", item.WholesalePrices)
	}
}

func TestDecoratePublicProductForTenantHiddenProduct(t *testing.T) {
	h := &PublicHandler{pricer: stubResellerDisplayPricer{result: &reseller.DisplayPriceResult{Visible: false}}}
	tenant := reseller.ResellerTenantContext("shop.example.test", 10, 99, "shop.example.test")
	product := &productdomain.Product{
		ID:          1,
		PriceAmount: money.FromDecimal(decimal.NewFromInt(100)),
		SKUs: []productdomain.ProductSKU{
			{ID: 11, ProductID: 1, IsActive: true, PriceAmount: money.FromDecimal(decimal.NewFromInt(100))},
		},
	}

	_, err := h.decoratePublicProductForTenant(product, nil, tenant, &reseller.DisplayPricingBatch{})
	if !errors.Is(err, productcontract.ErrResellerProductNotListed) {
		t.Fatalf("expected ErrResellerProductNotListed, got %v", err)
	}
}

func TestDecoratePublicProductForTenantAllHiddenSKUsReturnsNotListed(t *testing.T) {
	h := &PublicHandler{pricer: stubResellerDisplayPricer{result: &reseller.DisplayPriceResult{
		Visible:      true,
		DisplayPrice: money.FromDecimal(decimal.NewFromInt(100)),
		HiddenSKUIDs: map[uint]bool{11: true, 12: true},
	}}}
	tenant := reseller.ResellerTenantContext("shop.example.test", 10, 99, "shop.example.test")
	product := &productdomain.Product{
		ID:          1,
		PriceAmount: money.FromDecimal(decimal.NewFromInt(100)),
		SKUs: []productdomain.ProductSKU{
			{ID: 11, ProductID: 1, IsActive: true, PriceAmount: money.FromDecimal(decimal.NewFromInt(100))},
			{ID: 12, ProductID: 1, IsActive: true, PriceAmount: money.FromDecimal(decimal.NewFromInt(120))},
		},
	}

	_, err := h.decoratePublicProductForTenant(product, nil, tenant, &reseller.DisplayPricingBatch{})
	if !errors.Is(err, productcontract.ErrResellerProductNotListed) {
		t.Fatalf("expected ErrResellerProductNotListed, got %v", err)
	}
}

func TestDecoratePublicProductForTenantInvalidDisplayPricingIsHidden(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "below base", err: reseller.ErrPriceBelowBase},
		{name: "markup exceeds max", err: reseller.ErrMarkupExceeded},
		{name: "unknown pricing mode", err: reseller.ErrPricingModeInvalid},
		{name: "already not listed", err: productcontract.ErrResellerProductNotListed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &PublicHandler{pricer: stubResellerDisplayPricer{err: tt.err}}
			tenant := reseller.ResellerTenantContext("shop.example.test", 10, 99, "shop.example.test")
			product := &productdomain.Product{
				ID:          1,
				PriceAmount: money.FromDecimal(decimal.NewFromInt(100)),
				SKUs: []productdomain.ProductSKU{
					{ID: 11, ProductID: 1, IsActive: true, PriceAmount: money.FromDecimal(decimal.NewFromInt(100))},
				},
			}
			_, err := h.decoratePublicProductForTenant(product, nil, tenant, &reseller.DisplayPricingBatch{})
			if !errors.Is(err, productcontract.ErrResellerProductNotListed) {
				t.Fatalf("expected ErrResellerProductNotListed, got %v", err)
			}
		})
	}
}

type pagedPublicProducts struct {
	PublicProductQueries
	products []productdomain.Product
	pages    []int
}

func (s *pagedPublicProducts) ListPublicForTenant(_ reseller.TenantContext, category, search string, page, size int) ([]productdomain.Product, int64, error) {
	if category != "3" || search != "test" {
		return nil, 0, nil
	}
	s.pages = append(s.pages, page)
	start := min((page-1)*size, len(s.products))
	return s.products[start:min(start+size, len(s.products))], int64(len(s.products)), nil
}

func (*pagedPublicProducts) ApplyAutoStockCounts([]productdomain.Product) error { return nil }

func TestPublicProductSortBeforePagination(t *testing.T) {
	queries := &pagedPublicProducts{}
	for id := uint(1); id <= 101; id++ {
		product := productdomain.Product{ID: id, PriceAmount: money.FromDecimal(decimal.NewFromInt(10))}
		if id == 101 {
			product.SKUs = []productdomain.ProductSKU{{ID: 1, IsActive: true, PriceAmount: money.FromDecimal(decimal.NewFromInt(2))}}
		}
		queries.products = append(queries.products, product)
	}
	handler := &PublicHandler{products: queries}
	router := gin.New()
	RegisterPublicRoutes(router, handler)
	for _, tc := range []struct {
		query string
		ids   []uint
		pages []int
	}{
		{"page=1", []uint{1, 2}, []int{1}},
		{"page=1&sort=price_asc", []uint{101, 1}, []int{1, 2}},
		{"page=2&sort=price_asc", []uint{2, 3}, []int{1, 2}},
		{"page=51&sort=price_desc", []uint{101}, []int{1, 2}},
	} {
		t.Run(tc.query, func(t *testing.T) {
			queries.pages = nil
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/products?category_id=3&search=test&page_size=2&"+tc.query, nil))
			require.Equal(t, http.StatusOK, recorder.Code)
			var body struct {
				Data       []productpresenter.Product `json:"data"`
				Pagination response.Pagination        `json:"pagination"`
			}
			require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
			ids := make([]uint, 0, len(body.Data))
			for _, product := range body.Data {
				ids = append(ids, product.ID)
			}
			require.Equal(t, tc.ids, ids)
			require.Equal(t, int64(101), body.Pagination.Total)
			require.Equal(t, tc.pages, queries.pages)
		})
	}

	queries.pages = nil
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/products?category_id=3&search=test&sort=unknown", nil))
	var body response.Response
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	require.Equal(t, response.CodeBadRequest, body.StatusCode)
	require.Empty(t, queries.pages)
}

func TestPublicStockSortUsesOnlyPublicQuantities(t *testing.T) {
	rangeMin := 6
	exact := productpresenter.Product{StockDisplayMode: constants.ProductStockDisplayExact, ManualStockAvailable: 8}
	auto := productpresenter.Product{StockDisplayMode: constants.ProductStockDisplayExact, FulfillmentType: constants.FulfillmentTypeAuto, AutoStockAvailable: 9}
	unlimited := productpresenter.Product{StockDisplayMode: constants.ProductStockDisplayExact, StockStatus: constants.ProductStockStatusUnlimited}
	soldOut := productpresenter.Product{StockDisplayMode: constants.ProductStockDisplayExact, StockStatus: constants.ProductStockStatusOutOfStock}
	stockRange := productpresenter.Product{StockDisplayMode: constants.ProductStockDisplayRange, ManualStockAvailable: 20, StockRangeMin: &rangeMin}
	hidden := productpresenter.Product{StockDisplayMode: constants.ProductStockDisplayHidden, ManualStockAvailable: 100}
	statusOnly := productpresenter.Product{StockDisplayMode: constants.ProductStockDisplayStatus, ManualStockAvailable: 1}

	require.Negative(t, publicStockAsc.compare(soldOut, stockRange))
	require.Negative(t, publicStockAsc.compare(stockRange, exact))
	require.Negative(t, publicStockAsc.compare(exact, auto))
	require.Negative(t, publicStockDesc.compare(unlimited, auto))
	require.Negative(t, publicStockAsc.compare(unlimited, hidden))
	require.Negative(t, publicStockDesc.compare(soldOut, hidden))
	require.Zero(t, publicStockDesc.compare(hidden, statusOnly))
}

func TestPublicPriceSortUsesPromotion(t *testing.T) {
	promo := money.FromDecimal(decimal.NewFromInt(2))
	discounted := productpresenter.Product{PriceAmount: money.FromDecimal(decimal.NewFromInt(20)), PromotionPriceAmount: &promo}
	regular := productpresenter.Product{PriceAmount: money.FromDecimal(decimal.NewFromInt(10))}
	require.Negative(t, publicPriceAsc.compare(discounted, regular))
	require.Positive(t, publicPriceDesc.compare(discounted, regular))
}
