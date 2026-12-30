package connection

import (
	"context"
	"cy/vine/pkg/config"
	"database/sql"
	"fmt"
	"log"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	once sync.Once
	db   *gorm.DB
	err  error
)

// GetConnection Obtiene una conexión a base de datos
func GetConnection() *gorm.DB {

	once.Do(func() {
		db, err = getConnection()
		if err != nil || db == nil {
			log.Fatal("No puedo conectarme a la base de datos")
		}
	})
	return db
}

func GetPGConnection(db *gorm.DB) (*pgx.Conn, *sql.Conn, error) {

	var sqlDB *sql.DB

	if db == nil {
		sqlDB, err = GetConnection().DB()
	} else {
		sqlDB, err = db.DB()
	}

	if err != nil {
		return nil, nil, err
	}

	conn, err := sqlDB.Conn(context.Background())
	if err != nil {
		return nil, nil, err
	}

	// Extraer el *pgx.Conn nativo
	var pgxConn *pgx.Conn
	err = conn.Raw(func(driverConn interface{}) error {
		// Conversión: *stdlib.Conn -> *pgx.Conn
		stdlibConn := driverConn.(*stdlib.Conn) // Primero a stdlib.Conn
		pgxConn = stdlibConn.Conn()             // Luego a pgx.Conn
		return nil
	})
	if err != nil {
		conn.Close()
		return nil, nil, err
	}

	return pgxConn, conn, nil
}

// GetTransaction Obtiene una transacción a base de datos
func GetTransaction() *gorm.DB {
	return GetConnection().Begin()
}

func getConnection() (*gorm.DB, error) {

	conf := config.GetConfig()
	dbURL := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		conf.DBHost, conf.DBPort, conf.DBUser, conf.DBPassword, conf.DBName, conf.DBSSLMode)

	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Error),
		TranslateError: true,
	})
	if err != nil {
		panic("Error grave durante el intento de conexión a base de datos. Por favor, verifique la configuración que está utilizando")
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Println("Error de conexión a base de datos. ", err.Error())
	} else {
		log.Println("Conexión a Base de datos realizada exitosamente")
	}

	sqlDB.SetMaxIdleConns(conf.DBMaxIdleConns)
	sqlDB.SetMaxOpenConns(conf.DBMaxOpenConns)

	return db, err
}

// TestConnection Prueba conexión a base de datos.
func TestConnection() {
	GetConnection()
}
