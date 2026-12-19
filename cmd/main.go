package main

import (
	"parksysnc/internal/config"
	"parksysnc/internal/server"
)

func main() {
	// load environment variables
	cfg := config.LoadEnv()

	// connect to the database
	db := config.ConnectDB(cfg)

	// start the server
	server.StartServer(db, cfg)
}
