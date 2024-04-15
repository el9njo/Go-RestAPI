package db

import (
	"context"
	"errors"
	"log"
	"strconv"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	mockfs "github.com/weathersource/go-mockfs"
)

const idMappingsCollection = "database_id_mappings"
const NONE = ""

type DBContext struct {
	ctx    context.Context
	Client *firestore.Client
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
		DB.Client, err = app.Firestore(DB.ctx)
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
	DB.Client = mockclient
	DB.ctx = context.Background()

	return &DB, server, nil
}

func translateID(id string, collection string) (string, error) {
	//TODO: translate id to correctly stored doc id
	docs, err := GetAllInCollection(idMappingsCollection)
	if err != nil {
		return "", err
	}

	mp := docs[0].Data() //retrieves the stored id in the correct mapping of collection
	mappings := mp[collection].(map[string]interface{})
	found := false

	for key := range mappings {
		if key == id {
			found = true
			break
		}
	}
	storedID := ""
	if found {
		storedID = mp[collection].(map[string]interface{})[id].(string)
		return storedID, nil
	}

	return "", errors.New("could not find document with id: " + id)
}

func GetDocByID(id string, collection string) (*firestore.DocumentSnapshot, error) {
	storedID, err := translateID(id, collection)
	if err != nil {
		return nil, err
	}

	res := DB.Client.Collection(collection).Doc(storedID)
	doc, err := res.Get(DB.ctx)
	if err != nil {
		return nil, err
	} else if status.Code(err) == codes.NotFound {
		return nil, errors.New("no document with id of: " + id)
	}

	return doc, nil
}

func GetAllInCollection(collection string) ([]*firestore.DocumentSnapshot, error) {
	iter := DB.Client.Collection(collection).Documents(DB.ctx)

	docs, err := iter.GetAll()
	if err != nil {
		return nil, err
	}

	return docs, nil
}

func DeleteByID(id string, collection string) error {
	storedID, err := translateID(id, collection)
	if err != nil {
		return err
	}

	_, err = DB.Client.Collection(collection).Doc(storedID).Delete(DB.ctx)
	if err != nil {
		return err
	}

	removeIDMapping(collection, id)

	return nil
}

func AddDocumentWithId(entry interface{}, collection string, docID string) (*firestore.DocumentRef, error) {
	docRef, _, err := DB.Client.Collection(collection).Add(DB.ctx, entry)
	if err != nil {
		return nil, err
	}
	docs, err := GetAllInCollection(idMappingsCollection)
	if err != nil {
		return nil, err
	}

	_, err = addNewIDMapping(collection, docRef.ID, docID, docs)
	if err != nil {
		return nil, err
	}

	return docRef, nil
}

func AddDocument(entry interface{}, collection string) (*firestore.DocumentRef, error) {
	id, _, err := DB.Client.Collection(collection).Add(DB.ctx, entry)
	if err != nil {
		return nil, err
	}

	// TODO: Return user known ID, and update the mappings document with correct ID
	docs, err := GetAllInCollection(idMappingsCollection)
	if err != nil {
		return nil, err
	}

	userKnownId, err := addNewIDMapping(collection, id.ID, NONE, docs)
	if err != nil {
		return nil, err
	}
	id.ID = userKnownId //does not change the actual value stored in the database
	//changes the last added id to the document mappings

	return id, nil
}

func GetLastAddedId(collection string) (int64, error) {
	docs, err := GetAllInCollection(idMappingsCollection)
	if err != nil {
		return -1, err
	}
	log.Println(collection, docs[1].Data())
	lastId := docs[1].Data()[collection].(int64)

	return lastId, nil
}

func addNewIDMapping(collection string, docID, createdID string, docs []*firestore.DocumentSnapshot) (string, error) {
	userKnownId := ""
	var lastID int64

	lastIds := docs[1].Data()

	if createdID != NONE {
		userKnownId = createdID
		lastIds[collection] = createdID
	} else {
		lastID = lastIds[collection].(int64) //converts the last ID to an integer
		lastID++                             //increase the latest ID by one
		userKnownId = strconv.Itoa(int(lastID))
		lastIds[collection] = lastID
	}

	idMappings := docs[0].Data()
	idMappings[collection].(map[string]interface{})[userKnownId] = docID //adds a new "userknownid" : "docID" pair to the document

	OverWriteDocument(docs[0].Ref, idMappings) // writes the updated mappings to document
	OverWriteDocument(docs[1].Ref, lastIds)    //writes the new latest id to the document

	return userKnownId, nil
}

func removeIDMapping(collection string, userKnownId string) error {
	docs, err := GetAllInCollection(idMappingsCollection)
	if err != nil {
		return err
	}
	mp := docs[0].Data()

	delete(mp[collection].(map[string]interface{}), userKnownId)
	err = OverWriteDocument(docs[0].Ref, mp)
	if err != nil {
		return err
	}

	return nil
}

func OverWriteDocument(ref *firestore.DocumentRef, entry interface{}) error {
	_, err := ref.Set(DB.ctx, entry)
	if err != nil {
		return err
	}
	return nil
}

func CloseDB() error {
	err := DB.Client.Close()

	if err != nil {
		log.Println("Error closing connection to Firestore: ", err)
		return err
	}

	return nil
}
