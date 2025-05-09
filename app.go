package main

import (
	"github.com/gin-gonic/gin"
	events "github.com/inannan423/leaforum/internal/events/article"
	"github.com/inannan423/leaforum/ioc"
	"github.com/robfig/cron/v3"
)

type App struct {
	Server    *gin.Engine
	Consumers []events.Consumer
	Cron      *cron.Cron
	Search    ioc.SearchInitializer
}
