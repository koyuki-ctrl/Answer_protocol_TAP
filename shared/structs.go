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
