This repo is a simple REST API server on GO, which I built during a recreational programming session following the tutorial at [Boot.dev](https://www.boot.dev/courses/learn-http-servers-golang).

The API allows creation of users, which can post short messages -- "chirps". One can see other users' chirp without authorization, but posting or editing requires authorization. 

# Features
* Postgresql database integration
* Migrations with [Goose](https://github.com/pressly/goose)
* Type-safe SQL with [csql](https://sqlc.dev)
* Hashing passwords, not storing raw passwords in the database
* Authetication with email and password
* JWT to authentify logged in users
* Refresh token to renew JWT 
* Unit tests for the `auth` sub-package

# How to run it
1. Create the `.env` file and fill in the environmental variables based on `.env.example` file.
2. Install the dependencies: 
```
go install github.com/pressly/goose/v3/cmd/goose@latest
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
``` 
3. Create a postgres database.
4. Run migrations:
```
cd sql/schema
goose postgres $DB_CONNECTION up
```
5. Generate SQL bindings in Go:
```
sqlc generate
```
6. Run the server:
```
go run .
```

# Documentation

The web endpoints are described [here](./docs/Endpoints.md).
