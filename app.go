package main

import (
	"github.com/gin-gonic/gin"
	events "github.com/inannan423/leaforum/internal/events/article"
)

type App struct {
	Server    *gin.Engine
	Consumers []events.Consumer
}
