// Package database opens MySQL connections and applies the embedded schema.
package database

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"

	"eerouter/internal/config"
)

//go:embed schema.sql
var schemaSQL string

// Open creates the configured database when missing, applies the schema and
// returns a tuned *sql.DB. All timestamps are stored in UTC.
func Open(ctx context.Context, cfg config.MySQLConfig) (*sql.DB, error) {
	adminCfg := mysql.NewConfig()
	adminCfg.User = cfg.User
	adminCfg.Passwd = cfg.Password
	adminCfg.Net = "tcp"
	adminCfg.Addr = fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	adminCfg.ParseTime = true
	adminCfg.Loc = time.UTC
	adminCfg.Timeout = 10 * time.Second
	adminCfg.ReadTimeout = 30 * time.Second
	adminCfg.WriteTimeout = 30 * time.Second
	adminCfg.AllowNativePasswords = true

	adminDB, err := sql.Open("mysql", adminCfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("初始化 MySQL 连接失败: %w", err)
	}
	defer adminDB.Close()
	adminDB.SetMaxOpenConns(1)
	if err := adminDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("连接 MySQL(%s:%d) 失败: %w", cfg.Host, cfg.Port, err)
	}
	createSQL := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", cfg.Database)
	if _, err := adminDB.ExecContext(ctx, createSQL); err != nil {
		return nil, fmt.Errorf("创建数据库 %s 失败: %w", cfg.Database, err)
	}

	migrateCfg := adminCfg.Clone()
	migrateCfg.DBName = cfg.Database
	migrateCfg.MultiStatements = true
	migrateDB, err := sql.Open("mysql", migrateCfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("初始化迁移连接失败: %w", err)
	}
	defer migrateDB.Close()
	if _, err := migrateDB.ExecContext(ctx, schemaSQL); err != nil {
		return nil, fmt.Errorf("执行数据库结构初始化失败: %w", err)
	}

	appCfg := adminCfg.Clone()
	appCfg.DBName = cfg.Database
	appCfg.ParseTime = true
	appCfg.Loc = time.UTC
	appCfg.InterpolateParams = false
	db, err := sql.Open("mysql", appCfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("初始化应用数据库连接失败: %w", err)
	}
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetimeMinutes) * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("连接应用数据库失败: %w", err)
	}
	return db, nil
}

// Ping verifies that MySQL is reachable with the given settings without
// creating the database or applying the schema. It is used by the setup wizard.
func Ping(ctx context.Context, cfg config.MySQLConfig) error {
	c := mysql.NewConfig()
	c.User = cfg.User
	c.Passwd = cfg.Password
	c.Net = "tcp"
	c.Addr = fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	c.Timeout = 8 * time.Second
	c.AllowNativePasswords = true
	db, err := sql.Open("mysql", c.FormatDSN())
	if err != nil {
		return fmt.Errorf("初始化 MySQL 连接失败: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("连接 MySQL(%s:%d) 失败: %w", cfg.Host, cfg.Port, err)
	}
	return nil
}
