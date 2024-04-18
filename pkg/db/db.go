package db

import (
	"assignment-2/internal/model"
	"context"
	"errors"
	"log"
	"strconv"
	"time"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const idMappingsCollection = "database_id_mappings"
const NONE = ""

type DBContext interface {
	translateID(id string, collection string) (string, error)
	addNewIDMapping(collection string, docID, createdID string, docs []*firestore.DocumentSnapshot) (string, error)
	removeIDMapping(collection string, userKnownId string) error
	GetDocByID(id string, collection string) (*firestore.DocumentSnapshot, error)
	GetAllInCollection(collection string) ([]*firestore.DocumentSnapshot, error)
	DeleteByID(id string, collection string) error
	AddDocumentWithId(entry interface{}, collection string, docID string) (*firestore.DocumentRef, error)
	AddDocument(entry interface{}, collection string) (*firestore.DocumentRef, error)
	GetLastAddedId(collection string) (int64, error)
	OverWriteDocument(ref *firestore.DocumentRef, entry interface{}) error
	CloseDB() error
}

type RealDBContext struct {
	Ctx    context.Context
	Client *firestore.Client
}

type MockDBContext struct {
	Client FirestoreClient
}

type FirestoreClient struct {
	MockDoc     *firestore.DocumentRef
	MockDocSnap *firestore.DocumentSnapshot
	MockData    *model.Configuration
}

var DB DBContext

func Init(testing bool) (DBContext, error) {
	// Firebase initialisation
	if !testing {
		realDB := RealDBContext{}
		realDB.Ctx = context.Background()

		sa := option.WithCredentialsFile("./service-account.json")
		app, err := firebase.NewApp(realDB.Ctx, nil, sa)
		if err != nil {
			log.Println(err)
			return nil, err
		}
		// Instantiate client
		realDB.Client, err = app.Firestore(realDB.Ctx)
		// Check whether there is an error when connecting to Firestore
		if err != nil {
			log.Println(err)
			return nil, err
		}
		DB = &realDB

		return DB, nil
	}
	DB = &MockDBContext{}

	return DB, nil
}

func (rc *RealDBContext) translateID(id string, collection string) (string, error) {
	//TODO: translate id to correctly stored doc id
	docs, err := rc.GetAllInCollection(idMappingsCollection)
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

func (rc *RealDBContext) GetDocByID(id string, collection string) (*firestore.DocumentSnapshot, error) {
	storedID, err := rc.translateID(id, collection)
	if err != nil {
		return nil, err
	}

	res := rc.Client.Collection(collection).Doc(storedID)
	doc, err := res.Get(rc.Ctx)
	if err != nil {
		return nil, err
	} else if status.Code(err) == codes.NotFound {
		return nil, errors.New("no document with id of: " + id)
	}

	return doc, nil
}

func (rc *RealDBContext) GetAllInCollection(collection string) ([]*firestore.DocumentSnapshot, error) {
	iter := rc.Client.Collection(collection).Documents(rc.Ctx)

	docs, err := iter.GetAll()
	if err != nil {
		return nil, err
	}

	return docs, nil
}

func (rc *RealDBContext) DeleteByID(id string, collection string) error {
	storedID, err := rc.translateID(id, collection)
	if err != nil {
		return err
	}

	_, err = rc.Client.Collection(collection).Doc(storedID).Delete(rc.Ctx)
	if err != nil {
		return err
	}

	rc.removeIDMapping(collection, id)

	return nil
}

func (rc *RealDBContext) AddDocumentWithId(entry interface{}, collection string, docID string) (*firestore.DocumentRef, error) {
	docRef, _, err := rc.Client.Collection(collection).Add(rc.Ctx, entry)
	if err != nil {
		return nil, err
	}
	docs, err := rc.GetAllInCollection(idMappingsCollection)
	if err != nil {
		return nil, err
	}

	_, err = rc.addNewIDMapping(collection, docRef.ID, docID, docs)
	if err != nil {
		return nil, err
	}

	return docRef, nil
}

func (rc *RealDBContext) AddDocument(entry interface{}, collection string) (*firestore.DocumentRef, error) {
	id, _, err := rc.Client.Collection(collection).Add(rc.Ctx, entry)
	if err != nil {
		return nil, err
	}

	docs, err := rc.GetAllInCollection(idMappingsCollection)
	if err != nil {
		return nil, err
	}

	userKnownId, err := rc.addNewIDMapping(collection, id.ID, NONE, docs)
	if err != nil {
		return nil, err
	}
	id.ID = userKnownId //does not change the actual value stored in the database
	//changes the last added id to the document mappings

	return id, nil
}

func (rc *RealDBContext) GetLastAddedId(collection string) (int64, error) {
	docs, err := rc.GetAllInCollection(idMappingsCollection)
	if err != nil {
		return -1, err
	}
	log.Println(collection, docs[1].Data())
	lastId := docs[1].Data()[collection].(int64)

	return lastId, nil
}

func (rc *RealDBContext) addNewIDMapping(collection string, docID, createdID string, docs []*firestore.DocumentSnapshot) (string, error) {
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

	rc.OverWriteDocument(docs[0].Ref, idMappings) // writes the updated mappings to document
	rc.OverWriteDocument(docs[1].Ref, lastIds)    //writes the new latest id to the document

	return userKnownId, nil
}

func (rc *RealDBContext) removeIDMapping(collection string, userKnownId string) error {
	docs, err := rc.GetAllInCollection(idMappingsCollection)
	if err != nil {
		return err
	}
	mp := docs[0].Data()

	delete(mp[collection].(map[string]interface{}), userKnownId)
	err = rc.OverWriteDocument(docs[0].Ref, mp)
	if err != nil {
		return err
	}

	return nil
}

func (rc *RealDBContext) OverWriteDocument(ref *firestore.DocumentRef, entry interface{}) error {
	_, err := ref.Set(rc.Ctx, entry)
	if err != nil {
		return err
	}
	return nil
}

func (rc *RealDBContext) CloseDB() error {
	err := rc.Client.Close()

	if err != nil {
		log.Println("Error closing connection to Firestore: ", err)
		return err
	}

	return nil
}

func (mc *MockDBContext) translateID(id string, collection string) (string, error) {
	return "", nil
}

func (mc *MockDBContext) addNewIDMapping(collection string, docID, createdID string, docs []*firestore.DocumentSnapshot) (string, error) {
	return "", nil
}

func (mc *MockDBContext) removeIDMapping(collection string, userKnownId string) error {
	return nil
}

func (mc *MockDBContext) GetDocByID(id string, collection string) (*firestore.DocumentSnapshot, error) {
	d := &firestore.DocumentSnapshot{}
	if collection == model.REGCOLLECTION {
		mp := model.Configuration{
			Id:         int64(2),
			Country:    "Sweden",
			IsoCode:    "SE",
			LastChange: time.Now(),
			Feature: model.Feature{
				Temperature:      true,
				Precipitation:    false,
				Capital:          true,
				Coordinates:      false,
				Population:       true,
				Area:             false,
				TargetCurrencies: []string{"USD", "EUR"},
			},
		}

		d.DataTo(mp)
		log.Println("HEI PÅ DEG")
	}
	return d, nil
}

func (mc *MockDBContext) GetAllInCollection(collection string) ([]*firestore.DocumentSnapshot, error) {
	return []*firestore.DocumentSnapshot{}, nil
}

func (mc *MockDBContext) DeleteByID(id string, collection string) error {
	return nil
}

func (mc *MockDBContext) AddDocumentWithId(entry interface{}, collection string, docID string) (*firestore.DocumentRef, error) {
	return nil, nil
}

func (mc *MockDBContext) AddDocument(entry interface{}, collection string) (*firestore.DocumentRef, error) {
	return nil, nil
}

func (mc *MockDBContext) GetLastAddedId(collection string) (int64, error) {
	return int64(1), nil
}

func (mc *MockDBContext) OverWriteDocument(ref *firestore.DocumentRef, entry interface{}) error {
	return nil
}

func (mc *MockDBContext) CloseDB() error {
	return nil
}
