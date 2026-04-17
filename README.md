```
cd sql/schema
goose postgres $DB_CONNECTION down
```

```
sqlc generate
```

```
go run .
```


# Some curl requests I use for manual testing

```
curl -X POST http://localhost:8080/api/validate_chirp -d '{
  "body": "This is a kerfuffle opinion I need to share with the world"
}' | jq

curl -X POST http://localhost:8080/api/users -d '{
  "email": "user@example.com"
}' | jq

curl -X POST http://localhost:8080/admin/reset -d '{
  "email": "user@example.com"
}' | jq

curl http://localhost:8080/chirps/ | jq

```

See `/docs/Endpoints.md`.