package tioanime

import (
	"strconv"

	"github.com/dst3v3n/api-anime/internal/adapters/httpapi/handlers/response"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/gin-gonic/gin"
)

func (anime *TioanimeHandler) Search(c *gin.Context) {
	animeSearch := c.Query("q")
	if animeSearch == "" {
		response.Error(c, apperrors.E("TioanimeHandler", "Search", apperrors.KindInvalidInput, apperrors.ErrRequiredField))
		return
	}

	page := c.DefaultQuery("page", "1")
	pageUint, err := strconv.ParseUint(page, 10, 64)
	if err != nil {
		response.Error(c, apperrors.E("TioanimeHandler", "Search", apperrors.KindInvalidInput, apperrors.ErrInvalidPagination))
		return
	}

	if pageUint < 1 {
		response.Error(c, apperrors.E("TioanimeHandler", "Search", apperrors.KindInvalidInput, apperrors.ErrInvalidPagination))
		return
	}

	animeResult, err := anime.tioanime.Search(c.Request.Context(), animeSearch, uint(pageUint))
	if err != nil {
		response.Error(c, apperrors.Wrap("TioanimeHandler", "Search", err))
		return
	}

	response.OK(c, animeResult)
}
