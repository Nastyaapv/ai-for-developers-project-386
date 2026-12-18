// Package httpapi содержит HTTP-слой сервиса.
package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Nastyaapv/ai-for-developers-project-386/backend/internal/calendar"
)

// Server реализует контракт из OpenAPI (StrictServerInterface).
type Server struct {
	store    *Store
	schedule calendar.Schedule
	now      func() time.Time
}

var _ StrictServerInterface = (*Server)(nil)

// Option настраивает сервер.
type Option func(*Server)

// WithClock подменяет источник текущего времени (для тестов).
func WithClock(now func() time.Time) Option {
	return func(s *Server) {
		s.now = now
	}
}

// New создаёт сервер поверх хранилища.
func New(store *Store, opts ...Option) *Server {
	server := &Server{
		store:    store,
		schedule: calendar.DefaultSchedule(),
		now:      time.Now,
	}
	for _, opt := range opts {
		opt(server)
	}
	return server
}

// Open открывает хранилище по пути и создаёт сервер.
func Open(databasePath string, opts ...Option) (*Server, error) {
	store, err := OpenStore(databasePath)
	if err != nil {
		return nil, err
	}
	return New(store, opts...), nil
}

// Handler возвращает http.Handler для сервера.
func (s *Server) Handler() http.Handler {
	return Handler(NewStrictHandler(s, nil))
}

// Close закрывает хранилище сервера.
func (s *Server) Close() error {
	return s.store.Close()
}

func problem(status int32, problemType, title, detail string) Problem {
	return Problem{
		Type:   problemType,
		Title:  title,
		Status: status,
		Detail: detail,
	}
}

func validationProblem(errs []FieldError) Problem {
	list := errs
	return Problem{
		Type:   "validation_failed",
		Title:  "Ошибка валидации",
		Status: http.StatusUnprocessableEntity,
		Detail: "Проверьте заполнение полей.",
		Errors: &list,
	}
}

func notFoundProblem() Problem {
	return problem(http.StatusNotFound, "not_found", "Не найдено", "Ресурс не найден.")
}

func nowMoscow(loc *time.Location, value time.Time) time.Time {
	return value.In(loc)
}

func bookingResponse(b Booking, loc *time.Location) Booking {
	b.Start = nowMoscow(loc, b.Start)
	b.End = nowMoscow(loc, b.End)
	b.CreatedAt = nowMoscow(loc, b.CreatedAt)
	return b
}

func adminBookingResponse(b AdminBooking, loc *time.Location) AdminBooking {
	b.Start = nowMoscow(loc, b.Start)
	b.End = nowMoscow(loc, b.End)
	b.CreatedAt = nowMoscow(loc, b.CreatedAt)
	return b
}

// GetHealth сообщает, что сервис запущен.
func (s *Server) GetHealth(_ context.Context, _ GetHealthRequestObject) (GetHealthResponseObject, error) {
	return GetHealth200JSONResponse{Status: Ok}, nil
}

// ListEventTypes возвращает активные типы встреч.
func (s *Server) ListEventTypes(ctx context.Context, _ ListEventTypesRequestObject) (ListEventTypesResponseObject, error) {
	items, err := s.store.ListEventTypes(ctx, false)
	if err != nil {
		return nil, err
	}
	return ListEventTypes200JSONResponse(items), nil
}

// ListEventTypeSlots возвращает свободные слоты типа встречи.
func (s *Server) ListEventTypeSlots(ctx context.Context, request ListEventTypeSlotsRequestObject) (ListEventTypeSlotsResponseObject, error) {
	eventType, err := s.store.GetEventType(ctx, request.Id)
	if errors.Is(err, ErrNotFound) || (err == nil && eventType.Archived) {
		return ListEventTypeSlots404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}

	activeTypes, err := s.store.ListEventTypes(ctx, false)
	if err != nil {
		return nil, err
	}
	durations := make([]int, 0, len(activeTypes))
	for _, item := range activeTypes {
		durations = append(durations, int(item.DurationMinutes))
	}

	bookings, err := s.store.ListBookingIntervals(ctx)
	if err != nil {
		return nil, err
	}

	now := s.now()
	intervals := s.schedule.GenerateSlots(now, int(eventType.DurationMinutes), durations, bookings)
	slots := make([]Slot, 0, len(intervals))
	for _, interval := range intervals {
		slots = append(slots, Slot{
			Start: nowMoscow(s.schedule.Loc, interval.Start),
			End:   nowMoscow(s.schedule.Loc, interval.End),
		})
	}
	return ListEventTypeSlots200JSONResponse(slots), nil
}

