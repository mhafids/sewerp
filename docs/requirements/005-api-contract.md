# SewERP — Hierarchical Decoupled REST API Contract Specification (DDD Bounded Contexts)

> **Document ID**: `005-api-contract.md`  
> **Version**: 3.0 (Hierarchical REST Contract / MVP Complete) · **Date**: 2026-11-20 · **Status**: Approved Foundation  
> **Architecture**: Decoupled Domain-Driven Design (8 Autonomous Context Namespaces)  
> **Design Pattern**: Hierarchical / Nested JSON Payloads (`snake_case`), RFC 7807 Problem Details, UUIDv7 Identifiers, Rupiah Minor Units (`BIGINT`)  
> **Cross-Reference**: [001-SRS](001-SRS.md) · [003-Business-Flow](003-business-status-flow.md) · [004-ERD](004-erd-database.md) · [007-Architecture](007-technical-architecture.md) · [008-DDD](008-ddd-bounded-contexts.md)

---

## 1. Architectural Foundation & Global Envelope Standards

### 1.1 Global Conventions

| Specification | Standard | Detail / Constraint |
|:---|:---|:---|
| **Base URL** | `/api/v1` | Context namespace prefixed: `/api/v1/{context}/...` |
| **Data Format** | JSON (`application/json`) | Request & response field names strictly in `snake_case` |
| **Multipart Uploads** | `multipart/form-data` | Design files and payment receipts (max 10MB per file, MIME validation) |
| **Authentication** | Bearer JWT / HttpOnly Cookie | `Authorization: Bearer <access_token>` or secure session cookie |
| **Identifiers** | UUIDv7 String | 36-character hyphenated UUIDv7 (time-ordered, index-friendly) |
| **Order & SPK Numbers** | 10-char Base-36 Crockford | Autonomous human-readable tokens (e.g. `1ZTI8TUUYR`, `1ZTI8TVG16`) |
| **Monetary Amounts** | Rupiah Minor Units (`BIGINT`) | Integer Rupiah without decimals (e.g. `Rp 50.000` -> `50000`) |
| **Date & Timestamps** | ISO 8601 / RFC 3339 | Dates: `YYYY-MM-DD`, Timestamps: `YYYY-MM-DDTHH:mm:ssZ` |
| **Payload Architecture** | **Hierarchical ("Berjenjang")** | Structured domain sub-objects (`customer`, `financials`, `sizing`, etc.) |
| **Idempotency** | UUIDv7 Header | Mandatory header `Idempotency-Key: <UUIDv7>` for all financial mutations (`POST /billing/payments`, `POST /billing/refunds`) and order creation (`POST /ordering/orders`). Cached for 24 hours. |
| **Pagination & Limits** | Standard Offset Pagination | Default `20` records per page (`per_page=20`), Hard limit cap configurable via `MAX_PAGINATION_LIMIT` env (default: `100` records per request to prevent server/client memory spikes) |

---

### 1.2 Standard Success & Error Envelopes

#### Success Envelopes

```json
// Single Resource Mutation / Query Response (200 OK / 201 Created)
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000010",
    "type": "order",
    "attributes": { ... }
  }
}

// Paginated Query Response (200 OK)
{
  "data": [ ... ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 145,
    "total_pages": 8
  }
}
```

#### RFC 7807 Standard Problem Details Error Envelope

```json
{
  "type": "https://sewerp.app/errors/validation_failed",
  "title": "Validation Failed",
  "status": 422,
  "detail": "The payload contains 2 domain constraint violations.",
  "invalid_params": [
    {
      "name": "schedule.deadline",
      "reason": "Deadline must be at least 3 business days in the future."
    },
    {
      "name": "items[0].sizing.breakdown",
      "reason": "Size breakdown sum must equal total_quantity (expected 60, got 55)."
    }
  ]
}
```

---

## 2. Context-Bounded Endpoint Catalog

```mermaid
graph LR
    Client["Client / Web / Mobile PWA"]
    Client -->|/api/v1/iam| IAM["IAM Context"]
    Client -->|/api/v1/crm| CRM["CRM Context"]
    Client -->|/api/v1/ordering| ORD["Ordering Context"]
    Client -->|/api/v1/production| PRD["Production Context"]
    Client -->|/api/v1/qc| QC["QC Context"]
    Client -->|/api/v1/billing| BIL["Billing Context"]
    Client -->|/api/v1/fulfillment| FLF["Fulfillment Context"]
    Client -->|/api/v1/supporting| SUP["Supporting Context"]
```

