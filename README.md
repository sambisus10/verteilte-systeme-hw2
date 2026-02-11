# Texas Hold'em Poker Hand Evaluator

**Verteilte Systeme - HW2**

A distributed Texas Hold'em poker hand evaluator with probability calculator, deployed on Google Kubernetes Engine.

## Features

- **Hand Evaluation**: Determine the best 5-card hand from 2 hole cards + 5 community cards
- **Hand Comparison**: Compare two players' hands and determine the winner
- **Monte Carlo Simulation**: Estimate winning probability using Monte Carlo methods

## Architecture

```
┌─────────────────────┐         ┌──────────────────────┐
│   Flutter Web App   │  /api/* │   Go REST Backend    │
│   (nginx:80)        │────────>│   (:8080)            │
│                     │  proxy  │                      │
└─────────────────────┘         └──────────────────────┘
        │                                │
        │          GKE Cluster           │
        │        Namespace: hw2          │
        └────────────────────────────────┘
```

### Technology Stack

| Layer       | Technology                                |
|-------------|-------------------------------------------|
| Backend     | Go 1.22, REST API (net/http)              |
| Frontend    | Flutter/Dart (Web), Material 3            |
| API         | REST / JSON                               |
| Proxy       | Nginx (serves frontend + proxies API)     |
| Container   | Docker (multi-stage builds)               |
| Orchestration | Kubernetes (GKE)                        |

## Card Notation

Cards are represented as 2-character strings:
- **First character**: Suit — `H` (Hearts), `D` (Diamonds), `S` (Spades), `C` (Clubs)
- **Second character**: Rank — `2`-`9`, `T` (Ten), `J` (Jack), `Q` (Queen), `K` (King), `A` (Ace)

Examples: `HA` = Heart Ace, `S7` = Spade 7, `CT` = Club Ten

## REST API

### POST /api/evaluate

Evaluate the best 5-card hand from hole cards and community cards.

```json
// Request
{
  "holeCards": ["HA", "SA"],
  "communityCards": ["DK", "SK", "HK", "C2", "D3"]
}

// Response
{
  "bestHand": ["HK", "SK", "DK", "HA", "SA"],
  "handRank": "Full House"
}
```

### POST /api/compare

Compare two players' hands with shared community cards.

```json
// Request
{
  "communityCards": ["D6", "S9", "H4", "S3", "C2"],
  "player1HoleCards": ["SK", "CA"],
  "player2HoleCards": ["HA", "SQ"]
}

// Response
{
  "player1": { "bestHand": ["CA", "SK", "S9", "D6", "H4"], "handRank": "High Card" },
  "player2": { "bestHand": ["HA", "SQ", "S9", "D6", "H4"], "handRank": "High Card" },
  "result": "player1"
}
```

### POST /api/simulate

Run Monte Carlo simulation for winning probability.

```json
// Request
{
  "holeCards": ["HA", "SA"],
  "communityCards": [],
  "numPlayers": 4,
  "numSimulations": 10000
}

// Response
{
  "winProbability": 0.4523,
  "tieProbability": 0.0102,
  "loseProbability": 0.5375,
  "numSimulations": 10000
}
```

## Project Structure

```
├── backend/
│   ├── main.go                 # HTTP server with CORS
│   ├── go.mod
│   ├── Dockerfile
│   ├── poker/
│   │   ├── card.go             # Card, Suit, Rank types
│   │   ├── deck.go             # Deck with shuffle/deal
│   │   ├── hand.go             # Hand evaluation (5-card)
│   │   ├── evaluator.go        # Best hand finder (7-card)
│   │   ├── simulator.go        # Monte Carlo simulation
│   │   └── poker_test.go       # Comprehensive tests
│   └── api/
│       ├── handlers.go         # REST API handlers
│       └── models.go           # Request/Response types
├── frontend/
│   ├── lib/
│   │   ├── main.dart           # App entry point
│   │   ├── api_service.dart    # REST API client
│   │   ├── card_widget.dart    # Card display widgets
│   │   ├── evaluate_tab.dart   # Hand evaluation UI
│   │   ├── compare_tab.dart    # Hand comparison UI
│   │   └── simulate_tab.dart   # Monte Carlo UI
│   ├── Dockerfile
│   ├── nginx.conf
│   └── pubspec.yaml
├── k8s/
│   ├── namespace.yaml
│   ├── backend-deployment.yaml
│   ├── backend-service.yaml
│   ├── backend-hpa.yaml
│   ├── frontend-deployment.yaml
│   └── frontend-service.yaml
└── scripts/
    ├── deploy-hw2.sh
    └── cleanup-hw2.sh
```

## Local Development

### Backend

```bash
cd backend
go run main.go
# Server starts on http://localhost:8080

# Run tests
go test ./poker/ -v
```

### Frontend

```bash
cd frontend
flutter pub get
flutter run -d chrome --dart-define=BACKEND_URL=http://localhost:8080
```

## Deployment to GKE

```bash
# Deploy (reuses cluster from HW1)
./scripts/deploy-hw2.sh <your-project-id>

# Cleanup
./scripts/cleanup-hw2.sh
```

## Hand Rankings (Highest to Lowest)

1. **Royal Flush** — A, K, Q, J, 10 of the same suit
2. **Straight Flush** — Five consecutive cards of the same suit
3. **Four of a Kind** — Four cards of the same rank
4. **Full House** — Three of a kind plus a pair
5. **Flush** — Five cards of the same suit
6. **Straight** — Five consecutive cards
7. **Three of a Kind** — Three cards of the same rank
8. **Two Pair** — Two different pairs
9. **One Pair** — Two cards of the same rank
10. **High Card** — No combination; highest card plays
