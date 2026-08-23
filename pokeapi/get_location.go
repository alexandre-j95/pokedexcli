package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetLocation(locationName string) (Location, error){
	url := baseURL + "/location-area/" + locationName

	// search caches before http requesting
	if val, ok := c.cache.Get(url); ok {
		locationResp := Location{}
		err := json.Unmarshal(val, &locationResp)
		if err != nil {
			return Location{}, nil
		}

		return locationResp, nil
	}

	// actual request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Location{}, nil
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Location{}, nil
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Location{}, nil
	}

	locationResp := Location{}
	err = json.Unmarshal(data, &locationResp)
	if err != nil {
		return Location{}, nil
	}

	// cache it before returning
	c.cache.Add(url, data)
	return locationResp, nil
}
