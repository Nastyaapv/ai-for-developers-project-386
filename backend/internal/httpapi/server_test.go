package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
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

func findEventTypeByDuration(t *testing.T, handler http.Handler, duration int32) EventType {
	t.Helper()
	rec := doJSON(t, handler, http.MethodGet, "/api/event-types", nil)
	var types []EventType
	if err := json.Unmarshal(rec.Body.Bytes(), &types); err != nil {
		t.Fatalf("decode event types: %v", err)
	}
	for _, item := range types {
		if item.DurationMinutes == duration {
			return item
		}
	}
	t.Fatalf("event type with duration %d not found", duration)
	return EventType{}
}

func decodeProblem(t *testing.T, rec *httptest.ResponseRecorder) Problem {
	t.Helper()
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("problem content-type = %q, want application/problem+json", got)
	}
	var p Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	return p
}

func TestCreateAndGetBooking(t *testing.T) {
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, calendar.MoscowLocation)
	server := mustOpen(t, filepath.Join(t.TempDir(), "calendar.db"), WithClock(func() time.Time { return now }))
	handler := server.Handler()
	type30 := findEventTypeByDuration(t, handler, 30)
	type15 := findEventTypeByDuration(t, handler, 15)

	createRec := doJSON(t, handler, http.MethodPost, "/api/bookings", map[string]any{
		"eventTypeId":  type30.Id,
		"start":        "2026-12-14T10:00:00+03:00",
		"guestName":    "  Иван  ",
		"guestEmail":   "  Ivan@Example.COM ",
		"guestComment": "  Вопрос  ",
	})
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create booking status = %d, want 201: %s", createRec.Code, createRec.Body.String())
	}
	var created Booking
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode booking: %v", err)
	}
	if created.Id == "" || created.GuestName != "Иван" || created.GuestEmail != "ivan@example.com" {
		t.Fatalf("unexpected booking: %+v", created)
	}
	if created.GuestComment == nil || *created.GuestComment != "Вопрос" {
		t.Fatalf("comment not normalized: %+v", created.GuestComment)
	}
	if !created.Start.Equal(time.Date(2026, 12, 14, 10, 0, 0, 0, calendar.MoscowLocation)) ||
		!created.End.Equal(time.Date(2026, 12, 14, 10, 30, 0, 0, calendar.MoscowLocation)) {
		t.Fatalf("unexpected start/end: %s %s", created.Start, created.End)
	}
	if got := createRec.Header().Get("Location"); got != "/api/bookings/"+created.Id {
		t.Fatalf("location = %q", got)
	}
	if !strings.Contains(createRec.Body.String(), "+03:00") {
		t.Fatalf("booking time must include +03:00: %s", createRec.Body.String())
	}

	getRec := doJSON(t, handler, http.MethodGet, "/api/bookings/"+created.Id, nil)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get booking status = %d, want 200", getRec.Code)
	}
	var fetched Booking
	if err := json.Unmarshal(getRec.Body.Bytes(), &fetched); err != nil {
		t.Fatalf("decode fetched booking: %v", err)
	}
	if fetched.Id != created.Id || fetched.GuestEmail != "ivan@example.com" {
		t.Fatalf("unexpected fetched booking: %+v", fetched)
	}

	missingRec := doJSON(t, handler, http.MethodGet, "/api/bookings/missing", nil)
	if missingRec.Code != http.StatusNotFound {
		t.Fatalf("missing booking status = %d, want 404", missingRec.Code)
	}
	if p := decodeProblem(t, missingRec); p.Type != "not_found" {
		t.Fatalf("problem type = %q", p.Type)
	}

	// Занятый слот исчезает из выдачи слотов для всех типов встреч.
	for _, eventType := range []EventType{type30, type15} {
		slotsRec := doJSON(t, handler, http.MethodGet, "/api/event-types/"+eventType.Id+"/slots", nil)
		var slots []Slot
		if err := json.Unmarshal(slotsRec.Body.Bytes(), &slots); err != nil {
			t.Fatalf("decode slots: %v", err)
		}
		for _, slot := range slots {
			if slot.Start.Equal(time.Date(2026, 12, 14, 10, 0, 0, 0, calendar.MoscowLocation)) {
				t.Fatalf("taken slot returned for type %s", eventType.Title)
			}
			if eventType.DurationMinutes == 15 && slot.Start.Equal(time.Date(2026, 12, 14, 10, 15, 0, 0, calendar.MoscowLocation)) {
				t.Fatalf("partially overlapped slot returned for 15-minute type")
			}
		}
	}

	// Изменение длительности типа не меняет уже созданную бронь.
	patchRec := doJSON(t, handler, http.MethodPatch, "/api/admin/event-types/"+type30.Id, map[string]any{
		"durationMinutes": 60,
	})
	if patchRec.Code != http.StatusOK {
		t.Fatalf("patch status = %d", patchRec.Code)
	}
	afterPatch := doJSON(t, handler, http.MethodGet, "/api/bookings/"+created.Id, nil)
	var unchanged Booking
	if err := json.Unmarshal(afterPatch.Body.Bytes(), &unchanged); err != nil {
		t.Fatalf("decode unchanged: %v", err)
	}
	if !unchanged.End.Equal(time.Date(2026, 12, 14, 10, 30, 0, 0, calendar.MoscowLocation)) {
		t.Fatalf("booking end changed after event type duration update: %s", unchanged.End)
	}
}

