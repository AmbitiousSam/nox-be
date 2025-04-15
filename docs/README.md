# Noxtag API Documentation

This directory contains documentation for the Noxtag API microservice.

## Contents

- `api_documentation.md` - Comprehensive documentation of all API endpoints with request/response examples

## Testing

The API includes a test authentication middleware for easy testing without needing to set up real authentication. This middleware is active in the current configuration and automatically authenticates requests with a test user ID: `11111111-1111-1111-1111-111111111111`.

### Test Environment

To test the API:

1. Start the server: `go run cmd/api/main.go`
2. The server will be available at `http://localhost:8080`
3. All endpoints can be tested without authentication tokens due to the test middleware

### Sample Test Commands

For convenience, here are some sample curl commands to test the API:

```bash
# List all tags
curl -s http://localhost:8080/api/v1/tags | jq

# Create a user tag
curl -s -X POST http://localhost:8080/api/v1/tags/user -H "Content-Type: application/json" \
  -d '{"name":"TestTag", "description":"A test tag", "visibility":"private"}' | jq

# Create a post with a tag
curl -s -X POST http://localhost:8080/api/v1/posts/ -H "Content-Type: application/json" \
  -d '{"title":"Test Post", "contentType":"text", "textContent":"This is a test post", "tags":["Programming"]}' | jq
```

For more examples and details, refer to the `api_documentation.md` file.