| Context | Method | Path | Auth Role | Description |
|:---|:---:|:---|:---|:---|
| **`iam`** | POST | `/api/v1/iam/login` | Public | Authenticate user credentials & issue token pair |
| **`iam`** | POST | `/api/v1/iam/refresh` | Public | Rotate refresh token & issue new access token |
| **`iam`** | POST | `/api/v1/iam/logout` | All | Invalidate active session |
| **`iam`** | GET | `/api/v1/iam/me` | All | Get authenticated user profile & permissions |
| **`iam`** | PUT | `/api/v1/iam/me/password` | All | Change own password |
| **`iam`** | GET | `/api/v1/iam/users` | OWNER | List workshop system users (paginated) |
| **`iam`** | POST | `/api/v1/iam/users` | OWNER | Create new system user with roles |
| **`iam`** | PUT | `/api/v1/iam/users/{id}` | OWNER | Update user profile & role assignment |
| **`iam`** | PUT | `/api/v1/iam/users/{id}/status` | OWNER | Activate or deactivate user |
| **`crm`** | GET | `/api/v1/crm/customers` | OWNER, ADMIN | List customers (paginated with search) |
| **`crm`** | POST | `/api/v1/crm/customers` | OWNER, ADMIN | Create customer with nested contacts & encrypted PII |
| **`crm`** | GET | `/api/v1/crm/customers/{id}` | OWNER, ADMIN | Get customer detail with decrypted PII & contacts |
| **`crm`** | PUT | `/api/v1/crm/customers/{id}` | OWNER, ADMIN | Update customer details & primary contacts |
| **`crm`** | POST | `/api/v1/crm/customers/{id}/contacts` | OWNER, ADMIN | Add customer contact person |
| **`crm`** | PUT | `/api/v1/crm/customers/{id}/contacts/{contact_id}` | OWNER, ADMIN | Update specific customer contact person |
| **`crm`** | POST | `/api/v1/crm/customers/merge` | OWNER | Merge duplicate customer records |
| **`ordering`** | GET | `/api/v1/ordering/orders` | OWNER, ADMIN | List orders with filters & pagination |
| **`ordering`** | POST | `/api/v1/ordering/orders` | OWNER, ADMIN | Create order with items & size breakdowns *(Requires `Idempotency-Key`)* |
| **`ordering`** | GET | `/api/v1/ordering/orders/{id}` | All (Filtered) | Get order detail + items (Zero cross-context nesting) |
| **`ordering`** | PUT | `/api/v1/ordering/orders/{id}` | OWNER, ADMIN | Update draft order or amend order pre-production |
| **`ordering`** | PUT | `/api/v1/ordering/orders/{id}/confirm` | OWNER, ADMIN | Confirm draft order (`draft` → `confirmed`) |
| **`ordering`** | POST | `/api/v1/ordering/orders/{id}/cancel` | OWNER, ADMIN | Cancel order with structured audit reason |
| **`ordering`** | POST | `/api/v1/ordering/orders/{id}/override-gate` | OWNER | Emergency gate override (DP or shipment release) with audit reason |
| **`ordering`** | GET | `/api/v1/ordering/orders/{id}/print/spk` | All (Filtered) | Render printable HTML SPK bundle sheet (`@media print`) |
| **`ordering`** | POST | `/api/v1/ordering/orders/{id}/items/{item_id}/designs` | OWNER, ADMIN | Upload item design revision & WhatsApp ACC proof |
| **`ordering`** | PUT | `/api/v1/ordering/designs/{id}/review` | OWNER, ADMIN | Approve or reject design proof |
| **`production`**| GET | `/api/v1/production/jobs` | OWNER, ADMIN | List production SPK jobs (paginated) |
| **`production`**| GET | `/api/v1/production/my-queue` | PROD_STAFF | List assigned jobs for logged-in operator |
| **`production`**| POST| `/api/v1/production/jobs/{id}/assign` | OWNER, ADMIN | Assign job to operator for specific stage |
| **`production`**| PUT | `/api/v1/production/jobs/{id}/advance` | PROD_STAFF | Advance job stage with quantity, loss & rework metrics |
| **`production`**| POST| `/api/v1/production/jobs/{id}/issue` | PROD_STAFF | Report production blocker issue |
| **`production`**| PUT | `/api/v1/production/jobs/{id}/resolve-issue` | OWNER, ADMIN, PROD_STAFF | Resolve blocker and return job to active |
| **`qc`** | GET | `/api/v1/qc/queue` | QC_STAFF, ADMIN | List jobs pending QC inspection |
| **`qc`** | POST | `/api/v1/qc/checks` | QC_STAFF | Record inspection result with defect classifications |
| **`qc`** | GET | `/api/v1/qc/checks/{id}` | QC_STAFF, ADMIN | Get inspection details & defect classifications |
| **`billing`** | GET | `/api/v1/billing/payments` | OWNER, ADMIN | List payment records |
| **`billing`** | POST | `/api/v1/billing/payments` | OWNER, ADMIN | Record customer payment (DP / Pelunasan) *(Requires `Idempotency-Key`)* |
| **`billing`** | POST | `/api/v1/billing/payments/{id}/verify` | OWNER, ADMIN | Verify recorded payment transaction (Triggers production if DP met) |
| **`billing`** | POST | `/api/v1/billing/payments/{id}/void` | OWNER | Void incorrect payment with audit reason |
| **`billing`** | POST | `/api/v1/billing/refunds` | OWNER | Issue refund for voided/cancelled transactions *(Requires `Idempotency-Key`)* |
| **`billing`** | GET | `/api/v1/billing/orders/{id}/print/invoice` | OWNER, ADMIN | Render printable HTML Invoice / Kwitansi (`@media print`) |
| **`fulfillment`**| GET | `/api/v1/fulfillment/shipments` | OWNER, ADMIN | List shipments |
| **`fulfillment`**| POST| `/api/v1/fulfillment/shipments` | OWNER, ADMIN | Create & dispatch shipment consignment |
| **`fulfillment`**| PUT | `/api/v1/fulfillment/shipments/{id}/status` | OWNER, ADMIN | Update shipment status (`packed`→`shipped`→`delivered`) |
| **`fulfillment`**| GET | `/api/v1/fulfillment/shipments/{id}/print/delivery-note` | OWNER, ADMIN | Render printable HTML Surat Jalan Delivery Note (`@media print`) |
| **`supporting`** | POST| `/api/v1/supporting/uploads` | All Authenticated | Upload binary design file, payment proof, or QC defect photo (multipart/form-data, max 10MB) |
| **`supporting`** | GET | `/api/v1/supporting/notifications` | All | Fetch notifications (paginated) |
| **`supporting`** | PUT | `/api/v1/supporting/notifications/{id}/read` | All | Mark single notification as read |
| **`supporting`** | PUT | `/api/v1/supporting/notifications/read-all` | All | Mark all user notifications as read |
| **`supporting`** | GET | `/api/v1/supporting/audit-logs` | OWNER | Query system audit trail |

---

## 3. Detailed Hierarchical Create & Update REST API Contracts

This section defines the hierarchical ("berjenjang") payload structures for all Create (`POST`) and Update (`PUT` / `PATCH`) operations across each bounded context.

---

### 3.1 IAM Context (`/api/v1/iam`)

#### 3.1.1 Authenticate User Session (`POST /api/v1/iam/login`)
- **Role**: Public
- **Description**: Authenticate credentials and establish session.

**Request Payload:**
```json
{
  "credentials": {
    "identifier": "owner@sewerp.app",
    "password": "SecurePassword123!"
  },
  "client_info": {
    "user_agent": "Mozilla/5.0 (X11; Linux x86_64)"
  }
}
```
*(Note: Client IP is extracted exclusively from TCP socket / trusted reverse-proxy headers via Axum `ConnectInfo` to eliminate IP spoofing risks).*

**Response Payload (200 OK):**
```json
{
  "data": {
    "tokens": {
      "access_token": "eyJhbGciOiJIUzI1NiIsIn...",
      "refresh_token": "e0a1b2c3d4e5f6...",
      "token_type": "Bearer",
      "expires_in_seconds": 900
    },
    "user": {
      "id": "01930000-0000-7000-8000-000000000001",
      "username": "owner_jaya",
      "full_name": "Pak Jaya Konveksi",
      "email": "owner@sewerp.app",
      "roles": ["owner"]
    }
  }
}
```

---

#### 3.1.2 Rotate Refresh Token (`POST /api/v1/iam/refresh`)
- **Role**: Public

**Request Payload:**
```json
{
  "session": {
    "refresh_token": "e0a1b2c3d4e5f6..."
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "tokens": {
      "access_token": "eyJhbGciOiJIUzI1NiIsIn...",
      "refresh_token": "f7b8c9d0e1f2a3...",
      "token_type": "Bearer",
      "expires_in_seconds": 900
    }
  }
}
```

---

#### 3.1.3 Create User (`POST /api/v1/iam/users`)
- **Role**: `OWNER`
- **Description**: Creates staff or admin user with assigned roles.

**Request Payload:**
```json
{
  "account": {
    "username": "budi_operator",
    "password": "InitialStaffPassword123!",
    "role_ids": ["production_staff"]
  },
  "profile": {
    "full_name": "Budi Santoso",
    "email": "budi.santoso@sewerp.app",
    "phone": "081298765432"
  }
}
```

**Response Payload (201 Created):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000005",
    "account": {
      "username": "budi_operator",
      "is_active": true,
      "roles": ["production_staff"]
    },
    "profile": {
      "full_name": "Budi Santoso",
      "email": "budi.santoso@sewerp.app",
      "phone": "081298765432"
    },
    "audit": {
      "created_at": "2026-11-20T10:00:00Z"
    }
  }
}
```

---

#### 3.1.4 Update User (`PUT /api/v1/iam/users/{id}`)
- **Role**: `OWNER`

**Request Payload:**
```json
{
  "account": {
    "role_ids": ["production_staff", "qc_staff"]
  },
  "profile": {
    "full_name": "Budi Santoso, S.T.",
    "email": "budi.santoso.new@sewerp.app",
    "phone": "081298765439"
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000005",
    "account": {
      "username": "budi_operator",
      "is_active": true,
      "roles": ["production_staff", "qc_staff"]
    },
    "profile": {
      "full_name": "Budi Santoso, S.T.",
      "email": "budi.santoso.new@sewerp.app",
      "phone": "081298765439"
    },
    "audit": {
      "updated_at": "2026-11-20T10:30:00Z"
    }
  }
}
```

---

#### 3.1.5 Update User Status (`PUT /api/v1/iam/users/{id}/status`)
- **Role**: `OWNER`

**Request Payload:**
```json
{
  "status": {
    "is_active": false,
    "reason": "Karyawan telah resign per 20 November 2026"
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000005",
    "is_active": false,
    "updated_at": "2026-11-20T10:35:00Z"
  }
}
```

---

#### 3.1.6 Update Own Password (`PUT /api/v1/iam/me/password`)
- **Role**: All authenticated

**Request Payload:**
```json
{
  "security": {
    "current_password": "OldPassword123!",
    "new_password": "NewSecurePassword456!",
    "confirm_new_password": "NewSecurePassword456!"
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "message": "Password successfully updated. Other active sessions invalidated."
  }
}
```

---

#### 3.1.7 Invalidate Session / Logout (`POST /api/v1/iam/logout`)
- **Role**: All authenticated
- **Description**: Revokes active session and invalidates the supplied refresh token.

**Request Payload:**
```json
{
  "session": {
    "refresh_token": "e0a1b2c3d4e5f6..."
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "message": "Session successfully invalidated."
  }
}
```

---

#### 3.1.8 Get Current User Profile (`GET /api/v1/iam/me`)
- **Role**: All authenticated
- **Description**: Returns authenticated user profile, roles, and evaluated permissions.

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000001",
    "account": {
      "username": "owner_jaya",
      "is_active": true,
      "roles": ["owner"]
    },
    "profile": {
      "full_name": "Pak Jaya Konveksi",
      "email": "owner@sewerp.app",
      "phone": "081298765432"
    },
    "permissions": [
      "orders:create",
      "orders:amend",
      "orders:cancel",
      "gates:override",
      "billing:verify",
      "billing:void",
      "billing:refund",
      "users:manage"
    ]
  }
}
```

