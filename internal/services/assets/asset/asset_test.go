package asset

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Autumn-27/ScopeSentry/internal/models"
	assetrepo "github.com/Autumn-27/ScopeSentry/internal/repositories/assets/asset"
	"github.com/gin-gonic/gin"
)

type fakeAssetRepo struct {
	assetrepo.Repository
	asset        *models.Asset
	getErr       error
	body         models.HttpBody
	bodyErr      error
	bodyHashSeen string
}

func (f *fakeAssetRepo) GetAssetByID(context.Context, string) (*models.Asset, error) {
	return f.asset, f.getErr
}

func (f *fakeAssetRepo) FindBodyByHash(_ context.Context, hash string) (models.HttpBody, error) {
	f.bodyHashSeen = hash
	return f.body, f.bodyErr
}

func newTestGinContext() *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	return c
}

func TestGetAssetByIDMissingReturnsNil(t *testing.T) {
	svc := &service{assetRepo: &fakeAssetRepo{}}
	got, err := svc.GetAssetByID(newTestGinContext(), "507f1f77bcf86cd799439011")
	if err != nil {
		t.Fatalf("GetAssetByID returned error: %v", err)
	}
	if got != nil {
		t.Fatalf("GetAssetByID returned %+v, want nil for missing document", got)
	}
}

func TestGetAssetByIDAttachesBody(t *testing.T) {
	repo := &fakeAssetRepo{
		asset: &models.Asset{ResponseBodyHash: "abc123"},
		body:  models.HttpBody{Content: "response body"},
	}
	svc := &service{assetRepo: repo}
	got, err := svc.GetAssetByID(newTestGinContext(), "507f1f77bcf86cd799439011")
	if err != nil {
		t.Fatalf("GetAssetByID returned error: %v", err)
	}
	if got == nil || got.Body != "response body" {
		t.Fatalf("GetAssetByID = %+v, want body attached", got)
	}
	if repo.bodyHashSeen != "abc123" {
		t.Fatalf("FindBodyByHash called with %q, want abc123", repo.bodyHashSeen)
	}
}
