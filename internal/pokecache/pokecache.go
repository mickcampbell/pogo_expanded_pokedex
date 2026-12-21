package pokecache

type Cache struct {
	cache	map[string][]byte
}

func NewCache() Cache {
	return Cache {
		cache: map[string][]byte{},
	}
}

func (c Cache) Add(key string, val []byte) {
	c.cache[key] = val
}

func (c Cache) Get(key string) ([]byte, bool) {
	val, ok := c.cache[key]

	if ok {
		return val, true
	} else {
		return nil, false
	}
}