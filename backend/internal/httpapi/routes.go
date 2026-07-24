package httpapi

import "github.com/gin-gonic/gin"

func RegisterRoutes(router gin.IRouter) {
	RegisterStockRoutes(router.Group("/stocks"))
	RegisterSectorRoutes(router.Group("/sectors"))
}

func RegisterStockRoutes(router gin.IRouter) {
	router.GET("", listStocks)
	router.POST("", createStock)
	router.GET("/:id", getStock)
	router.PATCH("/:id", updateStock)
	router.DELETE("/:id", deleteStock)
}

func RegisterSectorRoutes(router gin.IRouter) {
	router.GET("", listSectors)
	router.POST("", createSector)
	router.GET("/:id", getSector)
	router.PATCH("/:id", updateSector)
	router.DELETE("/:id", deleteSector)
}
