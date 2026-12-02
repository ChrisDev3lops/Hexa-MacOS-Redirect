package creation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"

	"evora/src/utils"
)

const CatalogPath = "src/resources/storefront/catalog.json"

type Price struct {
	CurrencyType    string `json:"currencyType"`
	CurrencySubType string `json:"currencySubType"`
	RegularPrice    int    `json:"regularPrice"`
	FinalPrice      int    `json:"finalPrice"`
	SaleExpiration  string `json:"saleExpiration"`
	BasePrice       int    `json:"basePrice"`
}

type Meta struct {
	NewDisplayAssetPath  string `json:"NewDisplayAssetPath"`
	SectionID            string `json:"SectionId"`
	LayoutID             string `json:"LayoutId"`
	TileSize             string `json:"TileSize"`
	AnalyticOfferGroupID string `json:"AnalyticOfferGroupId"`
	FirstSeen            string `json:"FirstSeen"`
}

type Requirement struct {
	RequirementType string `json:"requirementType"`
	RequiredID      string `json:"requiredId"`
	MinQuantity     int    `json:"minQuantity"`
}

type GiftInfo struct {
	BIsEnabled              bool   `json:"bIsEnabled"`
	ForcedGiftBoxTemplateID string `json:"forcedGiftBoxTemplateId"`
	PurchaseRequirements    []any  `json:"purchaseRequirements"`
	GiftRecordIDs           []any  `json:"giftRecordIds"`
}

type MetaInfo struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ItemGrant struct {
	TemplateID string `json:"templateId"`
	Quantity   int    `json:"quantity"`
}

type CatalogEntry struct {
	DevName              string        `json:"devName"`
	OfferID              string        `json:"offerId"`
	FulfillmentIDs       []string      `json:"fulfillmentIds"`
	DailyLimit           int           `json:"dailyLimit"`
	WeeklyLimit          int           `json:"weeklyLimit"`
	MonthlyLimit         int           `json:"monthlyLimit"`
	Categories           []string      `json:"categories"`
	Prices               []Price       `json:"prices"`
	Meta                 Meta          `json:"meta"`
	MatchFilter          string        `json:"matchFilter"`
	FilterWeight         int           `json:"filterWeight"`
	AppStoreID           []string      `json:"appStoreId"`
	Requirements         []Requirement `json:"requirements"`
	OfferType            string        `json:"offerType"`
	GiftInfo             GiftInfo      `json:"giftInfo"`
	Refundable           bool          `json:"refundable"`
	MetaInfo             []MetaInfo    `json:"metaInfo"`
	DisplayAssetPath     string        `json:"displayAssetPath"`
	ItemGrants           []ItemGrant   `json:"itemGrants"`
	SortPriority         int           `json:"sortPriority"`
	CatalogGroupPriority int           `json:"catalogGroupPriority"`
}

type Storefront struct {
	Name           string         `json:"name"`
	CatalogEntries []CatalogEntry `json:"catalogEntries"`
}

type Catalog struct {
	RefreshIntervalHrs int               `json:"refreshIntervalHrs"`
	DailyPurchaseHrs   int               `json:"dailyPurchaseHrs"`
	Expiration         string            `json:"expiration"`
	Storefronts        []json.RawMessage `json:"storefronts"`
}

var itemPrefix = map[string]string{
	"SKIN":    "AthenaCharacter",
	"PICKAXE": "AthenaPickaxe",
	"DANCE":   "AthenaDance",
	"GLIDER":  "AthenaGlider",
}

