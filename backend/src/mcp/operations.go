package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"evora/src/config"
	"evora/src/creation"
	"evora/src/database"
	"evora/src/server"
	"evora/src/utils"
)

const (
	operationPrefix   = "/fortnite/api/game/v2/profile/:accountId/client/"
	dancesPerLoadout  = 6
	wrapsPerLoadout   = 7
	dailyQuestCount   = 3
	lastDailyQuestSet = 10
	repeatablesDir    = "src/resources/quests/repeatables"
	weeklyDir         = "src/resources/quests/weekly"
)

var favoriteSlots = map[string]string{
	"Character":       "favorite_character",
	"Backpack":        "favorite_backpack",
	"Pickaxe":         "favorite_pickaxe",
	"Glider":          "favorite_glider",
	"SkyDiveContrail": "favorite_skydivecontrail",
	"LoadingScreen":   "favorite_loadingscreen",
	"MusicPack":       "favorite_musicpack",
}

func Register(app *server.App) {
	app.POST("/fortnite/api/game/v2/profile/:accountId/dedicated_server/QueryProfile", queryProfile)

	operations := map[string]server.Handler{
		"QueryProfile":                   queryProfile,
		"ClientQuestLogin":               clientQuestLogin,
		"CopyCosmeticLoadout":            copyCosmeticLoadout,
		"EquipBattleRoyaleCustomization": equipBattleRoyaleCustomization,
		"MarkItemSeen":                   markItemSeen,
		"PopulatePrerolledOffers":        passthrough("athena"),
		"PurchaseCatalogEntry":           purchaseCatalogEntry,
		"RedeemRealMoneyPurchases":       redeemRealMoneyPurchases,
		"RefreshExpeditions":             passthrough("athena"),
		"RemoveGiftBox":                  removeGiftBox,
		"SetAffiliateName":               setAffiliateName,
		"SetCosmeticLockerBanner":        setCosmeticLockerBanner,
		"SetCosmeticLockerName":          setCosmeticLockerName,
		"SetCosmeticLockerSlot":          setCosmeticLockerSlot,
		"SetHomebaseName":                setHomebaseName,
		"SetItemFavoriteStatusBatch":     setItemFavoriteStatusBatch,
		"SetRandomCosmeticLoadout":       setRandomCosmeticLoadout,
		"UpdateQuestClientObjectives":    passthrough("athena"),
		"SetMtxPlatform":                 passthrough("common_core"),
		"SetBattleRoyaleBanner":          setBattleRoyaleBanner,
		"MarkNewQuestNotificationSent":   passthrough("athena"),
		"ClaimMfaEnabled":                passthrough("common_core"),
		"SetReceiveGiftsEnabled":         passthrough("common_core"),
		"VerifyRealMoneyPurchase":        passthrough("common_core"),
	}
	for name, handler := range operations {
		app.POST(operationPrefix+name, handler)
	}
	app.POST(operationPrefix+":operation", passthrough("athena"))
	app.POST("/fortnite/api/game/v2/profile/:accountId/dedicated_server/:operation", passthrough("athena"))
}

func passthrough(fallback string) server.Handler {
	return func(c *server.Ctx) {
		session, ok := open(c, profileIDOr(c, fallback))
		if !ok {
			return
		}
		session.ApplyProfileChanges(c)
	}
}

func queryProfile(c *server.Ctx) {
	session, ok := open(c, profileIDOr(c, "athena"))
	if !ok {
		return
	}
	if session.ProfileID == "athena" {
		if ver, err := utils.GetVersion(c.Header("User-Agent")); err == nil {
			session.Attributes()["season_num"] = float64(ver.Build)
		}
	}
	session.ApplyProfileChanges(c)
}

func readQuest(path string) map[string]any {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	quest := map[string]any{}
	if json.Unmarshal(data, &quest) != nil {
		return nil
	}
	return quest
}

func newQuest(templateID, bundleID string, objectives map[string]any) map[string]any {
	now := utils.ISO()
	attributes := map[string]any{
		"creation_time":                 now,
		"level":                         float64(-1),
		"item_seen":                     false,
		"playlists":                     []any{},
		"sent_new_notification":         true,
		"challenge_bundle_id":           bundleID,
		"xp_reward_scalar":              float64(1),
		"challenge_linked_quest_given":  "",
		"quest_pool":                    "",
		"quest_state":                   "Active",
		"bucket":                        "",
		"last_state_change_time":        now,
		"challenge_linked_quest_parent": "",
		"max_level_bonus":               float64(0),
		"xp":                            float64(0),
		"quest_rarity":                  "uncommon",
		"favorite":                      false,
	}
	for key, value := range objectives {
		attributes[key] = value
	}
	return map[string]any{"templateId": templateID, "attributes": attributes, "quantity": float64(1)}
}

