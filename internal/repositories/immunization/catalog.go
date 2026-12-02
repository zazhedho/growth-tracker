package immunization

import (
	"context"

	"gorm.io/gorm"

	domainimmunization "growth-tracker/internal/domain/immunization"
)

type doseRow struct {
	VaccineCode string
	SeriesCode  string
	DoseNumber  int
	DoseLabel   string
	Timing      string
	AfterDose   int
	Recommended domainimmunization.Duration  `gorm:"embedded;embeddedPrefix:recommended_"`
	Interval    domainimmunization.Duration  `gorm:"embedded;embeddedPrefix:min_interval_"`
	Every       domainimmunization.Duration  `gorm:"embedded;embeddedPrefix:every_"`
	LateAfter   *domainimmunization.Duration `gorm:"embedded;embeddedPrefix:late_after_"`
	MaxAge      *domainimmunization.Duration `gorm:"embedded;embeddedPrefix:max_age_"`
	Notes       string
	SourceRef   string
}

func (r *Repository) ActiveCatalog(ctx context.Context) (domainimmunization.Catalog, error) {
	db := r.db.WithContext(ctx)
	var catalog domainimmunization.Catalog
	if err := db.Table("immunization_schedules").Where("is_active").Take(&catalog.Schedule).Error; err != nil {
		return catalog, err
	}
	id := catalog.Schedule.ID
	if err := db.Table("immunization_vaccines").Where("schedule_id = ?", id).Order("sort_order, code").Find(&catalog.Vaccines).Error; err != nil {
		return catalog, err
	}
	if err := db.Table("immunization_series").Where("schedule_id = ?", id).Order("code").Find(&catalog.Series).Error; err != nil {
		return catalog, err
	}
	for i := range catalog.Series {
		catalog.Series[i].MinAge, catalog.Series[i].MaxAge = optional(catalog.Series[i].MinAge), optional(catalog.Series[i].MaxAge)
	}
	var err error
	catalog.Doses, err = catalogDoses(db, id)
	if err != nil {
		return catalog, err
	}
	catalog.Combinations, err = catalogCombinations(db, id)
	return catalog, err
}

func catalogDoses(db *gorm.DB, scheduleID string) ([]domainimmunization.Dose, error) {
	var rows []doseRow
	err := db.Raw(`
		SELECT d.*, s.vaccine_code, s.code AS series_code, d.after_dose_number AS after_dose,
			COALESCE(d.recommended_age_value, d.start_age_value) AS recommended_value,
			COALESCE(d.recommended_age_unit, d.start_age_unit) AS recommended_unit
		FROM immunization_doses d JOIN immunization_series s ON s.id = d.series_id
		WHERE s.schedule_id = ? ORDER BY d.sort_order, d.dose_number`, scheduleID).Scan(&rows).Error
	doses := make([]domainimmunization.Dose, 0, len(rows))
	for _, row := range rows {
		doses = append(doses, domainimmunization.Dose{
			VaccineCode: row.VaccineCode, SeriesCode: row.SeriesCode, Label: row.DoseLabel, DoseNumber: row.DoseNumber,
			Notes: row.Notes, SourceRef: row.SourceRef, LateAfter: optional(row.LateAfter), MaxAge: optional(row.MaxAge),
			Timing: domainimmunization.Timing{
				Kind: row.Timing, Recommended: row.Recommended, AfterDose: row.AfterDose, Interval: row.Interval, Every: row.Every,
			},
		})
	}
	return doses, err
}

// GORM fills embedded pointers with a zero value even when every column is NULL.
func optional(d *domainimmunization.Duration) *domainimmunization.Duration {
	if d == nil || d.Unit == "" {
		return nil
	}
	return d
}

func catalogCombinations(db *gorm.DB, scheduleID string) ([]domainimmunization.Combination, error) {
	var rows []struct{ Code, Label, VaccineCode string }
	err := db.Raw(`
		SELECT c.code, c.label, cc.vaccine_code
		FROM immunization_combinations c JOIN immunization_combination_components cc ON cc.combination_code = c.code
		WHERE cc.schedule_id = ? ORDER BY c.code, cc.vaccine_code`, scheduleID).Scan(&rows).Error
	var combinations []domainimmunization.Combination
	for _, row := range rows {
		last := len(combinations) - 1
		if last < 0 || combinations[last].Code != row.Code {
			combinations = append(combinations, domainimmunization.Combination{Code: row.Code, Label: row.Label})
			last++
		}
		combinations[last].Components = append(combinations[last].Components, row.VaccineCode)
	}
	return combinations, err
}
