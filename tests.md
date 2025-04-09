# Tests

## Register

```bash
curl -X POST http://localhost:8080/users/register \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example1.com", "password": "Password123"}'
```

## Login

```bash
curl -X POST http://localhost:8080/users/login \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example1.com", "password": "Password123"}'
```