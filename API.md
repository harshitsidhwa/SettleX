# API Documentation

## Base URL

```
http://localhost:8080
```

## Authentication

All endpoints (except `/health`) require a Bearer token in the Authorization header.

**Header:**
```
Authorization: Bearer <token>
```

**Note:** Currently using stub authentication. Any token starting with "Bearer " will work.

## Response Format

**Success Response:**
```json
{
  "field1": "value1",
  "field2": "value2"
}
```

**Error Response:**
```json
{
  "error": "error message describing what went wrong"
}
```

---

## API Endpoints

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/health` | Health check | No |
| POST | `/expenses` | Create expense | Yes |
| GET | `/expenses` | List expenses for user | Yes |
| GET | `/expenses/{id}` | Get specific expense | Yes |
| GET | `/balances` | Get user balances | Yes |
| GET | `/balances/overall` | Get overall balance | Yes |
| GET | `/users` | List all users | Yes |
| GET | `/users/{id}` | Get specific user | Yes |
| POST | `/groups` | Create group | Yes |
| GET | `/groups` | List user groups | Yes |
| GET | `/groups/{id}` | Get specific group | Yes |
| POST | `/groups/{id}/members` | Add member to group | Yes |

---

## Endpoints

---

### Create Expense - Equal Split

Create an expense split equally among participants.

**Endpoint:** `POST /expenses`

**Authentication:** Required

**Request Body:**
```json
{
  "group_id": "group-1",
  "payments": [
    {
      "user_id": "user-1",
      "amount": 1200.00
    }
  ],
  "amount": 1200.00,
  "currency": "INR",
  "split_type": "EQUAL",
  "splits": [
    {"user_id": "user-1"},
    {"user_id": "user-2"},
    {"user_id": "user-3"},
    {"user_id": "user-4"}
  ],
  "description": "Team dinner at Italian restaurant"
}
```

**cURL:**
```bash
curl -X POST http://localhost:8080/expenses \
  -H "Authorization: Bearer token123" \
  -H "Content-Type: application/json" \
  -d '{
    "group_id": "group-1",
    "payments": [
      {
        "user_id": "user-1",
        "amount": 1200.00
      }
    ],
    "amount": 1200.00,
    "currency": "INR",
    "split_type": "EQUAL",
    "splits": [
      {"user_id": "user-1"},
      {"user_id": "user-2"},
      {"user_id": "user-3"},
      {"user_id": "user-4"}
    ],
    "description": "Team dinner at Italian restaurant"
  }'
```

**Response (201 Created):**
```json
{
  "expense": {
    "id": "expense-abc123",
    "group_id": "group-1",
    "amount": 1200.00,
    "currency": "INR",
    "split_type": "EQUAL",
    "description": "Team dinner at Italian restaurant",
    "created_at": 1705315800000,
    "updated_at": 1705315800000
  },
  "payments": [
    {
      "id": "payment-xyz789",
      "expense_id": "expense-abc123",
      "user_id": "user-1",
      "amount": 1200.00,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    }
  ],
  "splits": [
    {
      "id": "split-1",
      "expense_id": "expense-abc123",
      "user_id": "user-1",
      "amount": 300.00,
      "percentage": null,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    },
    {
      "id": "split-2",
      "expense_id": "expense-abc123",
      "user_id": "user-2",
      "amount": 300.00,
      "percentage": null,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    },
    {
      "id": "split-3",
      "expense_id": "expense-abc123",
      "user_id": "user-3",
      "amount": 300.00,
      "percentage": null,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    },
    {
      "id": "split-4",
      "expense_id": "expense-abc123",
      "user_id": "user-4",
      "amount": 300.00,
      "percentage": null,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    }
  ]
}
```

**Calculation:** 1200 / 4 users = 300 per user

---

### Create Expense - Percentage Split

Create an expense split by custom percentages.

**Endpoint:** `POST /expenses`

**Authentication:** Required

**Request Body:**
```json
{
  "group_id": "group-2",
  "payments": [
    {
      "user_id": "user-2",
      "amount": 800.00
    }
  ],
  "amount": 800.00,
  "currency": "INR",
  "split_type": "PERCENTAGE",
  "splits": [
    {"user_id": "user-2", "percentage": 50.0},
    {"user_id": "user-5", "percentage": 25.0},
    {"user_id": "user-6", "percentage": 25.0}
  ],
  "description": "Movie tickets for weekend"
}
```

**cURL:**
```bash
curl -X POST http://localhost:8080/expenses \
  -H "Authorization: Bearer token123" \
  -H "Content-Type: application/json" \
  -d '{
    "group_id": "group-2",
    "payments": [{"user_id": "user-2", "amount": 800.00}],
    "amount": 800.00,
    "currency": "INR",
    "split_type": "PERCENTAGE",
    "splits": [
      {"user_id": "user-2", "percentage": 50.0},
      {"user_id": "user-5", "percentage": 25.0},
      {"user_id": "user-6", "percentage": 25.0}
    ],
    "description": "Movie tickets for weekend"
  }'
