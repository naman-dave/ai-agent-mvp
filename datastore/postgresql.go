package datastore

import (
	"deploy/constants"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/spf13/viper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var PostgeSQLConn *gorm.DB

func ConnectPostgeSQL() error {
	if PostgeSQLConn != nil {
		return nil
	}
	host := viper.GetString(constants.POSTGRESQL_HOST)
	port := viper.GetString(constants.POSTGRESQL_PORT)
	dbName := viper.GetString(constants.POSTGRESQL_DATABASE_NAME)
	user := viper.GetString(constants.POSTGRESQL_USERNAME)
	password := viper.GetString(constants.POSTGRESQL_PASSWORD)
	dsn := fmt.Sprintf("host=%v user=%v password=%v dbname=%v port=%v sslmode=disable", host, user, password, dbName, port)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Got error when connect database, the error is '%v'", err)
		return errors.Join(err, errors.New("unable to connect to POSTGRESQLl db"))
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB from GORM: %v", err)
	}

	// Set the maximum number of concurrently open connections (total in-use + idle).
	sqlDB.SetMaxOpenConns(100)

	// Set the maximum number of idle connections.
	sqlDB.SetMaxIdleConns(50)

	// Set the maximum lifetime of a connection. If a connection is older than this,
	// it is automatically closed before reuse.
	sqlDB.SetConnMaxLifetime(time.Hour)
	PostgeSQLConn = db
	return nil
}