func TestCreateBookingValidationAndErrors(t *testing.T) {
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, calendar.MoscowLocation)
	server := mustOpen(t, filepath.Join(t.TempDir(), "calendar.db"), WithClock(func() time.Time { return now }))
	handler := server.Handler()
	type30 := findEventTypeByDuration(t, handler, 30)

	validBody := func() map[string]any {
		return map[string]any{
			"eventTypeId": type30.Id,
			"start":       "2026-12-14T10:00:00+03:00",
			"guestName":   "Иван",
			"guestEmail":  "ivan@example.com",
		}
	}

	longComment := strings.Repeat("а", 1001)
	cases := []struct {
		name  string
		field string
		edit  func(map[string]any)
	}{
		{name: "empty name", field: "guestName", edit: func(b map[string]any) { b["guestName"] = "   " }},
		{name: "long name", field: "guestName", edit: func(b map[string]any) { b["guestName"] = strings.Repeat("а", 101) }},
		{name: "invalid email", field: "guestEmail", edit: func(b map[string]any) { b["guestEmail"] = "not-an-email" }},
		{name: "long comment", field: "guestComment", edit: func(b map[string]any) { b["guestComment"] = longComment }},
		{name: "weekend", field: "start", edit: func(b map[string]any) { b["start"] = "2026-12-19T10:00:00+03:00" }},
		{name: "off grid", field: "start", edit: func(b map[string]any) { b["start"] = "2026-12-14T10:10:00+03:00" }},
		{name: "before work hours", field: "start", edit: func(b map[string]any) { b["start"] = "2026-12-14T08:45:00+03:00" }},
		{name: "after work hours", field: "start", edit: func(b map[string]any) { b["start"] = "2026-12-14T17:45:00+03:00" }},
		{name: "outside window", field: "start", edit: func(b map[string]any) { b["start"] = "2026-12-28T10:00:00+03:00" }},
		{name: "wrong offset", field: "start", edit: func(b map[string]any) { b["start"] = "2026-12-14T07:00:00Z" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := validBody()
			tc.edit(body)
			rec := doJSON(t, handler, http.MethodPost, "/api/bookings", body)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422: %s", rec.Code, rec.Body.String())
			}
			p := decodeProblem(t, rec)
			if p.Type != "validation_failed" {
				t.Fatalf("problem type = %q, want validation_failed", p.Type)
			}
			if p.Errors == nil {
				t.Fatalf("validation errors missing: %+v", p)
			}
			found := false
			for _, item := range *p.Errors {
				if item.Field == tc.field {
					found = true
				}
			}
			if !found {
				t.Fatalf("errors %+v do not include field %q", *p.Errors, tc.field)
			}
		})
	}

	unknownBody := validBody()
	unknownBody["eventTypeId"] = "missing"
	unknownRec := doJSON(t, handler, http.MethodPost, "/api/bookings", unknownBody)
	if unknownRec.Code != http.StatusBadRequest {
		t.Fatalf("unknown event type status = %d, want 400", unknownRec.Code)
	}
	if p := decodeProblem(t, unknownRec); p.Type != "invalid_event_type" {
		t.Fatalf("problem type = %q, want invalid_event_type", p.Type)
	}

	if rec := doJSON(t, handler, http.MethodDelete, "/api/admin/event-types/"+type30.Id, nil); rec.Code != http.StatusNoContent {
		t.Fatalf("archive status = %d", rec.Code)
	}
	archivedBody := validBody()
	archivedRec := doJSON(t, handler, http.MethodPost, "/api/bookings", archivedBody)
	if archivedRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("archived event type status = %d, want 422", archivedRec.Code)
	}
	if p := decodeProblem(t, archivedRec); p.Type != "event_type_archived" {
		t.Fatalf("problem type = %q, want event_type_archived", p.Type)
	}
}

