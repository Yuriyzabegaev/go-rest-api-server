# Endpoints of the server

### `GET /app`

Serves the static content.

## REST API endpoints

### `GET /api/healthz`

Returns 200 is the serice is healthy.

### `POST /api/users`
Creates a user.

Body:
* `email` must be a valid user email. Not validated so far tho.
* `password` must be a valid user password. Also not validated.

Returns: Status code `201` if successful.
* `id`
* `created_at`
* `updated_at`
* `email`
* `is_chirpy_red`

### `POST /api/login`
Authentifies a user.

Body:
* `email`
* `password`

Returns:
* `id`
* `created_at`
* `updated_at`
* `email`
* `is_chirpy_red`
* `token` JWT, valid for 1 hour.
* `refresh_token` valid for 60 days.

### `PUT /api/users`
Updates the user email and password.

Headers:
* `Authorization`: `Bearer {token}`

Body:
* `email`
* `password`

Returns:
* `id`
* `created_at`
* `updated_at`
* `email`
* `is_chirpy_red`

### `POST /api/refresh`
Use a refresh token to renew the JWT.

Headers:
* `Authorization`: `Bearer {refresh_token}`

Returns:
* `token` JWT, valid for 1 hour.

### `POST /api/revoke`
Revokes the refresh token.

Headers:
* `Authorization`: `Bearer {refresh_token}`

Returns: status code `204` if successful.

### `GET /api/chirps`
List the chirps.

Parameters:
* `author_id`: only return the chirps of the corresponding author, optional.
* `sort`: either `asc` or `desc`, optional.

Returns: array of the following:
* `id`
* `created_at`
* `updated_at`
* `body`
* `user_id`

### `GET /api/chirps`
List chirps.

Parameters:
`author_id`: only return the chirps of the corresponding author.

Returns: array of the following:
* `id`
* `created_at`
* `updated_at`
* `body`
* `user_id`

### `POST /api/chirps`
Creates a chirps.

Headers:
* `Authorization`: `Bearer {token}`

Returns: Status code `201` if successful.
* `id`
* `created_at`
* `updated_at`
* `body`
* `user_id`

### `GET /api/chirps/{chirp_id}`
Get a particular chirp

Returns:
* `id`
* `created_at`
* `updated_at`
* `body`
* `user_id`

### `DELETE /api/chirps/{chirp_id}`
Deletes a chirps.

Headers:
* `Authorization`: `Bearer {token}`

Returns: Status code `204` if successful.

### `GET /api/polka/webhooks`
An endpoint for confirming payments.

Headers:
* `Authorization`: `ApiKey {token}`

Returns: Status code `204` if successful.


## Miscellaneous

`GET /admin/metrics` returns a page with metrics information. 

`POST /admin/reset` resets the whole database contents.