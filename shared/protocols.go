package shared

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

func ParseCommand(line string) (*Command, error) {
	value := strings.SplitN(line, " ", 3)

	if len(value) <= 0 {
		return nil, errors.New("Empty Line")
	}

	cmd := &Command{
		Name: value[0],
		Args: value[1:],
	}

	return cmd, nil
}

func FormatResponse(resp *Response) string {
	if resp.Success {
		if resp.Data != nil {
			jsonBytes, _ := json.Marshal(resp.Data)
			return "OK " + string(jsonBytes) + "\n"
		}
		return "OK " + resp.Message + "\n"
	}

	return fmt.Sprintf("ERR %d %s\n", resp.Code, resp.Message)
}

func FormatEvent(evt *Event) string {
    parts := []string{"EVT", evt.Type, evt.SubType, evt.Data}
    result := strings.Join(parts, " ")
    return strings.TrimSpace(result) + "\n"
}
