package routes

import (
	"strings"

	"evora/src/config"
	sdkfiles "evora/src/routes/sdk"
	"evora/src/server"
	"evora/src/utils"
)

func affiliates(app *server.App) {
	app.GET("/affiliate/api/public/affiliates/slug/:slug", func(c *server.Ctx) {
		slug := c.Param("slug")
		for _, a := range strings.Split(config.Get().Creators, ",") {
			a = strings.TrimSpace(a)
			if a == "" {
				continue
			}
			if strings.EqualFold(slug, a) {
				c.JSON(O{{"id", a}, {"slug", a}, {"displayName", a}, {"status", "ACTIVE"}, {"verified", false}})
				return
			}
		}
		c.JSON(emptyArr(), 404)
	})
}

func lightswitch(app *server.App) {
	status := func() []O {
		m := config.Get().Maintenance
		st, msg := "UP", "Fortnite is online"
		if m {
			st, msg = "DOWN", "Fortnite is offline"
		}
		return []O{{
			{"serviceInstanceId", "fortnite"},
			{"status", st},
			{"message", msg},
			{"maintenanceUri", nil},
			{"overrideCatalogIds", []string{"a7f138b2e51945ffbfdacc1af0541053"}},
			{"allowedActions", []string{"PLAY", "DOWNLOAD"}},
			{"banned", false},
			{"launcherInfoDTO", O{{"appName", "Fortnite"}, {"catalogItemId", "4fe75bbc5a674f4f9b356b5c90567da5"}, {"namespace", "fn"}}},
		}}
	}
	app.GET("/lightswitch/api/service/bulk/status", func(c *server.Ctx) { c.JSON(status()) })
	app.GET("/lightswitch/api/service/Fortnite/status", func(c *server.Ctx) { c.JSON(status()[0]) })
}

func storefront(app *server.App) {
	app.GET("/fortnite/api/storefront/v2/catalog", func(c *server.Ctx) {
		sendJSONFile(c, "src/resources/storefront/catalog.json")
	})
	app.GET("/catalog/api/shared/bulk/offers", func(c *server.Ctx) {
		c.JSON(O{})
	})
	app.GET("/fortnite/api/storefront/v2/gift/check_eligibility/recipient/:recipientId/offer/:offerId", func(c *server.Ctx) {
		c.JSON(O{{"price", O{}}, {"items", emptyArr()}})
	})
}

func sdk(app *server.App) {
	app.GET("/sdk/v1/default", func(c *server.Ctx) { sendJSONFile(c, sdkfiles.DefaultConfig) })
	app.GET("/sdk/v1/product/prod-fn", func(c *server.Ctx) { sendJSONFile(c, sdkfiles.ProductConfig) })
	app.GET("/sdk/v1/*", func(c *server.Ctx) { sendJSONFile(c, sdkfiles.FallbackConfig) })
}

func assets(app *server.App) {
	panel := func(numPages, pageSize int, listName, panelName, native string, tags []string) O {
		return O{
			{"NumPages", numPages},
			{"AnalyticsId", utils.UUID()},
			{"PanelType", "AnalyticsList"},
			{"AnalyticsListName", listName},
			{"CuratedListOfLinkCodes", emptyArr()},
			{"ModelName", ""},
			{"PageSize", pageSize},
			{"PlatformBlacklist", emptyArr()},
			{"PanelName", panelName},
			{"MetricInterval", ""},
			{"CountryCodeBlocklist", emptyArr()},
			{"SkippedEntriesCount", 0},
			{"SkippedEntriesPercent", 0},
			{"SplicedEntries", emptyArr()},
			{"PlatformWhitelist", emptyArr()},
			{"MMRegionBlocklist", emptyArr()},
			{"EntrySkippingMethod", "None"},
			{"PanelDisplayName", O{
				{"Category", "Game"},
				{"NativeCulture", ""},
				{"Namespace", "CreativeDiscoverySurface_Frontend"},
				{"LocalizedStrings", emptyArr()},
				{"bIsMinimalPatch", false},
				{"NativeString", native},
				{"Key", panelName},
			}},
			{"PlayHistoryType", "RecentlyPlayed"},
			{"bLowestToHighest", false},
			{"PanelLinkCodeBlacklist", emptyArr()},
			{"CountryCodeAllowlist", emptyArr()},
			{"PanelLinkCodeWhitelist", emptyArr()},
			{"FeatureTags", tags},
			{"MMRegionAllowlist", emptyArr()},
			{"MetricName", ""},
		}
	}

	app.POST("/api/v1/assets/Fortnite/*", func(c *server.Ctx) {
		now := utils.ISO()
		c.JSON(O{{"FortCreativeDiscoverySurface", O{
			{"meta", O{{"promotion", 26}}},
			{"assets", O{{"CreativeDiscoverySurface_Frontend", O{
				{"meta", O{{"revision", 32}, {"headRevision", 32}, {"revisedAt", now}, {"promotion", 26}, {"promotedAt", now}}},
				{"assetData", O{
					{"AnalyticsId", "v538"},
					{"TestCohorts", []O{{
						{"AnalyticsId", "c-1v2_v2_c727"},
						{"CohortSelector", "PlayerDeterministic"},
						{"PlatformBlacklist", emptyArr()},
						{"CountryCodeBlocklist", emptyArr()},
						{"ContentPanels", []O{
							panel(1, 7, "ByEpicNoBigBattle", "ByEpicNoBigBattle6Col", "LTMS", []string{}),
							panel(2, 25, "EventPanel", "EventPanel", "Event LTMS", []string{"col:6"}),
						}},
						{"PlatformWhitelist", emptyArr()},
						{"SelectionChance", 0.1},
						{"TestName", "testing"},
					}}},
					{"GlobalLinkCodeBlacklist", emptyArr()},
					{"SurfaceName", "CreativeDiscoverySurface_Frontend"},
					{"TestName", "20.10_4/11/2022_hero_combat_popularConsole"},
					{"primaryAssetId", "FortCreativeDiscoverySurface:CreativeDiscoverySurface_Frontend"},
					{"GlobalLinkCodeWhitelist", emptyArr()},
				}},
			}}}},
		}}})
	})
}
