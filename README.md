# Medical Scheduling Platform

A two-service medical scheduling system built with Go, Clean Architecture, and REST-based microservices.

---

## Architecture Overview

```
┌──────────────────────────────┐        REST         ┌──────────────────────────────┐
│        Doctor Service        │ ◄─────────────────── │     Appointment Service       │
│          :8080               │  GET /doctors/{id}   │           :8081               │
│                              │                      │                              │
│  ┌────────────────────────┐  │                      │  ┌────────────────────────┐  │
│  │   transport/http       │  │                      │  │   transport/http       │  │
│  │   (Gin handlers)       │  │                      │  │   (Gin handlers)       │  │
│  └──────────┬─────────────┘  │                      │  └──────────┬─────────────┘  │
│             │                │                      │             │                │
│  ┌──────────▼─────────────┐  │                      │  ┌──────────▼─────────────┐  │
│  │       usecase          │  │                      │  │       usecase          │  │
│  │  (business logic)      │  │                      │  │  (business logic)      │  │
│  └──────────┬─────────────┘  │                      │  └──────┬──────┬──────────┘  │
│             │                │                      │         │      │             │
│  ┌──────────▼─────────────┐  │                      │  ┌──────▼──┐ ┌─▼──────────┐  │
│  │      repository        │  │                      │  │  repo   │ │  client/   │  │
│  │  (in-memory store)     │  │                      │  │  (mem)  │ │  doctor    │  │
│  └────────────────────────┘  │                      │  └─────────┘ └────────────┘  │
│                              │                      │                              │
│  [Doctor data owned here]    │                      │ [Appointment data owned here]│
└──────────────────────────────┘                      └──────────────────────────────┘
```

Each service owns its own in-memory data store. No shared database exists. The only communication channel between services is HTTP.

---

## Project Structure

```
medical-platform/
├── doctor-service/
│   ├── cmd/doctor-service/main.go      # Entrypoint
│   ├── internal/
│   │   ├── model/doctor.go             # Domain model (no framework deps)
│   │   ├── usecase/doctor_usecase.go   # Business rules
│   │   ├── repository/                 # Persistence interface + in-memory impl
│   │   ├── transport/http/             # Thin Gin handlers
│   │   └── app/app.go                  # Dependency wiring
│   └── go.mod
│
└── appointment-service/
    ├── cmd/appointment-service/main.go
    ├── internal/
    │   ├── model/appointment.go        # Domain model + Status type
    │   ├── usecase/appointment_usecase.go
    │   ├── repository/                 # Persistence interface + in-memory impl
    │   ├── client/doctor_client.go     # Outbound HTTP client (interface + impl)
    │   ├── transport/http/             # Thin Gin handlers
    │   └── app/app.go
    └── go.mod
```

### Dependency Direction

```
transport/http  →  usecase  →  repository (interface)
                          ↘  client (interface)
```

Dependencies always point **inward**. The domain model and use case have no knowledge of HTTP, Gin, or any concrete infrastructure. This is the Dependency Inversion Principle applied in practice.

---

## Service Responsibilities

### Doctor Service (port 8080)
- Creates and stores doctor profiles.
- Enforces: `full_name` required, `email` required, `email` unique.
- Owns and manages all doctor data — no other service may read its store directly.

### Appointment Service (port 8081)
- Creates and stores appointments.
- Validates doctor existence by calling the Doctor Service over REST before persisting.
- Enforces status transitions: `new → in_progress → done` (reverting from `done` to `new` is forbidden).
- Owns and manages all appointment data independently.

---

## How to Run

Prerequisites: Go 1.21+

### Terminal 1 — Doctor Service
```bash
cd doctor-service
go mod tidy
go run ./cmd/doctor-service
# Listening on :8080
```

### Terminal 2 — Appointment Service
```bash
cd appointment-service
go mod tidy
go run ./cmd/appointment-service
# Listening on :8081
# Uses DOCTOR_SERVICE_URL env var (default: http://localhost:8080)
```

To point the Appointment Service at a different Doctor Service address:
```bash
DOCTOR_SERVICE_URL=http://192.168.1.10:8080 go run ./cmd/appointment-service
```

---

## API Examples

### Doctor Service

**Create a doctor**
```
POST http://localhost:8080/doctors
Content-Type: application/json

{
  "full_name": "Dr. Aisha Seitkali",
  "specialization": "Cardiology",
  "email": "a.seitkali@clinic.kz"
}
```
Response `201 Created`:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "full_name": "Dr. Aisha Seitkali",
  "specialization": "Cardiology",
  "email": "a.seitkali@clinic.kz"
}
```

**Get a doctor by ID**
```
GET http://localhost:8080/doctors/{id}
```

**List all doctors**
```
GET http://localhost:8080/doctors
```

---

### Appointment Service

**Create an appointment**
```
POST http://localhost:8081/appointments
Content-Type: application/json

