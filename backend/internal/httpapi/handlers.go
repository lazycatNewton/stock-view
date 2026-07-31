package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"stock-view/backend/ent"
	sectorpkg "stock-view/backend/ent/sector"
	stockpkg "stock-view/backend/ent/stock"
	"stock-view/backend/internal/database"
)

type stockResponse struct {
	ID        int              `json:"id"`
	Code      string           `json:"code"`
	Name      string           `json:"name"`
	Market    stockpkg.Market  `json:"market"`
	Status    stockpkg.Status  `json:"status"`
	Hidden    bool             `json:"hidden"`
	Sectors   []sectorResponse `json:"sectors"`
	CreatedAt string           `json:"created_at"`
	UpdatedAt string           `json:"updated_at"`
}

type paginatedStockResponse struct {
	Items      []stockResponse `json:"items"`
	Total      int             `json:"total"`
	Page       int             `json:"page"`
	PageSize   int             `json:"page_size"`
	TotalPages int             `json:"total_pages"`
}

type sectorResponse struct {
	ID   int            `json:"id"`
	Name string         `json:"name"`
	Type sectorpkg.Type `json:"type"`
}

type createStockRequest struct {
	Code      string          `json:"code"`
	Name      string          `json:"name"`
	Market    stockpkg.Market `json:"market"`
	Status    stockpkg.Status `json:"status"`
	Hidden    bool            `json:"hidden"`
	SectorIDs []int           `json:"sector_ids"`
}

type updateStockRequest struct {
	Code      *string          `json:"code"`
	Name      *string          `json:"name"`
	Market    *stockpkg.Market `json:"market"`
	Status    *stockpkg.Status `json:"status"`
	Hidden    *bool            `json:"hidden"`
	SectorIDs *[]int           `json:"sector_ids"`
}

type createSectorRequest struct {
	Name string         `json:"name"`
	Type sectorpkg.Type `json:"type"`
}

func listStocks(c *gin.Context) {
	ctx := c.Request.Context()
	page, pageSize, ok := parsePagination(c)
	if !ok {
		return
	}

	query := database.Ent.Stock.Query()
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		query.Where(stockpkg.Or(stockpkg.CodeHasPrefix(q), stockpkg.NameHasPrefix(q)))
	}
	if market := strings.TrimSpace(c.Query("market")); market != "" {
		query.Where(stockpkg.MarketEQ(stockpkg.Market(market)))
	}
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		query.Where(stockpkg.StatusEQ(stockpkg.Status(status)))
	}
	if hidden := strings.TrimSpace(c.Query("hidden")); hidden != "" {
		value, err := strconv.ParseBool(hidden)
		if err != nil {
			respondError(c, http.StatusBadRequest, "invalid hidden filter")
			return
		}
		query.Where(stockpkg.HiddenEQ(value))
	}
	if sectorID := strings.TrimSpace(c.Query("sector_id")); sectorID != "" {
		id, err := strconv.Atoi(sectorID)
		if err != nil || id <= 0 {
			respondError(c, http.StatusBadRequest, "invalid sector_id")
			return
		}
		query.Where(stockpkg.HasSectorsWith(sectorpkg.IDEQ(id)))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		respondEntError(c, err)
		return
	}

	stocks, err := query.
		Order(stockpkg.ByID()).
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		WithSectors().
		All(ctx)
	if err != nil {
		respondEntError(c, err)
		return
	}

	result := make([]stockResponse, 0, len(stocks))
	for _, item := range stocks {
		result = append(result, stockToResponse(item))
	}
	c.JSON(http.StatusOK, paginatedStockResponse{
		Items:      result,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages(total, pageSize),
	})
}

func createStock(c *gin.Context) {
	var req createStockRequest
	if !bindJSON(c, &req) {
		return
	}
	req.Code = strings.TrimSpace(req.Code)
	req.Name = strings.TrimSpace(req.Name)

	ctx := c.Request.Context()
	tx, err := database.Ent.Tx(ctx)
	if err != nil {
		respondEntError(c, err)
		return
	}
	defer rollbackUnlessCommitted(tx)

	if err := ensureSectorsExist(ctx, tx.Sector, req.SectorIDs); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	sectorIDs := uniqueInts(req.SectorIDs)
	create := tx.Stock.Create().
		SetCode(req.Code).
		SetName(req.Name).
		SetMarket(req.Market).
		SetHidden(req.Hidden)
	if len(sectorIDs) > 0 {
		create.AddSectorIDs(sectorIDs...)
	}
	if req.Status != "" {
		create.SetStatus(req.Status)
	}
	created, err := create.Save(ctx)
	if err != nil {
		respondEntError(c, err)
		return
	}
	if err := tx.Commit(); err != nil {
		respondEntError(c, err)
		return
	}

	respondStockByID(c, created.ID, http.StatusCreated)
}

