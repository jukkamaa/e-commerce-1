# Starting the stack:
```
./infra/scripts/dev.sh
```

# Shutdown the stack:
```
docker compose -f infra/compose.yaml --env-file infra/env/.env down
```