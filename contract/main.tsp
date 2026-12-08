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