func getStock(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	respondStockByID(c, id, http.StatusOK)
}

func updateStock(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req updateStockRequest
	if !bindJSON(c, &req) {
		return
	}

	ctx := c.Request.Context()
	tx, err := database.Ent.Tx(ctx)
	if err != nil {
		respondEntError(c, err)
		return
	}
	defer rollbackUnlessCommitted(tx)

	update := tx.Stock.UpdateOneID(id)
	if req.Code != nil {
		update.SetCode(strings.TrimSpace(*req.Code))
	}
	if req.Name != nil {
		update.SetName(strings.TrimSpace(*req.Name))
	}
	if req.Market != nil {
		update.SetMarket(*req.Market)
	}
	if req.Status != nil {
		update.SetStatus(*req.Status)
	}
	if req.Hidden != nil {
		update.SetHidden(*req.Hidden)
	}
	if _, err := update.Save(ctx); err != nil {
		respondEntError(c, err)
		return
	}
	if req.SectorIDs != nil {
		sectorIDs := uniqueInts(*req.SectorIDs)
		if err := ensureSectorsExist(ctx, tx.Sector, sectorIDs); err != nil {
			respondError(c, http.StatusBadRequest, err.Error())
			return
		}
		update.ClearSectors()
		if len(sectorIDs) > 0 {
			update.AddSectorIDs(sectorIDs...)
		}
	}
	if err := tx.Commit(); err != nil {
		respondEntError(c, err)
		return
	}

	respondStockByID(c, id, http.StatusOK)
}

func deleteStock(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	updated, err := database.Ent.Stock.UpdateOneID(id).
		SetStatus(stockpkg.StatusInactive).
		SetHidden(true).
		Save(ctx)
	if err != nil {
		respondEntError(c, err)
		return
	}
	c.JSON(http.StatusOK, stockToResponse(updated))
}

func respondStockByID(c *gin.Context, id int, status int) {
	item, err := database.Ent.Stock.Query().
		Where(stockpkg.IDEQ(id)).
		WithSectors().
		Only(c.Request.Context())
	if err != nil {
		respondEntError(c, err)
		return
	}
	c.JSON(status, stockToResponse(item))
}

func listSectors(c *gin.Context) {
	ctx := c.Request.Context()
	sectors, err := database.Ent.Sector.Query().
		Order(sectorpkg.ByType(), sectorpkg.ByID()).
		All(ctx)
	if err != nil {
		respondEntError(c, err)
		return
	}

	result := make([]sectorResponse, 0, len(sectors))
	for _, item := range sectors {
		result = append(result, sectorToResponse(item))
	}
	c.JSON(http.StatusOK, result)
}

func createSector(c *gin.Context) {
	var req createSectorRequest
	if !bindJSON(c, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)

	if !validSectorType(req.Type) {
		respondError(c, http.StatusBadRequest, "invalid sector type")
		return
	}

	create := database.Ent.Sector.Create().
		SetName(req.Name).
		SetType(req.Type)
	created, err := create.Save(c.Request.Context())
	if err != nil {
		respondEntError(c, err)
		return
	}
	c.JSON(http.StatusCreated, sectorToResponse(created))
}

func getSector(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	item, err := database.Ent.Sector.Get(c.Request.Context(), id)
	if err != nil {
		respondEntError(c, err)
		return
	}
	c.JSON(http.StatusOK, sectorToResponse(item))
}

