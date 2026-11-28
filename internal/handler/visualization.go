package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"example.com/train-ticket-system/backend-app/internal/repository"
	"example.com/train-ticket-system/backend-app/internal/service"
	"example.com/train-ticket-system/backend-app/internal/workerpool"

	"github.com/gin-gonic/gin"
)

type VisualizationHandler struct {
	service *service.TrainService
	pool    *workerpool.WorkerPool
}

func NewVisualizationHandler(
	svc *service.TrainService,
	pool *workerpool.WorkerPool,
) *VisualizationHandler {

	return &VisualizationHandler{
		service: svc,
		pool:    pool,
	}
}

// 注册可视化接口。
func (h *VisualizationHandler) RegisterRoutes(
	router *gin.Engine,
) {
	group := router.Group("/api/visualization")

	group.GET("/runtime", h.runtime)
	group.GET("/trie", h.trie)
	group.GET("/trie/trace", h.trieTrace)
	group.GET("/heap", h.heap)
	group.GET("/bitmap/:train_id", h.bitmap)
	group.GET("/bitmap/:train_id/preview", h.bitmapPreview)
}

// 1. 任务调度系统快照。
func (h *VisualizationHandler) runtime(c *gin.Context) {

	queue := h.pool.QueueSnapshot()
	workers := h.pool.WorkersSnapshot()

	running := 0
	idle := 0
	stopped := 0

	for _, worker := range workers {
		switch worker.Status {
		case "running":
			running++
		case "idle":
			idle++
		case "stopped":
			stopped++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"queue":   queue,
			"workers": workers,

			"worker_count":  len(workers),
			"running_count": running,
			"idle_count":    idle,
			"stopped_count": stopped,

			"captured_at": time.Now(),
		},
	})
}

// 2. Trie 完整树形快照。
func (h *VisualizationHandler) trie(c *gin.Context) {

	state, err := h.service.StationSnapshot(
		c.Request.Context(),
	)

	if err != nil {
		respondVisualizationError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": state,
	})
}

// 3. Trie 查询过程。
func (h *VisualizationHandler) trieTrace(c *gin.Context) {

	prefix := c.Query("prefix")

	limit, err := strconv.Atoi(
		c.DefaultQuery("limit", "10"),
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "limit 必须是整数",
		})
		return
	}

	state, err := h.service.StationTrace(
		c.Request.Context(),
		prefix,
		limit,
	)

	if err != nil {
		respondVisualizationError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": state,
	})
}

// 4. Heap Top-K 执行过程。
func (h *VisualizationHandler) heap(c *gin.Context) {

	from := c.Query("from")
	to := c.Query("to")

	strategy := c.DefaultQuery("strategy", "price")

	k, err := strconv.Atoi(
		c.DefaultQuery("k", "3"),
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "k 必须是整数",
		})
		return
	}

	result, trace, err := h.service.RecommendTrainsWithTrace(
		c.Request.Context(),
		from,
		to,
		strategy,
		k,
	)

	if err != nil {
		respondVisualizationError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"strategy": strategy,
			"k":        k,
			"results":  result,
			"trace":    trace,
		},
	})
}

// 5. Bitmap 真实座位快照。
func (h *VisualizationHandler) bitmap(c *gin.Context) {

	state, err := h.service.SeatSnapshot(
		c.Request.Context(),
		c.Param("train_id"),
	)

	if err != nil {
		respondVisualizationError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": state,
	})
}

// 6. Bitmap 分配预演。
func (h *VisualizationHandler) bitmapPreview(c *gin.Context) {

	quantity, err := strconv.Atoi(
		c.DefaultQuery("quantity", "2"),
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "quantity 必须是整数",
		})
		return
	}

	state, err := h.service.PreviewSeatAllocation(
		c.Request.Context(),
		c.Param("train_id"),
		quantity,
	)

	if err != nil {
		respondVisualizationError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": state,
	})
}

// 复用原有业务错误处理。
func respondVisualizationError(
	c *gin.Context,
	err error,
) {
	if errors.Is(err, repository.ErrSeatStateConflict) {
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})
		return
	}

	respondError(c, err)
}