```

**Response (201 Created):**
```json
{
  "expense": {
    "id": "expense-def456",
    "group_id": "group-2",
    "amount": 800.00,
    "currency": "INR",
    "split_type": "PERCENTAGE",
    "description": "Movie tickets for weekend",
    "created_at": 1705315800000,
    "updated_at": 1705315800000
  },
  "payments": [
    {
      "id": "payment-pqr123",
      "expense_id": "expense-def456",
      "user_id": "user-2",
      "amount": 800.00,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    }
  ],
  "splits": [
    {
      "id": "split-5",
      "expense_id": "expense-def456",
      "user_id": "user-2",
      "amount": 400.00,
      "percentage": 50.00,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    },
    {
      "id": "split-6",
      "expense_id": "expense-def456",
      "user_id": "user-5",
      "amount": 200.00,
      "percentage": 25.00,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    },
    {
      "id": "split-7",
      "expense_id": "expense-def456",
      "user_id": "user-6",
      "amount": 200.00,
      "percentage": 25.00,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    }
  ]
}
```

**Calculation:**
- user-2: 800 × 50% = 400
- user-5: 800 × 25% = 200
- user-6: 800 × 25% = 200

**Validation:** Percentages must sum to 100%

---

### Create Expense - Manual Split

Create an expense with custom amounts for each participant.

**Endpoint:** `POST /expenses`

**Authentication:** Required

**Request Body:**
```json
{
  "group_id": "group-3",
  "payments": [
    {
      "user_id": "user-3",
      "amount": 1000.00
    },
    {
      "user_id": "user-4",
      "amount": 500.00
    }
  ],
  "amount": 1500.00,
  "currency": "INR",
  "split_type": "MANUAL",
  "splits": [
    {"user_id": "user-3", "amount": 600.00},
    {"user_id": "user-4", "amount": 500.00},
    {"user_id": "user-7", "amount": 400.00}
  ],
  "description": "Monthly groceries - multi-payer"
}
```

**cURL:**
```bash
curl -X POST http://localhost:8080/expenses \
  -H "Authorization: Bearer token123" \
  -H "Content-Type: application/json" \
  -d '{
    "group_id": "group-3",
    "payments": [
      {"user_id": "user-3", "amount": 1000.00},
      {"user_id": "user-4", "amount": 500.00}
    ],
    "amount": 1500.00,
    "currency": "INR",
    "split_type": "MANUAL",
    "splits": [
      {"user_id": "user-3", "amount": 600.00},
      {"user_id": "user-4", "amount": 500.00},
      {"user_id": "user-7", "amount": 400.00}
    ],
    "description": "Monthly groceries - multi-payer"
  }'
