package measurement

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"
	"github.com/zazhedho/gokit"

	domainmeasurement "growth-tracker/internal/domain/measurement"
	dtomeasurement "growth-tracker/internal/dto/measurement"
)

const childID = "11111111-1111-1111-1111-111111111111"

type serviceDouble struct {
	actor                          domainmeasurement.Actor
	userID, childID, measurementID string
	input                          dtomeasurement.SaveInput
	err                            error
}

func (s *serviceDouble) ListMeasurements(_ context.Context, actor domainmeasurement.Actor, childID string) ([]domainmeasurement.Measurement, error) {
	s.actor, s.childID = actor, childID
	return []domainmeasurement.Measurement{{ID: "record", ChildID: childID}}, s.err
}

func (s *serviceDouble) SaveMeasurement(_ context.Context, userID, childID, measurementID string, input dtomeasurement.SaveInput) (domainmeasurement.Measurement, error) {
	s.userID, s.childID, s.measurementID, s.input = userID, childID, measurementID, input
	return domainmeasurement.Measurement{ID: "record", ChildID: childID}, s.err
}

func TestListMeasurementsRejectsInvalidScope(t *testing.T) {
	svc := &serviceDouble{}
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/children/"+childID+"/measurements?scope=ALL", nil)
	ctx.Params = gin.Params{{Key: "child_id", Value: childID}}
	New(svc).ListMeasurements(ctx)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "periksa kembali data yang diisi") || svc.childID != "" {
		t.Fatalf("response = %d: %s, service child %q", rec.Code, rec.Body.String(), svc.childID)
	}
}

func TestListMeasurementsScopesKeepArray(t *testing.T) {
	for _, tc := range []struct {
		name, query        string
		permitted, wantAll bool
	}{
		{"opted in", "?scope=all&page=ignored&limit=ignored", true, true},
		{"no permission", "?scope=all", false, false},
		{"no opt in", "", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &serviceDouble{}
			scope := authkit.Scope{UserID: "account"}
			if tc.permitted {
				scope.Permissions = map[string]struct{}{"measurement:list_any": {}}
			}
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequestWithContext(authkit.WithScope(t.Context(), scope), http.MethodGet, "/children/"+childID+"/measurements"+tc.query, nil)
			ctx.Params = gin.Params{{Key: "child_id", Value: childID}}
			New(svc).ListMeasurements(ctx)

			var response struct {
				CurrentPage json.RawMessage                 `json:"current_page"`
				Limit       json.RawMessage                 `json:"limit"`
				Total       json.RawMessage                 `json:"total_data"`
				Data        []domainmeasurement.Measurement `json:"data"`
			}
			if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &response) != nil ||
				response.CurrentPage != nil || response.Limit != nil || response.Total != nil ||
				len(response.Data) != 1 || response.Data[0].ID != "record" {
				t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
			}
			if svc.actor != (domainmeasurement.Actor{UserID: scope.UserID, CanListAny: tc.wantAll}) || svc.childID != childID {
				t.Fatalf("service got %+v, %q", svc.actor, svc.childID)
			}
		})
	}
}

func TestSaveMeasurementStatus(t *testing.T) {
	const measurementID = "22222222-2222-2222-2222-222222222222"
	for _, tc := range []struct {
		method, id string
		status     int
	}{
		{http.MethodPost, "", http.StatusCreated},
		{http.MethodPut, measurementID, http.StatusOK},
	} {
		t.Run(tc.method, func(t *testing.T) {
			scope := authkit.Scope{UserID: "admin", Permissions: map[string]struct{}{"measurement:list_any": {}}}
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			path := "/children/" + childID + "/measurements"
			ctx.Params = gin.Params{{Key: "child_id", Value: childID}}
			if tc.id != "" {
				path += "/" + tc.id
				ctx.Params = append(ctx.Params, gin.Param{Key: "measurement_id", Value: tc.id})
			}
			body := strings.NewReader(`{"measured_on":"2024-08-02","weight_kg":3.15}`)
			ctx.Request = httptest.NewRequestWithContext(authkit.WithScope(t.Context(), scope), tc.method, path+"?scope=all", body)
			svc := &serviceDouble{}
			New(svc).SaveMeasurement(ctx)

			var response struct{ Data domainmeasurement.Measurement }
			if rec.Code != tc.status || json.Unmarshal(rec.Body.Bytes(), &response) != nil || response.Data.ID != "record" {
				t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
			}
			if svc.userID != scope.UserID || svc.childID != childID || svc.measurementID != tc.id ||
				svc.input.MeasuredOn != "2024-08-02" || svc.input.WeightKG == nil || *svc.input.WeightKG != 3.15 {
				t.Fatalf("service got %q, %q, %q, %+v", svc.userID, svc.childID, svc.measurementID, svc.input)
			}
		})
	}
}