func TestBookingConflictsAndOneFutureBookingPerEmail(t *testing.T) {
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, calendar.MoscowLocation)
	server := mustOpen(t, filepath.Join(t.TempDir(), "calendar.db"), WithClock(func() time.Time { return now }))
	handler := server.Handler()
	type60 := findEventTypeByDuration(t, handler, 60)
	type30 := findEventTypeByDuration(t, handler, 30)

	create := func(body map[string]any) *httptest.ResponseRecorder {
		return doJSON(t, handler, http.MethodPost, "/api/bookings", body)
	}
	first := create(map[string]any{
		"eventTypeId": type60.Id,
		"start":       "2026-12-14T10:00:00+03:00",
		"guestName":   "Первый",
		"guestEmail":  "first@example.com",
	})
	if first.Code != http.StatusCreated {
		t.Fatalf("first booking status = %d: %s", first.Code, first.Body.String())
	}

	// Частичное наложение встречи на 30 минут в 10:30 на встречу 10:00–11:00 запрещено.
	for _, start := range []string{"2026-12-14T10:30:00+03:00", "2026-12-14T10:00:00+03:00"} {
		overlapRec := create(map[string]any{
			"eventTypeId": type30.Id,
			"start":       start,
			"guestName":   "Второй",
			"guestEmail":  "second@example.com",
		})
		if overlapRec.Code != http.StatusConflict {
			t.Fatalf("overlap at %s status = %d, want 409: %s", start, overlapRec.Code, overlapRec.Body.String())
		}
		if p := decodeProblem(t, overlapRec); p.Type != "slot_taken" {
			t.Fatalf("problem type = %q, want slot_taken", p.Type)
		}
	}

	// Соседняя встреча 11:00–12:00 после 10:00–11:00 разрешена.
	adjacent := create(map[string]any{
		"eventTypeId": type60.Id,
		"start":       "2026-12-14T11:00:00+03:00",
		"guestName":   "Второй",
		"guestEmail":  "second@example.com",
	})
	if adjacent.Code != http.StatusCreated {
		t.Fatalf("adjacent booking status = %d, want 201: %s", adjacent.Code, adjacent.Body.String())
	}

	emailConflict := create(map[string]any{
		"eventTypeId": type30.Id,
		"start":       "2026-12-14T12:00:00+03:00",
		"guestName":   "Первый",
		"guestEmail":  "FIRST@example.com",
	})
	if emailConflict.Code != http.StatusConflict {
		t.Fatalf("email conflict status = %d, want 409: %s", emailConflict.Code, emailConflict.Body.String())
	}
	emailProblem := decodeProblem(t, emailConflict)
	if emailProblem.Type != "email_has_booking" || emailProblem.ExistingBooking == nil {
		t.Fatalf("unexpected email problem: %+v", emailProblem)
	}
	if !emailProblem.ExistingBooking.Start.Equal(time.Date(2026, 12, 14, 10, 0, 0, 0, calendar.MoscowLocation)) ||
		!emailProblem.ExistingBooking.End.Equal(time.Date(2026, 12, 14, 11, 0, 0, 0, calendar.MoscowLocation)) {
		t.Fatalf("unexpected existing booking: %+v", emailProblem.ExistingBooking)
	}

	// После того как бронь стала прошедшей, email снова может бронировать.
	now = time.Date(2026, 12, 14, 12, 30, 0, 0, calendar.MoscowLocation)
	afterPast := create(map[string]any{
		"eventTypeId": type30.Id,
		"start":       "2026-12-14T13:00:00+03:00",
		"guestName":   "Первый",
		"guestEmail":  "first@example.com",
	})
	if afterPast.Code != http.StatusCreated {
		t.Fatalf("booking after existing became past status = %d, want 201: %s", afterPast.Code, afterPast.Body.String())
	}
}

