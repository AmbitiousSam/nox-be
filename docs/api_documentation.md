# Noxtag API Documentation

This document provides detailed information about the Noxtag API endpoints, their usage, and expected responses.

## Base URL

All API endpoints are prefixed with `/api/v1`.

## Authentication

All endpoints that require authentication expect a JWT token to be provided in the `Authorization` header as a Bearer token:

```
Authorization: Bearer <your-jwt-token>
```

For testing purposes, a test authentication middleware is included which automatically authenticates requests with a test user.

## Tag Management

### List Public Tags

Retrieves all public tags.

**Endpoint:** `GET /tags`

**Authentication:** Not required

**Response:**
```json
[
  {
    "id": "c052195f-676d-47a5-a944-7dc9e91eac39",
    "name": "Programming",
    "description": "Programming related topics",
    "creatorId": "00000000-0000-0000-0000-000000000000",
    "visibility": "public",
    "createdAt": "2025-03-30T18:49:14.694922+05:30"
  }
]
```

### List All Tags (Admin Only)

Retrieves all tags in the system.

**Endpoint:** `GET /tags/all`

**Authentication:** Required (Admin role)

**Response:**
```json
[
  {
    "id": "c052195f-676d-47a5-a944-7dc9e91eac39",
    "name": "Programming",
    "description": "Programming related topics",
    "creatorId": "00000000-0000-0000-0000-000000000000",
    "visibility": "public",
    "createdAt": "2025-03-30T18:49:14.694922+05:30"
  }
]
```

### Get Tag by ID

Retrieves a specific tag by its ID.

**Endpoint:** `GET /tags/:id`

**Authentication:** Not required

**Response:**
```json
{
  "id": "c052195f-676d-47a5-a944-7dc9e91eac39",
  "name": "Programming",
  "description": "Programming related topics",
  "creatorId": "00000000-0000-0000-0000-000000000000",
  "visibility": "public",
  "createdAt": "2025-03-30T18:49:14.694922+05:30"
}
```

### List User's Tags

Retrieves all tags created by the authenticated user.

**Endpoint:** `GET /tags/my`

**Authentication:** Required

**Response:**
```json
[
  {
    "id": "68128cbd-e046-4b4e-b48f-303bbd7c6439",
    "name": "Personal",
    "description": "My personal tag",
    "creatorId": "11111111-1111-1111-1111-111111111111",
    "visibility": "private",
    "createdAt": "2025-03-30T18:49:03.424922+05:30"
  }
]
```

### Create Public Tag (Admin Only)

Creates a new public tag.

**Endpoint:** `POST /tags`

**Authentication:** Required (Admin role)

**Request Body:**
```json
{
  "name": "NewTag",
  "description": "A new tag for categorization"
}
```

**Response:**
```json
{
  "id": "f052195f-676d-47a5-a944-7dc9e91eac40",
  "name": "NewTag",
  "description": "A new tag for categorization",
  "creatorId": "11111111-1111-1111-1111-111111111111",
  "visibility": "public",
  "createdAt": "2025-03-30T19:10:14.694922+05:30"
}
```

### Create User Tag

Creates a new tag for the authenticated user.

**Endpoint:** `POST /tags/user`

**Authentication:** Required

**Request Body:**
```json
{
  "name": "MyTag",
  "description": "My custom tag",
  "visibility": "private"
}
```

**Response:**
```json
{
  "id": "68128cbd-e046-4b4e-b48f-303bbd7c6439",
  "name": "MyTag",
  "description": "My custom tag",
  "creatorId": "11111111-1111-1111-1111-111111111111",
  "visibility": "private",
  "createdAt": "2025-03-30T19:10:14.694922+05:30"
}
```

### Update Public Tag (Admin Only)

Updates an existing public tag.

**Endpoint:** `PUT /tags/:id`

**Authentication:** Required (Admin role)

**Request Body:**
```json
{
  "name": "UpdatedTag",
  "description": "Updated tag description"
}
```

**Response:**
```json
{
  "id": "c052195f-676d-47a5-a944-7dc9e91eac39",
  "name": "UpdatedTag",
  "description": "Updated tag description",
  "creatorId": "00000000-0000-0000-0000-000000000000",
  "visibility": "public",
  "createdAt": "2025-03-30T18:49:14.694922+05:30"
}
```

### Update User Tag

Updates a tag owned by the authenticated user.

**Endpoint:** `PUT /tags/user/:id`

**Authentication:** Required

**Request Body:**
```json
{
  "name": "UpdatedUserTag",
  "description": "Updated user tag description",
  "visibility": "public"
}
```

**Response:**
```json
{
  "id": "68128cbd-e046-4b4e-b48f-303bbd7c6439",
  "name": "UpdatedUserTag",
  "description": "Updated user tag description",
  "creatorId": "11111111-1111-1111-1111-111111111111",
  "visibility": "public",
  "createdAt": "2025-03-30T18:49:03.424922+05:30"
}
```

### Delete Tag

Deletes a tag. Admin can delete any tag, users can only delete their own tags.

**Endpoint:** `DELETE /tags/:id`

**Authentication:** Required

**Response:** HTTP 204 No Content

## Post Management

### List Posts

Retrieves all posts with optional filtering by tag.

**Endpoint:** `GET /posts`

**Query Parameters:**
- `tag` (optional): Filter posts by tag ID
- `limit` (optional): Limit the number of results
- `offset` (optional): Offset for pagination

**Authentication:** Not required