func TestMeasurementServiceErrorStatuses(t *testing.T) {
	const path = "/children/" + childID + "/measurements"
	const measurementID = "22222222-2222-2222-2222-222222222222"
	for _, tc := range []struct {
		method, path, date string
		err                error
		status             int
	}{
		{http.MethodGet, path, "", domainmeasurement.ErrNotFound, http.StatusNotFound},
		{http.MethodPost, path, "2024-08-02", domainmeasurement.ErrNotFound, http.StatusNotFound},
		{http.MethodPut, path + "/" + measurementID, "2024-08-02", domainmeasurement.ErrNotFound, http.StatusNotFound},
		{http.MethodPost, path, "2024-07-31", domainmeasurement.ErrInvalid, http.StatusBadRequest},
	} {
		h := New(&serviceDouble{err: tc.err})
		engine := gin.New()
		engine.GET("/children/:child_id/measurements", h.ListMeasurements)
		engine.POST("/children/:child_id/measurements", h.SaveMeasurement)
		engine.PUT("/children/:child_id/measurements/:measurement_id", h.SaveMeasurement)
		body := strings.NewReader(`{"measured_on":"` + tc.date + `","weight_kg":3.15}`)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, body))
		if rec.Code != tc.status {
			t.Errorf("%s %s with %v = %d, want %d: %s", tc.method, tc.path, tc.err, rec.Code, tc.status, rec.Body.String())
		}
	}
}

func TestMeasurementFailRedactsStorageErrors(t *testing.T) {
	err := errors.New("private measurement value")
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/children/"+childID+"/measurements", nil)
	ctx.Params = gin.Params{{Key: "child_id", Value: childID}}
	mark := logs.Mark()
	New(&serviceDouble{err: err}).ListMeasurements(ctx)
	logged := logs.Since(mark)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), err.Error()) {
		t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(logged, "storage operation failed") || strings.Contains(logged, err.Error()) {
		t.Fatalf("unexpected log: %s", logged)
	}
}

func TestSaveMeasurementRejectsMalformedJSON(t *testing.T) {
	const path = "/children/" + childID + "/measurements"
	const measurementID = "22222222-2222-2222-2222-222222222222"
	for _, method := range []string{http.MethodPost, http.MethodPut} {
		t.Run(method, func(t *testing.T) {
			svc := &serviceDouble{}
			h := New(svc)
			engine := gin.New()
			engine.POST("/children/:child_id/measurements", h.SaveMeasurement)
			engine.PUT("/children/:child_id/measurements/:measurement_id", h.SaveMeasurement)
			target := path
			if method == http.MethodPut {
				target += "/" + measurementID
			}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(method, target, strings.NewReader("{"))
			req.Header.Set("Content-Type", "application/json")
			engine.ServeHTTP(rec, req)

			var response gokit.APIResponse
			if rec.Code != http.StatusBadRequest || json.Unmarshal(rec.Body.Bytes(), &response) != nil ||
				len(response.Error) != 1 || response.Error[0].Message != "periksa kembali data yang diisi" {
				t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
			}
			if svc.childID != "" {
				t.Fatal("service called for malformed JSON")
			}

		})
	}
}
