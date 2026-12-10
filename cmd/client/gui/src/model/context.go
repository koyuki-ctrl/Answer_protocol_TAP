package model

import (
	"tap/cmd/client/gui/src/service"
	"tap/cmd/client/gui/src/utils"
)

type GameConfig struct {
}

type GameContext struct {
	Config          GameConfig
	ResourceManager *utils.ResourceManager
	PlayerName      string
	TCPClient       *service.TCPClient
}
