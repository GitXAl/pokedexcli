package main

const PA_LOCATION_AREA_URL = "https://pokeapi.co/api/v2/location-area?offset=0&limit=20"

type locationResponse struct {
	Count    int
	Next     string
	Previous string
	Results  []locationArea
}

type locationArea struct {
	Name string
	Url  string
}
