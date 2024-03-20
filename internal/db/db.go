package db

import (
	"context"
	"log"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

var ctx context.Context
var client *firestore.Client

func Init() error {
	// Firebase initialisation
	ctx = context.Background()

	sa := option.WithCredentialsFile("./service-account.json")
	app, err := firebase.NewApp(ctx, nil, sa)
	if err != nil {
		log.Println(err)
		return err
	}

	// Instantiate client
	client, err = app.Firestore(ctx)

	// Check whether there is an error when connecting to Firestore
	if err != nil {
		log.Println(err)
		return err
	}

	return nil
}

func GetDocByID(id string, collection string) (*firestore.DocumentSnapshot, error) {
	res := client.Collection(collection).Doc(id)

	doc, err := res.Get(ctx)
	if err != nil {
		return nil, err
	}

	return doc, nil
}

func DeleteByID(id string, collection string) bool {

	return true
}

func CloseDB() error {
	err := client.Close()

	if err != nil {
		log.Println("Error closing connection to Firestore: ", err)
		return err
	}

	return nil
}
