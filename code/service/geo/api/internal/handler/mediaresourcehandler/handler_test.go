package mediaresourcehandler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/logic/mediaresourcelogic"
)

type testPlatformStore struct {
	token  string
	orders map[string]map[string]bool
}

func (s *testPlatformStore) Token(context.Context) (string, error) { return s.token, nil }
func (s *testPlatformStore) OwnsOrder(_ context.Context, tenant, order string) (bool, error) {
	return s.orders[tenant][order], nil
}
func (s *testPlatformStore) RecordOrder(_ context.Context, tenant string, order mediaresourcelogic.OrderRow, _ mediaresourcelogic.OrderSnapshot) error {
	if s.orders[tenant] == nil {
		s.orders[tenant] = make(map[string]bool)
	}
	s.orders[tenant][order.ID] = true
	return nil
}

func (s *testPlatformStore) OrderRows(_ context.Context, tenant string) ([]mediaresourcelogic.OrderRow, error) {
	rows := make([]mediaresourcelogic.OrderRow, 0, len(s.orders[tenant]))
	for id := range s.orders[tenant] {
		rows = append(rows, mediaresourcelogic.OrderRow{ID: id, OrderNo: id})
	}
	return rows, nil
}

func (s *testPlatformStore) UpdateOrderStatus(ctx context.Context, tenant, id string, _ json.RawMessage) (mediaresourcelogic.OrderRow, error) {
	return s.OrderRow(ctx, tenant, id)
}

func (s *testPlatformStore) OrderRow(_ context.Context, tenant, id string) (mediaresourcelogic.OrderRow, error) {
	if s.orders[tenant][id] {
		return mediaresourcelogic.OrderRow{ID: id, OrderNo: id}, nil
	}
	return mediaresourcelogic.OrderRow{}, nil
}

func TestPlatformTokenAndTenantOrders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	token := "mr_" + strings.Repeat("a", 64)
	const orderA = "0bb6c778-9a32-48e3-b05a-9d63379f9931"
	const orderB = "0bb6c778-9a32-48e3-b05a-9d63379f9932"
	const external = "/api/geo/openapi/media-resources"
	key := func(tenant string) string {
		sum := sha256.Sum256([]byte(tenant + "\x00order-key"))
		return hex.EncodeToString(sum[:])
	}
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token || r.Header.Get("TENANT_ID") != "" {
			t.Error("unexpected upstream authentication")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case external + "/orders":
			var order string
			switch r.Header.Get("Idempotency-Key") {
			case key("tenant-a"):
				order = orderA
			case key("tenant-b"):
				order = orderB
			default:
				t.Error("order idempotency key was not scoped")
			}
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"id":"` + order + `"}`))
		case external + "/orders/" + orderA:
			_, _ = w.Write([]byte(`{"order":{"id":"` + orderA + `"}}`))
		default:
			t.Error("unexpected upstream path")
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer upstream.Close()
	t.Setenv("MEDIA_RESOURCES_URL", upstream.URL+"/api")
	store := &testPlatformStore{token: token, orders: make(map[string]map[string]bool)}
	l := mediaresourcelogic.MediaResourceLogic{Store: store, Client: upstream.Client()}
	router := gin.New()
	const orderPath = "/media-release/orders"
	orders := router.Group(orderPath, FeatureUserHandler(nil))
	orders.POST("", proxy(l, "/orders"))
	orders.GET(orderA, proxy(l, "/orders/"+orderA))

	send := func(method, path, uid, tenant, body string, expected int) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:41000"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("USER_ID", uid)
		req.Header.Set("PLATFORM_ID", "3")
		req.Header.Set("TENANT_ID", tenant)
		req.Header.Set("Idempotency-Key", "order-key")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != expected || strings.Contains(rec.Body.String(), token) {
			t.Fatalf("%s %s returned unexpected status or exposed the platform token: %d", method, path, rec.Code)
		}
	}

	send(http.MethodPost, orderPath, "7", "tenant-a", "{}", http.StatusOK)
	send(http.MethodPost, orderPath, "8", "tenant-b", "{}", http.StatusOK)
	send(http.MethodGet, orderPath+"/"+orderA, "8", "tenant-b", "", http.StatusNotFound)
	send(http.MethodGet, orderPath+"/"+orderA, "7", "tenant-a", "", http.StatusOK)
}

func (s *testPlatformStore) OrderSnapshot(context.Context, string, string) (mediaresourcelogic.OrderSnapshot, error) {
	return mediaresourcelogic.OrderSnapshot{}, nil
}
