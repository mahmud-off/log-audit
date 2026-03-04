package mondb

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoConnctionConfig struct {
	Addr string
	Port string
	DB   string
}

func NewMongoConnection(cfg *MongoConnctionConfig) (*mongo.Client, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(fmt.Sprintf("mongodb://%s:%s/%s", cfg.Addr, cfg.Port, cfg.DB)))
	err = pingMongo(client)
	if err != nil {
		return nil, err
	}

	return client, err
}

func pingMongo(mdb *mongo.Client) error {
	err := mdb.Ping(context.Background(), nil)
	return err
}