---

#### 3.1.9 List System Users (`GET /api/v1/iam/users`)
- **Role**: `OWNER`
- **Query Parameters**: `page` (default: 1), `per_page` (default: 20, max: 100), `role` (optional), `q` (search name/username).

**Response Payload (200 OK):**
```json
{
  "data": [
    {
      "id": "01930000-0000-7000-8000-000000000001",
      "username": "owner_jaya",
      "full_name": "Pak Jaya Konveksi",
      "email": "owner@sewerp.app",
      "roles": ["owner"],
      "is_active": true,
      "created_at": "2026-11-20T08:00:00Z"
    },
    {
      "id": "01930000-0000-7000-8000-000000000005",
      "username": "budi_operator",
      "full_name": "Budi Santoso",
      "email": "budi.santoso@sewerp.app",
      "roles": ["production_staff"],
      "is_active": true,
      "created_at": "2026-11-20T10:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 2,
    "total_pages": 1
  }
}
```

---

### 3.2 CRM Context (`/api/v1/crm`)

#### 3.2.1 Create Customer (`POST /api/v1/crm/customers`)
- **Role**: `OWNER`, `ADMIN`
- **Description**: Atomic creation of customer profile with encrypted PII and contact list.

**Request Payload:**
```json
{
  "customer": {
    "name": "CV Maju Garment Sukses",
    "status": "active",
    "notes": "Pelanggan corporate seragam kantor & BUMN"
  },
  "contact_info": {
    "phone": "081234567890",
    "email": "procurement@majugarment.com",
    "address": "Jl. Soekarno Hatta No. 120, Bandung, Jawa Barat"
  },
  "contacts": [
    {
      "contact_name": "Budi Hartono",
      "position": "Procurement Manager",
      "phone": "081234567891",
      "is_primary": true
    },
    {
      "contact_name": "Siti Nurhaliza",
      "position": "Finance & Invoicing",
      "phone": "081234567892",
      "is_primary": false
    }
  ]
}
```

**Response Payload (201 Created):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000010",
    "customer": {
      "name": "CV Maju Garment Sukses",
      "status": "active",
      "notes": "Pelanggan corporate seragam kantor & BUMN"
    },
    "contact_info": {
      "phone": "081234567890",
      "email": "procurement@majugarment.com",
      "address": "Jl. Soekarno Hatta No. 120, Bandung, Jawa Barat"
    },
    "contacts": [
      {
        "id": "01930000-0000-7000-8000-000000000011",
        "contact_name": "Budi Hartono",
        "position": "Procurement Manager",
        "phone": "081234567891",
        "is_primary": true
      },
      {
        "id": "01930000-0000-7000-8000-000000000012",
        "contact_name": "Siti Nurhaliza",
        "position": "Finance & Invoicing",
        "phone": "081234567892",
        "is_primary": false
      }
    ],
    "audit": {
      "created_at": "2026-11-20T10:40:00Z"
    }
  }
}
```

---

#### 3.2.2 Update Customer Details (`PUT /api/v1/crm/customers/{id}`)
- **Role**: `OWNER`, `ADMIN`

**Request Payload:**
```json
{
  "customer": {
    "name": "CV Maju Garment Sukses Perkasa",
    "status": "active",
    "notes": "Pelanggan corporate tier 1 - prioritas produksi"
  },
  "contact_info": {
    "phone": "081234567899",
    "email": "procurement.utama@majugarment.com",
    "address": "Kawasan Industri Batununggal No. 45, Bandung"
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000010",
    "customer": {
      "name": "CV Maju Garment Sukses Perkasa",
      "status": "active",
      "notes": "Pelanggan corporate tier 1 - prioritas produksi"
    },
    "contact_info": {
      "phone": "081234567899",
      "email": "procurement.utama@majugarment.com",
      "address": "Kawasan Industri Batununggal No. 45, Bandung"
    },
    "audit": {
      "updated_at": "2026-11-20T10:45:00Z"
    }
  }
}
```

---

#### 3.2.3 Add Customer Contact (`POST /api/v1/crm/customers/{id}/contacts`)
- **Role**: `OWNER`, `ADMIN`

**Request Payload:**
```json
{
  "contact": {
    "contact_name": "Dedi Mulyadi",
    "position": "QC Representative",
    "phone": "081387654321",
    "is_primary": false
  }
}
```

**Response Payload (201 Created):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000013",
    "customer_id": "01930000-0000-7000-8000-000000000010",
    "contact": {
      "contact_name": "Dedi Mulyadi",
      "position": "QC Representative",
      "phone": "081387654321",
      "is_primary": false
    },
    "created_at": "2026-11-20T10:50:00Z"
  }
}
```

---

#### 3.2.4 Update Customer Contact (`PUT /api/v1/crm/customers/{id}/contacts/{contact_id}`)
- **Role**: `OWNER`, `ADMIN`

**Request Payload:**
```json
{
  "contact": {
    "contact_name": "Dedi Mulyadi, S.Kom",
    "position": "Head of Quality & Sampling",
    "phone": "081387654329",
    "is_primary": true
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000013",
    "customer_id": "01930000-0000-7000-8000-000000000010",
    "contact": {
      "contact_name": "Dedi Mulyadi, S.Kom",
      "position": "Head of Quality & Sampling",
      "phone": "081387654329",
      "is_primary": true
    }
  }
}
```

---

#### 3.2.5 Merge Duplicate Customers (`POST /api/v1/crm/customers/merge`)
- **Role**: `OWNER`

**Request Payload:**
```json
{
  "merge": {
    "source_customer_id": "01930000-0000-7000-8000-000000000099",
    "target_customer_id": "01930000-0000-7000-8000-000000000010",
    "reason": "Duplikasi input kontak sales dengan nama CV serupa"
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "merged_source_id": "01930000-0000-7000-8000-000000000099",
    "surviving_target_id": "01930000-0000-7000-8000-000000000010",
    "status": "merged",
    "merged_at": "2026-11-20T10:55:00Z"
  }
}
```

---

#### 3.2.6 List Customers (`GET /api/v1/crm/customers`)
- **Role**: `OWNER`, `ADMIN`
- **Query Parameters**: `page` (default: 1), `per_page` (default: 20, max: 100), `q` (search customer name), `status` (`active` | `blacklisted`).
- **Performance Note**: To eliminate AES-256-GCM batch CPU bottlenecks, the collection view only decrypts customer name snapshot and masked contact phone. Full PII is loaded on detail endpoint.

