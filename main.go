package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"pokedexcli/internal"
	"strings"
	"time"
)

type cliCommand struct {
	name        string
	description string
	callback    func(config *Config) error
}

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	IsDefault      bool   `json:"is_default"`
	Order          int    `json:"order"`
	Weight         int    `json:"weight"`
	Abilities      []struct {
		IsHidden bool `json:"is_hidden"`
		Slot     int  `json:"slot"`
		Ability  struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"ability"`
	} `json:"abilities"`
	Forms []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"forms"`
	GameIndices []struct {
		GameIndex int `json:"game_index"`
		Version   struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"version"`
	} `json:"game_indices"`
	HeldItems []struct {
		Item struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"item"`
		VersionDetails []struct {
			Rarity  int `json:"rarity"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"held_items"`
	LocationAreaEncounters string `json:"location_area_encounters"`
	Moves                  []struct {
		Move struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"move"`
		VersionGroupDetails []struct {
			LevelLearnedAt int `json:"level_learned_at"`
			VersionGroup   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version_group"`
			MoveLearnMethod struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"move_learn_method"`
			Order int `json:"order"`
		} `json:"version_group_details"`
	} `json:"moves"`
	Species struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"species"`
	Sprites struct {
		BackDefault      string      `json:"back_default"`
		BackFemale       interface{} `json:"back_female"`
		BackShiny        string      `json:"back_shiny"`
		BackShinyFemale  interface{} `json:"back_shiny_female"`
		FrontDefault     string      `json:"front_default"`
		FrontFemale      interface{} `json:"front_female"`
		FrontShiny       string      `json:"front_shiny"`
		FrontShinyFemale interface{} `json:"front_shiny_female"`
		Other            struct {
			DreamWorld struct {
				FrontDefault string      `json:"front_default"`
				FrontFemale  interface{} `json:"front_female"`
			} `json:"dream_world"`
			Home struct {
				FrontDefault     string      `json:"front_default"`
				FrontFemale      interface{} `json:"front_female"`
				FrontShiny       string      `json:"front_shiny"`
				FrontShinyFemale interface{} `json:"front_shiny_female"`
			} `json:"home"`
			OfficialArtwork struct {
				FrontDefault string `json:"front_default"`
				FrontShiny   string `json:"front_shiny"`
			} `json:"official-artwork"`
			Showdown struct {
				BackDefault      string      `json:"back_default"`
				BackFemale       interface{} `json:"back_female"`
				BackShiny        string      `json:"back_shiny"`
				BackShinyFemale  interface{} `json:"back_shiny_female"`
				FrontDefault     string      `json:"front_default"`
				FrontFemale      interface{} `json:"front_female"`
				FrontShiny       string      `json:"front_shiny"`
				FrontShinyFemale interface{} `json:"front_shiny_female"`
			} `json:"showdown"`
		} `json:"other"`
		Versions struct {
			GenerationI struct {
				RedBlue struct {
					BackDefault  string `json:"back_default"`
					BackGray     string `json:"back_gray"`
					FrontDefault string `json:"front_default"`
					FrontGray    string `json:"front_gray"`
				} `json:"red-blue"`
				Yellow struct {
					BackDefault  string `json:"back_default"`
					BackGray     string `json:"back_gray"`
					FrontDefault string `json:"front_default"`
					FrontGray    string `json:"front_gray"`
				} `json:"yellow"`
			} `json:"generation-i"`
			GenerationIi struct {
				Crystal struct {
					BackDefault  string `json:"back_default"`
					BackShiny    string `json:"back_shiny"`
					FrontDefault string `json:"front_default"`
					FrontShiny   string `json:"front_shiny"`
				} `json:"crystal"`
				Gold struct {
					BackDefault  string `json:"back_default"`
					BackShiny    string `json:"back_shiny"`
					FrontDefault string `json:"front_default"`
					FrontShiny   string `json:"front_shiny"`
				} `json:"gold"`
				Silver struct {
					BackDefault  string `json:"back_default"`
					BackShiny    string `json:"back_shiny"`
					FrontDefault string `json:"front_default"`
					FrontShiny   string `json:"front_shiny"`
				} `json:"silver"`
			} `json:"generation-ii"`
			GenerationIii struct {
				Emerald struct {
					FrontDefault string `json:"front_default"`
					FrontShiny   string `json:"front_shiny"`
				} `json:"emerald"`
				FireredLeafgreen struct {
					BackDefault  string `json:"back_default"`
					BackShiny    string `json:"back_shiny"`
					FrontDefault string `json:"front_default"`
					FrontShiny   string `json:"front_shiny"`
				} `json:"firered-leafgreen"`
				RubySapphire struct {
					BackDefault  string `json:"back_default"`
					BackShiny    string `json:"back_shiny"`
					FrontDefault string `json:"front_default"`
					FrontShiny   string `json:"front_shiny"`
				} `json:"ruby-sapphire"`
			} `json:"generation-iii"`
			GenerationIv struct {
				DiamondPearl struct {
					BackDefault      string      `json:"back_default"`
					BackFemale       interface{} `json:"back_female"`
					BackShiny        string      `json:"back_shiny"`
					BackShinyFemale  interface{} `json:"back_shiny_female"`
					FrontDefault     string      `json:"front_default"`
					FrontFemale      interface{} `json:"front_female"`
					FrontShiny       string      `json:"front_shiny"`
					FrontShinyFemale interface{} `json:"front_shiny_female"`
				} `json:"diamond-pearl"`
				HeartgoldSoulsilver struct {
					BackDefault      string      `json:"back_default"`
					BackFemale       interface{} `json:"back_female"`
					BackShiny        string      `json:"back_shiny"`
					BackShinyFemale  interface{} `json:"back_shiny_female"`
					FrontDefault     string      `json:"front_default"`
					FrontFemale      interface{} `json:"front_female"`
					FrontShiny       string      `json:"front_shiny"`
					FrontShinyFemale interface{} `json:"front_shiny_female"`
				} `json:"heartgold-soulsilver"`
				Platinum struct {
					BackDefault      string      `json:"back_default"`
					BackFemale       interface{} `json:"back_female"`
					BackShiny        string      `json:"back_shiny"`
					BackShinyFemale  interface{} `json:"back_shiny_female"`
					FrontDefault     string      `json:"front_default"`
					FrontFemale      interface{} `json:"front_female"`
					FrontShiny       string      `json:"front_shiny"`
					FrontShinyFemale interface{} `json:"front_shiny_female"`
				} `json:"platinum"`
			} `json:"generation-iv"`
			GenerationV struct {
				BlackWhite struct {
					Animated struct {
						BackDefault      string      `json:"back_default"`
						BackFemale       interface{} `json:"back_female"`
						BackShiny        string      `json:"back_shiny"`
						BackShinyFemale  interface{} `json:"back_shiny_female"`
						FrontDefault     string      `json:"front_default"`
						FrontFemale      interface{} `json:"front_female"`
						FrontShiny       string      `json:"front_shiny"`
						FrontShinyFemale interface{} `json:"front_shiny_female"`
					} `json:"animated"`
					BackDefault      string      `json:"back_default"`
					BackFemale       interface{} `json:"back_female"`
					BackShiny        string      `json:"back_shiny"`
					BackShinyFemale  interface{} `json:"back_shiny_female"`
					FrontDefault     string      `json:"front_default"`
					FrontFemale      interface{} `json:"front_female"`
					FrontShiny       string      `json:"front_shiny"`
					FrontShinyFemale interface{} `json:"front_shiny_female"`
				} `json:"black-white"`
			} `json:"generation-v"`
			GenerationVi struct {
				OmegarubyAlphasapphire struct {
					FrontDefault     string      `json:"front_default"`
					FrontFemale      interface{} `json:"front_female"`
					FrontShiny       string      `json:"front_shiny"`
					FrontShinyFemale interface{} `json:"front_shiny_female"`
				} `json:"omegaruby-alphasapphire"`
				XY struct {
					FrontDefault     string      `json:"front_default"`
					FrontFemale      interface{} `json:"front_female"`
					FrontShiny       string      `json:"front_shiny"`
					FrontShinyFemale interface{} `json:"front_shiny_female"`
				} `json:"x-y"`
			} `json:"generation-vi"`
			GenerationVii struct {
				Icons struct {
					FrontDefault string      `json:"front_default"`
					FrontFemale  interface{} `json:"front_female"`
				} `json:"icons"`
				UltraSunUltraMoon struct {
					FrontDefault     string      `json:"front_default"`
					FrontFemale      interface{} `json:"front_female"`
					FrontShiny       string      `json:"front_shiny"`
					FrontShinyFemale interface{} `json:"front_shiny_female"`
				} `json:"ultra-sun-ultra-moon"`
			} `json:"generation-vii"`
			GenerationViii struct {
				Icons struct {
					FrontDefault string      `json:"front_default"`
					FrontFemale  interface{} `json:"front_female"`
				} `json:"icons"`
			} `json:"generation-viii"`
		} `json:"versions"`
	} `json:"sprites"`
	Cries struct {
		Latest string `json:"latest"`
		Legacy string `json:"legacy"`
	} `json:"cries"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
	PastTypes []struct {
		Generation struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"generation"`
		Types []struct {
			Slot int `json:"slot"`
			Type struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"type"`
		} `json:"types"`
	} `json:"past_types"`
	PastAbilities []struct {
		Generation struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"generation"`
		Abilities []struct {
			Ability  interface{} `json:"ability"`
			IsHidden bool        `json:"is_hidden"`
			Slot     int         `json:"slot"`
		} `json:"abilities"`
	} `json:"past_abilities"`
}

type Config struct {
	Next       string
	Previous   string
	API_URL    string
	cache      internal.Cache
	cbArgument string
	pokedex    map[string]Pokemon
}

var cliMap = map[string]cliCommand{}

func main() {
	config := Config{
		API_URL: "https://pokeapi.co/api/v2",
		Next:    "https://pokeapi.co/api/v2/location-area",
		cache:   *internal.NewCache(time.Minute),
		pokedex: map[string]Pokemon{},
	}

	cliMap = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "describes usage",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "displays the names of 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "map",
			description: "displays the names of 20 location areas in the Pokemon world",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "Explores a given location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempts to catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name: "inspect",
			description: "Returns stats for provided pokemon",
			callback:  commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "displays a list of pokemon in a user's pokedex",
			callback: commandPokedex,
		},
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanedInput := cleanInput(input)
		commandName := cleanedInput[0]

		command, exists := cliMap[commandName]
		if exists {
			if len(cleanedInput) > 1 {
				config.cbArgument = cleanedInput[1]
			}
			cb := command.callback
			err := cb(&config)
			if err != nil {
				fmt.Println(err)
			}

		} else {
			fmt.Println("Unknown command")
		}
	}
}

func commandExit(cfg *Config) error {
	fmt.Println(("Closing the Pokedex... Goodbye!"))
	os.Exit((0))
	return nil
}



type ExploreResponse struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	GameIndex            int    `json:"game_index"`
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	Location struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Names []struct {
		Name     string `json:"name"`
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
			MaxChance        int `json:"max_chance"`
			EncounterDetails []struct {
				MinLevel        int           `json:"min_level"`
				MaxLevel        int           `json:"max_level"`
				ConditionValues []interface{} `json:"condition_values"`
				Chance          int           `json:"chance"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
			} `json:"encounter_details"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

func commandExplore(cfg *Config) error {
	var locationData ExploreResponse
	locationName := cfg.cbArgument
	apiURl := cfg.API_URL + "/location-area/" + locationName
	req, err := http.NewRequest("GET", apiURl, nil)
	if err != nil {
		return err
	}
	req.Header.Add("User-Agent", "Pokedex-Golang-Practice")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&locationData)

	if err != nil {
		return err
	}

	fmt.Printf("Exploring %v...\n", locationData.Name)
	fmt.Println("Found Pokemon:")
	pokemon := locationData.PokemonEncounters
	for _, p := range pokemon {
		fmt.Printf("- %v\n", p.Pokemon.Name)
	}

	return nil

}

func commandHelp(cfg *Config) error {
	fmt.Print(
		"Welcome to the Pokedex!\nUsage\n",
	)
	for _, val := range cliMap {
		fmt.Printf("%v: %v\n", val.name, val.description)
	}

	return nil

}

func commandPokedex(cfg *Config) error {
	pokedex := cfg.pokedex

	for pokemon := range pokedex {
		fmt.Printf("- %v\n", pokemon)
	}


	return nil

}



type PokemonData struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	BaseExperience     	 int    `json:"base_experience"`


	
}

func commandInspect(cfg *Config) error {
	pokemonName := cfg.cbArgument
	pokemon, exists := cfg.pokedex[pokemonName]
	if !exists {
		fmt.Printf("No Data for pokemon: %v\n", pokemonName)
		return nil
	}

	println("Stats:")
	stats := pokemon.Stats
	for _, stat := range stats {
		baseStat := stat.BaseStat
		statName := stat.Stat.Name
		fmt.Printf("-%v: %v\n", statName, baseStat)
	}
	println("Types:")

	for _, pType := range pokemon.Types {
		typeName := pType.Type.Name

		fmt.Printf("- %v\n", typeName)
	}





	return nil
}


func commandCatch(cfg *Config) error {
	pokemonName := cfg.cbArgument
	url := cfg.API_URL + "/pokemon/" + pokemonName
	var pokemonData Pokemon
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Add("User-Agent", "Pokedex-Golang-Practice")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&pokemonData)

	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %v...\n", pokemonName)
	baseExp := pokemonData.BaseExperience

	weight := (608.0 - float64(baseExp)) / 608.0
	randVal := rand.Float64() *  weight
	if randVal * weight < 0.4 {
		fmt.Printf("%v was caught\n", pokemonName)
		cfg.pokedex[pokemonName] = pokemonData
	} else {
		fmt.Printf("%v escaped!\n", pokemonName)
	}

	return nil
}


