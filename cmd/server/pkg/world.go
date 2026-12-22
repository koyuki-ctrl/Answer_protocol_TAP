package pkg

import "tap/shared"

type Room struct {
	ID          string
	Name        string
	Description string
	Exits       map[string]string
	Items       []string // IDs d'items (référencent World.Items.Type)
	NPCs        []string
}

type World struct {
	Rooms map[string]*Room
	Items *shared.Items // registre global des items
}

func NewWorld() *World {
	world := &World{
		Rooms: make(map[string]*Room),
		Items: &shared.Items{
			Type: make(map[string]*shared.Item),
		},
	}

	// --- Registre des items ---
	registerItem := func(id, name, desc string) {
		world.Items.Type[id] = &shared.Item{
			Id:          id,
			Name:        name,
			Description: desc,
			Obtainable:  true,
		}
	}

	registerItem("item.torch", "Torch", "A simple wooden torch.")
	registerItem("item.rope", "Rope", "A coil of sturdy rope.")
	registerItem("item.mug", "Mug", "A wooden mug.")
	registerItem("item.bread", "Bread", "A loaf of fresh bread.")
	registerItem("item.key", "Rusty Key", "An old rusty key.")

	// --- Rooms ---
	square := &Room{
		ID:          "loc.square",
		Name:        "Village Square",
		Description: "A bustling square with cobblestone paths.",
		Exits: map[string]string{
			"north": "loc.tavern",
		},
		Items: []string{"item.torch", "item.rope"},
		NPCs:  []string{},
	}

	tavern := &Room{
		ID:          "loc.tavern",
		Name:        "The Prancing Pony",
		Description: "A cozy tavern filled with warmth and laughter.",
		Exits: map[string]string{
			"south": "loc.square",
		},
		Items: []string{"item.mug", "item.bread", "item.key"},
		NPCs:  []string{},
	}

	world.Rooms["loc.square"] = square
	world.Rooms["loc.tavern"] = tavern

	return world
}