**Response Payload (200 OK):**
```json
{
  "data": [
    {
      "id": "01930000-0000-7000-8000-000000000010",
      "name": "CV Maju Garment Sukses Perkasa",
      "status": "active",
      "masked_phone": "0812****7890",
      "contacts_count": 2,
      "total_orders": 5,
      "created_at": "2026-11-20T10:40:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 1,
    "total_pages": 1
  }
}
```

---

#### 3.2.7 Get Customer Detail (`GET /api/v1/crm/customers/{id}`)
- **Role**: `OWNER`, `ADMIN`
- **Description**: Returns complete customer profile with decrypted PII and full contact list.

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000010",
    "customer": {
      "name": "CV Maju Garment Sukses Perkasa",
      "status": "active",
      "notes": "Pelanggan corporate tier 1 - prioritas produksi"
    },
    "contact_info": {
      "phone": "081234567890",
      "email": "procurement@majugarment.com",
      "address": "Jl. Soekarno Hatta No. 120, Bandung, Jawa Barat"
    },
    "contacts": [
      {
        "id": "01930000-0000-7000-8000-000000000011",
        "contact_name": "Budi Hartono",
        "position": "Procurement Manager",
        "phone": "081234567891",
        "is_primary": true
      }
    ],
    "metrics": {
      "lifetime_value": 25750000,
      "active_orders_count": 1,
      "is_repeat_customer": true
    },
    "audit": {
      "created_at": "2026-11-20T10:40:00Z",
      "updated_at": "2026-11-20T10:45:00Z"
    }
  }
}
```

---

### 3.3 Ordering Context (`/api/v1/ordering`)

#### 3.3.1 Create Order (`POST /api/v1/ordering/orders`)
- **Role**: `OWNER`, `ADMIN`
- **Header**: `Idempotency-Key: <UUIDv7>` (Mandatory, prevents duplicate order placement on network drop)
- **Description**: Atomic order creation with items, size quantities, financial parameters, and production constraints.

**Request Payload:**
```json
{
  "customer": {
    "id": "01930000-0000-7000-8000-000000000010"
  },
  "schedule": {
    "deadline": "2026-12-05",
    "priority": "normal"
  },
  "financials": {
    "shipping_fee": 50000,
    "discount_amount": 0
  },
  "specifications": {
    "notes": "Pesanan polo shirt gathering kantor. Kain combed pique 24s gramasi tebal."
  },
  "items": [
    {
      "product_type": "Kaos Polo Bordir Dada & Punggung",
      "fabric_type": "Lacoste CVC 24s",
      "fabric_color": "Navy Blue",
      "embellishment_type": "bordir_komputer",
      "pricing": {
        "unit_price": 85000
      },
      "sizing": {
        "breakdown": {
          "S": 10,
          "M": 25,
          "L": 20,
          "XL": 5
        },
        "total_quantity": 60
      },
      "specifications": {
        "notes": "Warna navy blue #001f3f, kancing putih mutiara 3 buah"
      }
    }
  ]
}
```

**Response Payload (201 Created):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000020",
    "order_number": "1ZTI8TUUYR",
    "customer": {
      "id": "01930000-0000-7000-8000-000000000010",
      "name_snapshot": "CV Maju Garment Sukses Perkasa"
    },
    "status": {
      "order_status": "draft",
      "payment_status": "unpaid",
      "priority": "normal",
      "on_hold": false,
      "hold_reason": null
    },
    "schedule": {
      "deadline": "2026-12-05"
    },
    "financials": {
      "items_subtotal": 5100000,
      "shipping_fee": 50000,
      "discount_amount": 0,
      "total_amount": 5150000,
      "dp_target_amount": 2575000,
      "paid_amount": 0
    },
    "specifications": {
      "notes": "Pesanan polo shirt gathering kantor. Kain combed pique 24s gramasi tebal."
    },
    "items": [
      {
        "id": "01930000-0000-7000-8000-000000000025",
        "product_type": "Kaos Polo Bordir Dada & Punggung",
        "fabric_type": "Lacoste CVC 24s",
        "fabric_color": "Navy Blue",
        "embellishment_type": "bordir_komputer",
        "pricing": {
          "unit_price": 85000,
          "subtotal": 5100000
        },
        "sizing": {
          "breakdown": {
            "S": 10,
            "M": 25,
            "L": 20,
            "XL": 5
          },
          "total_quantity": 60
        },
        "specifications": {
          "notes": "Warna navy blue #001f3f, kancing putih mutiara 3 buah"
        }
      }
    ],
    "audit": {
      "created_at": "2026-11-20T11:00:00Z"
    }
  }
}
```

---

#### 3.3.2 Update Order Pre-Production (`PUT /api/v1/ordering/orders/{id}`)
- **Role**: `OWNER`, `ADMIN`
- **Description**: Modifies order details. If the order is already `confirmed`, an amendment audit record (`ord_order_amendments`) is automatically captured.

**Request Payload:**
```json
{
  "schedule": {
    "deadline": "2026-12-08",
    "priority": "high"
  },
  "financials": {
    "shipping_fee": 75000,
    "discount_amount": 50000
  },
  "specifications": {
    "notes": "Revisi deadline dimajukan karena acara dimajukan."
  },
  "amendment": {
    "reason": "Permintaan customer menambah ukuran dan memajukan deadline pengiriman"
  },
  "items": [
    {
      "id": "01930000-0000-7000-8000-000000000025",
      "product_type": "Kaos Polo Bordir Dada & Punggung",
      "pricing": {
        "unit_price": 85000
      },
      "sizing": {
        "breakdown": {
          "S": 10,
          "M": 25,
          "L": 25,
          "XL": 10
        },
        "total_quantity": 70
      },
      "specifications": {
        "notes": "Tambahan 5 pcs L dan 5 pcs XL"
      }
    }
  ]
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000020",
    "order_number": "1ZTI8TUUYR",
    "status": {
      "order_status": "draft",
      "payment_status": "unpaid",
      "priority": "high"
    },
    "financials": {
      "items_subtotal": 5950000,
      "shipping_fee": 75000,
      "discount_amount": 50000,
      "total_amount": 5975000,
      "dp_target_amount": 2987500,
      "paid_amount": 0
    },
    "audit": {
      "updated_at": "2026-11-20T11:15:00Z"
    }
  }
}
```

---

#### 3.3.3 Confirm Order (`PUT /api/v1/ordering/orders/{id}/confirm`)
- **Role**: `OWNER`, `ADMIN`
- **Description**: Transitions order from `draft` to `confirmed`. Computes final DP target and broadcasts `ord.order_confirmed` event.

**Request Payload:**
```json
{
  "confirmation": {
    "notes": "Customer telah menyetujui spesifikasi order dan rincian ukuran."
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000020",
    "order_number": "1ZTI8TUUYR",
    "status": {
      "order_status": "confirmed",
      "payment_status": "unpaid"
    },
    "financials": {
      "total_amount": 5975000,
      "dp_target_amount": 2987500
    },
    "audit": {
      "confirmed_at": "2026-11-20T11:20:00Z"
    }
  }
}
```

---

#### 3.3.4 Cancel Order (`POST /api/v1/ordering/orders/{id}/cancel`)
- **Role**: `OWNER`, `ADMIN`
- **Description**: Cancels order with structured reason before or during production.

**Request Payload:**
```json
{
  "cancellation": {
    "reason": "Customer membatalkan event gathering kantor secara sepihak",
    "refund_required": false
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000020",
    "order_number": "1ZTI8TUUYR",
    "status": {
      "order_status": "cancelled"
    },
    "cancellation": {
      "reason": "Customer membatalkan event gathering kantor secara sepihak",
      "cancelled_at": "2026-11-20T11:25:00Z"
    }
  }
}
```

