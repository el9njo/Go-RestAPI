package db

import (
	"context"
	"errors"
	"log"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	} else if status.Code(err) == codes.NotFound {
		return nil, errors.New("no document with id of: " + id)
	}

	return doc, nil
}

func GetAllInCollection(collection string) ([]*firestore.DocumentSnapshot, error) {
	iter := client.Collection(collection).Documents(ctx)

	docs, err := iter.GetAll()
	if err != nil {
		return nil, err
	}

	return docs, nil
}

func DeleteByID(id string, collection string) error {
	_, err := client.Collection(collection).Doc(id).Delete(ctx)

	if err != nil {
		return err
	}

	return nil
}

func AddDocumentWithId(entry interface{}, collection string, docID string) (*firestore.DocumentRef, error) {
	docRef := client.Collection(collection).Doc(docID)
	_, err := docRef.Create(ctx, entry)
	if err != nil {
		return nil, err
	}

	return docRef, nil
}

func AddDocument(entry interface{}, collection string) (*firestore.DocumentRef, error) {
	id, _, err := client.Collection(collection).Add(ctx, entry)

	if err != nil {
		return nil, err
	}

	return id, nil
}

func OverWriteDocument(ref *firestore.DocumentRef, entry interface{}) error {
	_, err := ref.Set(ctx, entry)
	if err != nil {
		return err
	}
	return nil
}

func CloseDB() error {
	err := client.Close()

	if err != nil {
		log.Println("Error closing connection to Firestore: ", err)
		return err
	}

	return nil
}