func TestConcurrentBookingsSameSlot(t *testing.T) {
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, calendar.MoscowLocation)
	server := mustOpen(t, filepath.Join(t.TempDir(), "calendar.db"), WithClock(func() time.Time { return now }))
	handler := server.Handler()
	type30 := findEventTypeByDuration(t, handler, 30)

	const workers = 8
	statuses := make([]int, workers)
	problemTypes := make([]string, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			body, _ := json.Marshal(map[string]any{
				"eventTypeId": type30.Id,
				"start":       "2026-12-14T10:00:00+03:00",
				"guestName":   "Гость",
				"guestEmail":  "guest" + string(rune('a'+index)) + "@example.com",
			})
			req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/bookings", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			statuses[index] = rec.Code
			var p Problem
			if err := json.Unmarshal(rec.Body.Bytes(), &p); err == nil {
				problemTypes[index] = p.Type
			}
		}(i)
	}
	wg.Wait()

	created := 0
	conflicts := 0
	for i, status := range statuses {
		switch status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			conflicts++
			if problemTypes[i] != "slot_taken" {
				t.Fatalf("worker %d problem type = %q, want slot_taken", i, problemTypes[i])
			}
		default:
			t.Fatalf("worker %d unexpected status = %d", i, status)
		}
	}
	if created != 1 || conflicts != workers-1 {
		t.Fatalf("created = %d, conflicts = %d, want 1 and %d", created, conflicts, workers-1)
	}
}

func TestConcurrentBookingsSameEmail(t *testing.T) {
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, calendar.MoscowLocation)
	server := mustOpen(t, filepath.Join(t.TempDir(), "calendar.db"), WithClock(func() time.Time { return now }))
	handler := server.Handler()
	type30 := findEventTypeByDuration(t, handler, 30)

	starts := []string{
		"2026-12-14T10:00:00+03:00",
		"2026-12-14T10:30:00+03:00",
		"2026-12-14T11:00:00+03:00",
		"2026-12-14T11:30:00+03:00",
	}
	statuses := make([]int, len(starts))
	var wg sync.WaitGroup
	for i, start := range starts {
		wg.Add(1)
		go func(index int, start string) {
			defer wg.Done()
			body, _ := json.Marshal(map[string]any{
				"eventTypeId": type30.Id,
				"start":       start,
				"guestName":   "Гость",
				"guestEmail":  "same@example.com",
			})
			req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/bookings", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			statuses[index] = rec.Code
		}(i, start)
	}
	wg.Wait()

	created := 0
	conflicts := 0
	for _, status := range statuses {
		switch status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			conflicts++
		default:
			t.Fatalf("unexpected status = %d", status)
		}
	}
	if created != 1 || conflicts != len(starts)-1 {
		t.Fatalf("created = %d, conflicts = %d, want 1 and %d", created, conflicts, len(starts)-1)
	}
}

