package postgres

import (
	"database/sql"
	"embed"
	"errors"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/cmd/config"
	"github.com/golang-migrate/migrate/v4"
	migratepostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func New(cfg config.Config) (*gorm.DB, error) {
	sqlDB, err := sql.Open("pgx", cfg.PostgresDSN())
	if err != nil {
		return nil, errors.Join(errors.New("open postgres"), err)
	}

	if err := Migrate(sqlDB, cfg.DB.Name); err != nil {
		return nil, err
	}

	db, err := gorm.Open(
		postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
			DisableAutomaticPing: true,
			TranslateError:       true,
		},
	)
	if err != nil {
		_ = sqlDB.Close()
		return nil, errors.Join(errors.New("init gorm"), err)
	}

	RegisterULIDPlugin(db)

	return db, nil
}

func Migrate(db *sql.DB, dbName string) error {
	driver, err := migratepostgres.WithInstance(
		db, &migratepostgres.Config{
			DatabaseName: dbName,
		},
	)
	if err != nil {
		return errors.Join(errors.New("postgres migrate driver"), err)
	}

	source, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return errors.Join(errors.New("migrate source"), err)
	}
	defer source.Close()

	m, err := migrate.NewWithInstance("iofs", source, "postgres", driver)
	if err != nil {
		return errors.Join(errors.New("migrate init"), err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return errors.Join(errors.New("apply migrations"), err)
	}

	return nil
}
