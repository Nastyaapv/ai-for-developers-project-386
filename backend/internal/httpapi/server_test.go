package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Nastyaapv/ai-for-developers-project-386/backend/internal/calendar"
)

func TestGetHealth(t *testing.T) {
	server := mustOpen(t, filepath.Join(t.TempDir(), "calendar.db"))
	handler := server.Handler()

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/health", nil)
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type = %q, want application/json", got)
	}

	var body HealthStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Status != Ok {
		t.Fatalf("status = %q, want %q", body.Status, Ok)
	}
}

func mustOpen(t *testing.T, path string, opts ...Option) *Server {
	t.Helper()
	server, err := Open(path, opts...)
	if err != nil {
		t.Fatalf("open server: %v", err)
	}
	t.Cleanup(func() {
		_ = server.Close()
	})
	return server
}

func doJSON(t *testing.T, handler http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var requestBody *bytes.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		requestBody = bytes.NewReader(data)
	} else {
		requestBody = bytes.NewReader(nil)
	}
	req := httptest.NewRequestWithContext(context.Background(), method, path, requestBody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestListEventTypesReturnsSeedInStableOrder(t *testing.T) {
	server := mustOpen(t, filepath.Join(t.TempDir(), "calendar.db"))
	rec := doJSON(t, server.Handler(), http.MethodGet, "/api/event-types", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type = %q, want application/json", got)
	}

	var body []EventType
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body) != 3 {
		t.Fatalf("len = %d, want 3", len(body))
	}
	want := []struct {
		title    string
		duration int32
	}{
		{"Знакомство", 15},
		{"Консультация", 30},
		{"Детальный разбор проблемы", 60},
	}
	for i, w := range want {
		if body[i].Title != w.title || body[i].DurationMinutes != w.duration {
			t.Fatalf("item %d = %+v, want title=%q duration=%d", i, body[i], w.title, w.duration)
		}
		if body[i].Archived {
			t.Fatalf("item %d should be active", i)
		}
		if body[i].Id == "" {
			t.Fatalf("item %d has empty id", i)
		}
	}
}

func TestListEventTypeSlotsFormatWindowAndNotFound(t *testing.T) {
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, calendar.MoscowLocation)
	server := mustOpen(t, filepath.Join(t.TempDir(), "calendar.db"), WithClock(func() time.Time { return now }))
	handler := server.Handler()

	listRec := doJSON(t, handler, http.MethodGet, "/api/event-types", nil)
	var types []EventType
	if err := json.Unmarshal(listRec.Body.Bytes(), &types); err != nil {
		t.Fatalf("decode event types: %v", err)
	}
	if len(types) != 3 {
		t.Fatalf("event types len = %d", len(types))
	}
	shortType := types[0]
	if shortType.DurationMinutes != 15 {
		t.Fatalf("expected first demo type to be 15 minutes, got %d", shortType.DurationMinutes)
	}

	rec := doJSON(t, handler, http.MethodGet, "/api/event-types/"+shortType.Id+"/slots", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("slots status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "+03:00") {
		t.Fatalf("slots must be returned with +03:00 offset: %s", rec.Body.String())
	}
	var slots []Slot
	if err := json.Unmarshal(rec.Body.Bytes(), &slots); err != nil {
		t.Fatalf("decode slots: %v", err)
	}
	// 10 будних дней окна, шаг 15 минут, длительность 15 минут: 36 слотов в день.
	if len(slots) != 10*36 {
		t.Fatalf("len(slots) = %d, want %d", len(slots), 10*36)
	}
	if !slots[0].Start.Equal(time.Date(2026, 12, 14, 9, 0, 0, 0, calendar.MoscowLocation)) {
		t.Fatalf("first slot = %s", slots[0].Start)
	}
	if !slots[0].End.Equal(time.Date(2026, 12, 14, 9, 15, 0, 0, calendar.MoscowLocation)) {
		t.Fatalf("first slot end = %s", slots[0].End)
	}
	last := slots[len(slots)-1]
	if !last.Start.Equal(time.Date(2026, 12, 25, 17, 45, 0, 0, calendar.MoscowLocation)) {
		t.Fatalf("last slot = %s", last.Start)
	}
	for _, slot := range slots {
		if _, offset := slot.Start.Zone(); offset != 3*60*60 {
			t.Fatalf("slot offset = %d, want +03:00", offset)
		}
		if weekday := slot.Start.Weekday(); weekday == time.Saturday || weekday == time.Sunday {
			t.Fatalf("slot on weekend: %s", slot.Start)
		}
	}

	notFoundRec := doJSON(t, handler, http.MethodGet, "/api/event-types/missing/slots", nil)
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("unknown slots status = %d, want 404", notFoundRec.Code)
	}
	if got := notFoundRec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("problem content-type = %q", got)
	}
	var problem Problem
	if err := json.Unmarshal(notFoundRec.Body.Bytes(), &problem); err != nil || problem.Type != "not_found" {
		t.Fatalf("unexpected problem: %+v err=%v", problem, err)
	}

	archiveRec := doJSON(t, handler, http.MethodDelete, "/api/admin/event-types/"+shortType.Id, nil)
	if archiveRec.Code != http.StatusNoContent {
		t.Fatalf("archive status = %d", archiveRec.Code)
	}
	archivedRec := doJSON(t, handler, http.MethodGet, "/api/event-types/"+shortType.Id+"/slots", nil)
	if archivedRec.Code != http.StatusNotFound {
		t.Fatalf("archived slots status = %d, want 404", archivedRec.Code)
	}
}