func objectiveStates(objectives []any, useStage bool) map[string]any {
	states := map[string]any{}
	for _, raw := range objectives {
		objective := utils.Map(raw)
		value := float64(0)
		if useStage {
			value = utils.Num(objective["Stage"])
		}
		states["completion_"+utils.Str(objective["BackendName"])] = value
	}
	return states
}

func weeklyBundle(build int) map[string]any {
	dir := filepath.Join(weeklyDir, fmt.Sprintf("Season%d", build))
	files, err := os.ReadDir(dir)
	if err != nil || len(files) == 0 {
		return nil
	}
	return readQuest(filepath.Join(dir, files[0].Name()))
}

func addWeeklies(session *Session, build int, multiUpdate *[]any) {
	bundle := weeklyBundle(build)
	if bundle == nil {
		return
	}
	items := session.Items()
	name := utils.Str(bundle["Name"])
	bundleID := "ChallengeBundle:" + name

	if objectives := utils.Arr(bundle["Objectives"]); objectives != nil {
		quest := newQuest(name, bundleID, objectiveStates(objectives, true))
		items[name] = quest
		*multiUpdate = append(*multiUpdate, Change{"changeType": "itemAdded", "itemId": name, "item": quest})
		return
	}

	var granted []any
	for _, raw := range utils.Arr(bundle["Objects"]) {
		object := utils.Map(raw)
		templateID := utils.Str(object["Name"])
		if templateID == "" || items[templateID] != nil {
			continue
		}
		quest := newQuest(templateID, bundleID, objectiveStates(utils.Arr(object["Objectives"]), false))
		items[templateID] = quest
		granted = append(granted, templateID)
		*multiUpdate = append(*multiUpdate, Change{"changeType": "itemAdded", "itemId": templateID, "item": quest})
	}
	if items[bundleID] == nil && len(granted) > 0 {
		bundleItem := map[string]any{
			"templateId": bundleID,
			"attributes": map[string]any{
				"has_unlock_by_completion":      false,
				"num_quests_completed":          float64(0),
				"level":                         float64(0),
				"grantedquestinstanceids":       granted,
				"item_seen":                     true,
				"max_allowed_bundle_level":      float64(0),
				"num_granted_bundle_quests":     float64(len(granted)),
				"max_level_bonus":               float64(0),
				"challenge_bundle_schedule_id":  utils.Str(bundle["ChallengeBundleSchedule"]),
				"num_progress_quests_completed": float64(0),
				"xp":                            float64(0),
				"favorite":                      false,
			},
			"quantity": float64(1),
		}
		items[bundleID] = bundleItem
		*multiUpdate = append(*multiUpdate, Change{"changeType": "itemAdded", "itemId": bundleID, "item": bundleItem})
	}
}

func addDailies(session *Session, multiUpdate *[]any) {
	files, err := os.ReadDir(repeatablesDir)
	if err != nil {
		return
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name() < files[j].Name() })
	if len(files) > dailyQuestCount {
		files = files[:dailyQuestCount]
	}
	items := session.Items()
	for _, file := range files {
		content := readQuest(filepath.Join(repeatablesDir, file.Name()))
		if content == nil {
			continue
		}
		templateID := "Quest:" + utils.Str(content["Name"])
		owned := false
		for _, item := range items {
			if utils.Str(utils.Path(item, "templateId")) == templateID {
				owned = true
				break
			}
		}
		if owned {
			continue
		}
		objectives := utils.Arr(utils.Path(content, "Properties", "Objectives"))
		if len(objectives) == 0 {
			continue
		}
		quest := newQuest(templateID, "", objectiveStates(objectives[:1], false))
		id := utils.UUID()
		items[id] = quest
		*multiUpdate = append(*multiUpdate, Change{"changeType": "itemAdded", "itemId": id, "item": quest})
	}
}