---

#### 3.3.5 Upload Item Design File (`POST /api/v1/ordering/orders/{id}/items/{item_id}/designs`)
- **Role**: `OWNER`, `ADMIN`
- **Content-Type**: `application/json`
- **Workflow**: Binary design assets and WhatsApp ACC proof images are first uploaded via `POST /api/v1/supporting/uploads`, which returns authenticated storage keys (`file_path` and `proof_file_path`). Those paths are then associated with the order item here.

**Request Payload (JSON with storage paths):**
```json
{
  "design": {
    "file_name": "polo_front_back_v2.ai",
    "file_path": "uploads/designs/2026/11/polo_front_back_v2.ai",
    "proof_file_path": "uploads/proofs/2026/11/wa_acc_polo_v2.jpg",
    "version_notes": "Revisi ukuran logo dada kiri menjadi 7 cm"
  }
}
```

**Response Payload (201 Created):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000028",
    "order_id": "01930000-0000-7000-8000-000000000020",
    "order_item_id": "01930000-0000-7000-8000-000000000025",
    "design": {
      "version": 2,
      "status": "draft",
      "file_name": "polo_front_back_v2.ai",
      "file_path": "uploads/designs/2026/11/polo_front_back_v2.ai",
      "proof_file_path": "uploads/proofs/2026/11/wa_acc_polo_v2.jpg"
    },
    "audit": {
      "uploaded_at": "2026-11-20T11:30:00Z"
    }
  }
}
```

---

#### 3.3.6 Review Design File (`PUT /api/v1/ordering/designs/{id}/review`)
- **Role**: `OWNER`, `ADMIN`

**Request Payload:**
```json
{
  "review": {
    "status": "approved",
    "review_notes": "Sesuai screenshot WhatsApp ACC dari Pak Budi per 20 Nov 2026"
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000028",
    "status": "approved",
    "review": {
      "reviewed_by": "01930000-0000-7000-8000-000000000001",
      "review_notes": "Sesuai screenshot WhatsApp ACC dari Pak Budi per 20 Nov 2026",
      "reviewed_at": "2026-11-20T11:35:00Z"
    }
  }
}
```

---

#### 3.3.7 Emergency Gate Override (`POST /api/v1/ordering/orders/{id}/override-gate`)
- **Role**: `OWNER`
- **Description**: Authorizes emergency business bypass on strict system release gates (e.g. releasing order to production before 50% DP for strategic BUMN accounts, or releasing shipment before final settlement under credit terms).
- **Audit Rule**: Generates immutable high-severity entry in `sup_audit_logs`.

**Request Payload:**
```json
{
  "override": {
    "gate_type": "down_payment",
    "reason": "PO Resmi PT Telkom Indonesia No. 4500012938 terlampir; pembayaran term of payment 30 hari kalender",
    "client_authorized_by": "Ibu Ratna Dewi (VP Procurement)"
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000020",
    "order_number": "1ZTI8TUUYR",
    "override_status": {
      "gate_type": "down_payment",
      "is_overridden": true,
      "authorized_by": "01930000-0000-7000-8000-000000000001",
      "authorized_at": "2026-11-20T11:38:00Z"
    },
    "status": {
      "order_status": "in_production"
    }
  }
}
```

---

#### 3.3.8 List Orders (`GET /api/v1/ordering/orders`)
- **Role**: `OWNER`, `ADMIN`
- **Query Parameters**: `page` (default: 1), `per_page` (default: 20, max: 100), `status` (`draft` | `confirmed` | `in_production` | `ready_to_ship` | `shipped` | `delivered` | `cancelled`), `q` (order number or customer name), `priority` (`normal` | `high`), `sort` (`deadline` | `created_at`), `order` (`asc` | `desc`).

**Response Payload (200 OK):**
```json
{
  "data": [
    {
      "id": "01930000-0000-7000-8000-000000000020",
      "order_number": "1ZTI8TUUYR",
      "customer": {
        "id": "01930000-0000-7000-8000-000000000010",
        "name_snapshot": "CV Maju Garment Sukses Perkasa"
      },
      "status": {
        "order_status": "in_production",
        "payment_status": "partial",
        "priority": "high",
        "on_hold": false
      },
      "schedule": {
        "deadline": "2026-12-08"
      },
      "financials": {
        "total_amount": 5975000,
        "paid_amount": 2987500
      },
      "items_count": 1,
      "created_at": "2026-11-20T11:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 1,
    "total_pages": 1
  }
}
```

---

### 3.4 Production Context (`/api/v1/production`)

#### 3.4.1 Assign Production Job (`POST /api/v1/production/jobs/{id}/assign`)
- **Role**: `OWNER`, `ADMIN`

**Request Payload:**
```json
{
  "assignment": {
    "operator_user_id": "01930000-0000-7000-8000-000000000005",
    "stage": "cutting"
  }
}
```

**Response Payload (201 Created):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000035",
    "production_id": "01930000-0000-7000-8000-000000000030",
    "assignment": {
      "operator_user_id": "01930000-0000-7000-8000-000000000005",
      "stage": "cutting"
    },
    "assigned_at": "2026-11-20T11:40:00Z"
  }
}
```

---

#### 3.4.2 Advance Stage Batch (`PUT /api/v1/production/jobs/{id}/advance`)
- **Role**: `PROD_STAFF`, `OWNER`, `ADMIN`
- **Description**: Records batch output quantity, defect losses, rework flags, and advances stage (`cutting`→`embellishment`→`sewing`→`finishing`).
- **Authorization Guard (ABAC)**: If called by `PROD_STAFF`, the authenticated user must match `assigned_operator_id` on the job (or return `403 Forbidden`).
- **Anti-Overclaim Guard**: Backend validates `quantity_done + loss_quantity <= previous_stage_quantity`. Exceeding previous stage output is strictly rejected with RFC 7807 problem details `overclaim_rejected` (HTTP 422).
- **Blocker Guard**: Advances are rejected with `409 state_conflict` if `stage_status == 'blocked'`.

**Request Payload:**
```json
{
  "stage": {
    "from": "cutting",
    "to": "sewing"
  },
  "metrics": {
    "quantity_done": 70,
    "loss_quantity": 2,
    "is_rework": false
  },
  "audit": {
    "notes": "Potongan rapi, toleransi 2 panel cacat serat rajut"
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000030",
    "spk_number": "1ZTI8TVG16",
    "progress": {
      "current_stage": "sewing",
      "stage_status": "in_progress",
      "target_quantity": 70,
      "completed_quantity": 0
    },
    "last_log": {
      "logged_stage": "cutting",
      "quantity_done": 70,
      "loss_quantity": 2,
      "is_rework": false,
      "logged_at": "2026-11-20T11:45:00Z"
    }
  }
}
```

---

#### 3.4.3 Report Blocker Issue (`POST /api/v1/production/jobs/{id}/issue`)
- **Role**: `PROD_STAFF`

**Request Payload:**
```json
{
  "blocker": {
    "stage": "sewing",
    "issue_notes": "Benang navy no. 40 habis di gudang, menunggu pengiriman supplier"
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000030",
    "spk_number": "1ZTI8TVG16",
    "status": "blocked",
    "stage_status": "blocked",
    "issue_notes": "Benang navy no. 40 habis di gudang, menunggu pengiriman supplier",
    "blocked_at": "2026-11-20T11:50:00Z"
  }
}
```

---

#### 3.4.4 Resolve Blocker Issue (`PUT /api/v1/production/jobs/{id}/resolve-issue`)
- **Role**: `OWNER`, `ADMIN`, `PROD_STAFF`

**Request Payload:**
```json
{
  "resolution": {
    "resolution_notes": "Benang telah tiba dari supplier dan diverifikasi siap pakai."
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000030",
    "spk_number": "1ZTI8TVG16",
    "status": "in_progress",
    "stage_status": "in_progress",
    "issue_notes": null,
    "resolved_at": "2026-11-20T12:00:00Z"
  }
}
```

---

#### 3.4.5 List Production Jobs (`GET /api/v1/production/jobs`)
- **Role**: `OWNER`, `ADMIN`
- **Query Parameters**: `page` (default: 1), `per_page` (default: 20, max: 100), `status` (`in_progress` | `blocked` | `completed`), `stage` (`cutting` | `embellishment` | `sewing` | `finishing`), `operator_id` (optional).

**Response Payload (200 OK):**
```json
{
  "data": [
    {
      "id": "01930000-0000-7000-8000-000000000030",
      "spk_number": "1ZTI8TVG16",
      "order_id": "01930000-0000-7000-8000-000000000020",
      "order_number": "1ZTI8TUUYR",
      "product_type": "Kaos Polo Bordir Dada & Punggung",
      "target_quantity": 70,
      "current_stage": "sewing",
      "stage_status": "in_progress",
      "assigned_operator": {
        "id": "01930000-0000-7000-8000-000000000005",
        "name": "Budi Santoso"
      },
      "created_at": "2026-11-20T11:40:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 1,
    "total_pages": 1
  }
}
```

---

#### 3.4.6 List Assigned Queue for Operator (`GET /api/v1/production/my-queue`)
- **Role**: `PROD_STAFF`
- **Description**: Returns active jobs assigned directly to the authenticated operator for mobile floor display.

**Response Payload (200 OK):**
```json
{
  "data": [
    {
      "id": "01930000-0000-7000-8000-000000000030",
      "spk_number": "1ZTI8TVG16",
      "product_type": "Kaos Polo Bordir Dada & Punggung",
      "target_quantity": 70,
      "current_stage": "sewing",
      "stage_status": "in_progress",
      "notes": "Pesanan gathering kantor BUMN; pastikan kancing 3 mutiara"
    }
  ]
}
```

---

### 3.5 QC Context (`/api/v1/qc`)

#### 3.5.1 Record Inspection Result (`POST /api/v1/qc/checks`)
- **Role**: `QC_STAFF`
- **Description**: Records garment inspection metrics, defect classifications, and routes either to rework stage or marks ready for shipment.

**Request Payload:**
```json
{
  "target": {
    "production_id": "01930000-0000-7000-8000-000000000030"
  },
  "metrics": {
    "quantity_checked": 70,
    "quantity_passed": 68,
    "quantity_failed": 2
  },
  "disposition": {
    "status": "rework",
    "rework_target_stage": "sewing",
    "defect_notes": "2 pcs jahitan ketiak lepas, perlu obras ulang"
  },
  "defects": [
    {
      "category": "stitching",
      "type": "Jahitan obras ketiak lepas",
      "severity": "medium",
      "quantity": 2
    }
  ],
  "evidence": {
    "photos": [
      "uploads/qc/2026/11/defect_ketiak_01.jpg",
      "uploads/qc/2026/11/defect_ketiak_02.jpg"
    ]
  }
}
```

**Response Payload (201 Created):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000040",
    "production_id": "01930000-0000-7000-8000-000000000030",
    "metrics": {
      "quantity_checked": 70,
      "quantity_passed": 68,
      "quantity_failed": 2
    },
    "disposition": {
      "status": "rework",
      "rework_target_stage": "sewing"
    },
    "defects_count": 1,
    "audit": {
      "checked_at": "2026-11-20T12:15:00Z"
    }
  }
}
```

---

#### 3.5.2 List Jobs Pending QC Inspection (`GET /api/v1/qc/queue`)
- **Role**: `QC_STAFF`, `ADMIN`
- **Description**: Returns finished production batches awaiting quality inspection.

**Response Payload (200 OK):**
```json
{
  "data": [
    {
      "production_id": "01930000-0000-7000-8000-000000000030",
      "spk_number": "1ZTI8TVG16",
      "order_number": "1ZTI8TUUYR",
      "product_type": "Kaos Polo Bordir Dada & Punggung",
      "ready_quantity": 70,
      "finished_at": "2026-11-20T12:05:00Z"
    }
  ]
}
```

---

#### 3.5.3 Get Inspection Details (`GET /api/v1/qc/checks/{id}`)
- **Role**: `QC_STAFF`, `ADMIN`
- **Description**: Returns detailed inspection report with defect classifications and photo evidence.

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000040",
    "production_id": "01930000-0000-7000-8000-000000000030",
    "metrics": {
      "quantity_checked": 70,
      "quantity_passed": 68,
      "quantity_failed": 2
    },
    "disposition": {
      "status": "rework",
      "rework_target_stage": "sewing",
      "defect_notes": "2 pcs jahitan ketiak lepas, perlu obras ulang"
    },
    "defects": [
      {
        "category": "stitching",
        "type": "Jahitan obras ketiak lepas",
        "severity": "medium",
        "quantity": 2
      }
    ],
    "evidence": {
      "photos": [
        "uploads/qc/2026/11/defect_ketiak_01.jpg"
      ]
    },
    "audit": {
      "inspector_id": "01930000-0000-7000-8000-000000000008",
      "checked_at": "2026-11-20T12:15:00Z"
    }
  }
}
```

