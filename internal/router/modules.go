package router

import (
	"context"
	"errors"

	domainchild "growth-tracker/internal/domain/child"
	domainshared "growth-tracker/internal/domain/shared"
	routerchild "growth-tracker/internal/router/child"
	routerfamily "growth-tracker/internal/router/family"
	routerlocation "growth-tracker/internal/router/location"
	routermeasurement "growth-tracker/internal/router/measurement"
	routermedia "growth-tracker/internal/router/media"
	routermilestone "growth-tracker/internal/router/milestone"
	"growth-tracker/internal/router/module"
	servicechild "growth-tracker/internal/services/child"
)

func modules(d module.Deps) []module.Entry {
	children := legacyChildFinder{routerchild.Wire(d)}
	return []module.Entry{
		{Name: "child", Register: routerchild.Register},
		{Name: "family", Register: routerfamily.Register},
		{Name: "location", Register: routerlocation.Register},
		{Name: "measurement", Register: routermeasurement.Bind(children)},
		{Name: "media", Register: routermedia.Register},
		{Name: "milestone", Register: routermilestone.Bind(children)},
	}
}

type legacyChildFinder struct {
	children *servicechild.Service
}

func (f legacyChildFinder) FindChild(ctx context.Context, userID, childID string) (domainchild.Child, error) {
	child, err := f.children.FindChild(ctx, userID, childID)
	if errors.Is(err, domainchild.ErrNotFound) {
		return child, domainshared.ErrNotFound
	}
	return child, err
}
