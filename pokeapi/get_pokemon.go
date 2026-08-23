package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetPokemon(name string) (Pokemon, error) {
	url := baseURL + "/pokemon/" + name

	// cache checking
	if val, ok := c.cache.Get(url); ok {
		pokemonResult := Pokemon{}
		err := json.Unmarshal(val, pokemonResult)
		if err != nil {
			return Pokemon{}, nil
		}
		return pokemonResult, nil
	}

	// Request logic
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, nil
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Pokemon{}, nil
	}

	pokemonResult := Pokemon{}
	err = json.Unmarshal(data, &pokemonResult)
	if err != nil {
		return Pokemon{}, nil
	}
	
	// Add to cache before returning
	c.cache.Add(url, data)

	return pokemonResult, nil

}