func clientQuestLogin(c *server.Ctx) {
	profileID := profileIDOr(c, "athena")
	session, ok := open(c, profileID)
	if !ok {
		return
	}
	ver, err := utils.GetVersion(c.Header("User-Agent"))
	if err != nil {
		c.JSON(emptyResponse(profileID))
		return
	}

	base := session.Revision()
	multiUpdate := []any{}
	if config.Get().Weekly {
		addWeeklies(session, ver.Build, &multiUpdate)
	}
	if ver.Build <= lastDailyQuestSet {
		addDailies(session, &multiUpdate)
	}

	session.Bump()
	if err := database.SaveProfile(session.AccountID, "athena", session.Profile); err != nil {
		c.Error(err)
		return
	}
	c.JSON(O{
		{"profileRevision", session.Revision()},
		{"profileId", profileID},
		{"profileChangesBaseRevision", base},
		{"profileChanges", []any{}},
		{"profileCommandRevision", session.CommandRevision()},
		{"serverTime", utils.ISO()},
		{"multiUpdate", multiUpdate},
		{"responseVersion", 1},
	})
}

func deepCopy(value any) any {
	data, _ := json.Marshal(value)
	var out any
	_ = json.Unmarshal(data, &out)
	return out
}

func loadoutKey(index int) string { return fmt.Sprintf("Evora%d-loadout", index-1) }

func setLoadoutAt(attributes map[string]any, index int, key string) {
	loadouts := utils.Arr(attributes["loadouts"])
	for len(loadouts) <= index {
		loadouts = append(loadouts, nil)
	}
	loadouts[index] = key
	attributes["loadouts"] = loadouts
}

func copyCosmeticLoadout(c *server.Ctx) {
	session, ok := open(c, profileIDOr(c, "athena"))
	if !ok {
		return
	}
	body := c.BindJSON()
	sourceIndex := int(utils.Num(body["sourceIndex"]))
	targetIndex := int(utils.Num(body["targetIndex"]))
	newName := utils.Str(body["optNewNameForTarget"])

	items := session.Items()
	attributes := session.Attributes()
	sandbox := session.Item("sandbox_loadout")
	if sandbox == nil {
		c.JSON(O{{"error", "missing sandbox_loadout"}}, 400)
		return
	}
	sandboxAttributes := utils.EnsureMap(sandbox, "attributes")

	if sourceIndex == 0 {
		key := loadoutKey(targetIndex)
		if items[key] == nil {
			items[key] = deepCopy(sandbox)
		}
		target := utils.Map(items[key])
		targetAttributes := utils.EnsureMap(target, "attributes")
		if newName != "" {
			targetAttributes["locker_name"] = newName
		}
		sandboxAttributes["locker_slots_data"] = targetAttributes["locker_slots_data"]
		setLoadoutAt(attributes, targetIndex, key)
		attributes["active_loadout_index"] = float64(targetIndex)
		attributes["last_applied_loadout"] = key
	} else {
		key := loadoutKey(sourceIndex)
		source := utils.Map(items[key])
		if source == nil {
			c.JSON(O{{"error", "loadout not found"}}, 400)
			return
		}
		sourceAttributes := utils.EnsureMap(source, "attributes")
		attributes["active_loadout_index"] = float64(sourceIndex)
		attributes["last_applied_loadout"] = key
		sandboxAttributes["locker_slots_data"] = sourceAttributes["locker_slots_data"]
		name := sourceAttributes["locker_name"]
		copied := utils.Map(deepCopy(sandbox))
		utils.EnsureMap(copied, "attributes")["locker_name"] = name
		items[key] = copied
	}

	session.Bump()
	session.ApplyProfileChanges(c)
}

func applyVariants(session *Session, itemID string, updates []any) []any {
	items := session.Items()
	item := utils.Map(items[itemID])
	if item == nil {
		item = map[string]any{"attributes": map[string]any{"variants": []any{}}}
		items[itemID] = item
	}
	attributes := utils.EnsureMap(item, "attributes")
	variants := utils.Arr(attributes["variants"])
	for _, raw := range updates {
		update := utils.Map(raw)
		if !utils.Truthy(update["channel"]) || !utils.Truthy(update["active"]) {
			continue
		}
		found := false
		for _, existing := range variants {
			current := utils.Map(existing)
			if current != nil && current["channel"] == update["channel"] {
				current["active"] = update["active"]
				found = true
				break
			}
		}
		if !found {
			variants = append(variants, update)
		}
	}
	if variants == nil {
		variants = []any{}
	}
	attributes["variants"] = variants
	return variants
}

