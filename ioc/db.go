package ioc

import (
	"github.com/inannan423/leaforum/internal/repository/dao"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {

	type Config struct {
		dsn string `yaml:"dsn"`
	}
	var cfg = Config{
		dsn: "root:root@tcp(localhost:3306)/leaforum", // default value
	}

	err := viper.UnmarshalKey("mysql", &cfg)
	if err != nil {
		panic(err)
	}

	// Connect to the MySQL database (on Kubernetes, the service name is leaforum)
	db, err := gorm.Open(mysql.Open(cfg.dsn), &gorm.Config{})
	// db, err := gorm.Open(mysql.Open("root:root@tcp(mysql-service:3306)/leaforum"), &gorm.Config{})
	if err != nil {
		// If error occurs, panic and exit the program
		panic("failed to connect to database")
	}

	err = dao.InitTables(db)
	if err != nil {
		panic("failed to initialize database tables")
	}
	return db
}
