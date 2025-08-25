package dynamicupstream

import (
	"context"
	"net/http"
	"strings"
)

// Config — конфиг плагина (можно расширить).
type Config struct {
	DefaultUpstream string `json:"defaultUpstream,omitempty"`
}

// CreateConfig — дефолтный конфиг.
func CreateConfig() *Config {
	return &Config{
		DefaultUpstream: "http://default-backend:8080",
	}
}

// DynamicUpstream — структура middleware.
type DynamicUpstream struct {
	next            http.Handler
	defaultUpstream string
	name            string
}

// New создаёт новый middleware.
func New(ctx context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	return &DynamicUpstream{
		next:            next,
		defaultUpstream: config.DefaultUpstream,
		name:            name,
	}, nil
}

// ServeHTTP обрабатывает запрос.
func (m *DynamicUpstream) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	upstream := req.Header.Get("X-Upstream")
	if upstream != "" {
		// если указано без схемы — добавим http://
		if !strings.Contains(upstream, "://") {
			upstream = "http://" + upstream
		}
		// подменяем URL
		req.URL.Scheme = strings.Split(upstream, "://")[0]
		req.URL.Host = strings.Split(upstream, "://")[1]
	} else {
		// если нет заголовка — отправляем на дефолт
		if !strings.Contains(m.defaultUpstream, "://") {
			m.defaultUpstream = "http://" + m.defaultUpstream
		}
		req.URL.Scheme = strings.Split(m.defaultUpstream, "://")[0]
		req.URL.Host = strings.Split(m.defaultUpstream, "://")[1]
	}

	m.next.ServeHTTP(rw, req)
}
