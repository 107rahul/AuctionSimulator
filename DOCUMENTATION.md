# Auction Simulator (Go + Echo)

This project simulates multiple auctions running concurrently using the **Echo** framework in **Golang**.  
Each auction collects bids from 100 simulated bidders and declares a winner after a timeout.

---

## Objective

- Run **40 auctions concurrently**
- Each auction has **20 attributes**
- **100 bidders** can respond with random bids
- Auction ends after a **timeout**
- Winner is the **highest bidder**
- Measure total time taken from start to end of all auctions

---

## Tech Stack

- **Go (Golang)**
- **Echo Framework**
- **Goroutines & Channels** (for concurrency)
- **sync.WaitGroup** (to wait for all auctions)
- **time** package (for measuring execution)

---

## Project Structure

```
.
├── main.go                             # Entry point
├── controllers/auction_controller.go   # Handles API requests
├── services/auction_service.go         # Business logic for auctions
├── models/auction.go                   # Auction and bidder data structures
├── routes/auction_routes.go            # Defines API endpoints
├── utils/auction_resource.go           # Resource management helpers
├── go.mod
├── go.sum
└── DOCUMENTATION.md
```

**Descriptions:**

- `main.go` → Initializes Echo server and routes  
- `controllers/` → Handles API endpoints and responses  
- `services/` → Contains auction simulation logic  
- `models/` → Defines auction and bidder structures  
- `routes/` → Links API endpoints to controllers  
- `utils/` → Resource standardization and helper functions  

---

## How to Run

```bash
go mod tidy
go run main.go
```

Open browser or Postman:

```
GET http://localhost:8080/simulate
```

This will start all auctions and return results in JSON.

---

## API Endpoint

| Method | Endpoint    | Description                       |
|--------|------------|-----------------------------------|
| GET    | /simulate  | Starts all auctions and returns results |

---

## How It Works

1. **Client/API Call** → Sends GET request to `/simulate`  
2. **Auction Controller** → Receives request and calls Auction Service  
3. **Auction Service** → Starts 40 auctions concurrently using goroutines  
4. **RunAuction (per auction)**  
   - Spawns 100 bidder goroutines  
   - Each bidder randomly decides to place a bid  
   - Bids are sent through a **channel**  
   - Auction closes after **timeout**, highest bid wins  
5. **Combine Results** → Aggregates results from all auctions  
6. **Return JSON Response** → Sent back to the client  

---

### Flow Diagram

```text
Client/API Call
       │
       ▼
Auction Controller (/simulate)
       │
       ▼
Auction Service (SimulateAuctions)
       │
       ├─▶ Loop for each auction (concurrent)
       │       │
       │       ▼
       │   RunAuction (per auction)
       │       │
       │       ├─▶ Spawn 100 bidder goroutines
       │       │       └─▶ Each bidder may place a bid
       │       │
       │       └─▶ Collect bids via channel
       │
       ▼
Combine auction results
       │
       ▼
Return JSON response
```

---

## Concurrency & Resource Management

- **Goroutines:** Handle multiple auctions and bidders concurrently  
- **Channels:** Safely collect bids from multiple bidders  
- **WaitGroup:** Ensures all auctions complete before returning results  
- **Resource Standardization:** Suggests number of auctions based on **vCPU** and **RAM** to prevent system overload  

---

## Example JSON Response

```json
{
    "auctions_count": 40,
    "bidders_count": 100,
    "total_duration_ms": 3015,
    "per_auction_results": [
        {
            "auction_id": 3,
            "winner_id": 76,
            "winner_bid": 924.4571167592301,
            "total_bids": 58,
            "duration_ms": 3015,
            "closed_at": "2025-10-04T14:49:40.933216+05:30",
            "started_at": "2025-10-04T14:49:37.918076+05:30"
        },
        ...
        ],
    "resource_normalized": "vCPUs=8, RAM_MB=8192, scale=1.50, suggested_auctions=60",
    "started_at": "2025-10-04T14:49:37.917927+05:30",
    "completed_at": "2025-10-04T14:49:40.933447+05:30",
    "total_bids_collected": 2387
}
```

---

