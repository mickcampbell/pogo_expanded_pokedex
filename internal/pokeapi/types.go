package pokeapi

type locationArea struct {
	Count		int
	Next		*string
	Previous	*string
	Results		[]locationAreaData
}

type locationAreaData struct {
	Name	string
	Url		string
}

type LocationAreaResponse struct {
	Names	[]string
	Next	*string
	Prev	*string
}
