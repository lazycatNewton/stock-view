package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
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
	ID        int               `json:"id"`
	Name      string            `json:"name"`
	ParentID  *int              `json:"parent_id"`
	Level     int               `json:"level"`
	SortOrder int               `json:"sort_order"`
	Children  []*sectorResponse `json:"children,omitempty"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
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
	Name      string `json:"name"`
	ParentID  *int   `json:"parent_id"`
	SortOrder *int   `json:"sort_order"`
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
		sectors, err := collectSectorSubtree(ctx, database.Ent.Sector, id)
		if err != nil {
			respondEntError(c, err)
			return
		}
		sectorIDs := make([]int, 0, len(sectors))
		for _, sector := range sectors {
			sectorIDs = append(sectorIDs, sector.ID)
		}
		query.Where(stockpkg.HasSectorsWith(sectorpkg.IDIn(sectorIDs...)))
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
		Order(sectorpkg.ByLevel(), sectorpkg.BySortOrder(), sectorpkg.ByName()).
		All(ctx)
	if err != nil {
		respondEntError(c, err)
		return
	}

	nodes := make([]*sectorResponse, 0, len(sectors))
	for _, item := range sectors {
		node := sectorToResponse(item)
		nodes = append(nodes, &node)
	}
	if c.Query("flat") == "true" {
		c.JSON(http.StatusOK, nodes)
		return
	}
	c.JSON(http.StatusOK, buildSectorTree(nodes))
}

func createSector(c *gin.Context) {
	var req createSectorRequest
	if !bindJSON(c, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)

	ctx := c.Request.Context()
	level, err := levelForParent(ctx, req.ParentID)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	create := database.Ent.Sector.Create().
		SetName(req.Name).
		SetLevel(level).
		SetNillableParentID(req.ParentID)
	if req.SortOrder != nil {
		create.SetSortOrder(*req.SortOrder)
	}
	created, err := create.Save(ctx)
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

	ctx := c.Request.Context()
	tx, err := database.Ent.Tx(ctx)
	if err != nil {
		respondEntError(c, err)
		return
	}
	defer rollbackUnlessCommitted(tx)

	update := tx.Sector.UpdateOneID(id)
	var relevel *struct {
		oldLevel int
		newLevel int
	}
	if value, exists := raw["name"]; exists {
		var name string
		if err := json.Unmarshal(value, &name); err != nil {
			respondError(c, http.StatusBadRequest, "invalid sector name")
			return
		}
		update.SetName(strings.TrimSpace(name))
	}
	if value, exists := raw["sort_order"]; exists {
		var sortOrder int
		if err := json.Unmarshal(value, &sortOrder); err != nil {
			respondError(c, http.StatusBadRequest, "invalid sort_order")
			return
		}
		update.SetSortOrder(sortOrder)
	}
	if value, exists := raw["parent_id"]; exists {
		parentID, err := decodeNullableInt(value)
		if err != nil {
			respondError(c, http.StatusBadRequest, "invalid parent_id")
			return
		}
		current, err := tx.Sector.Get(ctx, id)
		if err != nil {
			respondEntError(c, err)
			return
		}
		newLevel, err := validateSectorMove(ctx, tx.Sector, id, parentID)
		if err != nil {
			respondError(c, http.StatusBadRequest, err.Error())
			return
		}
		relevel = &struct {
			oldLevel int
			newLevel int
		}{oldLevel: current.Level, newLevel: newLevel}
		if parentID == nil {
			update.ClearParentID().SetLevel(newLevel)
		} else {
			update.SetParentID(*parentID).SetLevel(newLevel)
		}
	}

	updated, err := update.Save(ctx)
	if err != nil {
		respondEntError(c, err)
		return
	}
	if relevel != nil {
		if err := relevelDescendants(ctx, tx.Sector, id, relevel.oldLevel, relevel.newLevel); err != nil {
			respondEntError(c, err)
			return
		}
		updated.Level = relevel.newLevel
	}
	if err := tx.Commit(); err != nil {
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

	nodes, err := collectSectorSubtree(ctx, tx.Sector, id)
	if err != nil {
		respondEntError(c, err)
		return
	}
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].Level > nodes[j].Level
	})
	for _, node := range nodes {
		if _, err := tx.Sector.UpdateOneID(node.ID).ClearStocks().Save(ctx); err != nil {
			respondEntError(c, err)
			return
		}
		if err := tx.Sector.DeleteOneID(node.ID).Exec(ctx); err != nil {
			respondEntError(c, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		respondEntError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func levelForParent(ctx context.Context, parentID *int) (int, error) {
	if parentID == nil {
		return 1, nil
	}
	parent, err := database.Ent.Sector.Get(ctx, *parentID)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, fmt.Errorf("parent sector not found")
		}
		return 0, err
	}
	if parent.Level >= 2 {
		return 0, fmt.Errorf("sector level cannot exceed 2")
	}
	return parent.Level + 1, nil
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
		ID:        item.ID,
		Name:      item.Name,
		ParentID:  item.ParentID,
		Level:     item.Level,
		SortOrder: item.SortOrder,
		CreatedAt: item.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: item.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func buildSectorTree(nodes []*sectorResponse) []*sectorResponse {
	byID := make(map[int]*sectorResponse, len(nodes))
	for _, node := range nodes {
		node.Children = nil
		byID[node.ID] = node
	}
	roots := []*sectorResponse{}
	for _, node := range nodes {
		if node.ParentID == nil {
			roots = append(roots, node)
			continue
		}
		parent, ok := byID[*node.ParentID]
		if !ok {
			roots = append(roots, node)
			continue
		}
		parent.Children = append(parent.Children, node)
	}
	return roots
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

func validateSectorMove(ctx context.Context, client *ent.SectorClient, id int, parentID *int) (int, error) {
	current, err := client.Get(ctx, id)
	if err != nil {
		return 0, err
	}
	if parentID == nil {
		return 1, ensureSubtreeDepth(ctx, client, id, 1)
	}
	if *parentID == id {
		return 0, fmt.Errorf("sector cannot be its own parent")
	}
	descendants, err := collectSectorSubtree(ctx, client, id)
	if err != nil {
		return 0, err
	}
	for _, descendant := range descendants {
		if descendant.ID == *parentID {
			return 0, fmt.Errorf("sector cannot move under its descendant")
		}
	}
	parent, err := client.Get(ctx, *parentID)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, fmt.Errorf("parent sector not found")
		}
		return 0, err
	}
	newLevel := parent.Level + 1
	if newLevel > 2 {
		return 0, fmt.Errorf("sector level cannot exceed 2")
	}
	if err := ensureSubtreeDepth(ctx, client, current.ID, newLevel); err != nil {
		return 0, err
	}
	return newLevel, nil
}

func ensureSubtreeDepth(ctx context.Context, client *ent.SectorClient, rootID int, rootLevel int) error {
	nodes, err := collectSectorSubtree(ctx, client, rootID)
	if err != nil {
		return err
	}
	var currentRootLevel int
	for _, node := range nodes {
		if node.ID == rootID {
			currentRootLevel = node.Level
			break
		}
	}
	for _, node := range nodes {
		level := rootLevel + (node.Level - currentRootLevel)
		if level > 2 {
			return fmt.Errorf("moving this sector would exceed the 2-level limit")
		}
	}
	return nil
}

func relevelDescendants(ctx context.Context, client *ent.SectorClient, rootID int, oldRootLevel int, newRootLevel int) error {
	nodes, err := collectSectorSubtree(ctx, client, rootID)
	if err != nil {
		return err
	}
	for _, node := range nodes {
		if node.ID == rootID {
			continue
		}
		level := newRootLevel + (node.Level - oldRootLevel)
		if _, err := client.UpdateOneID(node.ID).SetLevel(level).Save(ctx); err != nil {
			return err
		}
	}
	return nil
}

func collectSectorSubtree(ctx context.Context, client *ent.SectorClient, rootID int) ([]*ent.Sector, error) {
	root, err := client.Get(ctx, rootID)
	if err != nil {
		return nil, err
	}
	result := []*ent.Sector{root}
	children, err := client.Query().Where(sectorpkg.ParentIDEQ(rootID)).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, child := range children {
		childTree, err := collectSectorSubtree(ctx, client, child.ID)
		if err != nil {
			return nil, err
		}
		result = append(result, childTree...)
	}
	return result, nil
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

func decodeNullableInt(raw json.RawMessage) (*int, error) {
	if string(raw) == "null" {
		return nil, nil
	}
	var value int
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	return &value, nil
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