func equipBattleRoyaleCustomization(c *server.Ctx) {
	session, ok := open(c, profileIDOr(c, "athena"))
	if !ok {
		return
	}
	body := c.BindJSON()
	itemToSlot := utils.Str(body["itemToSlot"])
	slotName := utils.Str(body["slotName"])
	attributes := session.Attributes()

	if stat, ok := favoriteSlots[slotName]; ok {
		attributes[stat] = itemToSlot
	}

	if slotName == "Dance" || slotName == "ItemWrap" {
		stat, size := "favorite_itemwraps", wrapsPerLoadout
		if slotName == "Dance" {
			stat, size = "favorite_dance", dancesPerLoadout
		}
		slots := utils.Arr(attributes[stat])
		index := int(utils.Num(body["indexWithinSlot"]))
		if index == -1 {
			slots = make([]any, size)
			for i := range slots {
				slots[i] = itemToSlot
			}
		} else {
			for len(slots) <= index {
				slots = append(slots, nil)
			}
			slots[index] = itemToSlot
		}
		kept := []any{}
		for _, slot := range slots {
			if utils.Truthy(slot) {
				kept = append(kept, slot)
			}
		}
		attributes[stat] = kept
	}

	if updates, ok := body["variantUpdates"].([]any); ok {
		applyVariants(session, itemToSlot, updates)
	}
	session.ApplyProfileChanges(c)
}

func setBattleRoyaleBanner(c *server.Ctx) {
	session, ok := open(c, profileIDOr(c, "athena"))
	if !ok {
		return
	}
	body := c.BindJSON()
	attributes := session.Attributes()
	attributes["banner_icon"] = utils.Str(body["homebaseBannerIconId"])
	attributes["banner_color"] = utils.Str(body["homebaseBannerColorId"])
	session.ApplyProfileChanges(c)
}

func markItemSeen(c *server.Ctx) {
	session, ok := open(c, profileIDOr(c, "athena"))
	if !ok {
		return
	}
	base := session.Revision()
	changes := []any{}
	for _, raw := range utils.Arr(c.BindJSON()["itemIds"]) {
		itemID := utils.Str(raw)
		item := session.Item(itemID)
		if item == nil {
			continue
		}
		utils.EnsureMap(item, "attributes")["item_seen"] = true
		changes = append(changes, Change{
			"changeType":     "itemAttrChanged",
			"itemId":         itemID,
			"attributeName":  "item_seen",
			"attributeValue": true,
		})
	}
	session.Bump()
	if err := session.Save(); err != nil {
		c.Error(err)
		return
	}
	session.Respond(c, base, changes, []any{})
}

func findOffer(offerID string) map[string]any {
	data, err := os.ReadFile(creation.CatalogPath)
	if err != nil {
		return nil
	}
	var catalog map[string]any
	if json.Unmarshal(data, &catalog) != nil {
		return nil
	}
	for _, storefront := range utils.Arr(catalog["storefronts"]) {
		for _, entry := range utils.Arr(utils.Path(storefront, "catalogEntries")) {
			if utils.Str(utils.Path(entry, "offerId")) == offerID {
				return utils.Map(entry)
			}
		}
	}
	return nil
}

