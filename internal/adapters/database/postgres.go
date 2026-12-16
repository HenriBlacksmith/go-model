package database

import (
	"context"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func OpenPostgres(ctx context.Context, dsn string, poolSize, poolRecycle int) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, fmt.Errorf("open postgres database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get postgres connection pool: %w", err)
	}
	sqlDB.SetMaxOpenConns(poolSize)
	sqlDB.SetMaxIdleConns(poolSize)
	sqlDB.SetConnMaxLifetime(time.Duration(poolRecycle) * time.Second)
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()

		return nil, fmt.Errorf("ping postgres database: %w", err)
	}
	if err := db.WithContext(ctx).AutoMigrate(&userRecord{}); err != nil {
		_ = sqlDB.Close()

		return nil, fmt.Errorf("migrate database schema: %w", err)
	}
	if err := installUserEventsTrigger(db.WithContext(ctx)); err != nil {
		_ = sqlDB.Close()

		return nil, fmt.Errorf("install user event trigger: %w", err)
	}

	return db, nil
}

func installUserEventsTrigger(db *gorm.DB) error {
	if err := db.Exec(`
		CREATE OR REPLACE FUNCTION user_events() RETURNS TRIGGER AS $$
		DECLARE
			record_data JSON;
		BEGIN
			IF TG_OP = 'DELETE' THEN
				record_data = row_to_json(OLD);
			ELSE
				record_data = row_to_json(NEW);
			END IF;
			PERFORM pg_notify('user_events', json_build_object('action', TG_OP, 'data', record_data)::text);
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql;
	`).Error; err != nil {
		return err
	}

	return db.Exec(`
		DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1
				FROM pg_trigger
				WHERE tgname = 'user_events_trigger'
					AND tgrelid = 'users'::regclass
					AND NOT tgisinternal
			) THEN
				EXECUTE 'CREATE TRIGGER user_events_trigger
					AFTER INSERT OR UPDATE OR DELETE ON users
					FOR EACH ROW EXECUTE FUNCTION user_events()';
			END IF;
		END;
		$$;
	`).Error
}
