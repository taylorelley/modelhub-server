package migrations

import (
	"context"

	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/uptrace/bun"
)

func init() {
	Migrations.MustRegister(func(ctx context.Context, db *bun.DB) error {
		tags := []database.Tag{
			{Name: "internet", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Internet", I18nKey: "org_industry_internet", BuiltIn: true},
			{Name: "finance", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Finance", I18nKey: "org_industry_finance", BuiltIn: true},
			{Name: "healthcare", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Healthcare", I18nKey: "org_industry_healthcare", BuiltIn: true},
			{Name: "education", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Education", I18nKey: "org_industry_education", BuiltIn: true},
			{Name: "manufacturing", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Manufacturing", I18nKey: "org_industry_manufacturing", BuiltIn: true},
			{Name: "transportation", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Transportation", I18nKey: "org_industry_transportation", BuiltIn: true},
			{Name: "energy", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Energy", I18nKey: "org_industry_energy", BuiltIn: true},
			{Name: "agriculture", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Agriculture", I18nKey: "org_industry_agriculture", BuiltIn: true},
			{Name: "retail", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Retail", I18nKey: "org_industry_retail", BuiltIn: true},
			{Name: "media", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Media", I18nKey: "org_industry_media", BuiltIn: true},
			{Name: "telecom", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Telecom", I18nKey: "org_industry_telecom", BuiltIn: true},
			{Name: "legal", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Legal", I18nKey: "org_industry_legal", BuiltIn: true},
			{Name: "government", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Government", I18nKey: "org_industry_government", BuiltIn: true},
			{Name: "real_estate", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Real Estate", I18nKey: "org_industry_real_estate", BuiltIn: true},
			{Name: "biotech", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Biotech", I18nKey: "org_industry_biotech", BuiltIn: true},
			{Name: "semiconductor", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Semiconductor", I18nKey: "org_industry_semiconductor", BuiltIn: true},
			{Name: "automotive", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Automotive", I18nKey: "org_industry_automotive", BuiltIn: true},
			{Name: "game", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Gaming", I18nKey: "org_industry_game", BuiltIn: true},
			{Name: "cybersecurity", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Cybersecurity", I18nKey: "org_industry_cybersecurity", BuiltIn: true},
			{Name: "other", Category: "industry", Group: "industry", Scope: "organization", ShowName: "Other", I18nKey: "org_industry_other", BuiltIn: true},
		}

		for _, tag := range tags {
			exists, err := db.NewSelect().Model((*database.Tag)(nil)).
				Where("name = ? AND category = ? AND scope = ?", tag.Name, tag.Category, tag.Scope).
				Exists(ctx)
			if err != nil {
				return err
			}
			if exists {
				continue
			}
			_, err = db.NewInsert().Model(&tag).Exec(ctx)
			if err != nil {
				return err
			}
		}
		return nil
	}, func(ctx context.Context, db *bun.DB) error {
		return nil
	})
}
