package initialization

import (
	"fmt"
	"log"
	"net"
	"time"

	delivery "github.com/adhyttungga/go-grpc-practice/api/v1"
	pb "github.com/adhyttungga/go-grpc-practice/internal/pb"
	"github.com/adhyttungga/go-grpc-practice/internal/repository"
	"github.com/adhyttungga/go-grpc-practice/pkg/config"
	"google.golang.org/grpc"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func DBInit() (*gorm.DB, error) {
	var dialect gorm.Dialector

	gormConfig := &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", config.Config.DB.Host, config.Config.DB.Port, config.Config.DB.User, config.Config.DB.Password, config.Config.DB.Name)
	dialect = postgres.Open(dsn)

	db, err := gorm.Open(dialect, gormConfig)
	if err != nil {
		log.Println("error open connection to postgreSQL")
		return nil, fmt.Errorf("error to open: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("error: %v", err)
	}

	// SetMaxIdleConns sets the maximum number
	// of connections in the iddle connection pool.
	sqlDB.SetMaxIdleConns(20)

	// SetMaxOpenConns sets the maximum number
	// of open connections to the database.
	sqlDB.SetMaxOpenConns(100)

	// Pool time
	tm := time.Minute * time.Duration(20)

	// SetConnMaxLifetime sets the amount of
	// time a connection may be reused.
	sqlDB.SetConnMaxLifetime(tm)

	return db, nil
}

func ServerInit(db *gorm.DB) error {
	network := "tcp"
	address := fmt.Sprintf(":%s", config.Config.Port)
	listen, err := net.Listen(network, address)
	if err != nil {
		return fmt.Errorf("error to listen: %v", err)
	}

	defer listen.Close()

	grpcServer := grpc.NewServer()

	// register
	repo := repository.NewProductRepository(db)
	delivery := delivery.NewServer(repo)

	// put register server here
	pb.RegisterProductGapiServer(grpcServer, delivery)
	err = grpcServer.Serve(listen)
	if err != nil {
		return fmt.Errorf("error to server: %v", err)
	}

	return nil
}
