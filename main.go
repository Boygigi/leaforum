package main

import (
	"fmt"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/inannan423/leaforum/internal/repository"
	"github.com/inannan423/leaforum/internal/repository/dao"
	"github.com/inannan423/leaforum/internal/service"
	"github.com/inannan423/leaforum/internal/web"
	"github.com/inannan423/leaforum/internal/web/middleware"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(mysql.Open("root:root@tcp(localhost:3306)/leaforum"), &gorm.Config{})
	if err != nil {
		// If error occurs, panic and exit the program
		panic("failed to connect to database")
	}

	err = dao.InitTables(db)
	if err != nil {
		panic("failed to initialize database tables")
	}

	ud := dao.NewUserDAO(db)
	repo := repository.NewUserRepository(ud)
	svc := service.NewUserService(repo)
	u := web.NewUserHandler(svc)

	server := gin.Default()

	server.Use(cors.New(cors.Config{
		AllowCredentials: true,                                         // Allow user to send cookies
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"}, // Allow headers
		AllowOriginFunc: func(origin string) bool {
			// If the origin is localhost, allow it
			if strings.HasPrefix(origin, "http://localhost:") {
				return true
			}
			// If the origin is my domain, allow it
			return strings.Contains(origin, "jetzihan.com")
		}, // Allow origins
		ExposeHeaders: []string{"x-jwt-token"}, // Expose headers, if don't set, the browser will not be able to access the headers
		MaxAge:        300,
	}))

	// UPDATE: Use the new JWT middleware instead of the session middleware
	// Set up session management, 16 is the maximum number of connections
	// tcp is the protocol, localhost:6379 is the address of the Redis server
	// "" is the password, "" is the database name, and the last two are the secret keys
	// The secret keys are used to encrypt the session data: Authentication Key、Encryption Key
	// The session data is stored in Redis, which is a key-value store
	// store, err := redis.NewStore(16, "tcp", "localhost:6379", "", "", []byte("Dg1d3KROzSj8xU38wgX4iwafeKeeoab6"), []byte("G3OU5HfQh0PR1o3gJxTL2URBySxSkhrx"))
	// if err != nil {
	// 	panic("failed to create redis store")
	// }
	// server.Use(sessions.Sessions("leaforum_sessions", store))
	// server.Use(middleware.NewLoginMiddlewareBuilder().IgnorePaths("/users/login", "/users/register").Build())
	server.Use(middleware.NewLoginJWTMiddlewareBuilder().IgnorePaths("/users/login", "/users/register").Build())

	u.RegisterUserRoutes(server)

	logo := `
 **       ********     **     ********   *******   *******   **     ** ****     ****
/**      /**/////     ****   /**/////   **/////** /**////** /**    /**/**/**   **/**
/**      /**         **//**  /**       **     //**/**   /** /**    /**/**//** ** /**
/**      /*******   **  //** /******* /**      /**/*******  /**    /**/** //***  /**
/**      /**////   **********/**////  /**      /**/**///**  /**    /**/**  //*   /**
/**      /**      /**//////**/**      //**     ** /**  //** /**    /**/**   /    /**
/********/********/**     /**/**       //*******  /**   //**//******* /**        /**
//////// //////// //      // //         ///////   //     //  ///////  //         // `

	fmt.Println(logo)
	fmt.Println("🍂 Welcome to Leaforum 🚀")

	// Run the server on port 8080
	if err := server.Run(":8080"); err != nil {
		panic("failed to run server")
	}
}
