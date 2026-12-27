package pokeapi

type locationAreaCallResponse struct {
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

type pokemonAreaCallResponse struct {
	Name	string
	Pokemon_Encounters []struct {
		Pokemon struct {
			Name	string
		}
	}
}

type PokemonAreaResponse struct {
	Names	[]string
}

type pokemonEntryCallResponse struct {
	Name			string
	Base_Experience	int
	Height			int
	Weight			int
	Stats			[]struct {
		Base_Stat			int
		Stat				struct {
			Name				string
		}
	}
	Types			[]struct {
		Type			struct {
			Name			string
		}
	}
}

type PokemonEntryResponse struct {
	Name	string
	Caught	bool
	BaseExp	int
	Height	int
	Weight	int
	Types	[]string
	Stats	struct {
		HP		int
		Atk		int
		Def		int
		SpAtk	int
		SpDef	int
		Speed	int
	}
}