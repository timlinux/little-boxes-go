# API Reference

Little Boxes provides a REST API for game control and state management.

## Base URL

```
http://localhost:8765/api/v1
```

The port can be changed with the `-port` flag.

## Authentication

The API currently does not require authentication. Sessions are identified by unique IDs.

## Endpoints

### Health Check

Check if the server is running.

```
GET /health
```

**Response**

```json
{
  "status": "ok"
}
```

---

### Create Session

Create a new game session.

```
POST /sessions
```

**Request Body**

```json
{
  "config": {
    "viewport_width": 800,
    "viewport_height": 600,
    "stars_per_round": 30,
    "initial_spawn_rate": 2.0,
    "min_spawn_rate": 0.3,
    "spawn_rate_decrement": 0.05,
    "base_depletion_rate": 0.03,
    "star_collection_value": 0.1
  }
}
```

All config fields are optional. Defaults will be used if not specified.

**Response**

```json
{
  "session_id": "a1b2c3d4e5f6..."
}
```

---

### List Sessions

Get all active sessions.

```
GET /sessions
```

**Response**

```json
{
  "sessions": [
    {
      "id": "a1b2c3d4...",
      "created_at": "2024-01-15T10:30:00Z",
      "last_activity": "2024-01-15T10:35:00Z"
    }
  ]
}
```

---

### Delete Session

End and remove a session.

```
DELETE /sessions/{id}
```

**Response**

```json
{
  "status": "deleted"
}
```

---

### Start Game

Begin gameplay for a session.

```
POST /sessions/{id}/start
```

**Request Body**

```json
{
  "mode": "vs_human"  // or "vs_computer"
}
```

**Response**

```json
{
  "status": "started",
  "state": { /* GameState object */ }
}
```

---

### Get Game State

Retrieve current game state.

```
GET /sessions/{id}/state
```

**Response**

```json
{
  "phase": "playing",
  "round": 1,
  "stars_collected": 5,
  "stars_per_round": 30,
  "players": [
    {
      "id": 1,
      "x": 100.5,
      "y": 500.0,
      "score": 10,
      "energy": 0.85,
      "on_home_base": false
    },
    {
      "id": 2,
      "x": 700.5,
      "y": 500.0,
      "score": 8,
      "energy": 0.92,
      "on_home_base": true
    }
  ],
  "stars": [
    {
      "id": "star-1",
      "x": 400.0,
      "y": 200.0,
      "radius": 20.0,
      "is_solid": false,
      "age": 3.5
    }
  ],
  "home_bases": [
    {
      "id": 1,
      "x": 0,
      "y": 520,
      "width": 100,
      "height": 80
    },
    {
      "id": 2,
      "x": 700,
      "y": 520,
      "width": 100,
      "height": 80
    }
  ]
}
```

---

### Move Player

Send movement input for a player.

```
POST /sessions/{id}/move
```

**Request Body**

```json
{
  "player_id": 1,
  "direction": "up"  // "up", "down", "left", "right", "stop"
}
```

**Response**

```json
{
  "status": "ok"
}
```

---

### Set Player Position

Set absolute position for a player (for mouse control).

```
POST /sessions/{id}/position
```

**Request Body**

```json
{
  "player_id": 1,
  "x": 250.5,
  "y": 300.0
}
```

**Response**

```json
{
  "status": "ok"
}
```

---

### Start New Round

Advance to the next round (after celebration).

```
POST /sessions/{id}/round
```

**Response**

```json
{
  "status": "ok",
  "round": 2
}
```

---

### Reset Game

Reset the game to initial state.

```
POST /sessions/{id}/reset
```

**Response**

```json
{
  "status": "ok"
}
```

---

### Get Configuration

Get the current game configuration.

```
GET /sessions/{id}/config
```

**Response**

```json
{
  "viewport_width": 800,
  "viewport_height": 600,
  "stars_per_round": 30,
  "initial_spawn_rate": 2.0,
  "min_spawn_rate": 0.3,
  "spawn_rate_decrement": 0.05,
  "base_depletion_rate": 0.03,
  "star_collection_value": 0.1,
  "player_size": 40,
  "star_size": 20,
  "home_base_width": 100,
  "home_base_height": 80
}
```

---

### Get Statistics

Get game statistics for the session.

```
GET /sessions/{id}/stats
```

**Response**

```json
{
  "games_played": 5,
  "player1_wins": 3,
  "player2_wins": 2,
  "total_stars_collected": 150,
  "high_score_player1": 85,
  "high_score_player2": 72
}
```

---

### Save Statistics

Persist statistics to disk.

```
POST /sessions/{id}/stats/save
```

**Response**

```json
{
  "status": "saved"
}
```

---

### Trigger Update

Force a game state update (for testing).

```
POST /sessions/{id}/update
```

**Request Body**

```json
{
  "delta_time": 0.033  // Time step in seconds
}
```

**Response**

```json
{
  "status": "updated"
}
```

## Error Responses

All endpoints may return error responses:

```json
{
  "error": "Session not found",
  "code": "SESSION_NOT_FOUND"
}
```

### Error Codes

| Code | Description |
|------|-------------|
| `SESSION_NOT_FOUND` | Invalid session ID |
| `INVALID_PLAYER` | Invalid player ID (must be 1 or 2) |
| `INVALID_DIRECTION` | Unknown movement direction |
| `GAME_NOT_STARTED` | Action requires game to be started |
| `INVALID_JSON` | Malformed request body |
| `SERVER_ERROR` | Internal server error |

## WebSocket (Planned)

A WebSocket endpoint is planned for real-time state updates:

```
WS /sessions/{id}/ws
```

This will provide:

- Real-time state push
- Lower latency input
- Event notifications

## Rate Limits

Currently no rate limits are enforced. For production deployments, consider adding rate limiting at the reverse proxy level.

## CORS

The server includes CORS headers allowing requests from any origin. For production, configure allowed origins appropriately.
