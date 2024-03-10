package cache

import (
	"log"
	"sync"
	"time"
)

const MAXENTRIES = 50
const LOGLENGTH = 100
const PURGEINTERVAL = time.Hour * 24

var SignalPurged = make(chan bool)
var mutex = sync.Mutex{}
var purge = sync.Mutex{}

func New(signalPurge bool) (map[string]interface{}, []string) {
	cache := make(map[string]interface{})

	go func(signal bool) {
		for {
			time.Sleep(PURGEINTERVAL)
			purge.Lock()
			PurgeCache(cache) // Purges the cache after every PURGEINTERVAL
			if signal {
				SignalPurged <- true
				log.Println("Purged the cache")
			}
			purge.Unlock()
		}
	}(signalPurge)

	return cache, make([]string, 0)
}

// Gets item from the cache, and logs the event
func Get(cache map[string]interface{}, key string, log *[]string) (interface{}, bool) {
	mutex.Lock()
	defer mutex.Unlock()
	if val, ok := cache[key]; ok {
		Log(log, key)
		return val, true
	}

	return nil, false
}

// Gets multiple entries from the cache, and returns misses. Used for bigger cache searches, or when you want more than one value back
func GetMultiple(cache map[string]interface{}, keys []string, log *[]string) ([]interface{}, []string) {
	entries := make([]interface{}, 0)
	misses := make([]string, 0)

	for _, key := range keys {
		if entry, ok := Get(cache, key, log); ok {
			Log(log, key)
			entries = append(entries, entry)
		} else {
			misses = append(misses, key)
		}
	}

	return entries, misses
}

func Log(log *[]string, key string) {

	if len(*log) == LOGLENGTH {
		*log = (*log)[1:] //removes the 0th element of the slice
	}
	*log = append(*log, key)
}

// Deletes item from cache by passing reference of cache
func Delete(cache map[string]interface{}, key string) {
	mutex.Lock()
	defer mutex.Unlock()
	delete(cache, key)
}

// Puts a new item inside the cache
func Put(cache map[string]interface{}, key string, newEntry interface{}, log []string) {
	if len(cache) == MAXENTRIES {
		removeLeastUsed(cache, log)
	}
	mutex.Lock()
	cache[key] = newEntry
	mutex.Unlock()
}

// removes all the least used entries in the cache
func removeLeastUsed(cache map[string]interface{}, log []string) {
	mp := make(map[string]int)
	least := MAXENTRIES + 1
	index := ""

	for _, key := range log {
		mp[key]++
	}

	//removes any entries that are not used at all lately
	for key := range cache {
		found := false
		for _, lastKey := range log {
			if key == lastKey {
				found = true
				break
			}
		}
		if !found {
			Delete(cache, key)
		}
	}
	//Finds the least used entry
	for key, val := range mp {
		if val < least {
			least = val
			index = key
		}
	}
	Delete(cache, index)
}

func PurgeCache(cache map[string]interface{}) {
	for key := range cache {
		Delete(cache, key)
	}
}