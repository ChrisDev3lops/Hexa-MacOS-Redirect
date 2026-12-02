package routes

import (
	"net/http"
	"os"
	"strconv"

	"evora/src/config"
	"evora/src/server"
)

func redirect(app *server.App) {
	app.GET("/evora/redirect/macos", func(c *server.Ctx) {
		data, err := os.ReadFile(config.Get().MacRedirectPath)
		if err != nil {
			c.JSON(O{{"error", "The macOS redirect has not been built. Run make in redirect/macos."}}, http.StatusNotFound)
			return
		}
		c.SetHeader("X-Evora-Sha256", sha256hex(data))
		c.SetHeader("Content-Disposition", `attachment; filename="libEvoraRedirect.dylib"`)
		c.SetHeader("Content-Length", strconv.Itoa(len(data)))
		c.Raw(data, "application/octet-stream")
	})
}
