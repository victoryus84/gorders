package repository

import (
	"strings"

	"gorm.io/gorm"
)

// loadCodeIDMap extrage perechi code -> id din orice tabelă, ignorând codurile goale
func loadCodeIDMap(db *gorm.DB, model any) (map[string]uint, error) {
	rows, err := db.Model(model).Select("id, code").Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultMap := make(map[string]uint)

	for rows.Next() {
		var id uint
		var code string

		if err := rows.Scan(&id, &code); err != nil {
			continue
		}

		cleanCode := strings.TrimSpace(code)
		if cleanCode != "" {
			resultMap[cleanCode] = id
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return resultMap, nil
}