**Response:**
```json
[
  {
    "id": "2a2c40d6-b662-4a9c-8282-651ef6b30a46",
    "userId": "11111111-1111-1111-1111-111111111111",
    "title": "Poll Post",
    "contentType": "poll",
    "textContent": "This is a poll post",
    "poll": {
      "id": "4e67fe92-a355-4206-8f77-8b6ebcc00c6f",
      "postId": "2a2c40d6-b662-4a9c-8282-651ef6b30a46",
      "question": "What is your favorite programming language?",
      "createdAt": "2025-03-30T19:06:04.81503+05:30",
      "expiresAt": "2025-04-30T05:30:00+05:30",
      "options": [
        {
          "id": "2a26292c-a407-489c-a4ad-eb4276273abd",
          "pollId": "4e67fe92-a355-4206-8f77-8b6ebcc00c6f",
          "text": "JavaScript",
          "voteCount": 0
        },
        {
          "id": "b85cf83c-4c89-4c31-9b63-5796b9f23aa9",
          "pollId": "4e67fe92-a355-4206-8f77-8b6ebcc00c6f",
          "text": "Go",
          "voteCount": 1
        }
      ]
    },
    "tags": [
      {
        "id": "c052195f-676d-47a5-a944-7dc9e91eac39",
        "name": "Programming",
        "description": "Programming related topics",
        "creatorId": "00000000-0000-0000-0000-000000000000",
        "visibility": "",
        "createdAt": "2025-03-30T18:49:14.694922+05:30"
      }
    ],
    "createdAt": "2025-03-30T19:06:04.81503+05:30",
    "updatedAt": "2025-03-30T19:06:04.81503+05:30",
    "upVotes": 0,
    "downVotes": 0
  }
]
```

### Get Post by ID

Retrieves a specific post by its ID.

**Endpoint:** `GET /posts/:id`

**Authentication:** Not required

**Response:**
```json
{
  "id": "c192561f-c788-4460-9eb5-ea3dd06a4fa8",
  "userId": "11111111-1111-1111-1111-111111111111",
  "title": "Image Post",
  "contentType": "image",
  "textContent": "This is a post with an image",
  "images": [
    {
      "id": "1c49bf33-45ba-495d-b01a-34cea045980d",
      "postId": "c192561f-c788-4460-9eb5-ea3dd06a4fa8",
      "imageUrl": "https://example.com/image.jpg",
      "caption": "Example image",
      "createdAt": "2025-03-30T19:05:55.449181+05:30"
    }
  ],
  "tags": [
    {
      "id": "c052195f-676d-47a5-a944-7dc9e91eac39",
      "name": "Programming",
      "description": "Programming related topics",
      "creatorId": "00000000-0000-0000-0000-000000000000",
      "visibility": "",
      "createdAt": "2025-03-30T18:49:14.694922+05:30"
    }
  ],
  "createdAt": "2025-03-30T19:05:55.449181+05:30",
  "updatedAt": "2025-03-30T19:05:55.449181+05:30",
  "upVotes": 0,
  "downVotes": 0
}
```

### Create Post

Creates a new post.

**Endpoint:** `POST /posts`

**Authentication:** Required

**Request Body for Text Post:**
```json
{
  "title": "My Text Post",
  "contentType": "text",
  "textContent": "This is a text post",
  "tags": ["Programming"]
}
```

**Request Body for Image Post:**
```json
{
  "title": "My Image Post",
  "contentType": "image",
  "textContent": "This is a post with images",
  "tags": ["Programming"],
  "images": [
    {
      "imageUrl": "https://example.com/image.jpg",
      "caption": "Example image"
    }
  ]
}
```

**Request Body for Poll Post:**
```json
{
  "title": "My Poll Post",
  "contentType": "poll",
  "textContent": "This is a poll post",
  "tags": ["Programming"],
  "poll": {
    "question": "What is your favorite programming language?",
    "options": ["Go", "Java", "Python", "JavaScript"],
    "expiresAt": "2025-04-30T00:00:00Z"
  }
}
```

**Response:** The created post object with ID and timestamps.

### Update Post

Updates an existing post.

**Endpoint:** `PUT /posts/:id`

**Authentication:** Required (must be the post creator)

**Request Body:** Similar to create post, but only updating the fields that need to change.

**Response:** The updated post object.

### Delete Post

Deletes a post.

**Endpoint:** `DELETE /posts/:id`

**Authentication:** Required (must be the post creator or admin)

**Response:** HTTP 204 No Content

### Vote on Post

Adds an upvote or downvote to a post.

**Endpoint:** `POST /posts/:id/vote`

**Authentication:** Required

**Request Body:**
```json
{
  "isUpvote": true
}
```

**Response:** Empty response with HTTP 200 OK

### Vote on Poll

Adds a vote to a poll option.

**Endpoint:** `POST /posts/polls/:id/vote`

**Authentication:** Required

**Request Body:**
```json
{
  "optionId": "b85cf83c-4c89-4c31-9b63-5796b9f23aa9"
}
```

**Response:** Empty response with HTTP 200 OK

## Error Responses

All endpoints return appropriate HTTP status codes:

- `200 OK`: Request succeeded
- `201 Created`: Resource successfully created
- `204 No Content`: Request succeeded with no content to return
- `400 Bad Request`: Invalid request parameters
- `401 Unauthorized`: Authentication required
- `403 Forbidden`: Insufficient permissions
- `404 Not Found`: Resource not found
- `409 Conflict`: Resource conflict (e.g., duplicate tag name)
- `500 Internal Server Error`: Server error

Error responses include an error message in the following format:

```json
{
  "error": "Error message"
}
```
