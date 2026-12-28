package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) ListLocations(pageUrl *string) (ResShallowLocations, error) {
	url := baseURL + "/location-area?offset=0&limit=20"

	if pageUrl != nil {
		url = *pageUrl
	}

	var locationsRes ResShallowLocations
	val, exist := c.cache.Get(url)
	if exist {
		fmt.Println("cache hit")
		fmt.Println(url)
		if err := json.Unmarshal(val, &locationsRes); err != nil {
			return ResShallowLocations{}, err
		}
		return locationsRes, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ResShallowLocations{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return ResShallowLocations{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return ResShallowLocations{}, err
	}

	if err := json.Unmarshal(data, &locationsRes); err != nil {
		return ResShallowLocations{}, err
	}

	c.cache.Add(url, data)
	fmt.Println("cache miss")
	fmt.Println(url)
	return locationsRes, nil
}
