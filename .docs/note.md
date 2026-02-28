## Certificate

```bash
openssl req -x509 -newkey rsa:4096 -keyout certs/server.key -out cert/server.crt -days 365 -nodes
```

## Private & Public Key Pair

```bash
openssl genrsa -out private.pem 2048
```

```bash
openssl rsa -in private.pem -pubout -out public.pem
```

## Migrations

- Create new migration sequence:

```bash
migrate create -ext sql -dir .migrations -seq create_users
```

- Migrate on OS database:

```bash
migrate -database "postgres://postgres:postgres@localhost:5432/auth_db?sslmode=disable" -path .migrations up
```

- Migrate on Docker:

```bash
docker run --rm --network go-microservices_default -v ${PWD}/.migrations:/migrations migrate/migrate -path=/migrations -database "postgres://postgres:postgres@postgres:5432/auth_db?sslmode=disable" up
```

## Deploy

```bash
docker compose up -d --build
```

```bash
docker compose up -d --build --scale auth=3 --scale resource=3
```

## Endpoints

### Auth-Server

- https://{host}:{port}/login

### Resource-Server

- https://{host}:{port}/me
