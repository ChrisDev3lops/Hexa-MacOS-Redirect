package routes

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"evora/src/database"
	"evora/src/server"
	"evora/src/utils"
)

const (
	hotfixDir             = "static/hotfixes"
	legacyHotfixLength    = 59
	maxClientSettingsSize = 400000
)

func sha1hex(b []byte) string   { h := sha1.Sum(b); return hex.EncodeToString(h[:]) }
func sha256hex(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func clientSettingsDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		if d, err := os.UserConfigDir(); err == nil {
			base = d
		} else {
			base = "."
		}
	}
	dir := filepath.Join(base, "Evora", "ClientSettings")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func hotfixList(realLength bool) []O {
	out := []O{}
	files, err := os.ReadDir(hotfixDir)
	if err != nil {
		return out
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name() < files[j].Name() })
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		buf, err := os.ReadFile(filepath.Join(hotfixDir, f.Name()))
		if err != nil {
			continue
		}
		length := legacyHotfixLength
		if realLength {
			length = len(buf)
		}
		out = append(out, O{
			{"uniqueFilename", f.Name()},
			{"filename", f.Name()},
			{"hash", sha1hex(buf)},
			{"hash256", sha256hex(buf)},
			{"length", length},
			{"contentType", "application/octet-stream"},
			{"uploaded", utils.ISO()},
			{"storageType", "DSS"},
			{"doNotCache", false},
		})
	}
	return out
}

func cloudstorage(app *server.App) {
	app.GET("/fortnite/api/cloudstorage/system/config", func(c *server.Ctx) {
		c.JSON(hotfixList(true))
	})

	app.GET("/fortnite/api/cloudstorage/system", func(c *server.Ctx) {
		c.JSON(hotfixList(false))
	})

	app.GET("/fortnite/api/cloudstorage/system/:file", func(c *server.Ctx) {
		file := c.Param("file")
		if !strings.Contains(file, "Default") {
			c.JSON(emptyArr(), 404)
			return
		}
		files, _ := os.ReadDir(hotfixDir)
		for _, f := range files {
			if f.Name() == file {
				data, err := os.ReadFile(filepath.Join(hotfixDir, file))
				if err != nil {
					c.Error(err)
					return
				}
				c.Text(string(data))
				return
			}
		}
		c.JSON(O{})
	})

	app.GET("/fortnite/api/cloudstorage/user/:accountId/:file", func(c *server.Ctx) {
		user, _ := database.UserByID(c.Param("accountId"))
		if c.Param("file") != "ClientSettings.Sav" || user == nil {
			c.JSON(O{{"error", "File not found."}}, 404)
			return
		}
		path := filepath.Join(clientSettingsDir(), "ClientSettings-"+user.AccountID+".Sav")
		data, err := os.ReadFile(path)
		if err != nil {
			c.JSON(O{{"error", "File not found."}}, 404)
			return
		}
		c.Raw(data, "application/octet-stream")
	})

	app.GET("/fortnite/api/cloudstorage/user/:accountId", func(c *server.Ctx) {
		user, _ := database.UserByID(c.Param("accountId"))
		if user == nil {
			c.JSON(emptyArr())
			return
		}
		path := filepath.Join(clientSettingsDir(), "ClientSettings-"+user.AccountID+".Sav")
		data, err := os.ReadFile(path)
		if err != nil {
			c.JSON(emptyArr())
			return
		}
		st, _ := os.Stat(path)
		c.JSON([]O{{
			{"uniqueFilename", "ClientSettings.Sav"},
			{"filename", "ClientSettings.Sav"},
			{"hash", sha1hex(data)},
			{"hash256", sha256hex(data)},
			{"length", len(data)},
			{"contentType", "application/octet-stream"},
			{"uploaded", utils.ISOOf(st.ModTime())},
			{"storageType", "S3"},
			{"storageIds", O{}},
			{"accountId", user.AccountID},
			{"doNotCache", false},
		}})
	})

	app.PUT("/fortnite/api/cloudstorage/user/:accountId/:file", func(c *server.Ctx) {
		body := c.Body()
		if len(body) >= maxClientSettingsSize {
			c.JSON(O{{"error", "File too large."}}, 400)
			return
		}
		if c.Param("file") != "ClientSettings.Sav" {
			c.JSON(O{{"error", "Invalid file."}}, 400)
			return
		}
		id := filepath.Base(c.Param("accountId"))
		path := filepath.Join(clientSettingsDir(), "ClientSettings-"+id+".Sav")
		if err := os.WriteFile(path, body, 0o644); err != nil {
			c.Error(err)
			return
		}
		c.JSON(emptyArr())
	})
}
