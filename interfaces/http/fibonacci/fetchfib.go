package fibonacci

import (
	"context"
	"errors"
	"fibonacci/core/config"
	"fibonacci/core/domainerrors"
	"fibonacci/core/utils"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CalculateService interface {
	GetOrCalculate(ctx context.Context, index string) (string, error)
	CalculateSequence(ctx context.Context, index string) (map[string]string, error)
}

type Logger interface {
	Error(msg string, args ...any)
}

type Handler struct {
	logger           Logger
	calculateService CalculateService
}

func NewHandler(calculateService CalculateService, logger Logger) *Handler {
	return &Handler{calculateService: calculateService, logger: logger}
}

func (h *Handler) FetchFibonacci(c *gin.Context) {
	index := c.Param("index")

	cannot, err := utils.CheckMax(index)
	if errors.Is(err, domainerrors.InvalidIndex) {
		h.logger.Error("FetchFibonacci: " + err.Error())
		c.JSON(http.StatusBadRequest, domainerrors.InvalidIndex)
		return
	}

	if cannot {
		h.logger.Error("FetchFibonacci: invalid index: " + index)
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("index is very big, max permission %v", config.MAX_INDEX)})
		return
	}

	res, err := h.calculateService.GetOrCalculate(c, index)
	if errors.Is(err, domainerrors.InvalidIndex) {
		h.logger.Error("FetchFibonacci: " + err.Error())
		c.JSON(http.StatusBadRequest, domainerrors.InvalidIndex)
		return
	}
	if err != nil {
		h.logger.Error("FetchFibonacci: " + err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"FetchFibonacci": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"Your digit of fibonacci": res})
}

func (h *Handler) FetchFibonacciSequence(c *gin.Context) {
	index := c.Param("index")

	cannot, err := utils.CheckMax(index)
	if errors.Is(err, domainerrors.InvalidIndex) {
		h.logger.Error("FetchFibonacci " + err.Error())
		c.JSON(http.StatusBadRequest, domainerrors.InvalidIndex)
		return
	}

	if cannot {
		h.logger.Error("FetchFibonacciSequence " + err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("index is very big, max permission %v", config.MAX_INDEX)})
		return
	}

	respMap, err := h.calculateService.CalculateSequence(c, index)
	if errors.Is(err, domainerrors.InvalidIndex) {
		h.logger.Error("FetchFibonacciSequence: " + err.Error())
		c.JSON(http.StatusBadRequest, domainerrors.InvalidIndex)
		return
	}
	if err != nil {
		h.logger.Error("FetchFibonacciSequence: " + err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"FetchFibonacciSequence": err})
		return
	}

	c.JSON(http.StatusOK, gin.H{"Your sequence of fibonacci": respMap})
}