// CreateBooking создаёт бронирование.
func (s *Server) CreateBooking(ctx context.Context, request CreateBookingRequestObject) (CreateBookingResponseObject, error) {
	if request.Body == nil {
		return CreateBooking422ApplicationProblemPlusJSONResponse(validationProblem([]FieldError{
			{Field: "body", Message: "тело запроса обязательно"},
		})), nil
	}
	body := *request.Body

	fieldErrors := make([]FieldError, 0)
	if strings.TrimSpace(body.EventTypeId) == "" {
		fieldErrors = append(fieldErrors, FieldError{Field: "eventTypeId", Message: "укажите тип встречи"})
	}

	guestName := calendar.NormalizeGuestName(body.GuestName)
	nameLength := utf8.RuneCountInString(guestName)
	if nameLength < 1 || nameLength > 100 {
		fieldErrors = append(fieldErrors, FieldError{Field: "guestName", Message: "имя должно быть от 1 до 100 символов"})
	}

	guestEmail := calendar.NormalizeEmail(body.GuestEmail)
	if !calendar.IsValidEmail(guestEmail) {
		fieldErrors = append(fieldErrors, FieldError{Field: "guestEmail", Message: "укажите корректный email до 254 символов"})
	}

	var guestComment *string
	if body.GuestComment != nil {
		comment := calendar.NormalizeGuestComment(*body.GuestComment)
		if utf8.RuneCountInString(comment) > 1000 {
			fieldErrors = append(fieldErrors, FieldError{Field: "guestComment", Message: "комментарий должен быть не длиннее 1000 символов"})
		}
		if comment != "" {
			guestComment = &comment
		}
	}

	if len(fieldErrors) > 0 {
		return CreateBooking422ApplicationProblemPlusJSONResponse(validationProblem(fieldErrors)), nil
	}

	eventType, err := s.store.GetEventType(ctx, body.EventTypeId)
	if errors.Is(err, ErrNotFound) {
		return CreateBooking400ApplicationProblemPlusJSONResponse(
			problem(http.StatusBadRequest, "invalid_event_type", "Неизвестный тип встречи", "Указанный тип встречи не существует."),
		), nil
	}
	if err != nil {
		return nil, err
	}
	if eventType.Archived {
		return CreateBooking422ApplicationProblemPlusJSONResponse(
			problem(http.StatusUnprocessableEntity, "event_type_archived", "Тип встречи архивирован", "На этот тип встречи больше нельзя записаться."),
		), nil
	}

	activeTypes, err := s.store.ListEventTypes(ctx, false)
	if err != nil {
		return nil, err
	}
	durations := make([]int, 0, len(activeTypes))
	for _, item := range activeTypes {
		durations = append(durations, int(item.DurationMinutes))
	}

	now := s.now()
	if validationErr := s.schedule.ValidateStart(now, body.Start, int(eventType.DurationMinutes), durations); validationErr != nil {
		//nolint:nilerr // ошибка валидации преобразуется в 422, а не во внутреннюю 500.
		return CreateBooking422ApplicationProblemPlusJSONResponse(validationProblem([]FieldError{
			{Field: "start", Message: validationErr.Error()},
		})), nil
	}

	booking, err := s.store.CreateBooking(ctx, NewBookingInput{
		EventTypeID:  eventType.Id,
		Start:        body.Start.UTC(),
		Duration:     eventType.DurationMinutes,
		GuestName:    guestName,
		GuestEmail:   guestEmail,
		GuestComment: guestComment,
		Now:          now,
	})
	if errors.Is(err, ErrSlotTaken) {
		return CreateBooking409ApplicationProblemPlusJSONResponse(
			problem(http.StatusConflict, "slot_taken", "Слот занят", "Это время уже занято. Выберите другой слот."),
		), nil
	}
	var emailConflict *EmailConflictError
	if errors.As(err, &emailConflict) {
		existing := ExistingBooking{
			Start: nowMoscow(s.schedule.Loc, emailConflict.ExistingStart),
			End:   nowMoscow(s.schedule.Loc, emailConflict.ExistingEnd),
		}
		p := problem(http.StatusConflict, "email_has_booking", "Уже есть будущая запись", "На этот email уже есть будущая бронь.")
		p.ExistingBooking = &existing
		return CreateBooking409ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}

	response := bookingResponse(booking, s.schedule.Loc)
	return CreateBooking201JSONResponse{
		Body:    response,
		Headers: CreateBooking201ResponseHeaders{Location: "/api/bookings/" + response.Id},
	}, nil
}

