package main

import (
	"log"

	"github.com/adhyttungga/go-grpc-practice/internal/model/entity"
	"github.com/adhyttungga/go-grpc-practice/pkg/initialization"
)

func main() {
	// initialize connection to DB
	db, err := initialization.DBInit()
	if err != nil {
		log.Fatal(err.Error())
	}

	_ = db.AutoMigrate(&entity.Product{})

	// initialize Server
	// put this part on the last
	// the process under this section will never hit
	err = initialization.ServerInit(db)
	if err != nil {
		log.Fatal(err.Error())
	}
}
