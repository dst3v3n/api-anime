package tioanime

import (
	"github.com/dst3v3n/api-anime/internal/domain/services/tioanime"
)

type TioanimeHandler struct {
	tioanime *tioanime.TioanimeService
}

func NewTioanimeHandler(anime *tioanime.TioanimeService) *TioanimeHandler {
	return &TioanimeHandler{
		tioanime: anime,
	}
}
