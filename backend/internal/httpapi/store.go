package httpapi

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"

	"github.com/Nastyaapv/ai-for-developers-project-386/backend/internal/calendar"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

const (
	defaultDatabasePath = "./data/calendar.db"
	dbTimeLayout        = "2006-01-02T15:04:05.000000000Z"
)

// ErrNotFound возвращается, когда запись не найдена.
var ErrNotFound = errors.New("not found")

// ErrSlotTaken возвращается, когда интервал пересекается с существующей бронью.
var ErrSlotTaken = errors.New("slot taken")

// EmailConflictError возвращается, когда у email уже есть будущая бронь.
type EmailConflictError struct {
	ExistingStart time.Time
	ExistingEnd   time.Time
}

func (e *EmailConflictError) Error() string {
	return "email already has a future booking"
}

type demoEventType struct {
	id          string
	title       string
	description string
	duration    int32
}

var demoEventTypes = []demoEventType{
	{
		id:          "f0f0f0f0-0001-4000-8000-000000000001",
		title:       "Знакомство",
		description: "Короткий звонок, чтобы познакомиться и обсудить задачу.",
		duration:    15,
	},
	{
		id:          "f0f0f0f0-0002-4000-8000-000000000002",
		title:       "Консультация",
		description: "Ответы на вопросы и разбор текущей ситуации.",
		duration:    30,
	},
	{
		id:          "f0f0f0f0-0003-4000-8000-000000000003",
		title:       "Детальный разбор проблемы",
		description: "Глубокий разбор задачи с планом действий.",
		duration:    60,
	},
}

// Store — хранилище на SQLite.
type Store struct {
	db *sql.DB
}

// OpenStore открывает базу, применяет миграции и засевает демо-типы встреч.
func OpenStore(path string) (*Store, error) {
	if path == "" {
		path = os.Getenv("DATABASE_PATH")
	}
	if path == "" {
		path = defaultDatabasePath
	}
	if path != ":memory:" {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}

	dsn := "file:" + filepath.ToSlash(path)
	if path == ":memory:" {
		dsn = "file::memory:"
	}
	separator := "?"
	if strings.Contains(dsn, "?") {
		separator = "&"
	}
	dsn += separator + "_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// Одно соединение сериализует писателей и гарантирует предсказуемый BEGIN IMMEDIATE.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	store := &Store{db: db}
	if err := store.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.seedDemoEventTypes(context.Background(), time.Now()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

// Close закрывает соединение с базой.
func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		versionPart, _, _ := strings.Cut(entry.Name(), "_")
		version, err := strconv.Atoi(versionPart)
		if err != nil {
			return fmt.Errorf("invalid migration name %q: %w", entry.Name(), err)
		}

		var exists int
		err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, version).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check migration %d: %w", version, err)
		}
		if exists > 0 {
			continue
		}

		sqlBytes, err := migrationsFS.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration %d: %w", version, err)
		}
		if _, err := tx.ExecContext(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply migration %d: %w", version, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`, version, formatDBTime(time.Now())); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %d: %w", version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", version, err)
		}
	}
	return nil
}

