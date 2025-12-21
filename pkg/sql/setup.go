package sql

import (
	"github.com/pkg/errors"
	"github.com/starclusterteam/go-starbox/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	ErrMysqlURLMissing = errors.Errorf("MYSQL_DSN is missing")

	db *gorm.DB
)

func Setup() error {
	dsn := config.String("MYSQL_DSN", "root:@tcp(127.0.0.1:3306)/stress_test_db?charset=utf8mb4&parseTime=True&loc=Local")
	if dsn == "" {
		return ErrMysqlURLMissing
	}

	logLevelStr := config.String("MYSQL_LOG_LEVEL", "silent")
	var logLevel logger.LogLevel
	switch logLevelStr {
	case "silent":
		logLevel = logger.Silent
	case "error":
		logLevel = logger.Error
	case "warn":
		logLevel = logger.Warn
	case "info":
		logLevel = logger.Info
	}

	d, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return errors.Wrap(err, "failed to connect to database")
	}

	db = d

	return nil
}
