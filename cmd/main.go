package main

import (
	"tchat/internals/config"
	"tchat/internals/server"
)

func main() {
	config.Load(".env")
	srv := server.NewChatServer(config.Cfg.Port)
	srv.Run()
}
