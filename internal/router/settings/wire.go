package settings

import (
	httpsettings "growth-tracker/internal/handlers/http/settings"
	"growth-tracker/internal/router/module"
)

func wire(d module.Deps) *httpsettings.Handler {
	return httpsettings.New(d.Config.App.Timezone)
}