```

**Response (201 Created):**
```json
{
  "expense": {
    "id": "expense-ghi789",
    "group_id": "group-3",
    "amount": 1500.00,
    "currency": "INR",
    "split_type": "MANUAL",
    "description": "Monthly groceries - multi-payer",
    "created_at": 1705315800000,
    "updated_at": 1705315800000
  },
  "payments": [
    {
      "id": "payment-stu456",
      "expense_id": "expense-ghi789",
      "user_id": "user-3",
      "amount": 1000.00,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    },
    {
      "id": "payment-vwx789",
      "expense_id": "expense-ghi789",
      "user_id": "user-4",
      "amount": 500.00,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    }
  ],
  "splits": [
    {
      "id": "split-8",
      "expense_id": "expense-ghi789",
      "user_id": "user-3",
      "amount": 600.00,
      "percentage": null,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    },
    {
      "id": "split-9",
      "expense_id": "expense-ghi789",
      "user_id": "user-4",
      "amount": 500.00,
      "percentage": null,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    },
    {
      "id": "split-10",
      "expense_id": "expense-ghi789",
      "user_id": "user-7",
      "amount": 400.00,
      "percentage": null,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    }
  ]
}
```

**Balance Breakdown:**
- user-3: Paid 1000, Owes 600 → Net: +400 (gets back 400)
- user-4: Paid 500, Owes 500 → Net: 0 (settled)
- user-7: Paid 0, Owes 400 → Net: -400 (owes 400)

**Validation:** Sum of split amounts must equal total amount

---

### Get Specific Expense

Retrieve details of a specific expense.

**Endpoint:** `GET /expenses/{id}`

**Authentication:** Required

**cURL:**
```bash
curl http://localhost:8080/expenses/expense-1 \
  -H "Authorization: Bearer token123"
```

**Response (200 OK):**
```json
{
  "expense": {
    "id": "expense-1",
    "group_id": "group-1",
    "amount": 1200.00,
    "currency": "INR",
    "split_type": "equal",
    "description": "Team dinner at Italian restaurant",
    "created_at": 1705315800000,
    "updated_at": 1705315800000
  },
  "payments": [
    {
      "id": "payment-1-1",
      "expense_id": "expense-1",
      "user_id": "user-1",
      "amount": 1200.00,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    }
  ],
  "splits": [
    {
      "id": "split-1-1",
      "expense_id": "expense-1",
      "user_id": "user-1",
      "amount": 300.00,
      "percentage": null,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    },
    {
      "id": "split-1-2",
      "expense_id": "expense-1",
      "user_id": "user-2",
      "amount": 300.00,
      "percentage": null,
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    }
  ]
}
```

**Error (404 Not Found):**
```json
{
  "error": "expense not found"
}
```

---

### List Expenses for User

Get all expenses involving a specific user (as payer or participant).

**Endpoint:** `GET /expenses?user_id={user_id}`

**Authentication:** Required

**Query Parameters:**
- `user_id` (required): User ID to filter expenses

**cURL:**
```bash
curl "http://localhost:8080/expenses?user_id=user-1" \
  -H "Authorization: Bearer token123"
```

**Response (200 OK):**
```json
[
  {
    "expense": {
      "id": "expense-1",
      "group_id": "group-1",
      "amount": 1200.00,
      "currency": "INR",
      "split_type": "equal",
      "description": "Team dinner at Italian restaurant",
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    },
    "payments": [
      {
        "id": "payment-1-1",
        "expense_id": "expense-1",
        "user_id": "user-1",
        "amount": 1200.00,
        "created_at": 1705315800000,
        "updated_at": 1705315800000
      }
    ],
    "splits": [
      {
        "id": "split-1-1",
        "expense_id": "expense-1",
        "user_id": "user-1",
        "amount": 300.00,
        "percentage": null,
        "created_at": 1705315800000,
        "updated_at": 1705315800000
      }
    ]
  }
]
```

**Error (400 Bad Request):**
```json
{
  "error": "user_id is required"
}
```

---

### Get User Balances

Get balances between a user and all other users.

**Endpoint:** `GET /balances?user_id={user_id}`

**Authentication:** Required

**Query Parameters:**
- `user_id` (required): User ID to get balances for

**cURL:**
```bash
curl "http://localhost:8080/balances?user_id=user-1" \
  -H "Authorization: Bearer token123"
