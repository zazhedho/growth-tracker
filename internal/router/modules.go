package router

import (
	routerchild "growth-tracker/internal/router/child"
	routerfamily "growth-tracker/internal/router/family"
	routerlocation "growth-tracker/internal/router/location"
	routermeasurement "growth-tracker/internal/router/measurement"
	routermedia "growth-tracker/internal/router/media"
	routermilestone "growth-tracker/internal/router/milestone"
	"growth-tracker/internal/router/module"
	routersettings "growth-tracker/internal/router/settings"
)

var modules = []module.Entry{
	{Name: "child", Register: routerchild.Register},
	{Name: "family", Register: routerfamily.Register},
	{Name: "location", Register: routerlocation.Register},
	{Name: "measurement", Register: routermeasurement.Register},
	{Name: "media", Register: routermedia.Register},
	{Name: "milestone", Register: routermilestone.Register},
	{Name: "settings", Register: routersettings.Register},
}