func purchaseCatalogEntry(c *server.Ctx) {
	profileID := profileIDOr(c, "athena")
	accountID := c.Param("accountId")
	profiles, err := database.LoadProfiles(accountID)
	if err != nil || utils.Map(profiles[profileID]) == nil {
		c.JSON(emptyResponse(profileID))
		return
	}
	athena := utils.Map(profiles["athena"])
	commonCore := utils.Map(profiles["common_core"])
	if athena == nil || commonCore == nil {
		c.JSON(O{})
		return
	}

	body := c.BindJSON()
	offerID := utils.Str(body["offerId"])
	quantity := utils.Num(body["purchaseQuantity"])
	if quantity <= 0 {
		quantity = 1
	}
	expectedPrice := utils.Num(body["expectedTotalPrice"])

	if findOffer(offerID) == nil {
		c.JSON(O{})
		return
	}

	changes, athenaChanges, lootItems := []any{}, []any{}, []any{}
	if strings.Contains(offerID, "Athena") {
		currency := utils.Map(utils.Path(commonCore, "items", "Currency:MtxPurchased"))
		if currency == nil || utils.Num(currency["quantity"]) < expectedPrice {
			c.JSON(O{})
			return
		}
		currency["quantity"] = utils.Num(currency["quantity"]) - expectedPrice
		item := map[string]any{
			"attributes": map[string]any{
				"favorite":        false,
				"item_seen":       false,
				"level":           float64(0),
				"max_level_bonus": float64(0),
				"rnd_sel_cnt":     float64(0),
				"variants":        []any{},
				"xp":              float64(0),
			},
			"quantity":   quantity,
			"templateId": offerID,
		}
		utils.EnsureMap(athena, "items")[offerID] = item
		athenaChanges = append(athenaChanges, Change{"changeType": "itemAdded", "itemId": offerID, "item": item})
		changes = append(changes, Change{"changeType": "itemQuantityChanged", "itemId": "Currency:MtxPurchased", "quantity": currency["quantity"]})
		lootItems = append(lootItems, Change{"itemType": offerID, "itemGuid": offerID, "itemProfile": "athena", "quantity": quantity})
	}

	bump(athena)
	bump(commonCore)
	profiles["athena"] = athena
	profiles["common_core"] = commonCore
	if err := database.SaveProfiles(accountID, profiles); err != nil {
		c.Error(err)
		return
	}

	commonRevision := utils.Num(commonCore["rvn"])
	athenaRevision := utils.Num(athena["rvn"])
	c.JSON(O{
		{"profileRevision", commonRevision},
		{"profileId", profileID},
		{"profileChangesBaseRevision", commonRevision - 1},
		{"profileChanges", changes},
		{"notifications", []O{{
			{"type", "CatalogPurchase"},
			{"primary", true},
			{"lootResult", O{{"items", lootItems}}},
		}}},
		{"profileCommandRevision", utils.Num(commonCore["commandRevision"])},
		{"serverTime", utils.ISO()},
		{"multiUpdate", []O{{
			{"profileRevision", athenaRevision},
			{"profileId", "athena"},
			{"profileChangesBaseRevision", athenaRevision - 1},
			{"profileChanges", athenaChanges},
			{"profileCommandRevision", utils.Num(athena["commandRevision"])},
		}}},
		{"responseVersion", 1},
	})
}

func redeemRealMoneyPurchases(c *server.Ctx) {
	session, ok := open(c, profileIDOr(c, "common_core"))
	if !ok {
		return
	}
	base := session.Revision()
	session.Bump()
	session.Respond(c, base, []any{}, []any{})
}

func removeGiftBox(c *server.Ctx) {
	session, ok := open(c, profileIDOr(c, "athena"))
	if !ok {
		return
	}
	body := c.BindJSON()
	items := session.Items()
	for _, raw := range utils.Arr(body["giftBoxItemIds"]) {
		delete(items, utils.Str(raw))
	}
	if id := utils.Str(body["giftBoxItemId"]); id != "" {
		delete(items, id)
	}
	session.Bump()
	session.ApplyProfileChanges(c)
}

func setAffiliateName(c *server.Ctx) {
	session, ok := open(c, profileIDOr(c, "common_core"))
	if !ok {
		return
	}
	attributes := session.Attributes()
	attributes["mtx_affiliate"] = utils.Str(c.BindJSON()["affiliateName"])
	attributes["mtx_affiliate_set_time"] = utils.ISO()
	session.Bump()
	session.ApplyProfileChanges(c)
}

func setCosmeticLockerBanner(c *server.Ctx) {
	profileID := profileIDOr(c, "athena")
	session, ok := open(c, "athena")
	if !ok {
		return
	}
	session.ProfileID = profileID
	base := session.Revision()
	body := c.BindJSON()
	locker := session.Item(utils.Str(body["lockerItem"]))
	if locker == nil {
		c.JSON(O{{"error", "locker not found"}}, 400)
		return
	}
	attributes := utils.EnsureMap(locker, "attributes")
	attributes["banner_color_template"] = utils.Str(body["bannerColorTemplateName"])
	attributes["banner_icon_template"] = utils.Str(body["bannerIconTemplateName"])

	if err := database.SaveProfile(session.AccountID, "athena", session.Profile); err != nil {
		c.Error(err)
		return
	}
	session.Respond(c, base, session.FullUpdate(), []any{})
}

