package cache

import (
	//"log"
	"sync"
	"time"
)

type Cache struct {
	Cache        map[string]interface{}
	Log          []string
	cLock        sync.Mutex
	lLock        sync.Mutex
	Purge        sync.Mutex
	SignalPurged chan bool
}

const MAXENTRIES = 50
const LOGLENGTH = 100
const PURGEINTERVAL = (time.Hour * 24) * 7 // once every week

//var purge = sync.Mutex{}

func New(signalPurge bool) (map[string]interface{}, []string) {
	cache := make(map[string]interface{})

	go func(signal bool) {
		for {
			time.Sleep(PURGEINTERVAL)
			//purge.Lock()
			//PurgeCache(cache) // Purges the cache after every PURGEINTERVAL
			//			if signal {
			//				SignalPurged <- true
			//				log.Println("Purged the cache")
			//			}
			//purge.Unlock()
		}
	}(signalPurge)

	return cache, make([]string, 0)
}

func (c *Cache) Init() {
	c.Cache = make(map[string]interface{})
	c.Log = make([]string, 0)
	c.SignalPurged = make(chan bool)
	c.cLock = sync.Mutex{}
	go func() {
		for {
			time.Sleep(PURGEINTERVAL)
			c.Purge.Lock()
			c.PurgeCache(c.Cache)
			c.Purge.Unlock()
		}
	}()
}

// Gets item from the cache, and logs the event
func (c *Cache) Get(key string) (interface{}, bool) {
	c.cLock.Lock()
	defer c.cLock.Unlock()
	if val, ok := c.Cache[key]; ok {
		c.Logs(key)
		return val, true
	}

	return nil, false
}

// Gets multiple entries from the cache, and returns misses. Used for bigger cache searches, or when you want more than one value back
func (c *Cache) GetMultiple(keys []string) ([]interface{}, []string) {
	entries := make([]interface{}, 0)
	misses := make([]string, 0)

	for _, key := range keys {
		if entry, ok := c.Get(key); ok {
			c.Logs(key)
			entries = append(entries, entry)
		} else {
			misses = append(misses, key)
		}
	}

	return entries, misses
}

func (c *Cache) Logs(key string) {
	c.lLock.Lock()
	defer c.lLock.Unlock()
	if len(c.Log) == LOGLENGTH {
		c.Log = c.Log[1:] //removes the 0th element of the slice
	}
	c.Log = append(c.Log, key)
}

// Deletes item from cache by passing reference of cache
func (c *Cache) Delete(key string) {
	c.cLock.Lock()
	defer c.cLock.Unlock()
	delete(c.Cache, key)
}

// Puts a new item inside the cache
func (c *Cache) Put(key string, newEntry interface{}) {
	if len(c.Cache) == MAXENTRIES {
		removeLeastUsed(c)
	}

	c.cLock.Lock()
	defer c.cLock.Unlock()

	c.Cache[key] = newEntry
}

// removes all the least used entries in the cache
func removeLeastUsed(cache *Cache) {
	mp := make(map[string]int)
	least := MAXENTRIES + 1
	index := ""

	for _, key := range cache.Log {
		mp[key]++
	}

	//removes any entries that are not used at all lately
	for key := range cache.Cache {
		found := false
		for _, lastKey := range cache.Log {
			if key == lastKey {
				found = true
				break
			}
		}
		if !found {
			cache.Delete(key)
		}
	}
	//Finds the least used entry
	for key, val := range mp {
		if val < least {
			least = val
			index = key
		}
	}
	cache.Delete(index)
}

func (c *Cache) PurgeCache(cache map[string]interface{}) {
	for key := range cache {
		c.Delete(key)
	}
}