```

**Response (200 OK):**
```json
[
  {
    "user_id": "user-2",
    "amount": 300.00,
    "currency": "INR",
    "owes_me": true
  },
  {
    "user_id": "user-3",
    "amount": 150.00,
    "currency": "INR",
    "owes_me": false
  },
  {
    "user_id": "user-4",
    "amount": 50.00,
    "currency": "USD",
    "owes_me": true
  }
]
```

**Interpretation:**
- `owes_me: true` → Other user owes me this amount
- `owes_me: false` → I owe this amount to the other user

**Empty Response (no balances):**
```json
[]
```

---

### Get Overall Balance

Get overall balance for a user across all expenses and currencies.

**Endpoint:** `GET /balances/overall?user_id={user_id}`

**Authentication:** Required

**Query Parameters:**
- `user_id` (required): User ID to get overall balance for

**cURL:**
```bash
curl "http://localhost:8080/balances/overall?user_id=user-1" \
  -H "Authorization: Bearer token123"
```

**Response (200 OK):**
```json
{
  "user_id": "user-1",
  "net_balance": 150.00,
  "currency": "INR",
  "balances_by_currency": {
    "INR": 200.00,
    "USD": -50.00,
    "EUR": 0.00
  }
}
```

**Interpretation:**
- `net_balance`: Overall net across all currencies (positive = owed to me, negative = I owe)
- `balances_by_currency`: Breakdown by each currency

---

### List All Users

Get all users in the system.

**Endpoint:** `GET /users`

**Authentication:** Required

**cURL:**
```bash
curl http://localhost:8080/users \
  -H "Authorization: Bearer token123"
```

**Response (200 OK):**
```json
[
  {
    "id": "user-1",
    "name": "Alice Johnson",
    "email": "alice@example.com",
    "created_at": 1705315800000,
    "updated_at": 1705315800000
  },
  {
    "id": "user-2",
    "name": "Bob Smith",
    "email": "bob@example.com",
    "created_at": 1705315800000,
    "updated_at": 1705315800000
  }
]
```

---

### Get Specific User

Get details of a specific user.

**Endpoint:** `GET /users/{id}`

**Authentication:** Required

**cURL:**
```bash
curl http://localhost:8080/users/user-1 \
  -H "Authorization: Bearer token123"
```

**Response (200 OK):**
```json
{
  "id": "user-1",
  "name": "Alice Johnson",
  "email": "alice@example.com",
  "created_at": 1705315800000,
  "updated_at": 1705315800000
}
```

**Error (404 Not Found):**
```json
{
  "error": "user not found"
}
```

---

### Create Group

Create a new group with members.

**Endpoint:** `POST /groups`

**Authentication:** Required

**Request Body:**
```json
{
  "name": "Apartment Roommates",
  "description": "Shared expenses for apartment 5B",
  "created_by": "user-1",
  "member_ids": ["user-1", "user-2", "user-3"]
}
```

**cURL:**
```bash
curl -X POST http://localhost:8080/groups \
  -H "Authorization: Bearer token123" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Apartment Roommates",
    "description": "Shared expenses for apartment 5B",
    "created_by": "user-1",
    "member_ids": ["user-1", "user-2", "user-3"]
  }'
