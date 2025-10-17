# 🧠 Go Memory & GC Exporter

Утилита для мониторинга **использования памяти** и **работы сборщика мусора (GC)** в Go-приложениях.
Программа экспортирует метрики через HTTP в формате **Prometheus**, а также предоставляет доступ к профилированию через **pprof**.

---

## 🚀 Возможности

* 🔹 Экспорт ключевых метрик памяти и GC в формате **Prometheus**
* 🔹 Настройка интенсивности GC через HTTP (`debug.SetGCPercent`)
* 🔹 Профилирование приложения через **pprof**
* 🔹 Простая интеграция с **Prometheus** / **Grafana**

---

## 📊 Экспортируемые метрики

| Метрика                       | Описание                                        |
| ----------------------------- | ----------------------------------------------- |
| `go_mem_alloc_bytes`          | Текущее количество выделенной памяти (байт)     |
| `go_mem_total_alloc_bytes`    | Общее количество выделенной памяти за всё время |
| `go_mem_sys_bytes`            | Количество байт, запрошенных у ОС               |
| `go_mem_num_gc`               | Количество сборок мусора                        |
| `go_mem_last_gc_time_seconds` | Время последней сборки мусора (в секундах Unix) |
| `go_mem_heap_objects`         | Количество активных объектов в куче             |
| `go_mem_gc_cpu_fraction`      | Доля времени CPU, потраченная на GC             |
| `go_gc_percent`               | Текущий процент GOGC (порог запуска GC)         |

*(Метрики обновляются каждые N секунд — задаётся параметром запуска)*

---

## ⚙️ Запуск

### 🧩 Локально

```bash
go run ./cmd/gc-metrics -listen :8080 -interval 5s
```

Параметры:

* `-listen` — адрес HTTP-сервера (по умолчанию `:8080`)
* `-interval` — частота обновления метрик (по умолчанию `5s`)

После запуска сервер будет доступен на:

```
http://localhost:8080/
```

---

## 🔍 Эндпоинты

| Метод  | Эндпоинт        | Назначение                    |
| ------ | --------------- | ----------------------------- |
| `GET`  | `/metrics`      | Метрики Prometheus            |
| `GET`  | `/debug/pprof/` | Страница профилирования pprof |
| `POST` | `/gc?percent=N` | Установить новый процент GOGC |
| `GET`  | `/`             | Справка по эндпоинтам         |

---

## 🧪 Примеры запросов

### Получить метрики

```bash
curl http://localhost:8080/metrics
```

Пример вывода:

```
# HELP go_mem_alloc_bytes Allocated memory
# TYPE go_mem_alloc_bytes gauge
go_mem_alloc_bytes 3.216384e+06
# HELP go_mem_num_gc Number of completed GC cycles
# TYPE go_mem_num_gc counter
go_mem_num_gc 12
```

---

### Изменить порог GC (GOGC)

```bash
curl -X POST "http://localhost:8080/gc?percent=100"
```

Ответ:

```json
{
  "message": "GOGC updated",
  "previous": 50,
  "new_percent": 100,
  "note": "use -1 to disable GC completely"
}
```

---

### Профилирование через `pprof`

**Просмотр доступных профилей:**

```
http://localhost:8080/debug/pprof/
```

**Снятие профиля CPU на 10 секунд:**

```bash
go tool pprof http://localhost:8080/debug/pprof/profile?seconds=10
```

**Снятие профиля кучи (heap):**

```bash
go tool pprof http://localhost:8080/debug/pprof/heap
```

---

## 📁 Структура проекта

```
├── cmd/
│   └── gc-metrics/
│       └── main.go          # Точка входа
├── internal/
│   ├── collector/           # gc коллетор данных
│   ├── handlers/            # HTTP сервер с эндпоинтами
│   └── metrics/             # Регистрация и обновление метрик
├── go.mod
├── go.sum
└── README.md
```
