package api_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/educhile1/hackaton-uc-api/internal/api"
	"github.com/educhile1/hackaton-uc-api/internal/auth"
	"github.com/educhile1/hackaton-uc-api/internal/config"
	"github.com/educhile1/hackaton-uc-api/internal/db"
	"github.com/educhile1/hackaton-uc-api/internal/observability"
)

type fakeTerritorioStore struct {
	regiones []db.RegionConCentros
	comunas  map[int16][]db.ComunaConCentros
	centros  map[int32][]db.CentroSalud
}

func (f *fakeTerritorioStore) ListRegionesConCentros(_ context.Context) ([]db.RegionConCentros, error) {
	return f.regiones, nil
}

func (f *fakeTerritorioStore) ListComunasConCentrosByRegion(_ context.Context, regionCodigo int16) ([]db.ComunaConCentros, error) {
	return f.comunas[regionCodigo], nil
}

func (f *fakeTerritorioStore) ListCentrosSaludByComuna(_ context.Context, comunaCodigo int32) ([]db.CentroSalud, error) {
	return f.centros[comunaCodigo], nil
}

func newTerritorioTestRouter(t *testing.T, store api.TerritorioStore) http.Handler {
	t.Helper()
	authn, err := auth.NewDevMockAuthenticator("development", "app_session")
	if err != nil {
		t.Fatalf("dev_mock failed: %v", err)
	}
	return api.NewRouter(api.RouterDeps{
		Config: config.Config{
			AppEnv:               "development",
			AuthMode:             "dev_mock",
			AuthCookieName:       "app_session",
			AuthCSRFCookieName:   "csrf_token",
			RateLimitRPS:         100,
			RateLimitBurst:       100,
			PublicRateLimitRPS:   100,
			PublicRateLimitBurst: 100,
		},
		Logger:          observability.NewLoggerWithWriter(io.Discard, "development"),
		Authenticator:   authn,
		Readiness:       fakeReady{},
		TerritorioStore: store,
	})
}