func (s *Store) seedDemoEventTypes(ctx context.Context, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, demo := range demoEventTypes {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO event_types (id, title, description, duration_minutes, archived, created_at)
			VALUES (?, ?, ?, ?, 0, ?)
			ON CONFLICT(id) DO UPDATE SET
				title = excluded.title,
				description = excluded.description,
				duration_minutes = excluded.duration_minutes
		`, demo.id, demo.title, demo.description, demo.duration, formatDBTime(now))
		if err != nil {
			return fmt.Errorf("seed event type %s: %w", demo.id, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed: %w", err)
	}
	return nil
}

func formatDBTime(t time.Time) string {
	return t.UTC().Format(dbTimeLayout)
}

func parseDBTime(value string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, value)
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func stringPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	v := value.String
	return &v
}

const eventTypeColumns = `id, title, description, duration_minutes, archived`

func scanEventType(scanner interface{ Scan(...any) error }) (EventType, error) {
	var (
		item        EventType
		description sql.NullString
		archived    int
	)
	err := scanner.Scan(&item.Id, &item.Title, &description, &item.DurationMinutes, &archived)
	if err != nil {
		return EventType{}, err
	}
	item.Description = stringPtr(description)
	item.Archived = archived != 0
	return item, nil
}

// ListEventTypes возвращает типы встреч в стабильном порядке создания.
func (s *Store) ListEventTypes(ctx context.Context, includeArchived bool) ([]EventType, error) {
	query := `SELECT ` + eventTypeColumns + ` FROM event_types`
	if !includeArchived {
		query += ` WHERE archived = 0`
	}
	query += ` ORDER BY rowid ASC`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]EventType, 0)
	for rows.Next() {
		item, err := scanEventType(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// GetEventType возвращает тип встречи по идентификатору.
func (s *Store) GetEventType(ctx context.Context, id string) (EventType, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+eventTypeColumns+` FROM event_types WHERE id = ?`, id)
	item, err := scanEventType(row)
	if errors.Is(err, sql.ErrNoRows) {
		return EventType{}, ErrNotFound
	}
	return item, err
}

// CreateEventType создаёт тип встречи.
func (s *Store) CreateEventType(ctx context.Context, title string, description *string, duration int32) (EventType, error) {
	id := uuid.NewString()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO event_types (id, title, description, duration_minutes, archived, created_at)
		VALUES (?, ?, ?, ?, 0, ?)
	`, id, title, nullableString(description), duration, formatDBTime(time.Now()))
	if err != nil {
		return EventType{}, err
	}
	return s.GetEventType(ctx, id)
}

// UpdateEventType обновляет переданные поля типа встречи.
func (s *Store) UpdateEventType(ctx context.Context, id string, req UpdateEventTypeRequest) (EventType, error) {
	existing, err := s.GetEventType(ctx, id)
	if err != nil {
		return EventType{}, err
	}
	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		existing.Title = trimmed
	}
	if req.Description != nil {
		description := *req.Description
		existing.Description = &description
	}
	if req.DurationMinutes != nil {
		existing.DurationMinutes = *req.DurationMinutes
	}
	_, err = s.db.ExecContext(ctx, `
		UPDATE event_types SET title = ?, description = ?, duration_minutes = ? WHERE id = ?
	`, existing.Title, nullableString(existing.Description), existing.DurationMinutes, id)
	if err != nil {
		return EventType{}, err
	}
	return s.GetEventType(ctx, id)
}

// ArchiveEventType архивирует тип встречи идемпотентно.
func (s *Store) ArchiveEventType(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE event_types SET archived = 1 WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// ListBookingIntervals возвращает все занятые интервалы всех типов встреч.
func (s *Store) ListBookingIntervals(ctx context.Context) ([]calendar.Interval, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT start_at, end_at FROM bookings`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	intervals := make([]calendar.Interval, 0)
	for rows.Next() {
		var startRaw, endRaw string
		if err := rows.Scan(&startRaw, &endRaw); err != nil {
			return nil, err
		}
		start, err := parseDBTime(startRaw)
		if err != nil {
			return nil, err
		}
		end, err := parseDBTime(endRaw)
		if err != nil {
			return nil, err
		}
		intervals = append(intervals, calendar.Interval{Start: start, End: end})
	}
	return intervals, rows.Err()
}

// NewBookingInput — проверенные данные для создания брони.
type NewBookingInput struct {
	EventTypeID  string
	Start        time.Time
	Duration     int32
	GuestName    string
	GuestEmail   string
	GuestComment *string
	Now          time.Time
}

// CreateBooking атомарно проверяет пересечение и будущую бронь email и создаёт запись.
func (s *Store) CreateBooking(ctx context.Context, input NewBookingInput) (Booking, error) {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return Booking{}, err
	}
	defer func() { _ = conn.Close() }()

	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return Booking{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(context.Background(), `ROLLBACK`)
		}
	}()

	end := input.Start.Add(time.Duration(input.Duration) * time.Minute)
	startRaw := formatDBTime(input.Start)
	endRaw := formatDBTime(end)

	var overlap int
	err = conn.QueryRowContext(ctx, `
		SELECT 1 FROM bookings
		WHERE start_at < ? AND end_at > ?
		LIMIT 1
	`, endRaw, startRaw).Scan(&overlap)
	if err == nil {
		return Booking{}, ErrSlotTaken
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Booking{}, err
	}

	var existingStartRaw, existingEndRaw string
	err = conn.QueryRowContext(ctx, `
		SELECT start_at, end_at FROM bookings
		WHERE guest_email = ? AND start_at > ?
		ORDER BY start_at ASC
		LIMIT 1
	`, input.GuestEmail, formatDBTime(input.Now)).Scan(&existingStartRaw, &existingEndRaw)
	if err == nil {
		existingStart, parseErr := parseDBTime(existingStartRaw)
		if parseErr != nil {
			return Booking{}, parseErr
		}
		existingEnd, parseErr := parseDBTime(existingEndRaw)
		if parseErr != nil {
			return Booking{}, parseErr
		}
		return Booking{}, &EmailConflictError{ExistingStart: existingStart, ExistingEnd: existingEnd}
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Booking{}, err
	}

	id := uuid.NewString()
	createdAt := input.Now.UTC()
	_, err = conn.ExecContext(ctx, `
		INSERT INTO bookings (
			id, event_type_id, start_at, end_at, guest_name, guest_email, guest_comment, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, id, input.EventTypeID, startRaw, endRaw, input.GuestName, input.GuestEmail, nullableString(input.GuestComment), formatDBTime(createdAt))
	if err != nil {
		return Booking{}, err
	}
	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return Booking{}, err
	}
	committed = true

	return Booking{
		Id:           id,
		EventTypeId:  input.EventTypeID,
		Start:        input.Start.UTC(),
		End:          end.UTC(),
		GuestName:    input.GuestName,
		GuestEmail:   input.GuestEmail,
		GuestComment: input.GuestComment,
		CreatedAt:    createdAt,
	}, nil
}