func TestAdminEventTypeCRUDAndValidation(t *testing.T) {
	server := mustOpen(t, filepath.Join(t.TempDir(), "calendar.db"))
	handler := server.Handler()

	createRec := doJSON(t, handler, http.MethodPost, "/api/admin/event-types", map[string]any{
		"title":           "  Стратегическая сессия  ",
		"description":     "Длинный разговор",
		"durationMinutes": 90,
	})
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201: %s", createRec.Code, createRec.Body.String())
	}
	var created EventType
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created: %v", err)
	}
	if created.Title != "Стратегическая сессия" || created.DurationMinutes != 90 || created.Archived {
		t.Fatalf("unexpected created: %+v", created)
	}
	if got := createRec.Header().Get("Location"); got != "/api/admin/event-types/"+created.Id {
		t.Fatalf("location = %q", got)
	}

	invalidRec := doJSON(t, handler, http.MethodPost, "/api/admin/event-types", map[string]any{
		"title":           "",
		"durationMinutes": 1,
	})
	if invalidRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid status = %d, want 422", invalidRec.Code)
	}
	if got := invalidRec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("problem content-type = %q", got)
	}
	var validationProblem Problem
	if err := json.Unmarshal(invalidRec.Body.Bytes(), &validationProblem); err != nil {
		t.Fatalf("decode validation problem: %v", err)
	}
	if validationProblem.Type != "validation_failed" || validationProblem.Errors == nil || len(*validationProblem.Errors) < 2 {
		t.Fatalf("unexpected validation problem: %+v", validationProblem)
	}

	patchRec := doJSON(t, handler, http.MethodPatch, "/api/admin/event-types/"+created.Id, map[string]any{
		"title":           "Обновлённая сессия",
		"durationMinutes": 45,
	})
	if patchRec.Code != http.StatusOK {
		t.Fatalf("patch status = %d, want 200: %s", patchRec.Code, patchRec.Body.String())
	}
	var updated EventType
	if err := json.Unmarshal(patchRec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode updated: %v", err)
	}
	if updated.Title != "Обновлённая сессия" || updated.DurationMinutes != 45 || updated.Description == nil || *updated.Description != "Длинный разговор" {
		t.Fatalf("unexpected updated: %+v", updated)
	}

	notFoundPatch := doJSON(t, handler, http.MethodPatch, "/api/admin/event-types/missing", map[string]any{"title": "x"})
	if notFoundPatch.Code != http.StatusNotFound {
		t.Fatalf("patch unknown status = %d, want 404", notFoundPatch.Code)
	}
	var notFound Problem
	if err := json.Unmarshal(notFoundPatch.Body.Bytes(), &notFound); err != nil || notFound.Type != "not_found" {
		t.Fatalf("unexpected not_found: %+v err=%v", notFound, err)
	}

	archiveRec := doJSON(t, handler, http.MethodDelete, "/api/admin/event-types/"+created.Id, nil)
	if archiveRec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204", archiveRec.Code)
	}
	archiveAgain := doJSON(t, handler, http.MethodDelete, "/api/admin/event-types/"+created.Id, nil)
	if archiveAgain.Code != http.StatusNoContent {
		t.Fatalf("second delete status = %d, want 204", archiveAgain.Code)
	}
	deleteUnknown := doJSON(t, handler, http.MethodDelete, "/api/admin/event-types/missing", nil)
	if deleteUnknown.Code != http.StatusNotFound {
		t.Fatalf("delete unknown status = %d, want 404", deleteUnknown.Code)
	}

	publicRec := doJSON(t, handler, http.MethodGet, "/api/event-types", nil)
	var active []EventType
	if err := json.Unmarshal(publicRec.Body.Bytes(), &active); err != nil {
		t.Fatalf("decode active: %v", err)
	}
	for _, item := range active {
		if item.Id == created.Id {
			t.Fatalf("archived type must not be in public list")
		}
	}

	adminRec := doJSON(t, handler, http.MethodGet, "/api/admin/event-types", nil)
	var all []EventType
	if err := json.Unmarshal(adminRec.Body.Bytes(), &all); err != nil {
		t.Fatalf("decode admin: %v", err)
	}
	foundArchived := false
	for _, item := range all {
		if item.Id == created.Id && item.Archived {
			foundArchived = true
		}
	}
	if !foundArchived {
		t.Fatalf("archived type must remain in admin list")
	}
}