---

### 3.6 Billing Context (`/api/v1/billing`)

#### 3.6.1 Record Payment (`POST /api/v1/billing/payments`)
- **Role**: `OWNER`, `ADMIN`
- **Header**: `Idempotency-Key: <UUIDv7>` (Mandatory, protects against duplicate debit on retry)
- **Description**: Records down payment (DP) or final settlement (Pelunasan) with transfer slip attachment.
- **State Semantics**: Recording a payment sets status to `recorded`. It **does NOT** release the order to production. Production release strictly requires verification via `POST /billing/payments/{id}/verify` (or an explicit Owner Gate Override).

**Request Payload:**
```json
{
  "allocation": {
    "order_id": "01930000-0000-7000-8000-000000000020"
  },
  "transaction": {
    "payment_type": "dp",
    "payment_method": "bank_transfer",
    "destination_bank": "BCA - 1234567890 a/n Budi Owner",
    "amount": 2987500
  },
  "verification": {
    "reference_number": "TRX-BCA-982173491",
    "proof_file_path": "uploads/payments/2026/11/slip_bca_2987500.jpg"
  },
  "metadata": {
    "payment_date": "2026-11-20T12:20:00Z",
    "notes": "DP 50% via transfer BCA an CV Maju Garment"
  }
}
```

