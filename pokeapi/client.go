package pokeapi

import (
	"net/http"
	"time"

	"github.com/alexandre-j95/pokedexcli/internal/pokecache"
)

type Client struct {
	httpClient http.Client
	cache pokecache.Cache
}

func NewClient(timeout time.Duration, cacheTimer time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: pokecache.NewCache(cacheTimer),
	}
}
