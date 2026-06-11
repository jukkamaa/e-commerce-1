# Starting the stack:
In project root folder:
```
docker compose up --build

or

docker compose up
```

# Shutdown the stack:
```
docker compose stop

or remove containers

docker compose down
```

# Accessing database:
```
docker exec -it ecommerce-postgres psql -U app -d app
```


# logs

```
cd infra
docker compose logs api | grep "Redirecting to" | tail -n 1
```


# Adding data to database:

```cat backend/tests/product_test.sql | docker exec -i ecommerce-postgres psql -U app -d app
```


# Addtional install to the system:

jq for unit testing purposes


# Mailpit access
```
http://localhost:8025/
```

# Test access
Running test manually in the container:
```
docker compose exec api go test -v ./...
```

Running test in host:
(POSTGRES_PORT must be set to 5433 to avoid conflict with the container's Postgres)
```
cd backend
POSTGRES_PORT=5433 go test -v ./...
```