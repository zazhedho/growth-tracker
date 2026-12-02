package immunization

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	gormlogger "gorm.io/gorm/logger"

	domainchild "growth-tracker/internal/domain/child"
	domainimmunization "growth-tracker/internal/domain/immunization"
	repositoryshared "growth-tracker/internal/repositories/shared"
)

type Repository struct {
	db *gorm.DB
}

type seriesChoice struct {
	ChildID     string
	VaccineCode string
	SeriesCode  string
}

const recordsTable = "immunization_records"
const seriesTable = "immunization_child_series"
const byChild = "child_id = ?"
const byRecord = "id = ? AND child_id = ?"

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db.Session(&gorm.Session{Logger: gormlogger.Discard})}
}

func (r *Repository) FindChild(ctx context.Context, actor domainimmunization.Actor, childID string) (domainchild.Child, error) {
	var child domainchild.Child
	query := r.db.WithContext(ctx).Where("id = ?", childID)
	if !actor.CanListAny {
		query = query.Where(repositoryshared.ChildMembership, childID, actor.UserID)
	}
	err := query.Take(&child).Error
	return child, repositoryshared.NotFound(err, domainimmunization.ErrNotFound)
}

func (r *Repository) ChildState(ctx context.Context, childID string) ([]domainimmunization.Record, map[string]string, error) {
	var records []domainimmunization.Record
	var choices []seriesChoice
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(recordsTable).Where(byChild, childID).Order("vaccine_code, dose_number, occurrence").Find(&records).Error; err != nil {
			return err
		}
		return tx.Table(seriesTable).Where(byChild, childID).Find(&choices).Error
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	selected := make(map[string]string, len(choices))
	for _, choice := range choices {
		selected[choice.VaccineCode] = choice.SeriesCode
	}
	return records, selected, err
}

func (r *Repository) CreateRecords(ctx context.Context, userID, childID string, records []domainimmunization.Record, choices map[string]string) ([]domainimmunization.Record, error) {
	if len(records) == 0 {
		return nil, domainimmunization.ErrInvalid
	}
	created := append([]domainimmunization.Record(nil), records...)
	for i := range created {
		created[i].ChildID, created[i].CreatedBy, created[i].UpdatedBy = childID, userID, userID
	}
	err := r.write(ctx, userID, childID, func(tx *gorm.DB) error {
		if err := storeSeries(tx, childID, choices); err != nil {
			return err
		}
		if err := checkRecordOrder(tx, childID, created); err != nil {
			return err
		}
		return tx.Table(recordsTable).Create(&created).Error
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func storeSeries(tx *gorm.DB, childID string, choices map[string]string) error {
	for vaccine, series := range choices {
		result := tx.Exec(`
			INSERT INTO immunization_child_series (child_id, vaccine_code, series_code) VALUES (?, ?, ?)
			ON CONFLICT (child_id, vaccine_code) DO UPDATE SET series_code = EXCLUDED.series_code
			WHERE immunization_child_series.series_code = EXCLUDED.series_code`, childID, vaccine, series)
		if err := repositoryshared.Changed(result, domainimmunization.ErrInvalid); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) UpdateRecord(ctx context.Context, userID, childID, recordID string, given time.Time, place, note *string) (domainimmunization.Record, error) {
	var record domainimmunization.Record
	err := r.write(ctx, userID, childID, func(tx *gorm.DB) error {
		if err := tx.Table(recordsTable).Where(byRecord, recordID, childID).Take(&record).Error; err != nil {
			return repositoryshared.NotFound(err, domainimmunization.ErrNotFound)
		}
		record.GivenOn = given
		if err := checkRecordOrder(tx, childID, []domainimmunization.Record{record}); err != nil {
			return err
		}
		result := tx.Table(recordsTable).Model(&record).Clauses(clause.Returning{}).
			Where(byRecord, recordID, childID).
			Updates(map[string]any{"given_on": given, "place": place, "note": note, "updated_by": userID})
		return repositoryshared.Changed(result, domainimmunization.ErrNotFound)
	})
	return record, err
}

func (r *Repository) DeleteRecord(ctx context.Context, userID, childID, recordID string) error {
	return r.write(ctx, userID, childID, func(tx *gorm.DB) error {
		var record domainimmunization.Record
		result := tx.Table(recordsTable).Clauses(clause.Returning{}).
			Where(byRecord, recordID, childID).Delete(&record)
		if err := repositoryshared.Changed(result, domainimmunization.ErrNotFound); err != nil {
			return err
		}
		return tx.Table(seriesTable).Where("child_id = ? AND vaccine_code = ?", childID, record.VaccineCode).
			Where("NOT EXISTS (SELECT 1 FROM immunization_records WHERE child_id = ? AND vaccine_code = ?)", childID, record.VaccineCode).
			Delete(&seriesChoice{}).Error
	})
}

func (r *Repository) write(ctx context.Context, userID, childID string, change func(*gorm.DB) error) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var child domainchild.Child
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", childID).
			Where(repositoryshared.ChildMembership, childID, userID).Take(&child).Error
		if err != nil {
			return repositoryshared.NotFound(err, domainimmunization.ErrNotFound)
		}
		return change(tx)
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) || errors.Is(err, gorm.ErrCheckConstraintViolated) {
		return domainimmunization.ErrInvalid
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505", "23514", "22001":
			return domainimmunization.ErrInvalid
		}
	}
	return err
}

func checkRecordOrder(tx *gorm.DB, childID string, candidates []domainimmunization.Record) error {
	var records []domainimmunization.Record
	if err := tx.Table(recordsTable).Where(byChild, childID).Find(&records).Error; err != nil {
		return err
	}
	for _, candidate := range candidates {
		for _, existing := range records {
			if !candidate.InOrderWith(existing) {
				return domainimmunization.ErrInvalid
			}
		}
		records = append(records, candidate)
	}
	return nil
}
