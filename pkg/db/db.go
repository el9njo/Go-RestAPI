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

	mockfs "github.com/weathersource/go-mockfs"
)

type DBContext struct {
	ctx    context.Context
	client *firestore.Client
}

var DB DBContext

func Init(testing bool) (*DBContext, *mockfs.MockServer, error) {
	// Firebase initialisation
	if !testing {

		DB.ctx = context.Background()

		sa := option.WithCredentialsFile("./service-account.json")
		app, err := firebase.NewApp(DB.ctx, nil, sa)
		if err != nil {
			log.Println(err)
			return nil, nil, err
		}

		// Instantiate client
		DB.client, err = app.Firestore(DB.ctx)
		// Check whether there is an error when connecting to Firestore
		if err != nil {
			log.Println(err)
			return nil, nil, err
		}
		return &DB, nil, nil
	}

	mockclient, server, err := mockfs.New()
	if err != nil {
		log.Println(err)
	}
	DB.client = mockclient

	return &DB, server, nil
}

func GetDocByID(id string, collection string) (*firestore.DocumentSnapshot, error) {
	res := DB.client.Collection(collection).Doc(id)
	//TODO: translate id to correctly stored doc id
	doc, err := res.Get(DB.ctx)
	if err != nil {
		return nil, err
	} else if status.Code(err) == codes.NotFound {
		return nil, errors.New("no document with id of: " + id)
	}

	return doc, nil
}

func GetAllInCollection(collection string) ([]*firestore.DocumentSnapshot, error) {
	iter := DB.client.Collection(collection).Documents(DB.ctx)

	docs, err := iter.GetAll()
	if err != nil {
		return nil, err
	}

	return docs, nil
}

func DeleteByID(id string, collection string) error {
	_, err := DB.client.Collection(collection).Doc(id).Delete(DB.ctx)

	if err != nil {
		return err
	}

	return nil
}

func AddDocumentWithId(entry interface{}, collection string, docID string) (*firestore.DocumentRef, error) {
	docRef := DB.client.Collection(collection).Doc(docID)
	_, err := docRef.Create(DB.ctx, entry)
	if err != nil {
		return nil, err
	}

	return docRef, nil
}

func AddDocument(entry interface{}, collection string) (*firestore.DocumentRef, error) {
	id, _, err := DB.client.Collection(collection).Add(DB.ctx, entry)

	if err != nil {
		return nil, err
	}

	return id, nil
}

func OverWriteDocument(ref *firestore.DocumentRef, entry interface{}) error {
	_, err := ref.Set(DB.ctx, entry)
	if err != nil {
		return err
	}
	return nil
}

func CloseDB() error {
	err := DB.client.Close()

	if err != nil {
		log.Println("Error closing connection to Firestore: ", err)
		return err
	}

	return nil
}
