package pkg

type Room struct {
	ID          string
	Name        string
	Description string
	Exits       map[string]string
	Items       []string
	NPCs        []string
}

type World struct {
	Rooms map[string]*Room
}

// NewWorld crée un monde minimal avec 2 rooms
func NewWorld() *World {
    world := &World{
        Rooms: make(map[string]*Room),
    }

    // Room 1 : Village Square
    square := &Room{
        ID:          "loc.square",
        Name:        "Village Square",
        Description: "A bustling square with cobblestone paths.",
        Exits: map[string]string{
            "north": "loc.tavern",
        },
        Items: []string{},
        NPCs:  []string{},
    }

    // Room 2 : Tavern
    tavern := &Room{
        ID:          "loc.tavern",
        Name:        "The Prancing Pony",
        Description: "A cozy tavern filled with warmth and laughter.",
        Exits: map[string]string{
            "south": "loc.square",
        },
        Items: []string{},
        NPCs:  []string{},
    }

    // Ajoute les rooms au monde
    world.Rooms["loc.square"] = square
    world.Rooms["loc.tavern"] = tavern

    return world
}