# maxima-mailer

# API Endpoints

Base URL

```
/api-mail/v1
```

---

## Health Check

Checks whether the mailer service is running.

### Request

```http
GET /api/v1/health
```

### Response

```json
{
  "status": "success",
  "message": "Mailer is running"
}
```

---

## Welcome Email

Sends the welcome email to a registered mahasiswa.

### Request

```http
POST /api-mail/v1/welcome
```

#### Request Body

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000"
}
```

### Success Response

```json
{
  "success": true,
  "message": "Welcome email sent successfully"
}
```

### Error Responses

**404 Not Found**

```json
{
  "success": false,
  "message": "Mahasiswa not found"
}
```

**500 Internal Server Error**

```json
{
  "success": false,
  "message": "Failed to send email"
}
```

---

## Verification Email

Sends a verification success email to a mahasiswa.

### Request

```http
POST /api-mail/v1/verification
```

#### Request Body

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000"
}
```

### Success Response

```json
{
  "success": true,
  "message": "Verification email sent successfully"
}
```

### Error Responses

**404 Not Found**

```json
{
  "success": false,
  "message": "Mahasiswa not found"
}
```

**500 Internal Server Error**

```json
{
  "success": false,
  "message": "Failed to send email"
}
```

---

# Future Endpoints

| Method | Endpoint | Description |
|---------|----------|-------------|
| POST | `/api-mail/v1/accepted` | Send organisator acceptance email |
| POST | `/api-mail/v1/rejected` | Send rejection email |
| POST | `/api-mail/v1/ticket/internal` | Send internal ticket email |
| POST | `/api-mail/v1/ticket/external` | Send external ticket email |
| POST | `/api-mail/v1/reminder` | Send event reminder email |
| POST | `/api-mail/v1/station` | Send station assignment email |
| POST | `/api-mail/v1/password-reset` | Send password reset email |

---

# Notes

- This service is intended to be consumed internally by the MAXIMA Backend.
- The mailer service is **read-only** to the database.
- Database migrations are managed by the Backend service.
- The request body only requires the resource `id`; the mailer fetches the remaining user information from the database before rendering and sending the email.