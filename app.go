package main

import (
	"github.com/gin-gonic/gin"
	"github.com/inannan423/leaforum/ioc"
	"github.com/robfig/cron/v3"
)

type App struct {
	Server    *gin.Engine
	Consumers []ioc.Consumer
	Cron      *cron.Cron
	Search    ioc.SearchInitializer
}
