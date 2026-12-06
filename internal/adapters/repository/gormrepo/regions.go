package gormrepo

import (
	"context"
	"errors"

	"github.com/theluxuryasia/api-backend-lap-go/internal/application/regions"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Regions struct{ DB *gorm.DB }

func (r Regions) List(ctx context.Context, level regions.Level, parent uint64) ([]regions.Entry, error) {
	entries := []regions.Entry{}
	err := r.DB.WithContext(ctx).Table("emsifa_regions").
		Where("parent_id = ? AND level = ? AND active = ?", parent, level, true).
		Order("code").Find(&entries).Error
	return entries, err
}

func (r Regions) Resolve(ctx context.Context, selected regions.Selection) (regions.Address, error) {
	var address regions.Address
	db := r.DB.WithContext(ctx)
	var err error
	if selected.Imported() {
		err = db.Table("emsifa_regions AS v").
			Select("p.name AS province, c.name AS city, d.name AS district, v.name AS village, v.id AS postal_id, v.postal_code").
			Joins("JOIN emsifa_regions AS d ON d.id = v.parent_id AND d.level = 3 AND d.active = TRUE").
			Joins("JOIN emsifa_regions AS c ON c.id = d.parent_id AND c.level = 2 AND c.active = TRUE").
			Joins("JOIN emsifa_regions AS p ON p.id = c.parent_id AND p.level = 1 AND p.active = TRUE").
			Where("v.id = ? AND v.level = 4 AND v.active = TRUE AND d.id = ? AND c.id = ? AND p.id = ?",
				selected.VillageID, selected.DistrictID, selected.CityID, selected.ProvinceID).
			Take(&address).Error
	} else {
		err = db.Table("master_subdistrict AS v").
			Select("p.prov_name AS province, c.city_name AS city, d.dis_name AS district, v.subdis_name AS village, pc.postal_id, LPAD(pc.postal_code, 5, '0') AS postal_code").
			Joins("JOIN master_district AS d ON d.dis_id = v.dis_id").
			Joins("JOIN master_city AS c ON c.city_id = d.city_id").
			Joins("JOIN master_province AS p ON p.prov_id = c.prov_id").
			Joins("LEFT JOIN master_postal_code AS pc ON pc.subdis_id = v.subdis_id AND pc.dis_id = d.dis_id AND pc.city_id = c.city_id AND pc.prov_id = p.prov_id AND pc.postal_code BETWEEN 1 AND 99999").
			Where("v.subdis_id = ? AND d.dis_id = ? AND c.city_id = ? AND p.prov_id = ?",
				selected.VillageID, selected.DistrictID, selected.CityID, selected.ProvinceID).
			Order("pc.postal_id").Take(&address).Error
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return address, regions.ErrNotFound
	}
	return address, err
}

func (r Regions) Import(ctx context.Context, entries []regions.Entry) error {
	if len(entries) == 0 {
		return errors.New("empty region import")
	}
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("emsifa_regions").Where("active = ?", true).Update("active", false).Error; err != nil {
			return err
		}
		return tx.Table("emsifa_regions").Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"code", "name", "parent_id", "level", "postal_code", "active"}),
		}).CreateInBatches(entries, 500).Error
	})
}