type PokemonLocationResponse struct {
}

type LocationResponseResult struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LocationResponse struct {
	Count    int                      `json:"count"`
	Next     any                      `json:"next"`
	Previous any                      `json:"previous"`
	Results  []LocationResponseResult `json:"results"`
}

func commandMap(cfg *Config) error {
	var results []LocationResponseResult
	cachedResponse, contains := cfg.cache.Get(cfg.Next)
	if !contains {
		req, err := http.NewRequest("GET", cfg.Next, nil)
		if err != nil {
			fmt.Println("error making request")
			return err
		}
		req.Header.Add("User-Agent", "Pokedex-Golang-Practice")

		res, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Println("error after making request")
			return err
		}
		defer res.Body.Close()
		var data LocationResponse
		decoder := json.NewDecoder(res.Body)
		err = decoder.Decode(&data)

		if err != nil {
			return err
		}
		results = data.Results
		cacheVal, err := json.Marshal(data.Results)
		if err != nil {

			return err
		}

		cfg.cache.Add(cfg.Next, cacheVal)

		if nextStr, ok := data.Next.(string); ok {
			cfg.Next = nextStr
		}
		if prevStr, ok := data.Previous.(string); ok {
			cfg.Previous = prevStr
		}

	} else {
		err := json.Unmarshal(cachedResponse, &results)
		if err != nil {
			return err
		}
	}

	for _, val := range results {
		locationName := val.Name
		fmt.Println(locationName)

	}

	return nil
}

