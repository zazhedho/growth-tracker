package router

import (
	routerchild "growth-tracker/internal/router/child"
	routerfamily "growth-tracker/internal/router/family"
	routerlocation "growth-tracker/internal/router/location"
	routermeasurement "growth-tracker/internal/router/measurement"
	routermedia "growth-tracker/internal/router/media"
	routermilestone "growth-tracker/internal/router/milestone"
	"growth-tracker/internal/router/module"
)

func modules(d module.Deps) []module.Entry {
	children := routerchild.Wire(d)
	return []module.Entry{
		{Name: "child", Register: routerchild.Bind(children)},
		{Name: "family", Register: routerfamily.Register},
		{Name: "location", Register: routerlocation.Register},
		{Name: "measurement", Register: routermeasurement.Bind(children)},
		{Name: "media", Register: routermedia.Register},
		{Name: "milestone", Register: routermilestone.Bind(children)},
	}
}