const bookingColumns = `id, event_type_id, start_at, end_at, guest_name, guest_email, guest_comment, created_at`

func scanBooking(scanner interface{ Scan(...any) error }) (Booking, error) {
	var (
		item         Booking
		startRaw     string
		endRaw       string
		createdRaw   string
		guestComment sql.NullString
	)
	err := scanner.Scan(
		&item.Id,
		&item.EventTypeId,
		&startRaw,
		&endRaw,
		&item.GuestName,
		&item.GuestEmail,
		&guestComment,
		&createdRaw,
	)
	if err != nil {
		return Booking{}, err
	}
	item.GuestComment = stringPtr(guestComment)
	if item.Start, err = parseDBTime(startRaw); err != nil {
		return Booking{}, err
	}
	if item.End, err = parseDBTime(endRaw); err != nil {
		return Booking{}, err
	}
	if item.CreatedAt, err = parseDBTime(createdRaw); err != nil {
		return Booking{}, err
	}
	return item, nil
}

// GetBooking возвращает бронь по идентификатору.
func (s *Store) GetBooking(ctx context.Context, id string) (Booking, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+bookingColumns+` FROM bookings WHERE id = ?`, id)
	item, err := scanBooking(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Booking{}, ErrNotFound
	}
	return item, err
}

// ListAdminBookings возвращает встречи с началом не раньше from, по возрастанию start.
func (s *Store) ListAdminBookings(ctx context.Context, from time.Time) ([]AdminBooking, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT b.id, b.event_type_id, b.start_at, b.end_at, b.guest_name, b.guest_email,
		       b.guest_comment, b.created_at, e.title
		FROM bookings b
		JOIN event_types e ON e.id = b.event_type_id
		WHERE b.start_at >= ?
		ORDER BY b.start_at ASC, b.id ASC
	`, formatDBTime(from))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]AdminBooking, 0)
	for rows.Next() {
		var (
			item         AdminBooking
			startRaw     string
			endRaw       string
			createdRaw   string
			guestComment sql.NullString
		)
		err := rows.Scan(
			&item.Id,
			&item.EventTypeId,
			&startRaw,
			&endRaw,
			&item.GuestName,
			&item.GuestEmail,
			&guestComment,
			&createdRaw,
			&item.EventTypeTitle,
		)
		if err != nil {
			return nil, err
		}
		item.GuestComment = stringPtr(guestComment)
		if item.Start, err = parseDBTime(startRaw); err != nil {
			return nil, err
		}
		if item.End, err = parseDBTime(endRaw); err != nil {
			return nil, err
		}
		if item.CreatedAt, err = parseDBTime(createdRaw); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