func createEntry(id, typ string, price int, sectionID string) CatalogEntry {
	layout, analytic := "Evora", "Evora"
	if sectionID != "Featured" {
		layout, analytic = "Daily", "DailyEvora"
	}
	full := typ + ":" + id
	return CatalogEntry{
		DevName: full, OfferID: full,
		FulfillmentIDs: []string{}, DailyLimit: -1, WeeklyLimit: -1, MonthlyLimit: -1,
		Categories: []string{},
		Prices: []Price{{CurrencyType: "MtxCurrency", CurrencySubType: "", RegularPrice: price, FinalPrice: price,
			SaleExpiration: "9999-12-02T01:12:00Z", BasePrice: price}},
		Meta: Meta{NewDisplayAssetPath: "", SectionID: sectionID, LayoutID: layout, TileSize: "Normal",
			AnalyticOfferGroupID: analytic, FirstSeen: "2/2/2020"},
		MatchFilter: "", FilterWeight: 0, AppStoreID: []string{},
		Requirements: []Requirement{{RequirementType: "DenyOnItemOwnership", RequiredID: full, MinQuantity: 1}},
		OfferType:    "StaticPrice",
		GiftInfo:     GiftInfo{BIsEnabled: true, PurchaseRequirements: []any{}, GiftRecordIDs: []any{}},
		Refundable:   true,
		MetaInfo: []MetaInfo{
			{"NewDisplayAssetPath", "="}, {"SectionId", sectionID}, {"LayoutId", layout},
			{"TileSize", "Normal"}, {"AnalyticOfferGroupId", analytic}, {"FirstSeen", "2/2/2020"},
		},
		DisplayAssetPath: fmt.Sprintf("/Game/Catalog/DisplayAssets/DA_Featured_%s.DA_Featured_%s", id, id),
		ItemGrants:       []ItemGrant{{TemplateID: full, Quantity: 1}},
	}
}

type shopItem struct {
	id, typ string
	price   int
}

func readOrdered(path string) ([]string, map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	values := map[string]any{}
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	var keys []string
	if _, err := dec.Token(); err != nil {
		return nil, nil, err
	}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, nil, err
		}
		keys = append(keys, t.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return nil, nil, err
		}
	}
	return keys, values, nil
}

var keyPattern = regexp.MustCompile(`^([A-Z]+)(\d*)$`)

func createEntries() []shopItem {
	keys, cfg, err := readOrdered("config/shop_config.json")
	if err != nil {
		utils.LogError("Couldnt read config/shop_config.json: " + err.Error())
		return nil
	}
	var out []shopItem
	for _, key := range keys {
		m := keyPattern.FindStringSubmatch(key)
		if m == nil {
			continue
		}
		typ, ok := itemPrefix[m[1]]
		if !ok {
			continue
		}
		price := 0
		if p, ok := cfg[m[1]+m[2]+"_PRICE"].(float64); ok {
			price = int(p)
		}
		out = append(out, shopItem{id: utils.Str(cfg[key]), typ: typ, price: price})
	}
	return out
}

func CreateCatalog() Catalog {
	entries := createEntries()
	weekly, daily := []CatalogEntry{}, []CatalogEntry{}
	for i, e := range entries {
		switch {
		case i < 5:
			weekly = append(weekly, createEntry(e.id, e.typ, e.price, "Featured"))
		case i < 12:
			daily = append(daily, createEntry(e.id, e.typ, e.price, "Daily"))
		}
	}

	w, _ := json.Marshal(Storefront{Name: "BRWeeklyStorefront", CatalogEntries: weekly})
	d, _ := json.Marshal(Storefront{Name: "BRDailyStorefront", CatalogEntries: daily})
	fronts := []json.RawMessage{w, d}

	if data, err := os.ReadFile(CatalogPath); err == nil {
		var existing struct {
			Storefronts []json.RawMessage `json:"storefronts"`
		}
		if json.Unmarshal(data, &existing) == nil {
			for _, s := range existing.Storefronts {
				var named struct {
					Name string `json:"name"`
				}
				_ = json.Unmarshal(s, &named)
				if named.Name != "BRWeeklyStorefront" && named.Name != "BRDailyStorefront" {
					fronts = append(fronts, s)
				}
			}
		}
	}

	return Catalog{RefreshIntervalHrs: 24, DailyPurchaseHrs: 24, Expiration: "9999-12-31T00:00:00.000Z", Storefronts: fronts}
}

func WriteCatalog() error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(CreateCatalog()); err != nil {
		return err
	}
	return os.WriteFile(CatalogPath, bytes.TrimRight(buf.Bytes(), "\n"), 0o644)
}
