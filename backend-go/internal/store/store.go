package store

import (
	"fmt"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/karthik986/moneymate-go/internal/config"
)

func Open(cfg config.Config) (*gorm.DB, error) {
	dsn := normalizeMySQLDSN(cfg)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}
	return db, nil
}

func normalizeMySQLDSN(cfg config.Config) string {
	raw := cfg.DBURL
	raw = strings.TrimPrefix(raw, "jdbc:mysql://")
	if strings.Contains(raw, "@tcp(") {
		return raw
	}

	hostAndDB := raw
	query := ""
	if idx := strings.Index(raw, "?"); idx >= 0 {
		hostAndDB = raw[:idx]
		query = raw[idx+1:]
	}

	hostPort := hostAndDB
	database := ""
	if slash := strings.Index(hostAndDB, "/"); slash >= 0 {
		hostPort = hostAndDB[:slash]
		database = hostAndDB[slash+1:]
	}

	if query == "" {
		return fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=true", cfg.DBUsername, cfg.DBPassword, hostPort, database)
	}

	return fmt.Sprintf("%s:%s@tcp(%s)/%s?%s", cfg.DBUsername, cfg.DBPassword, hostPort, database, normalizeDriverQuery(query))
}

func normalizeDriverQuery(query string) string {
	params := []string{"parseTime=true"}
	for _, part := range strings.Split(query, "&") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		key, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}

		switch strings.ToLower(strings.TrimSpace(key)) {
		case "allowpublickeyretrieval":
			// Java JDBC-specific option; Go mysql driver does not support it.
			continue
		case "usessl":
			if strings.EqualFold(strings.TrimSpace(value), "false") {
				params = append(params, "tls=false")
			}
		case "servertimezone":
			if strings.EqualFold(strings.TrimSpace(value), "utc") {
				params = append(params, "loc=UTC")
			}
		default:
			params = append(params, fmt.Sprintf("%s=%s", strings.TrimSpace(key), strings.TrimSpace(value)))
		}
	}

	return strings.Join(params, "&")
}
