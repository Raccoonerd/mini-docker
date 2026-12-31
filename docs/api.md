# mini-docker API

Base URL: `http://127.0.0.1:8080`. All data is JSON.
Every error looks like this: `{"error": "message"}`

## Container object

```json
{
  "id": "a1b2c3",
  "command": ["sleep", "300"],
  "state": "running",
  "exit_code": null,
  "created_at": "2026-12-31T02:20:00+01:00"
}
```

- `state`: `running` or `exited`
- `exit_code`: `null` while the container is running, a number after it exits

## POST /containers
Creates and starts a new container.

Request body: `{"command": ["sleep", "300"]}`

- `201`: container started, returns the container object
- `400`: the body is not valid JSON, or `command` is missing or empty
- `500`: the container could not be started

## GET /containers
Returns every container, both running and exited.

- `200`: an array of container objects, `[]` if there are none

Returns every container, both running and exited, oldest first

## GET /containers/{id}
Returns the details of a single container.

- `200`: the container object
- `404`: container not found

## POST /containers/{id}/stop
Stops a running container. Sends SIGTERM first, then SIGKILL if the container is still running after 10 seconds.

- `204`: the container is not running (stopped now, or had already exited)
- `404`: container not found

## DELETE /containers/{id}
Removes an exited container from the list.

- `204`: container removed
- `404`: container not found
- `409`: the container is still running, stop it first

## Design decisions
- **POST returns 201, not 200**, because the request creates a new resource with its own ID.
- **Stopping an exited container returns 204**, because the client wanted it not to run, and it is not running. The container may also exit on its own just before the request arrives, and that is not the client's mistake.
- **DELETE on a running container returns 409**, because an accidental request should not kill a working process. Removing it takes two deliberate steps: stop, then delete.
- **There is one `exited` state**, because `exit_code` already tells how the container ended.

