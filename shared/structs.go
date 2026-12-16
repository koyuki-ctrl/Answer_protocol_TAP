package shared

const (
	PORT string = ":8080"
)

type Command struct {
	Name string
	Args []string
}

type Response struct {
	Success bool
	Code    int
	Message string
	Data    any
}

type Event struct {
	Type    string
	SubType string
	Data    string
}

type Item struct {
	Id          string
	Name        string
	Description string
	obtainable  bool
}

type Items struct {
	Type map[string]*Items
}

type NPC struct {
	Name        string
	Description string
	Dialogue    []string
	Stats       struct{}
}

type NPCS struct {
	Type map[string]*NPC
}
