package prometheus

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var systemCounter = make(map[string]*prometheus.CounterVec)

var fibonacciCounter *prometheus.CounterVec

type Event string

const (
	FibonacciCacheHit  Event = "cache_hit"
	FibonacciCacheMiss Event = "cache_miss"
)

type StatMeter interface {
	CountEvent(system string, event Event)
}

type promMetrics struct{}

func InitMetrics(engine *gin.Engine) StatMeter {

	fibonacciCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Subsystem: "webapp",
			Name:      "fibonacci",
			Help:      "",
		},
		[]string{"event"},
	)

	prometheus.MustRegister(fibonacciCounter)

	systemCounter["fibonacci"] = fibonacciCounter

	engine.GET("/metrics", func(c *gin.Context) {
		handler := promhttp.Handler()
		handler.ServeHTTP(c.Writer, c.Request)
	})

	return promMetrics{}
}

func countEvent(system, event string) {
	if counter, ok := systemCounter[system]; ok {
		counter.WithLabelValues(event).Inc()
	} else {
		log.Printf("System not found: %s", system)
	}
}

func (promMetrics) CountEvent(system string, event Event) {
	countEvent(system, string(event))
}
