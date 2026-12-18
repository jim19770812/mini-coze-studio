/*
 * Copyright 2025 coze-dev Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package orm

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/coze-dev/coze-studio/backend/pkg/envkey"
	"github.com/coze-dev/coze-studio/backend/pkg/logs"
)

type DB = gorm.DB

// Config holds database connection and pool settings.
type Config struct {
	DBType          string
	DSN             string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// New creates a *DB from environment variables.
// DB_TYPE selects the driver ("mysql" default, "postgres", "sqlite").
// DB_DSN provides the connection string (falling back to MYSQL_DSN when DB_TYPE is "mysql").
func New() (*DB, error) {
	dbType := strings.ToLower(strings.TrimSpace(os.Getenv("DB_TYPE")))
	if dbType == "" {
		dbType = "mysql"
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" && dbType == "mysql" {
		dsn = os.Getenv("MYSQL_DSN")
	}

	db, err := Open(&Config{
		DBType:          dbType,
		DSN:             dsn,
		MaxIdleConns:    envkey.GetIntD("DB_MAX_IDLE_CONNS", envkey.GetIntD("MYSQL_MAX_IDLE_CONNS", 10)),
		MaxOpenConns:    envkey.GetIntD("DB_MAX_OPEN_CONNS", envkey.GetIntD("MYSQL_MAX_OPEN_CONNS", 100)),
		ConnMaxLifetime: time.Duration(envkey.GetIntD("DB_CONN_MAX_LIFETIME", envkey.GetIntD("MYSQL_CONN_MAX_LIFETIME", 3600))) * time.Second,
		ConnMaxIdleTime: time.Duration(envkey.GetIntD("DB_CONN_MAX_IDLE_TIME", envkey.GetIntD("MYSQL_CONN_MAX_IDLE_TIME", 600))) * time.Second,
	})
	if err != nil {
		return nil, err
	}

	if err := AutoMigrate(db); err != nil {
		return nil, fmt.Errorf("auto migrate failed: %w", err)
	}

	return db, nil
}

// Open initializes a *DB with the given Config.
func Open(cfg *Config) (*DB, error) {
	if cfg == nil {
		return nil, fmt.Errorf("orm config cannot be nil")
	}

	dialector, err := newDialector(cfg.DBType, cfg.DSN)
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(dialector)
	if err != nil {
		return nil, fmt.Errorf("%s open, dsn: %s, err: %w", cfg.DBType, cfg.DSN, err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		logs.Errorf("InitDB. db.DB() fail. err:%v", err)
		return nil, err
	}

	if cfg.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}
	if cfg.ConnMaxIdleTime > 0 {
		sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	}

	return db, nil
}

func newDialector(dbType, dsn string) (gorm.Dialector, error) {
	switch strings.ToLower(strings.TrimSpace(dbType)) {
	case "", "mysql":
		return mysql.Open(dsn), nil
	case "postgres", "postgresql":
		return postgres.Open(dsn), nil
	case "sqlite", "sqlite3":
		return sqlite.Open(dsn), nil
	default:
		return nil, fmt.Errorf("unsupported DB_TYPE: %q", dbType)
	}
}
