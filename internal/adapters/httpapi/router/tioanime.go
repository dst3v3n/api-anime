package router

import "github.com/gin-gonic/gin"

func (r *Router) tioanimeRoutes(private *gin.RouterGroup) {
	tioanime := private.Group("/anime/tioanime")
	tioanime.GET("/search", r.dependencies.Tioanime.Search)
	tioanime.GET("/recent", r.dependencies.Tioanime.RecentAnime)
	tioanime.GET("/episodes/recent", r.dependencies.Tioanime.RecentEpisode)
	tioanime.GET("/:id_anime", r.dependencies.Tioanime.AnimeInfo)
	tioanime.GET("/:id_anime/episodes/:episode", r.dependencies.Tioanime.EpisodeStreamingProvider)
}
