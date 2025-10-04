# Auction Simulator (Go + Echo)

This project simulates multiple auctions running concurrently using the **Echo** framework in **Golang**.

---

## How to Run

```bash
go mod tidy
go run main.go
```

Then open your browser or Postman:

```
GET http://localhost:8080/simulate
```

---

## API Endpoints

| Method | Endpoint  | Description                             |
| ------ | --------- | --------------------------------------- |
| GET    | /simulate | Starts all auctions and returns results |

---

## Documentation

For detailed documentation, architecture, and flow, see [DOCUMENTATION.md](DOCUMENTATION.md).

---

## Author

Rahul Kumar Yadav
