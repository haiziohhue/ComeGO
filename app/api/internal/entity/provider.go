package entity

import (
	"ComeGO/app/api/internal/entity/gen"

	"gorm.io/gorm"
)

func InjectDB(db *gorm.DB) *gen.Query {
	gen.SetDefault(db)
	return gen.Q
}
