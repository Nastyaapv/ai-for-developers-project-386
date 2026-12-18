import "@typespec/http";

using Http;

@service(#{ title: "Calendar API" })
namespace CalendarApi;

/** Состояние сервиса. */
model HealthStatus {
  /** Всегда "ok", если сервис отвечает. */
  status: "ok";
}

/** Дымовая проверка: сервис поднялся и отвечает. */
@route("/health")
@get
op getHealth(): HealthStatus;

/** Тип встречи — шаблон звонка с названием, описанием и длительностью. */
model EventType {
  id: string;
  title: string;
  description?: string;
  durationMinutes: int32;
  archived: boolean;
}

/** Свободный интервал времени. */
model Slot {
  start: utcDateTime;
  end: utcDateTime;
}

/** Бронирование звонка. */
model Booking {
  id: string;
  eventTypeId: string;
  start: utcDateTime;
  end: utcDateTime;
  guestName: string;
  guestEmail: string;
  guestComment?: string;
  createdAt: utcDateTime;
}

/** Бронирование в списке владельца. */
model AdminBooking {
  ...Booking;
  eventTypeTitle: string;
}

/** Данные для создания бронирования. */
model CreateBookingRequest {
  eventTypeId: string;
  start: utcDateTime;
  guestName: string;
  guestEmail: string;
  guestComment?: string;
}

/** Данные для создания типа встречи. */
model CreateEventTypeRequest {
  title: string;
  description?: string;
  durationMinutes: int32;
}

/** Частичное обновление типа встречи. */
model UpdateEventTypeRequest {
  title?: string;
  description?: string;
  durationMinutes?: int32;
}

/** Ошибка поля формы. */
model FieldError {
  field: string;
  message: string;
}

/** Существующая бронь гостя. */
model ExistingBooking {
  start: utcDateTime;
  end: utcDateTime;
}

/** Ответ об ошибке в формате RFC 9457. */
model Problem {
  type: string;
  title: string;
  status: int32;
  detail: string;
  errors?: FieldError[];
  existingBooking?: ExistingBooking;
}

model BadRequestProblemResponse {
  @statusCode statusCode: 400;
  @header("Content-Type") contentType: "application/problem+json";
  @body body: Problem;
}

model NotFoundProblemResponse {
  @statusCode statusCode: 404;
  @header("Content-Type") contentType: "application/problem+json";
  @body body: Problem;
}

model ConflictProblemResponse {
  @statusCode statusCode: 409;
  @header("Content-Type") contentType: "application/problem+json";
  @body body: Problem;
}

model ValidationProblemResponse {
  @statusCode statusCode: 422;
  @header("Content-Type") contentType: "application/problem+json";
  @body body: Problem;
}

model NoContentResponse {
  @statusCode statusCode: 204;
}

model CreatedEventTypeResponse {
  @statusCode statusCode: 201;
  @header("Location") location: string;
  @body body: EventType;
}

model CreatedBookingResponse {
  @statusCode statusCode: 201;
  @header("Location") location: string;
  @body body: Booking;
}

/** Активные типы встреч (без архивных), стабильный порядок создания. */
@route("/api/event-types")
@get
op listEventTypes(): EventType[];

/** Свободные слоты типа встречи в окне 14 дней. */
@route("/api/event-types/{id}/slots")
@get
op listEventTypeSlots(@path id: string): Slot[] | NotFoundProblemResponse;

/** Создать бронирование. */
@route("/api/bookings")
@post
op createBooking(@body body: CreateBookingRequest):
  | CreatedBookingResponse
  | BadRequestProblemResponse
  | ConflictProblemResponse
  | ValidationProblemResponse;

/** Прочитать бронирование по идентификатору. */
@route("/api/bookings/{id}")
@get
op getBooking(@path id: string): Booking | NotFoundProblemResponse;

/** Все типы встреч, включая архивные. */
@route("/api/admin/event-types")
@get
op listAdminEventTypes(): EventType[];

/** Создать тип встречи. */
@route("/api/admin/event-types")
@post
op createEventType(@body body: CreateEventTypeRequest):
  | CreatedEventTypeResponse
  | ValidationProblemResponse;

/** Частично обновить тип встречи. */
@route("/api/admin/event-types/{id}")
@patch
op updateEventType(@path id: string, @body body: UpdateEventTypeRequest):
  | EventType
  | NotFoundProblemResponse
  | ValidationProblemResponse;

/** Архивировать тип встречи (идемпотентно). */
@route("/api/admin/event-types/{id}")
@delete
op archiveEventType(@path id: string): NoContentResponse | NotFoundProblemResponse;

/** Предстоящие встречи всех типов, по времени начала. */
@route("/api/admin/bookings")
@get
op listAdminBookings(): AdminBooking[];