func TestTerritorioSelectorCascada(t *testing.T) {
	store := &fakeTerritorioStore{
		regiones: []db.RegionConCentros{
			{RegionCodigo: 5, RegionNombre: "Valparaíso"},
		},
		comunas: map[int16][]db.ComunaConCentros{
			5: {
				{
					ComunaCodigo: 5101,
					ComunaNombre: "Valparaíso",
					RegionCodigo: 5,
					RegionNombre: "Valparaíso",
				},
			},
		},
		centros: map[int32][]db.CentroSalud{
			5101: {
				{
					CentroID:     1,
					CentroNombre: "CESFAM Plaza Justicia",
					CodigoDeis:   "105101",
					ComunaCodigo: 5101,
				},
			},
		},
	}

	router := newTerritorioTestRouter(t, store)

	// 1. Protected /api/v1/regiones without auth -> 401
	reqUnauth := httptest.NewRequest(http.MethodGet, "/api/v1/regiones", nil)
	recUnauth := httptest.NewRecorder()
	router.ServeHTTP(recUnauth, reqUnauth)
	assertProblemJSON(t, recUnauth, http.StatusUnauthorized)

	// 2. Step 1 (authenticated) returns integer region_codigo = 5
	reqReg := httptest.NewRequest(http.MethodGet, "/api/v1/regiones", nil)
	reqReg.Header.Set("X-Dev-Tenant-ID", "t1")
	reqReg.Header.Set("X-Dev-User-ID", "u1")
	recReg := httptest.NewRecorder()
	router.ServeHTTP(recReg, reqReg)
	if recReg.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/regiones, got %d (%s)", recReg.Code, recReg.Body.String())
	}
	var regiones []api.RegionDTO
	if err := json.Unmarshal(recReg.Body.Bytes(), &regiones); err != nil {
		t.Fatalf("failed to decode regiones: %v", err)
	}
	if len(regiones) != 1 || regiones[0].RegionCodigo != 5 || regiones[0].RegionNombre != "Valparaíso" {
		t.Fatalf("unexpected regiones: %+v", regiones)
	}

	// 3. Step 1 (public demo, no auth) -> 200 OK
	reqDemoReg := httptest.NewRequest(http.MethodGet, "/api/v1/demo/regiones", nil)
	recDemoReg := httptest.NewRecorder()
	router.ServeHTTP(recDemoReg, reqDemoReg)
	if recDemoReg.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/demo/regiones, got %d", recDemoReg.Code)
	}

	// 4. Step 2 accepts both /5/comunas and /05/comunas as integer 5
	for _, path := range []string{"/api/v1/demo/regiones/5/comunas", "/api/v1/demo/regiones/05/comunas"} {
		reqCom := httptest.NewRequest(http.MethodGet, path, nil)
		recCom := httptest.NewRecorder()
		router.ServeHTTP(recCom, reqCom)
		if recCom.Code != http.StatusOK {
			t.Fatalf("expected 200 on %s, got %d (%s)", path, recCom.Code, recCom.Body.String())
		}
		var comunas []api.ComunaDTO
		if err := json.Unmarshal(recCom.Body.Bytes(), &comunas); err != nil {
			t.Fatalf("failed to decode comunas: %v", err)
		}
		if len(comunas) != 1 || comunas[0].ComunaCodigo != 5101 || comunas[0].RegionCodigo != 5 {
			t.Fatalf("unexpected comunas for %s: %+v", path, comunas)
		}
	}

	// 5. Step 3 accepts /5101/centros and /05101/centros as integer 5101
	for _, path := range []string{"/api/v1/demo/comunas/5101/centros", "/api/v1/demo/comunas/05101/centros"} {
		reqCtr := httptest.NewRequest(http.MethodGet, path, nil)
		recCtr := httptest.NewRecorder()
		router.ServeHTTP(recCtr, reqCtr)
		if recCtr.Code != http.StatusOK {
			t.Fatalf("expected 200 on %s, got %d (%s)", path, recCtr.Code, recCtr.Body.String())
		}
		var centros []api.CentroSaludDTO
		if err := json.Unmarshal(recCtr.Body.Bytes(), &centros); err != nil {
			t.Fatalf("failed to decode centros: %v", err)
		}
		if len(centros) != 1 || centros[0].CentroID != 1 || centros[0].ComunaCodigo != 5101 {
			t.Fatalf("unexpected centros for %s: %+v", path, centros)
		}
	}

	// 6. Empty result must serialize as [] (never null)
	reqEmpty := httptest.NewRequest(http.MethodGet, "/api/v1/demo/regiones/99/comunas", nil)
	recEmpty := httptest.NewRecorder()
	router.ServeHTTP(recEmpty, reqEmpty)
	if recEmpty.Code != http.StatusOK {
		t.Fatalf("expected 200 on empty comunas, got %d", recEmpty.Code)
	}
	if strings.TrimSpace(recEmpty.Body.String()) != "[]" {
		t.Fatalf("expected JSON [], got %q", recEmpty.Body.String())
	}

	// 7. Invalid path parameters -> HTTP 400 RFC 9457 in Spanish
	for _, bad := range []string{"abc", "0", "-1", "999999"} {
		reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/demo/regiones/"+bad+"/comunas", nil)
		recBad := httptest.NewRecorder()
		router.ServeHTTP(recBad, reqBad)
		p := assertProblemJSON(t, recBad, http.StatusBadRequest)
		if !strings.Contains(p.Detail, "código de región inválido") {
			t.Fatalf("expected Spanish validation detail for %q, got %q", bad, p.Detail)
		}
	}

	for _, bad := range []string{"abc", "0", "-5", "999999999999999"} {
		reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/demo/comunas/"+bad+"/centros", nil)
		recBad := httptest.NewRecorder()
		router.ServeHTTP(recBad, reqBad)
		p := assertProblemJSON(t, recBad, http.StatusBadRequest)
		if !strings.Contains(p.Detail, "código de comuna inválido") {
			t.Fatalf("expected Spanish validation detail for %q, got %q", bad, p.Detail)
		}
	}
}
