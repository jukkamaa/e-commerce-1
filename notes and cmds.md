# Starting the stack:
New command:
```
docker compose --env-file .env up -d --build

```


Old command:
```
./infra/scripts/dev.sh
```

# Shutdown the stack:
```
docker compose --env-file .env down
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