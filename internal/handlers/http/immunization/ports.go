package immunization

import (
	"context"

	domainimmunization "growth-tracker/internal/domain/immunization"
	dtoimmunization "growth-tracker/internal/dto/immunization"
)

type Service interface {
	List(ctx context.Context, actor domainimmunization.Actor, childID string) (dtoimmunization.View, error)
	Record(ctx context.Context, userID, childID string, input dtoimmunization.RecordInput) ([]dtoimmunization.RecordView, error)
	Update(ctx context.Context, userID, childID, recordID string, input dtoimmunization.UpdateInput) (dtoimmunization.RecordView, error)
	Delete(ctx context.Context, userID, childID, recordID string) error
}
