package settings

import (
	httpsettings "growth-tracker/internal/handlers/http/settings"
	"growth-tracker/internal/router/module"
)

func wire(d module.Deps) *httpsettings.Handler {
	// authkit mounts the session routes only with Redis.
	return httpsettings.New(d.Config.App.Timezone, d.Redis != nil)
}