func commandMapBack(cfg *Config) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	var results []LocationResponseResult

	cachedResults, cached := cfg.cache.Get(cfg.Previous)

	if !cached {
		req, err := http.NewRequest("GET", cfg.Previous, nil)
		if err != nil {
			return err
		}
		req.Header.Add("User-Agent", "Pokedex-Golang-Practice")

		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		var data LocationResponse
		decoder := json.NewDecoder(res.Body)
		err = decoder.Decode(&data)

		if err != nil {
			return err
		}

		results = data.Results
		cacheVal, err := json.Marshal(data.Results)
		if err != nil {
			return err
		}
		cfg.cache.Add(cfg.Previous, cacheVal)

		if nextStr, ok := data.Next.(string); ok {
			cfg.Previous = nextStr
		}
		if prevStr, ok := data.Previous.(string); ok {
			cfg.Next = prevStr
		}

	} else {
		err := json.Unmarshal(cachedResults, &results)
		if err != nil {
			return err
		}
	}

	for _, val := range results {
		locationName := val.Name
		fmt.Println(locationName)
	}

	return nil
}

func cleanInput(text string) []string {
	stringSlice := strings.Fields(text)
	for i, char := range stringSlice {
		stringSlice[i] = strings.ToLower(char)
	}
	return stringSlice
}