{
  "title": "Initial cardiac consultation",
  "description": "Patient referred for palpitations and shortness of breath",
  "doctor_id": "550e8400-e29b-41d4-a716-446655440000"
}
```
Response `201 Created`:
```json
{
  "id": "...",
  "title": "Initial cardiac consultation",
  "description": "Patient referred for palpitations and shortness of breath",
  "doctor_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "new",
  "created_at": "2026-04-03T10:00:00Z",
  "updated_at": "2026-04-03T10:00:00Z"
}
```

**Get an appointment by ID**
```
GET http://localhost:8081/appointments/{id}
```

**List all appointments**
```
GET http://localhost:8081/appointments
```

**Update appointment status**
```
PATCH http://localhost:8081/appointments/{id}/status
Content-Type: application/json

{
  "status": "in_progress"
}
```

---

## Inter-Service Communication

The Appointment Service calls the Doctor Service **synchronously** via HTTP before creating an appointment. The contract is:

- `GET /doctors/{id}` → `200 OK` means the doctor exists.
- `GET /doctors/{id}` → `404 Not Found` means the doctor does not exist.
- Any network error or unexpected status code is treated as the service being unavailable.

The outbound call is abstracted behind the `DoctorClient` interface in `internal/client`. This means:
1. The use case never imports `net/http` directly — it depends on the interface.
2. The HTTP implementation can be swapped for a mock in tests without changing the use case.

---

## Why No Shared Database

Sharing a database between services would defeat the purpose of microservices decomposition. If both services read and write the same tables:

- A schema change in one service silently breaks the other.
- Deployments must be coordinated — you lose independent releasability.
- There is no clear ownership: anyone can modify any data at any time.
- The system is a **distributed monolith**: two processes with tight data coupling.

By giving each service its own store, we enforce explicit boundaries. The Doctor Service is the sole authority on doctor data. Other services must go through its public API to access or validate that data.

---

## Failure Scenario

### What happens when the Doctor Service is unavailable?

When `POST /appointments` is called and the Doctor Service cannot be reached (network timeout, process not running, etc.), the flow is:

1. `httpDoctorClient.DoctorExists()` receives a network error from `http.Client.Get()`.
2. It logs the error: `[appointment-service] failed to reach Doctor Service: ...`
3. It returns `ErrDoctorServiceUnavailable` to the use case.
4. The use case propagates the error without persisting anything.
5. The handler maps it to `503 Service Unavailable` with a descriptive message:
   ```json
   {
     "error": "the Doctor Service is currently unavailable; please try again later"
   }
   ```

### Where more advanced resilience would fit

| Pattern | When to add it |
|---|---|
| **Timeout** | Already applied (5s on `http.Client`). In production, tune per SLA. |
| **Retry with backoff** | Add when transient failures (flaky network) are common. Use exponential backoff with jitter to avoid thundering herd. |
| **Circuit Breaker** | Add when the Doctor Service degrades slowly (high latency, partial failures). The circuit opens after N failures and stops sending requests for a cooldown period, protecting both services and giving the upstream time to recover. Libraries: `gobreaker`, `sony/gobreaker`. |
| **Fallback / Degraded mode** | If business rules allow creating appointments without instant doctor validation, you could queue the validation asynchronously. Out of scope here. |

---

## Design Trade-offs

| Concern | Decision | Reason |
|---|---|---|
| Storage | In-memory maps | Keeps focus on architecture; trivially replaceable with a real DB by swapping the repository implementation behind its interface |
| Transport | REST (Gin) | Required by the assignment; gRPC would give stronger contracts in production |
| Config | Env var for Doctor Service URL | Twelve-Factor App principle; no hardcoded URLs |
| UUIDs | `github.com/google/uuid` | Collision-resistant IDs without a central sequence |

---

## Why This Is Not a Distributed Monolith

A distributed monolith appears as multiple services but behaves as one: shared databases, direct struct sharing, tightly coupled deployment. This system avoids all three:

- **No shared data store.** Each service has its own in-memory repository.
- **No shared code between services.** They are entirely separate Go modules.
- **Explicit API boundary.** The only coupling is the HTTP contract `GET /doctors/{id}`, which is versioned and documented.
- **Independent deployability.** Each service can be stopped, updated, and restarted without affecting the other's data.