// GetBooking возвращает бронирование по идентификатору.
func (s *Server) GetBooking(ctx context.Context, request GetBookingRequestObject) (GetBookingResponseObject, error) {
	booking, err := s.store.GetBooking(ctx, request.Id)
	if errors.Is(err, ErrNotFound) {
		return GetBooking404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	return GetBooking200JSONResponse(bookingResponse(booking, s.schedule.Loc)), nil
}

// ListAdminEventTypes возвращает все типы встреч, включая архивные.
func (s *Server) ListAdminEventTypes(ctx context.Context, _ ListAdminEventTypesRequestObject) (ListAdminEventTypesResponseObject, error) {
	items, err := s.store.ListEventTypes(ctx, true)
	if err != nil {
		return nil, err
	}
	return ListAdminEventTypes200JSONResponse(items), nil
}

// CreateEventType создаёт тип встречи.
func (s *Server) CreateEventType(ctx context.Context, request CreateEventTypeRequestObject) (CreateEventTypeResponseObject, error) {
	if request.Body == nil {
		return CreateEventType422ApplicationProblemPlusJSONResponse(validationProblem([]FieldError{
			{Field: "body", Message: "тело запроса обязательно"},
		})), nil
	}
	body := *request.Body

	fieldErrors := make([]FieldError, 0)
	title := strings.TrimSpace(body.Title)
	titleLength := utf8.RuneCountInString(title)
	if titleLength < 1 || titleLength > 120 {
		fieldErrors = append(fieldErrors, FieldError{Field: "title", Message: "название должно быть от 1 до 120 символов"})
	}
	if body.Description != nil && utf8.RuneCountInString(*body.Description) > 1000 {
		fieldErrors = append(fieldErrors, FieldError{Field: "description", Message: "описание должно быть не длиннее 1000 символов"})
	}
	if body.DurationMinutes < 5 || body.DurationMinutes > 480 {
		fieldErrors = append(fieldErrors, FieldError{Field: "durationMinutes", Message: "длительность должна быть от 5 до 480 минут"})
	}
	if len(fieldErrors) > 0 {
		return CreateEventType422ApplicationProblemPlusJSONResponse(validationProblem(fieldErrors)), nil
	}

	item, err := s.store.CreateEventType(ctx, title, body.Description, body.DurationMinutes)
	if err != nil {
		return nil, err
	}
	return CreateEventType201JSONResponse{
		Body:    item,
		Headers: CreateEventType201ResponseHeaders{Location: "/api/admin/event-types/" + item.Id},
	}, nil
}

// UpdateEventType частично обновляет тип встречи.
func (s *Server) UpdateEventType(ctx context.Context, request UpdateEventTypeRequestObject) (UpdateEventTypeResponseObject, error) {
	existing, err := s.store.GetEventType(ctx, request.Id)
	if errors.Is(err, ErrNotFound) {
		return UpdateEventType404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	if request.Body == nil {
		return UpdateEventType200JSONResponse(existing), nil
	}
	body := *request.Body

	fieldErrors := make([]FieldError, 0)
	if body.Title != nil {
		titleLength := utf8.RuneCountInString(strings.TrimSpace(*body.Title))
		if titleLength < 1 || titleLength > 120 {
			fieldErrors = append(fieldErrors, FieldError{Field: "title", Message: "название должно быть от 1 до 120 символов"})
		}
	}
	if body.Description != nil && utf8.RuneCountInString(*body.Description) > 1000 {
		fieldErrors = append(fieldErrors, FieldError{Field: "description", Message: "описание должно быть не длиннее 1000 символов"})
	}
	if body.DurationMinutes != nil && (*body.DurationMinutes < 5 || *body.DurationMinutes > 480) {
		fieldErrors = append(fieldErrors, FieldError{Field: "durationMinutes", Message: "длительность должна быть от 5 до 480 минут"})
	}
	if len(fieldErrors) > 0 {
		return UpdateEventType422ApplicationProblemPlusJSONResponse(validationProblem(fieldErrors)), nil
	}

	item, err := s.store.UpdateEventType(ctx, request.Id, body)
	if errors.Is(err, ErrNotFound) {
		return UpdateEventType404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	return UpdateEventType200JSONResponse(item), nil
}

// ArchiveEventType архивирует тип встречи идемпотентно.
func (s *Server) ArchiveEventType(ctx context.Context, request ArchiveEventTypeRequestObject) (ArchiveEventTypeResponseObject, error) {
	err := s.store.ArchiveEventType(ctx, request.Id)
	if errors.Is(err, ErrNotFound) {
		return ArchiveEventType404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	return ArchiveEventType204Response{}, nil
}

// ListAdminBookings возвращает предстоящие встречи владельца.
func (s *Server) ListAdminBookings(ctx context.Context, _ ListAdminBookingsRequestObject) (ListAdminBookingsResponseObject, error) {
	from := s.schedule.StartOfDay(s.now())
	items, err := s.store.ListAdminBookings(ctx, from)
	if err != nil {
		return nil, err
	}
	result := make([]AdminBooking, 0, len(items))
	for _, item := range items {
		result = append(result, adminBookingResponse(item, s.schedule.Loc))
	}
	return ListAdminBookings200JSONResponse(result), nil
}
