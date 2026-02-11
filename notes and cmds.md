# Starting the stack:
New command:
```
docker compose --env-file infra/env/.env -f infra/compose.yaml up -d --build

```


Old command:
```
./infra/scripts/dev.sh
```

# Shutdown the stack:
```
docker compose -f infra/compose.yaml --env-file infra/env/.env down
```



# logs

```
cd infra
docker compose logs api | grep "Redirecting to" | tail -n 1
```