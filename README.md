# Locator

This is a project I built to track planes in real-time. It grabs flight data from the OpenSky Network, saves it into a database, and then streams those updates directly to a map in your browser using WebSockets.

Just a heads up: I primarily made this project because I wanted to try out Golang and see how it handles real-time data ingestion. It is not hosted anywhere right now, so if you want to see it in action, you will have to run it locally. Also if you are wondering why only a small region is visible on the map, it is because I have set a bounding box to limit the area of interest as to not overload the free opensky api.

## What it does

- Fetches live flight data from the OpenSky API.
- Stores everything in PostgreSQL so we have a record of where planes have been.
- Uses Redis to pipe updates instantly from the backend to the frontend.
- Has a WebSocket server so your browser gets live updates without needing to refresh.
- Shows everything on a nice interactive map using MapLibre GL.
- Cleans up old data automatically so the database doesn't get too bloated.
- Only fetches data when someone is actually watching the map, which saves on API calls.

## How it works

The project is split into three main parts:

1. **The Ingestion Service** (`cmd/ingestion`): This is the part that does the heavy lifting. It talks to OpenSky, saves the data to Postgres, and tells Redis there is a new update. It also handles the boring stuff like database migrations and cleaning up old history.
2. **The WebSocket Server** (`cmd/websocket`): This acts as the middleman. It listens to Redis and pushes those plane updates out to anyone who has the web app open. It also tells the Ingestion service to start or stop polling based on whether anyone is actually connected.
3. **The Frontend** (`frontend/`): A React app that uses MapLibre GL to render a map. It connects to the WebSocket server and drops markers for all the planes it finds.

## Tech I used

### Backend
- **Go**: The core language for the services.
- **PostgreSQL**: Where the flight data lives.
- **Redis**: Used for the pub/sub messaging system.
- **Gorilla WebSocket**: For the real-time connection to the browser.

### Frontend
- **React & Vite**: For the UI.
- **TypeScript**: To keep the code clean and typed.
- **MapLibre GL**: For the map visualization.

## What you need to download

If you want to run this yourself, you will need to get a few things installed first:

- **Go (1.20 or newer)**: For the backend code. [Get it here](https://go.dev/dl/)
- **Node.js (18 or newer)**: For the frontend. [Get it here](https://nodejs.org/)
- **PostgreSQL**: To store the data. You can install it locally or use something like Neon. [Get it here](https://www.postgresql.org/download/)
- **Redis**: For the messaging between services. [Get it here](https://redis.io/download/) (or use Docker if you are on Windows).

## Getting it running

### 1. Grab the code
```bash
git clone <repository-url>
cd locator
```

### 2. Set up your environment
You will need a `.env` file in the root folder. You can copy the variables below and plug in your own details:

```env
DATABASE_URL=postgresql://user:password@host:port/dbname
REDIS_ADDR=localhost:6379
OPENSKY_URL=https://opensky-network.org/api
POLL_INTERVAL=15
OPENSKY_CLIENT_ID=your_client_id
OPENSKY_CLIENT_SECRET=your_client_secret
OPENSKY_LAMIN=5
OPENSKY_LAMAX=70
OPENSKY_LOMIN=-10
OPENSKY_LOMAX=100
```

### 3. Install dependencies
For the backend:
```bash
go mod download
```

For the frontend:
```bash
cd frontend
npm install
cd ..
```

### 4. Start everything up
You need to have three terminals open to run the whole stack:

Terminal 1 (Ingestion):
```bash
go run cmd/ingestion/main.go
```

Terminal 2 (WebSocket Server):
```bash
go run cmd/websocket/main.go
```

Terminal 3 (Frontend):
```bash
cd frontend
npm run dev
```

Once that's all going, just open `http://localhost:5173` in your browser.
