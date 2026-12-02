package creation

import (
	"strings"

	"evora/src/config"
	"evora/src/server"
	"evora/src/utils"
)

func shopSection(id string, showTimer bool) server.O {
	return server.O{
		{"bSortOffersByOwnership", false},
		{"bShowIneligibleOffersIfGiftable", false},
		{"bEnableToastNotification", true},
		{"background", server.O{{"stage", "default"}, {"_type", "DynamicBackground"}, {"key", "vault"}}},
		{"_type", "ShopSection"},
		{"landingPriority", 70},
		{"bHidden", false},
		{"sectionId", id},
		{"bShowTimer", showTimer},
		{"sectionDisplayName", id},
		{"bShowIneligibleOffers", true},
	}
}

func CreateSection() server.O {
	sections := []server.O{shopSection("Featured", true), shopSection("Daily", false)}
	for _, s := range strings.Split(config.Get().Sections, ",") {
		if s = strings.TrimSpace(s); s != "" {
			sections = append(sections, shopSection(s, false))
		}
	}
	now := utils.ISO()
	return server.O{
		{"_title", "shop-sections"},
		{"sectionList", server.O{{"_type", "ShopSectionList"}, {"sections", sections}}},
		{"_noIndex", false},
		{"_activeDate", now},
		{"lastModified", now},
		{"_locale", "en-US"},
		{"_templateName", "FortniteGameShopSections"},
	}
}
