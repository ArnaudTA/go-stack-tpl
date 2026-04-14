package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

type Service struct {
	userOperations   *prometheus.CounterVec
	userCacheResults *prometheus.CounterVec
}

func NewService(registerer prometheus.Registerer) *Service {
	if registerer == nil {
		registerer = prometheus.DefaultRegisterer
	}

	service := &Service{
		userOperations: prometheus.NewCounterVec(prometheus.CounterOpts{
			Subsystem: "users",
			Name:      "operations_total",
			Help:      "User service operations by name and result.",
		}, []string{"operation", "result"}),
		userCacheResults: prometheus.NewCounterVec(prometheus.CounterOpts{
			Subsystem: "users",
			Name:      "cache_total",
			Help:      "User cache access results.",
		}, []string{"result"}),
	}

	registerer.MustRegister(service.userOperations, service.userCacheResults)
	service.initializeSeries()

	return service
}

func (s *Service) initializeSeries() {
	for _, operation := range []string{"list", "get", "create", "delete"} {
		s.userOperations.WithLabelValues(operation, "success")
		s.userOperations.WithLabelValues(operation, "error")
	}

	for _, result := range []string{"hit", "miss", "error"} {
		s.userCacheResults.WithLabelValues(result)
	}
}

func (s *Service) ObserveUserOperation(operation string, success bool) {
	result := "success"
	if !success {
		result = "error"
	}
	s.userOperations.WithLabelValues(operation, result).Inc()
}

func (s *Service) ObserveUserCache(result string) {
	s.userCacheResults.WithLabelValues(result).Inc()
}