func setCosmeticLockerName(c *server.Ctx) {
	session, ok := open(c, profileIDOr(c, "athena"))
	if !ok {
		return
	}
	base := session.Revision()
	body := c.BindJSON()
	lockerID := utils.Str(body["lockerItem"])
	locker := session.Item(lockerID)
	if locker == nil {
		c.JSON(O{{"error", "locker not found"}}, 400)
		return
	}
	utils.EnsureMap(locker, "attributes")["locker_name"] = utils.Str(body["name"])
	multiUpdate := []any{Change{
		"changeType": "itemAttrChanged",
		"itemId":     lockerID,
		"itemName":   locker["templateId"],
		"item":       locker,
	}}
	session.Bump()
	if err := session.Save(); err != nil {
		c.Error(err)
		return
	}
	session.Respond(c, base, session.FullUpdate(), multiUpdate)
}

func setCosmeticLockerSlot(c *server.Ctx) {
	session, ok := open(c, profileIDOr(c, "athena"))
	if !ok {
		return
	}
	base := session.Revision()
	body := c.BindJSON()
	locker := session.Item(utils.Str(body["lockerItem"]))
	if locker == nil {
		c.JSON(O{{"error", "locker not found"}}, 400)
		return
	}
	category := utils.Str(body["category"])
	itemToSlot := utils.Str(body["itemToSlot"])
	slots := utils.EnsureMap(utils.EnsureMap(utils.EnsureMap(locker, "attributes"), "locker_slots_data"), "slots")
	slot := utils.EnsureMap(slots, category)

	if category == "Dance" {
		dances := utils.Arr(slot["items"])
		if index, isNumber := body["slotIndex"].(float64); isNumber && index >= 0 && int(index) < len(dances) {
			dances[int(index)] = itemToSlot
		}
	} else {
		slot["items"] = []any{itemToSlot}
	}
	if itemToSlot == "" {
		slot["items"] = []any{""}
	}

	if updates, ok := body["variantUpdates"].([]any); ok && itemToSlot != "" {
		applyVariants(session, itemToSlot, updates)
	}

	session.Bump()
	if err := session.Save(); err != nil {
		c.Error(err)
		return
	}
	session.Respond(c, base, session.FullUpdate(), []any{})
}

func setHomebaseName(c *server.Ctx) {
	session, ok := open(c, profileIDOr(c, "common_public"))
	if !ok {
		return
	}
	base := session.Revision()
	name := utils.Str(c.BindJSON()["homebaseName"])
	attributes := session.Attributes()
	if name != "" {
		switch session.ProfileID {
		case "profile0":
			utils.EnsureMap(attributes, "homebase")["townName"] = name
		case "common_public":
			attributes["homebase_name"] = name
		}
	}
	session.Bump()
	if err := session.Save(); err != nil {
		c.Error(err)
		return
	}
	session.Respond(c, base, session.FullUpdate(), []any{})
}

func setItemFavoriteStatusBatch(c *server.Ctx) {
	session, ok := open(c, profileIDOr(c, "athena"))
	if !ok {
		return
	}
	base := session.Revision()
	body := c.BindJSON()
	statuses := utils.Arr(body["itemFavStatus"])
	for index, raw := range utils.Arr(body["itemIds"]) {
		item := session.Item(utils.Str(raw))
		if item == nil {
			continue
		}
		favorite := body["itemFavStatus"]
		if index < len(statuses) {
			favorite = statuses[index]
		}
		utils.EnsureMap(item, "attributes")["favorite"] = utils.Truthy(favorite)
	}
	session.Bump()
	if err := session.Save(); err != nil {
		c.Error(err)
		return
	}
	session.Respond(c, base, session.FullUpdate(), []any{})
}

func setRandomCosmeticLoadout(c *server.Ctx) {
	session, ok := open(c, profileIDOr(c, "athena"))
	if !ok {
		return
	}
	base := session.Revision()
	loadouts := 0
	for key := range session.Items() {
		if strings.HasSuffix(key, "-loadout") && key != "PRESET-loadout" {
			loadouts++
		}
	}
	session.Attributes()["active_loadout_index"] = float64(loadouts)
	session.Bump()
	if err := session.Save(); err != nil {
		c.Error(err)
		return
	}
	session.Respond(c, base, session.FullUpdate(), []any{})
}
