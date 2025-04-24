package ioc

import (
	"github.com/inannan423/leaforum/internal/repository/dao"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	// Connect to the MySQL database (on Kubernetes, the service name is leaforum)
	db, err := gorm.Open(mysql.Open("root:root@tcp(localhost:3306)/leaforum"), &gorm.Config{})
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
