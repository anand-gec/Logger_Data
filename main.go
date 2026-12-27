package main

import (
	"demo/config"
	"demo/logger"
	"demo/router"
)

func main() {
	config.Init()
	config.Appconfig = config.GetConfig()
	logger.Init()
	logger.InfoLn("Logger Initialized Successfully")

	logger.InfoLn("Started Router Initializing")
	router.Init()
	logger.InfoLn("Router Initializing Successfully")

}
