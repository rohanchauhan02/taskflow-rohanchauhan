package database

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/config"
	"gorm.io/gorm"
)

func RunSeeders(db *gorm.DB, cfg config.ImmutableConfig) {
	files, err := os.ReadDir("database/seeders")
	if err != nil {
		log.Errorf("Could "+"not read seeders directory: %v", err)
		return
	}

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		path := filepath.Join("database/seeders", file.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			log.Errorf("Could "+"not read seed file %s: %v", file.Name(), err)
			continue
		}

		// Split by semicolon and execute each statement
		statements := strings.Split(string(content), ";")
		for _, stmt := range statements {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}
			if err := db.WithContext(context.Background()).Exec(stmt).Error; err != nil {
				log.Errorf("Could "+"not run seeder stmt in %s: %v", file.Name(), err)
				continue
			}
		}
		log.Infof("Seeder %s ran successfully", file.Name())
	}
}
