package main

import (
	"log"
	"tchat/internals/config"
	"tchat/internals/models"
	"tchat/internals/repository"
	"tchat/internals/server"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	config.Load(".env")
	db, err := gorm.Open(sqlite.Open(config.Cfg.DBPATH), &gorm.Config{})
	if err != nil {
		log.Fatal("cannot open the database internal server error")
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	db.Exec("PRAGMA journal_mode=WAL;")
	db.Exec("PRAGMA synchronous=NORMAL;")

	db.AutoMigrate(
		&models.User{},
		&models.Room{},
		&models.RoomMember{},
		&models.Message{},
	)

	// initilizing repositories
	usr_repo := repository.NewUserRepository(db)
	rooms_repo := repository.NewRoomRepository(db)
	room_member_repo := repository.NewRoomMemberRepository(db)
	message_repo := repository.NewMessageRepository(db)

	srv := server.NewChatServer(config.Cfg.Port, usr_repo, rooms_repo, room_member_repo, message_repo)
	srv.Run()
}