```

**Response (201 Created):**
```json
{
  "group": {
    "id": "group-new123",
    "name": "Apartment Roommates",
    "description": "Shared expenses for apartment 5B",
    "created_by": "user-1",
    "created_at": 1705315800000,
    "updated_at": 1705315800000
  },
  "members": [
    {
      "id": "gm-1",
      "group_id": "group-new123",
      "user_id": "user-1",
      "role": "admin",
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    },
    {
      "id": "gm-2",
      "group_id": "group-new123",
      "user_id": "user-2",
      "role": "member",
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    }
  ]
}
```

**Note:** Creator is automatically added as admin.

---

### List User Groups

Get all groups for a specific user.

**Endpoint:** `GET /groups?user_id={user_id}`

**Authentication:** Required

**Query Parameters:**
- `user_id` (required): User ID to filter groups

**cURL:**
```bash
curl "http://localhost:8080/groups?user_id=user-1" \
  -H "Authorization: Bearer token123"
```

**Response (200 OK):**
```json
[
  {
    "id": "group-1",
    "name": "Office Team",
    "description": "Work colleagues expense group",
    "created_by": "user-1",
    "created_at": 1705315800000,
    "updated_at": 1705315800000
  },
  {
    "id": "group-2",
    "name": "Friends Circle",
    "description": "Weekend hangout group",
    "created_by": "user-2",
    "created_at": 1705315800000,
    "updated_at": 1705315800000
  }
]
```

---

### Get Specific Group

Get details of a specific group with members.

**Endpoint:** `GET /groups/{id}`

**Authentication:** Required

**cURL:**
```bash
curl http://localhost:8080/groups/group-1 \
  -H "Authorization: Bearer token123"
```

**Response (200 OK):**
```json
{
  "group": {
    "id": "group-1",
    "name": "Office Team",
    "description": "Work colleagues expense group",
    "created_by": "user-1",
    "created_at": 1705315800000,
    "updated_at": 1705315800000
  },
  "members": [
    {
      "id": "gm-1",
      "group_id": "group-1",
      "user_id": "user-1",
      "role": "admin",
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    },
    {
      "id": "gm-2",
      "group_id": "group-1",
      "user_id": "user-2",
      "role": "member",
      "created_at": 1705315800000,
      "updated_at": 1705315800000
    }
  ]
}
```

---

### Add Group Member

Add a member to an existing group.

**Endpoint:** `POST /groups/{id}/members`

**Authentication:** Required

**Request Body:**
```json
{
  "user_id": "user-5",
  "role": "member"
}
```

**cURL:**
```bash
curl -X POST http://localhost:8080/groups/group-1/members \
  -H "Authorization: Bearer token123" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user-5",
    "role": "member"
  }'
```

**Response (200 OK):**
```json
{
  "message": "member added successfully"
}
```

**Error (400 Bad Request - Already Member):**
```json
{
  "error": "user is already a member of this group"
}
```

---

## Error Codes

| HTTP Status | Description |
|-------------|-------------|
| 200 | Success |
| 201 | Created |
| 400 | Bad Request (invalid input) |
| 401 | Unauthorized (missing/invalid token) |
| 404 | Not Found |
| 500 | Internal Server Error |

## Common Error Scenarios

**Missing Authorization:**
```bash
curl http://localhost:8080/expenses
```
Response (401):
```json
{
  "error": "unauthorized"
}
```

**Invalid JSON:**
```bash
curl -X POST http://localhost:8080/expenses \
  -H "Authorization: Bearer token123" \
  -H "Content-Type: application/json" \
  -d '{invalid json}'
```
Response (400):
```json
{
  "error": "[INVALID_JSON] failed to decode request: ..."
}
```

**Percentage Sum Not 100%:**
```json
{
  "split_type": "PERCENTAGE",
  "splits": [
    {"user_id": "user-1", "percentage": 40.0},
    {"user_id": "user-2", "percentage": 50.0}
  ]
}
```
Response (400):
```json
{
  "error": "percentages must sum to 100"
}
```

**Manual Amounts Don't Match Total:**
```json
{
  "amount": 1000.00,
  "split_type": "MANUAL",
  "splits": [
    {"user_id": "user-1", "amount": 500.00},
    {"user_id": "user-2", "amount": 400.00}
  ]
}
```
Response (400):
```json
{
  "error": "manual amounts must sum to total"
}
```

