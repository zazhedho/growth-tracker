package immunization

import (
	"context"
	"time"

	domainchild "growth-tracker/internal/domain/child"
	domainimmunization "growth-tracker/internal/domain/immunization"
)

type Repository interface {
	ActiveCatalog(ctx context.Context) (domainimmunization.Catalog, error)
	ChildState(ctx context.Context, childID string) ([]domainimmunization.Record, map[string]string, error)
	CreateRecords(ctx context.Context, userID, childID string, records []domainimmunization.Record, choices map[string]string) ([]domainimmunization.Record, error)
	UpdateRecord(ctx context.Context, userID, childID, recordID string, given time.Time, place, note *string) (domainimmunization.Record, error)
	DeleteRecord(ctx context.Context, userID, childID, recordID string) error
}

type ChildFinder interface {
	FindChild(ctx context.Context, actor domainimmunization.Actor, childID string) (domainchild.Child, error)
}
