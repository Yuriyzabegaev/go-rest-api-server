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