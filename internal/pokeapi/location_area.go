package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetLocation(name string) (ResLocation, error) {
	url := baseURL + "/location-area/" + name

	var locationRes ResLocation

	val, exist := c.cache.Get(url)

	if exist {
		if err := json.Unmarshal(val, &locationRes); err != nil {
			return ResLocation{}, err
		}
		return locationRes, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ResLocation{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return ResLocation{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return ResLocation{}, fmt.Errorf("request failed with status code: %d", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return ResLocation{}, err
	}

	if err := json.Unmarshal(data, &locationRes); err != nil {
		return ResLocation{}, err
	}

	c.cache.Add(url, data)
	return locationRes, nil
}
