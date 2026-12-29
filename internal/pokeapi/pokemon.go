package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetPokemon(name string) (ResPokemon, error) {
	url := baseURL + "/pokemon/" + name

	var resPokemon ResPokemon

	val, exist := c.cache.Get(url)
	if exist {
		if err := json.Unmarshal(val, &resPokemon); err != nil {
			return ResPokemon{}, err
		}
		return resPokemon, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ResPokemon{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return ResPokemon{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return ResPokemon{}, fmt.Errorf("request failed with status code: %d", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return ResPokemon{}, err
	}

	if err := json.Unmarshal(data, &resPokemon); err != nil {
		return ResPokemon{}, err
	}

	c.cache.Add(url, data)
	return resPokemon, nil
}