func TestSeedIsIdempotentAndPreservesArchived(t *testing.T) {
	path := filepath.Join(t.TempDir(), "calendar.db")
	first := mustOpen(t, path)
	rec := doJSON(t, first.Handler(), http.MethodGet, "/api/event-types", nil)
	var initial []EventType
	if err := json.Unmarshal(rec.Body.Bytes(), &initial); err != nil {
		t.Fatalf("decode initial: %v", err)
	}
	if len(initial) != 3 {
		t.Fatalf("initial len = %d, want 3", len(initial))
	}
	archivedID := initial[1].Id
	archiveRec := doJSON(t, first.Handler(), http.MethodDelete, "/api/admin/event-types/"+archivedID, nil)
	if archiveRec.Code != http.StatusNoContent {
		t.Fatalf("archive status = %d, want 204", archiveRec.Code)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first: %v", err)
	}

	second := mustOpen(t, path)
	publicRec := doJSON(t, second.Handler(), http.MethodGet, "/api/event-types", nil)
	var active []EventType
	if err := json.Unmarshal(publicRec.Body.Bytes(), &active); err != nil {
		t.Fatalf("decode active: %v", err)
	}
	if len(active) != 2 {
		t.Fatalf("active len = %d, want 2", len(active))
	}
	for _, item := range active {
		if item.Id == archivedID {
			t.Fatalf("archived type %s must not be in public list", archivedID)
		}
	}

	adminRec := doJSON(t, second.Handler(), http.MethodGet, "/api/admin/event-types", nil)
	var all []EventType
	if err := json.Unmarshal(adminRec.Body.Bytes(), &all); err != nil {
		t.Fatalf("decode admin: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("admin len = %d, want 3", len(all))
	}
	for _, item := range all {
		if item.Id == archivedID && !item.Archived {
			t.Fatalf("archived flag lost for %s", archivedID)
		}
	}
}