**Response Payload (201 Created):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000050",
    "allocation": {
      "order_id": "01930000-0000-7000-8000-000000000020"
    },
    "transaction": {
      "payment_type": "dp",
      "payment_method": "bank_transfer",
      "destination_bank": "BCA - 1234567890 a/n Budi Owner",
      "amount": 2987500,
      "status": "recorded",
      "is_voided": false
    },
    "verification": {
      "reference_number": "TRX-BCA-982173491",
      "proof_file_path": "uploads/payments/2026/11/slip_bca_2987500.jpg",
      "verified_at": null
    },
    "audit": {
      "recorded_at": "2026-11-20T12:25:00Z"
    }
  }
}
```

---

#### 3.6.2 Verify Payment Transaction (`POST /api/v1/billing/payments/{id}/verify`)
- **Role**: `OWNER`, `ADMIN`
- **Description**: Verifies payment against bank statement. If verified DP meets $\ge 50\%$ and all designs are approved, broadcasts `bil.payment_verified` to advance the order to `in_production` and generate production SPK jobs.

**Request Payload:**
```json
{
  "verification": {
    "status": "verified",
    "notes": "Mutasi rekening koran BCA telah dicocokkan dan dana efektif masuk"
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000050",
    "status": "verified",
    "verified_by": "01930000-0000-7000-8000-000000000001",
    "verified_at": "2026-11-20T12:30:00Z"
  }
}
```

---

#### 3.6.3 Void Payment (`POST /api/v1/billing/payments/{id}/void`)
- **Role**: `OWNER`
- **Description**: Reverses an incorrect payment entry without database deletion, recording an immutable void record.

**Request Payload:**
```json
{
  "void": {
    "reason": "Salah input nominal mutasi, slip milik order customer lain",
    "corrected_amount": null
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "void_id": "01930000-0000-7000-8000-000000000055",
    "payment_id": "01930000-0000-7000-8000-000000000050",
    "status": "voided",
    "is_voided": true,
    "voided_at": "2026-11-20T12:35:00Z"
  }
}
```

---

#### 3.6.4 Issue Refund (`POST /api/v1/billing/refunds`)
- **Role**: `OWNER`
- **Header**: `Idempotency-Key: <UUIDv7>` (Mandatory)

**Request Payload:**
```json
{
  "refund": {
    "payment_id": "01930000-0000-7000-8000-000000000050",
    "amount": 500000,
    "reason": "Kelebihan transfer / pembatalan sebagian item pesanan"
  }
}
```

**Response Payload (201 Created):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000058",
    "payment_id": "01930000-0000-7000-8000-000000000050",
    "amount": 500000,
    "reason": "Kelebihan transfer / pembatalan sebagian item pesanan",
    "refunded_at": "2026-11-20T12:40:00Z"
  }
}
```

---

#### 3.6.5 List Payments (`GET /api/v1/billing/payments`)
- **Role**: `OWNER`, `ADMIN`
- **Query Parameters**: `page` (default: 1), `per_page` (default: 20, max: 100), `order_id` (optional), `payment_type` (`dp` | `pelunasan` | `additional`), `status` (`recorded` | `verified` | `voided`).

**Response Payload (200 OK):**
```json
{
  "data": [
    {
      "id": "01930000-0000-7000-8000-000000000050",
      "order_id": "01930000-0000-7000-8000-000000000020",
      "payment_type": "dp",
      "payment_method": "bank_transfer",
      "amount": 2987500,
      "status": "verified",
      "reference_number": "TRX-BCA-982173491",
      "payment_date": "2026-11-20T12:20:00Z",
      "verified_at": "2026-11-20T12:30:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 1,
    "total_pages": 1
  }
}
```

---

### 3.7 Fulfillment Context (`/api/v1/fulfillment`)

#### 3.7.1 Dispatch Shipment Consignment (`POST /api/v1/fulfillment/shipments`)
- **Role**: `OWNER`, `ADMIN`
- **Description**: Creates packing consignment and marks initial status as `packed`. Pre-validates QC pass and Pelunasan payment.

**Request Payload (Third-Party Courier):**
```json
{
  "dispatch": {
    "order_id": "01930000-0000-7000-8000-000000000020"
  },
  "logistics": {
    "delivery_method": "third_party_courier",
    "courier": {
      "name": "JNE Cargo",
      "tracking_number": "JNE-BDO-20261120001"
    },
    "driver": null
  },
  "consignment": {
    "notes": "Packing kayu & plastik tebal anti-air",
    "items": [
      {
        "order_item_id": "01930000-0000-7000-8000-000000000025",
        "quantity_shipped": 70
      }
    ]
  }
}
```

**Alternative Request Payload (Workshop Driver Delivery):**
```json
{
  "dispatch": {
    "order_id": "01930000-0000-7000-8000-000000000020"
  },
  "logistics": {
    "delivery_method": "workshop_driver",
    "courier": null,
    "driver": {
      "name": "Asep Saepudin",
      "vehicle_plate": "D 1234 XY"
    }
  },
  "consignment": {
    "notes": "Pengantaran langsung ke gudang customer Bandung",
    "items": [
      {
        "order_item_id": "01930000-0000-7000-8000-000000000025",
        "quantity_shipped": 70
      }
    ]
  }
}
```

