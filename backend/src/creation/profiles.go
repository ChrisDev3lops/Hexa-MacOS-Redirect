package creation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"evora/src/utils"
)

const ProfilesDir = "src/resources/profiles"

func CreateProfiles(accountID string) (map[string]any, error) {
	files, err := os.ReadDir(ProfilesDir)
	if err != nil {
		return nil, err
	}
	profiles := map[string]any{}
	now := utils.ISO()
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(ProfilesDir, f.Name()))
		if err != nil {
			return nil, err
		}
		parsed := map[string]any{}
		if err := json.Unmarshal(data, &parsed); err != nil {
			return nil, err
		}
		parsed["_id"] = accountID
		parsed["accountId"] = accountID
		parsed["createdAt"] = now
		parsed["updatedAt"] = now
		if _, ok := parsed["commandRevision"]; !ok {
			parsed["commandRevision"] = float64(0)
		}
		profiles[strings.TrimSuffix(f.Name(), filepath.Ext(f.Name()))] = parsed
	}
	return profiles, nil
}

func emptySlots(characterVariants bool) map[string]any {
	character := map[string]any{"items": []any{}}
	if characterVariants {
		character["activeVariants"] = []any{map[string]any{"variants": []any{}}}
	}
	nulls := func(n int) []any { return make([]any, n) }
	blanks := func(n int) []any {
		a := make([]any, n)
		for i := range a {
			a[i] = ""
		}
		return a
	}
	return map[string]any{
		"Pickaxe":         map[string]any{"items": []any{"AthenaPickaxe:DefaultPickaxe"}, "activeVariants": []any{}},
		"Dance":           map[string]any{"items": blanks(6)},
		"Glider":          map[string]any{"items": []any{"AthenaGlider:DefaultGlider"}},
		"Character":       character,
		"Backpack":        map[string]any{"items": blanks(1), "activeVariants": []any{map[string]any{"variants": []any{}}}},
		"ItemWrap":        map[string]any{"items": blanks(7), "activeVariants": nulls(7)},
		"LoadingScreen":   map[string]any{"items": blanks(1), "activeVariants": nulls(1)},
		"MusicPack":       map[string]any{"items": blanks(1), "activeVariants": nulls(1)},
		"SkyDiveContrail": map[string]any{"items": blanks(1), "activeVariants": nulls(1)},
	}
}

func locker(name string, characterVariants bool) map[string]any {
	return map[string]any{
		"templateId": "CosmeticLocker:cosmeticlocker_athena",
		"attributes": map[string]any{
			"locker_slots_data":     map[string]any{"slots": emptySlots(characterVariants)},
			"use_count":             float64(0),
			"banner_icon_template":  "",
			"banner_color_template": "",
			"locker_name":           name,
			"item_seen":             false,
			"favorite":              false,
		},
		"quantity": float64(1),
	}
}

func CreateProfilesFromBearer(epic *EpicClient) (map[string]any, error) {
	athena, commonCore, err := epic.GetProfile()
	if err != nil {
		return nil, err
	}
	profiles := map[string]any{}
	if athena != nil {
		delete(athena, "_id")
		athena["version"] = "no_version"
		athena["rvn"] = float64(0)
		athena["commandRevision"] = float64(0)
		athena["wipeNumber"] = float64(0)
		stats := utils.EnsureMap(athena, "stats")
		attrs := utils.EnsureMap(stats, "attributes")
		attrs["past_seasons"] = []any{}
		attrs["loadouts"] = []any{"sandbox_loadout"}
		attrs["last_applied_loadout"] = "sandbox_loadout"
		attrs["active_loadout_index"] = float64(0)
		attrs["season_num"] = float64(12)
		attrs["book_purchased"] = true
		items := utils.EnsureMap(athena, "items")
		items["sandbox_loadout"] = locker("", false)
		items["Evora0-loadout"] = locker("Evora", true)
		profiles["athena"] = athena
	}
	if commonCore != nil {
		delete(commonCore, "_id")
		commonCore["version"] = "no_version"
		commonCore["rvn"] = float64(0)
		commonCore["commandRevision"] = float64(0)
		commonCore["wipeNumber"] = float64(0)
		profiles["common_core"] = commonCore
	}
	return profiles, nil
}
