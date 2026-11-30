package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

var validDBName = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// OpenMySQL initializes a pooled MySQL/MariaDB connection and verifies connectivity.
func OpenMySQL(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := openAndPing(ctx, dsn)
	if err == nil {
		return db, nil
	}

	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1049 {
		if createErr := ensureDatabase(ctx, dsn); createErr != nil {
			return nil, fmt.Errorf("create missing database: %w (original ping error: %v)", createErr, err)
		}
		return openAndPing(ctx, dsn)
	}

	return nil, err
}

func normalizeDSN(dsn string) string {
	if strings.Contains(strings.ToLower(dsn), "collation=") {
		return dsn
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return dsn
	}
	cfg.Collation = "utf8mb4_unicode_ci"
	return cfg.FormatDSN()
}

func openAndPing(ctx context.Context, dsn string) (*sql.DB, error) {
	dsn = normalizeDSN(dsn)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	return db, nil
}

func ensureDatabase(ctx context.Context, dsn string) error {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return fmt.Errorf("parse dsn: %w", err)
	}
	dbName := cfg.DBName
	if dbName == "" {
		return fmt.Errorf("database name missing in DB_DSN")
	}
	if !validDBName.MatchString(dbName) {
		return fmt.Errorf("unsafe database name %q", dbName)
	}

	cfg.DBName = ""
	adminDB, err := openAndPing(ctx, cfg.FormatDSN())
	if err != nil {
		return err
	}
	defer adminDB.Close()

	_, err = adminDB.ExecContext(
		ctx,
		fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", dbName),
	)
	return err
}

// RunMigrations executes pending *.up.sql files from fsys in lexicographical order.
func RunMigrations(ctx context.Context, dsn string, fsys fs.FS) ([]string, error) {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse dsn for migrations: %w", err)
	}
	cfg.MultiStatements = true

	migDB, err := openAndPing(ctx, cfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("connect for migrations: %w", err)
	}
	defer migDB.Close()

	const createTrackingTable = `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(120) NOT NULL,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (version)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`
	if _, err := migDB.ExecContext(ctx, createTrackingTable); err != nil {
		return nil, fmt.Errorf("ensure schema_migrations table: %w", err)
	}

	entries, err := fs.Glob(fsys, "*.up.sql")
	if err != nil {
		return nil, fmt.Errorf("glob migration files: %w", err)
	}
	sort.Strings(entries)

	applied := make([]string, 0)
	for _, name := range entries {
		var exists int
		err := migDB.QueryRowContext(ctx, `SELECT 1 FROM schema_migrations WHERE version = ? LIMIT 1`, name).Scan(&exists)
		if err == nil {
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return applied, fmt.Errorf("check migration %s: %w", name, err)
		}

		rawSQL, err := fs.ReadFile(fsys, name)
		if err != nil {
			return applied, fmt.Errorf("read migration %s: %w", name, err)
		}

		sqlText := strings.TrimSpace(string(rawSQL))
		if sqlText != "" {
			if _, err := migDB.ExecContext(ctx, sqlText); err != nil {
				return applied, fmt.Errorf("execute migration %s: %w", name, err)
			}
		}

		if _, err := migDB.ExecContext(ctx, `INSERT INTO schema_migrations (version) VALUES (?)`, name); err != nil {
			return applied, fmt.Errorf("record migration %s: %w", name, err)
		}
		applied = append(applied, name)
	}

	return applied, nil
}

// ResetMigrations drops all tables in the target database so --reset-db always recovers cleanly even from partial migrations.
func ResetMigrations(ctx context.Context, dsn string, _ fs.FS) ([]string, error) {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse dsn for reset: %w", err)
	}
	dbName := cfg.DBName
	if !validDBName.MatchString(dbName) {
		return nil, fmt.Errorf("unsafe database name %q", dbName)
	}
	cfg.MultiStatements = true

	migDB, err := openAndPing(ctx, cfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("connect for reset: %w", err)
	}
	defer migDB.Close()

	rows, err := migDB.QueryContext(ctx, `SELECT table_name FROM information_schema.tables WHERE table_schema = ?`, dbName)
	if err != nil {
		return nil, fmt.Errorf("list tables for reset: %w", err)
	}
	var tables []string
	for rows.Next() {
		var tbl string
		if err := rows.Scan(&tbl); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan table name: %w", err)
		}
		tables = append(tables, tbl)
	}
	_ = rows.Close()

	if len(tables) == 0 {
		return nil, nil
	}

	if _, err := migDB.ExecContext(ctx, `SET FOREIGN_KEY_CHECKS = 0`); err != nil {
		return nil, fmt.Errorf("disable fk checks: %w", err)
	}
	defer func() { _, _ = migDB.ExecContext(context.Background(), `SET FOREIGN_KEY_CHECKS = 1`) }()

	reverted := make([]string, 0, len(tables))
	for _, tbl := range tables {
		if _, err := migDB.ExecContext(ctx, fmt.Sprintf("DROP TABLE IF EXISTS `%s`", strings.ReplaceAll(tbl, "`", "``"))); err != nil {
			return reverted, fmt.Errorf("drop table %s: %w", tbl, err)
		}
		reverted = append(reverted, tbl)
	}

	return reverted, nil
}