**Response Payload (201 Created):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000060",
    "order_id": "01930000-0000-7000-8000-000000000020",
    "logistics": {
      "delivery_method": "third_party_courier",
      "courier": "JNE Cargo",
      "tracking_number": "JNE-BDO-20261120001",
      "status": "packed"
    },
    "timeline": {
      "packed_at": "2026-11-20T12:45:00Z",
      "shipped_at": null,
      "delivered_at": null
    }
  }
}
```

---

#### 3.7.2 Update Shipment Status (`PUT /api/v1/fulfillment/shipments/{id}/status`)
- **Role**: `OWNER`, `ADMIN`
- **Description**: Transitions status (`packed` → `shipped` → `delivered`).

**Request Payload:**
```json
{
  "transition": {
    "status": "shipped",
    "courier": {
      "name": "JNE Cargo",
      "tracking_number": "JNE-BDO-20261120001"
    },
    "notes": "Paket telah diserahterimakan ke agen JNE Cargo Bandung"
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000060",
    "status": "shipped",
    "logistics": {
      "courier": "JNE Cargo",
      "tracking_number": "JNE-BDO-20261120001"
    },
    "timeline": {
      "shipped_at": "2026-11-20T13:00:00Z"
    }
  }
}
```

---

#### 3.7.3 List Shipments (`GET /api/v1/fulfillment/shipments`)
- **Role**: `OWNER`, `ADMIN`
- **Query Parameters**: `page` (default: 1), `per_page` (default: 20, max: 100), `status` (`packed` | `shipped` | `delivered`), `order_id` (optional).

**Response Payload (200 OK):**
```json
{
  "data": [
    {
      "id": "01930000-0000-7000-8000-000000000060",
      "order_id": "01930000-0000-7000-8000-000000000020",
      "order_number": "1ZTI8TUUYR",
      "delivery_method": "third_party_courier",
      "courier": "JNE Cargo",
      "tracking_number": "JNE-BDO-20261120001",
      "status": "shipped",
      "shipped_at": "2026-11-20T13:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 1,
    "total_pages": 1
  }
}
```

---

### 3.8 Supporting Context (`/api/v1/supporting`)

#### 3.8.1 Mark Notification Read (`PUT /api/v1/supporting/notifications/{id}/read`)
- **Role**: All authenticated

**Request Payload:**
```json
{
  "action": {
    "is_read": true
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000070",
    "is_read": true,
    "read_at": "2026-11-20T13:05:00Z"
  }
}
```

---

#### 3.8.2 Bulk Mark All Notifications Read (`PUT /api/v1/supporting/notifications/read-all`)
- **Role**: All authenticated

**Request Payload:**
```json
{
  "action": {
    "mark_all_read": true
  }
}
```

**Response Payload (200 OK):**
```json
{
  "data": {
    "updated_count": 8,
    "marked_at": "2026-11-20T13:10:00Z"
  }
}
```

---

#### 3.8.3 Upload Binary Asset (`POST /api/v1/supporting/uploads`)
- **Role**: All authenticated
- **Content-Type**: `multipart/form-data`
- **Constraints**: Maximum file size 10MB (`10485760` bytes). MIME type validated via magic byte inspection (`image/jpeg`, `image/png`, `application/pdf`, `application/postscript`). Returns storage key and SHA-256 integrity hash.

**Request Payload (`multipart/form-data`):**
- `file`: `<binary>`
- `purpose`: `design` | `payment_proof` | `qc_defect`

**Response Payload (201 Created):**
```json
{
  "data": {
    "file_path": "uploads/designs/2026/11/polo_front_back_v2.ai",
    "file_name": "polo_front_back_v2.ai",
    "mime_type": "application/postscript",
    "file_size": 2457812,
    "sha256_hash": "a1b2c3d4e5f67890123456789abcdef0123456789abcdef0123456789abcdef0",
    "uploaded_at": "2026-11-20T11:28:00Z"
  }
}
```

---

#### 3.8.4 List Notifications (`GET /api/v1/supporting/notifications`)
- **Role**: All authenticated
- **Query Parameters**: `page` (default: 1), `per_page` (default: 20, max: 100), `is_read` (`true` | `false` | optional).

**Response Payload (200 OK):**
```json
{
  "data": [
    {
      "id": "01930000-0000-7000-8000-000000000070",
      "title": "Pembayaran DP Diverifikasi",
      "message": "Pembayaran DP Order 1ZTI8TUUYR sebesar Rp 2.987.500 telah diverifikasi. Pekerjaan SPK siap dipotong.",
      "category": "billing",
      "is_read": false,
      "created_at": "2026-11-20T12:30:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 1,
    "total_pages": 1
  }
}
```

---

#### 3.8.5 Query Audit Logs (`GET /api/v1/supporting/audit-logs`)
- **Role**: `OWNER`
- **Query Parameters**: `page` (default: 1), `per_page` (default: 20, max: 100), `action` (optional), `actor_id` (optional), `entity_id` (optional), `date_from` (`YYYY-MM-DD`), `date_to` (`YYYY-MM-DD`).

**Response Payload (200 OK):**
```json
{
  "data": [
    {
      "id": "01930000-0000-7000-8000-000000000080",
      "actor": {
        "id": "01930000-0000-7000-8000-000000000001",
        "name": "Pak Jaya Konveksi",
        "role": "owner"
      },
      "action": "gate.override",
      "entity_type": "order",
      "entity_id": "01930000-0000-7000-8000-000000000020",
      "details": {
        "gate_type": "down_payment",
        "reason": "PO BUMN No. 4500012938"
      },
      "ip_address": "192.168.1.50",
      "created_at": "2026-11-20T11:38:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 1,
    "total_pages": 1
  }
}
```

---

## 4. Query & Filter Conventions (`GET`)

All collection endpoints support standardized pagination, sorting, and field-level filters:

### 4.1 Standard Query Parameters

| Parameter | Type | Default | Example / Description |
|:---|:---:|:---:|:---|
| `page` | Integer | `1` | `?page=2` |
| `per_page` | Integer | `20` | `?per_page=50` (Default: 20, Hard limit cap: configurable via `MAX_PAGINATION_LIMIT` env, default: 100 records per request to prevent server/client memory spikes) |
| `sort` | String | `created_at` | `?sort=deadline` |
| `order` | String | `desc` | `?order=asc` or `desc` |
| `q` | String | null | Full-text / Trigram search keyword (`?q=polo+gathering`) |
| `status` | String | null | Entity status filter (`?status=in_production`) |

### 4.2 Sample Order Detail Query Response (`GET /api/v1/ordering/orders/{id}`)

```json
{
  "data": {
    "id": "01930000-0000-7000-8000-000000000020",
    "order_number": "1ZTI8TUUYR",
    "customer": {
      "id": "01930000-0000-7000-8000-000000000010",
      "name_snapshot": "CV Maju Garment Sukses Perkasa"
    },
    "status": {
      "order_status": "in_production",
      "payment_status": "partial",
      "priority": "high",
      "on_hold": false,
      "hold_reason": null
    },
    "schedule": {
      "deadline": "2026-12-08"
    },
    "financials": {
      "items_subtotal": 5950000,
      "shipping_fee": 75000,
      "discount_amount": 50000,
      "total_amount": 5975000,
      "dp_target_amount": 2987500,
      "paid_amount": 2987500
    },
    "items": [
      {
        "id": "01930000-0000-7000-8000-000000000025",
        "product_type": "Kaos Polo Bordir Dada & Punggung",
        "pricing": {
          "unit_price": 85000,
          "subtotal": 5950000
        },
        "sizing": {
          "breakdown": {
            "S": 10,
            "M": 25,
            "L": 25,
            "XL": 10
          },
          "total_quantity": 70
        },
        "active_design": {
          "id": "01930000-0000-7000-8000-000000000028",
          "version": 2,
          "status": "approved",
          "file_url": "/api/v1/ordering/designs/01930000-0000-7000-8000-000000000028/file"
        }
      }
    ],
    "audit": {
      "created_at": "2026-11-20T11:00:00Z",
      "updated_at": "2026-11-20T11:15:00Z"
    }
  }
}
```

---

## 5. Asynchronous Domain Event Contracts

Domain events decouple context communication through PostgreSQL outbox workers or background event buses:

| Event Type | Producer | Consumer(s) | Trigger / Business Consequence |
|:---|:---:|:---:|:---|
| `ord.order_confirmed` | `ordering` | `billing` | Calculates DP target (50%) & generates payment expectations |
| `bil.payment_recorded` | `billing` | `ordering` | Updates recorded ledger; does NOT release order to production |
| `bil.payment_verified` | `billing` | `ordering`, `production` | If DP satisfied (>=50%) and designs approved: shifts Order to `in_production` & generates SPK jobs |
| `ord.gate_overridden` | `ordering` | `production`, `fulfillment` | Owner bypasses DP or shipment release gate with immutable audit log |
| `prd.job_ready_for_qc` | `production` | `qc` | Finishes sewing/finishing stage; enqueues SPK into QC queue |
| `qc.check_completed` | `qc` | `production`, `fulfillment` | If rework: routes back to stage; If passed: marks ready for shipment |
| `flf.shipment_dispatched`| `fulfillment`| `ordering` | Transitions Order status to `shipped` |

### Sample Domain Event Envelope

```json
{
  "event_id": "01930000-0000-7000-8000-000000000099",
  "event_type": "bil.payment_verified",
  "occurred_at": "2026-11-20T12:30:00Z",
  "producer": "billing",
  "payload": {
    "payment_id": "01930000-0000-7000-8000-000000000050",
    "order_id": "01930000-0000-7000-8000-000000000020",
    "transaction": {
      "payment_type": "dp",
      "amount": 2987500,
      "total_paid_to_date": 2987500
    },
    "milestone": {
      "is_dp_satisfied": true,
      "is_fully_paid": false
    }
  }
}
```

---

## 6. Validation Rules & Problem Type Dictionary

| Problem Type URI | HTTP Status | Meaning |
|:---|:---:|:---|
| `https://sewerp.app/errors/validation_failed` | 422 | Payload syntax or business constraint failed |
| `https://sewerp.app/errors/unauthenticated` | 401 | Missing, invalid, or expired session token |
| `https://sewerp.app/errors/unauthorized` | 403 | Authenticated user lacks required role/permission |
| `https://sewerp.app/errors/resource_not_found` | 404 | Resource does not exist or has been soft-deleted |
| `https://sewerp.app/errors/state_conflict` | 409 | State transition invalid (e.g. advance stage while blocked) |
| `https://sewerp.app/errors/idempotency_conflict` | 409 | Duplicate mutation request with matching Idempotency-Key currently processing |
| `https://sewerp.app/errors/payment_gate_locked` | 422 | Shipment blocked due to unmet pelunasan or unverified payment |
| `https://sewerp.app/errors/qc_gate_locked` | 422 | Shipment blocked due to pending or failed QC inspection |
| `https://sewerp.app/errors/overclaim_rejected` | 422 | Logged production quantity exceeds target quota |
| `https://sewerp.app/errors/file_upload_rejected` | 422 | Uploaded file exceeds size limit (10MB) or fails MIME magic byte validation |
