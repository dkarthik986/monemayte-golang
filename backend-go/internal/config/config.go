package config

import (
	"bufio"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Port                 string
	AllowBeanOverride    bool
	MaxHTTPHeaderSize    string
	TomcatConnectionTimeout string
	LogCoyoteHTTP11      string
	LogTomcatNet         string
	DBURL                string
	DBDriverClassName    string
	DBUsername           string
	DBPassword           string
	HibernateDDLAuto     string
	ShowSQL              bool
	SwaggerAPIDocsPath   string
	SwaggerUIPath        string
	SwaggerServerURLs    []string
	JWTSecret            string
	JWTSecretBytes       []byte
	AccessExpiryMillis   int64
	RefreshExpiryMillis  int64
	AllowedOrigins       []string
	DailyReportSender    string
	DailyReportReceiver  string
	MailHost             string
	MailPort             string
	MailUsername         string
	MailPassword         string
	MailSMTPAuth         bool
	MailSMTPStartTLS     bool
	MailSMTPStartTLSRequired bool
	DailyReportCron      string
	MonthlyReportCron    string
	AppTimezone          string
	PenaltyType          string
	PenaltyValue         string
}

func Load() Config {
	loadDotEnv()

	secret := getEnv("JWT_SECRET", "Qm9vazEyMyQhQGZqZzEyMyQhQGZqZzEyMyQhQGZqZzEyMyQhQGZqZzEyMyQhQGZqZw==")
	decoded, _ := base64.StdEncoding.DecodeString(secret)

	return Config{
		Port:                    getEnv("PORT", "8080"),
		AllowBeanOverride:       getEnvBool("SPRING_MAIN_ALLOW_BEAN_DEFINITION_OVERRIDING", true),
		MaxHTTPHeaderSize:       getEnv("SERVER_MAX_HTTP_HEADER_SIZE", "64KB"),
		TomcatConnectionTimeout: getEnv("SERVER_TOMCAT_CONNECTION_TIMEOUT", "30s"),
		LogCoyoteHTTP11:         getEnv("LOGGING_LEVEL_ORG_APACHE_COYOTE_HTTP11", "DEBUG"),
		LogTomcatNet:            getEnv("LOGGING_LEVEL_ORG_APACHE_TOMCAT_UTIL_NET", "DEBUG"),
		DBURL:                   getEnv("DB_URL", "jdbc:mysql://localhost:3306/money_mate?useSSL=false&allowPublicKeyRetrieval=true&serverTimezone=UTC"),
		DBDriverClassName:       getEnv("DB_DRIVER_CLASS_NAME", "com.mysql.cj.jdbc.Driver"),
		DBUsername:              getEnv("DB_USERNAME", "root"),
		DBPassword:              getEnv("DB_PASSWORD", "rootroot"),
		HibernateDDLAuto:        getEnv("HIBERNATE_DDL_AUTO", "none"),
		ShowSQL:                 getEnvBool("SHOW_SQL", false),
		SwaggerAPIDocsPath:      getEnv("SWAGGER_API_DOCS_PATH", "/v3/api-docs"),
		SwaggerUIPath:           getEnv("SWAGGER_UI_PATH", "/swagger-ui.html"),
		SwaggerServerURLs:       splitCSV(getEnv("SWAGGER_SERVER_URLS", "http://localhost:8080")),
		JWTSecret:               secret,
		JWTSecretBytes:          decoded,
		AccessExpiryMillis:      getEnvInt64("JWT_ACCESS_EXPIRATION", 1800000),
		RefreshExpiryMillis:     getEnvInt64("JWT_REFRESH_EXPIRATION", 604800000),
		AllowedOrigins:          splitCSV(getEnv("FRONTEND_ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000")),
		DailyReportSender:       getEnv("DAILY_REPORT_SENDER", ""),
		DailyReportReceiver:     getEnv("DAILY_REPORT_RECEIVER", ""),
		MailHost:                getEnv("MAIL_HOST", "smtp.gmail.com"),
		MailPort:                getEnv("MAIL_PORT", "587"),
		MailUsername:            getEnv("MAIL_USERNAME", ""),
		MailPassword:            getEnv("MAIL_PASSWORD", ""),
		MailSMTPAuth:            getEnvBool("MAIL_SMTP_AUTH", true),
		MailSMTPStartTLS:        getEnvBool("MAIL_SMTP_STARTTLS", true),
		MailSMTPStartTLSRequired:getEnvBool("MAIL_SMTP_STARTTLS_REQUIRED", true),
		DailyReportCron:         getEnv("DAILY_REPORT_CRON", "59 59 23 * * *"),
		MonthlyReportCron:       getEnv("MONTHLY_REPORT_CRON", "59 59 23 L * *"),
		AppTimezone:             getEnv("APP_TIMEZONE", "Asia/Calcutta"),
		PenaltyType:             getEnv("PENALTY_TYPE", "FLAT"),
		PenaltyValue:            getEnv("PENALTY_VALUE", "100"),
	}
}

func loadDotEnv() {
	candidates := []string{".env", filepath.Join("backend-go", ".env")}
	for _, candidate := range candidates {
		file, err := os.Open(candidate)
		if err != nil {
			continue
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}

			key, value, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}

			key = strings.TrimSpace(key)
			if key == "" || os.Getenv(key) != "" {
				continue
			}

			value = strings.TrimSpace(value)
			value = strings.Trim(value, `"'`)
			_ = os.Setenv(key, value)
		}
		return
	}
}

func getEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}

	var value int64
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return fallback
		}
		value = value*10 + int64(ch-'0')
	}
	return value
}

func getEnvBool(key string, fallback bool) bool {
	raw := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	switch raw {
	case "true", "1", "yes", "y", "on":
		return true
	case "false", "0", "no", "n", "off":
		return false
	case "":
		return fallback
	default:
		return fallback
	}
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
