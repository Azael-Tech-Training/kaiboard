# Ticket: API Design

## Type: grilling

## Status: resolved

## Blocked by: 05

## Question

What API design should Kaiboard use? Decide between:

- REST API
- GraphQL
- gRPC

Consider:
- Real-time features (code execution, typing progress)
- Authentication patterns
- Rate limiting for scraping
- Error handling conventions
- Documentation approach (OpenAPI? GraphQL playground?)

Also decide on:
- API versioning strategy
- Pagination approach
- Response format (JSON? something else?)

## Answer

**API style:**
- REST API with JSON:API response format

**Authentication:**
- JWT tokens (stateless, scalable)
- Stored in httpOnly cookies for security

**Rate limiting:**
- Per-user limits (100 requests/hour)

**Error handling:**
- HTTP status codes + JSON error body

**Documentation:**
- OpenAPI/Swagger (auto-generated)

**Versioning:**
- URL path (`/api/v1/...`)

**Pagination:**
- Cursor-based (better for real-time, no duplicates)

**Response format:**
- JSON:API (structured, includes relationships, pagination links)