func updateSector(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	raw := map[string]json.RawMessage{}
	if !bindJSON(c, &raw) {
		return
	}

	update := database.Ent.Sector.UpdateOneID(id)
	if value, exists := raw["name"]; exists {
		var name string
		if err := json.Unmarshal(value, &name); err != nil {
			respondError(c, http.StatusBadRequest, "invalid sector name")
			return
		}
		update.SetName(strings.TrimSpace(name))
	}
	if value, exists := raw["type"]; exists {
		var sectorType sectorpkg.Type
		if err := json.Unmarshal(value, &sectorType); err != nil || !validSectorType(sectorType) {
			respondError(c, http.StatusBadRequest, "invalid sector type")
			return
		}
		update.SetType(sectorType)
	}

	updated, err := update.Save(c.Request.Context())
	if err != nil {
		respondEntError(c, err)
		return
	}
	c.JSON(http.StatusOK, sectorToResponse(updated))
}

func deleteSector(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	tx, err := database.Ent.Tx(ctx)
	if err != nil {
		respondEntError(c, err)
		return
	}
	defer rollbackUnlessCommitted(tx)

	if _, err := tx.Sector.UpdateOneID(id).ClearStocks().Save(ctx); err != nil {
		respondEntError(c, err)
		return
	}
	if err := tx.Sector.DeleteOneID(id).Exec(ctx); err != nil {
		respondEntError(c, err)
		return
	}
	if err := tx.Commit(); err != nil {
		respondEntError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func stockToResponse(item *ent.Stock) stockResponse {
	sectors := []sectorResponse{}
	if loadedSectors, err := item.Edges.SectorsOrErr(); err == nil {
		for _, sector := range loadedSectors {
			sectors = append(sectors, sectorToResponse(sector))
		}
	}
	return stockResponse{
		ID:        item.ID,
		Code:      item.Code,
		Name:      item.Name,
		Market:    item.Market,
		Status:    item.Status,
		Hidden:    item.Hidden,
		Sectors:   sectors,
		CreatedAt: item.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: item.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func sectorToResponse(item *ent.Sector) sectorResponse {
	return sectorResponse{
		ID:   item.ID,
		Name: item.Name,
		Type: item.Type,
	}
}

func validSectorType(value sectorpkg.Type) bool {
	return value == sectorpkg.TypeIndustry || value == sectorpkg.TypeNotion
}

func ensureSectorsExist(ctx context.Context, client *ent.SectorClient, ids []int) error {
	ids = uniqueInts(ids)
	if len(ids) == 0 {
		return nil
	}
	count, err := client.Query().Where(sectorpkg.IDIn(ids...)).Count(ctx)
	if err != nil {
		return err
	}
	if count != len(ids) {
		return fmt.Errorf("one or more sectors do not exist")
	}
	return nil
}

func uniqueInts(values []int) []int {
	seen := map[int]struct{}{}
	result := make([]int, 0, len(values))
	for _, value := range values {
		if value <= 0 {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func parseIDParam(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		respondError(c, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

func parsePagination(c *gin.Context) (int, int, bool) {
	page := 1
	pageSize := 20

	if rawPage := strings.TrimSpace(c.Query("page")); rawPage != "" {
		parsed, err := strconv.Atoi(rawPage)
		if err != nil || parsed <= 0 {
			respondError(c, http.StatusBadRequest, "invalid page")
			return 0, 0, false
		}
		page = parsed
	}

	if rawPageSize := strings.TrimSpace(c.Query("page_size")); rawPageSize != "" {
		parsed, err := strconv.Atoi(rawPageSize)
		if err != nil {
			respondError(c, http.StatusBadRequest, "invalid page_size")
			return 0, 0, false
		}
		switch parsed {
		case 20, 50, 100:
			pageSize = parsed
		default:
			respondError(c, http.StatusBadRequest, "page_size must be one of 20, 50, or 100")
			return 0, 0, false
		}
	}

	return page, pageSize, true
}

func totalPages(total int, pageSize int) int {
	if total == 0 {
		return 0
	}
	return (total + pageSize - 1) / pageSize
}

func bindJSON(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		respondError(c, http.StatusBadRequest, "invalid request body")
		return false
	}
	return true
}

func rollbackUnlessCommitted(tx *ent.Tx) {
	_ = tx.Rollback()
}

func respondEntError(c *gin.Context, err error) {
	switch {
	case ent.IsNotFound(err):
		respondError(c, http.StatusNotFound, "resource not found")
	case ent.IsConstraintError(err):
		respondError(c, http.StatusConflict, "resource conflicts with an existing record")
	case ent.IsValidationError(err):
		respondError(c, http.StatusBadRequest, err.Error())
	default:
		respondError(c, http.StatusInternalServerError, err.Error())
	}
}

func respondError(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": message})
}
