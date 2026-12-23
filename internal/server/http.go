package server

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"go-start-layout-kratos/internal/biz"
)

func NewHTTP(addr string, greeter *biz.Greeter) *khttp.Server {
	srv := khttp.NewServer(khttp.Address(addr), khttp.Timeout(3*time.Second))
	srv.ReadHeaderTimeout = 5 * time.Second
	routes := srv.Route("/")
	routes.GET("/health", func(c khttp.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	routes.POST("/hello", func(c khttp.Context) error {
		var input struct {
			Name string `json:"name"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(c.Response(), c.Request().Body, 4096))
		dec.DisallowUnknownFields()
		if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
			return c.JSON(http.StatusBadRequest, map[string]any{"code": 40001, "message": "expected a JSON object with a name"})
		}
		greeting, ok := greeter.Greet(input.Name)
		if !ok {
			return c.JSON(http.StatusBadRequest, map[string]any{"code": 40002, "message": "name is required"})
		}
		return c.JSON(http.StatusOK, map[string]any{"code": 0, "message": greeting})
	})
	return srv
}