func TestListAdminBookingsFiltersTodayAndFutureSorted(t *testing.T) {
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, calendar.MoscowLocation)
	server := mustOpen(t, filepath.Join(t.TempDir(), "calendar.db"), WithClock(func() time.Time { return now }))
	handler := server.Handler()
	type30 := findEventTypeByDuration(t, handler, 30)

	bookings := []struct {
		start   string
		name    string
		email   string
		comment string
	}{
		{start: "2026-12-14T09:00:00+03:00", name: "Вчера утром", email: "d14a@example.com"},
		{start: "2026-12-14T11:00:00+03:00", name: "Вчера днём", email: "d14b@example.com"},
		{start: "2026-12-15T15:00:00+03:00", name: "Сегодня будущий", email: "d15c@example.com"},
		{start: "2026-12-15T09:00:00+03:00", name: "Сегодня прошедший", email: "d15a@example.com"},
		{start: "2026-12-15T10:30:00+03:00", name: "Сегодня средний", email: "d15b@example.com", comment: "Позвонить"},
	}
	for _, item := range bookings {
		body := map[string]any{
			"eventTypeId": type30.Id,
			"start":       item.start,
			"guestName":   item.name,
			"guestEmail":  item.email,
		}
		if item.comment != "" {
			body["guestComment"] = item.comment
		}
		rec := doJSON(t, handler, http.MethodPost, "/api/bookings", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create booking at %s status = %d: %s", item.start, rec.Code, rec.Body.String())
		}
	}
	if rec := doJSON(t, handler, http.MethodDelete, "/api/admin/event-types/"+type30.Id, nil); rec.Code != http.StatusNoContent {
		t.Fatalf("archive status = %d", rec.Code)
	}

	// Наступает 15 декабря 12:00 по Москве: 14 декабря — уже вчера,
	// сегодняшняя встреча в 09:00 уже прошла, но должна остаться в списке.
	now = time.Date(2026, 12, 15, 12, 0, 0, 0, calendar.MoscowLocation)
	rec := doJSON(t, handler, http.MethodGet, "/api/admin/bookings", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin bookings status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "+03:00") {
		t.Fatalf("admin bookings must use +03:00: %s", rec.Body.String())
	}
	var result []AdminBooking
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode admin bookings: %v", err)
	}
	if len(result) != 3 {
		t.Fatalf("len = %d, want 3: %+v", len(result), result)
	}
	expectedStart := []time.Time{
		time.Date(2026, 12, 15, 9, 0, 0, 0, calendar.MoscowLocation),
		time.Date(2026, 12, 15, 10, 30, 0, 0, calendar.MoscowLocation),
		time.Date(2026, 12, 15, 15, 0, 0, 0, calendar.MoscowLocation),
	}
	expectedName := []string{"Сегодня прошедший", "Сегодня средний", "Сегодня будущий"}
	for i, item := range result {
		if !item.Start.Equal(expectedStart[i]) {
			t.Fatalf("item %d start = %s, want %s", i, item.Start, expectedStart[i])
		}
		if item.GuestName != expectedName[i] {
			t.Fatalf("item %d guestName = %q, want %q", i, item.GuestName, expectedName[i])
		}
		if item.EventTypeTitle != "Консультация" {
			t.Fatalf("item %d eventTypeTitle = %q", i, item.EventTypeTitle)
		}
		if item.Id == "" || item.EventTypeId != type30.Id || item.GuestEmail == "" || item.CreatedAt.IsZero() {
			t.Fatalf("item %d missing fields: %+v", i, item)
		}
		if _, offset := item.Start.Zone(); offset != 3*60*60 {
			t.Fatalf("item %d offset = %d, want +03:00", i, offset)
		}
		if !item.End.Equal(item.Start.Add(30 * time.Minute)) {
			t.Fatalf("item %d end = %s", i, item.End)
		}
	}
	if result[1].GuestComment == nil || *result[1].GuestComment != "Позвонить" {
		t.Fatalf("comment missing: %+v", result[1].GuestComment)
	}
	for _, item := range result {
		if item.Start.Before(time.Date(2026, 12, 15, 0, 0, 0, 0, calendar.MoscowLocation)) {
			t.Fatalf("yesterday booking leaked into list: %s", item.Start)
		}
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
