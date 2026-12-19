<p align="center">
  <img src="frontend/public/logo.svg" width="90" alt="MQTT Dashboard Logo" />
</p>

<h1 align="center">MQTT Dashboard</h1>

<p align="center">
  <strong>The lightweight, self-hosted MQTT dashboard & topic explorer for IoT developers.</strong><br>
  Single binary • Embedded SQLite • Zero external dependencies
</p>

<p align="center">
  <a href="https://mqtt-dashboard.apps.joff.sh" target="_blank" rel="noopener noreferrer">
    <img src="https://img.shields.io/badge/🚀_Live_Demo-mqtt--dashboard.apps.joff.sh-00b4d8?style=for-the-badge" alt="Live Demo" />
  </a>
</p>

<p align="center">
  <a href="https://github.com/jmischler72/mqtt-dashboard/stargazers"><img src="https://img.shields.io/github/stars/jmischler72/mqtt-dashboard?style=flat-square&logo=github&color=gold" alt="GitHub Stars"></a>
  <a href="https://github.com/jmischler72/mqtt-dashboard/releases"><img src="https://img.shields.io/github/v/release/jmischler72/mqtt-dashboard?style=flat-square" alt="GitHub Release"></a>
  <a href="https://github.com/jmischler72/mqtt-dashboard/pkgs/container/mqtt-dashboard"><img src="https://img.shields.io/badge/docker-ghcr.io-blue?style=flat-square&logo=docker" alt="Docker Image"></a>
  <a href="https://github.com/jmischler72/mqtt-dashboard/blob/main/LICENSE.txt"><img src="https://img.shields.io/github/license/jmischler72/mqtt-dashboard?style=flat-square" alt="License"></a>
</p>

<p align="center">
  <img src="assets/dashboard-page.png" alt="MQTT Dashboard Screenshot" width="49%" />
  <img src="assets/explorer-page.png" alt="MQTT Explorer Screenshot" width="49%" />
</p>

---

## ⚡ Why MQTT Dashboard?

Existing tools are either **purely ephemeral topic viewers** (where configurations vanish between sessions) or **heavyweight platforms** (Grafana, Home Assistant) requiring separate databases and complex setups.

**MQTT Dashboard** combines the best of both worlds:

- 🌲 **Explore & Inspect**: Collapsible MQTT topic trees, wildcard subscriptions (`+`, `#`), live numeric graphs, and searchable SQLite history.
- 🎛️ **Monitor & Control**: Drag-and-drop customizable dashboards with Gauges, Toggles, Sliders, Real-time Logs, Inputs, Buttons, and Logic automations.
- 🤖 **AI-Powered via MCP**: Built-in Model Context Protocol server. Connect Claude Desktop, Cursor, or Antigravity to inspect live broker telemetry, deduce payload schemas, and generate complete dashboards in seconds.
- 🔄 **Bidirectional Payload Shaping**: Automatically extract nested JSON fields (`telemetry.temp`), match textual stencils (`temp={value}`), or publish formatted templates with `{value}` chips.
- ⏰ **Automated Cron Jobs**: Schedule recurring publishes or sensor polling routines directly from dashboard panels.
- 🔒 **Production Security**: Optional built-in web authentication (login page & session cookies) and MCP token protection for public or shared instances, plus multi-broker TCP, TLS/SSL, and mutual TLS (mTLS).
- 📦 **Zero-Config Deployment**: Single self-contained Go binary with embedded SQLite and React UI. No external database or Redis needed.

> 🚀 **[Try the Live Demo without installing](https://mqtt-dashboard.apps.joff.sh)**

---

## 🚀 Quick Start

### 🖥️ Option A: Desktop App (Windows, macOS, Linux)

Download the native desktop app from **[GitHub Releases](https://github.com/jmischler72/mqtt-dashboard/releases)** — zero open ports by default, native file pickers, and on-demand localhost MCP:

- **Windows**: `mqtt-dashboard_<version>_windows_<amd64|arm64>-setup.exe` (installer) or portable `.exe`
- **macOS**: `mqtt-dashboard_<version>_darwin_universal.dmg` (Apple Silicon & Intel)
- **Linux**: `mqtt-dashboard_<version>_linux_<amd64|arm64>.AppImage` or `.deb`

Data is stored automatically in your OS user config directory (`%APPDATA%\mqtt-dashboard`, `~/Library/Application Support/mqtt-dashboard`, or `~/.config/mqtt-dashboard`).

---

### 🐳 Option B: Docker (Self-Hosted)

Run the lightweight container and connect to your broker via the web UI:

```bash
docker run -d \
  --name mqtt-dashboard \
  --restart unless-stopped \
  -p 8080:8080 \
  -v mqtt_data:/app/data \
  ghcr.io/jmischler72/mqtt-dashboard:latest
```

*(Or use Docker Compose: `docker compose -f docker/doc/docker-compose.yml up -d`)*

---

### 📦 Option C: Standalone Server Binary (Linux, macOS, Windows)

No Docker or Node.js required. Download the headless `mqtt-dashboard-server` archive for your platform from **[GitHub Releases](https://github.com/jmischler72/mqtt-dashboard/releases)** and run:

```bash
# Example for Linux / macOS
./mqtt-dashboard-server
```

Open **[http://localhost:8080](http://localhost:8080)** and start building!

---

> 🔐 **Exposing publicly?** Pass `-e MQTT_DASHBOARD_AUTH_PASSWORD=your-secret` (and optionally `-e MQTT_DASHBOARD_AUTH_USERNAME=admin`) to protect the web UI, APIs, WebSockets, and MCP endpoint behind a login page. See [Web Authentication](docs/configuration.md#web-authentication--public-exposure) for details.

> 🛠️ **More Deployment & Developer Options:**
>
> - **[All-in-One Compose with Mosquitto](docker/doc/docker-compose.with-broker.yml)** — Launch a complete test stack with an integrated broker (`docker compose -f docker/doc/docker-compose.with-broker.yml up -d`).
> - **[Building from Source](docs/building-from-source.md)** — Instructions to compile the standalone binary or build the Docker container locally.
> - **[Configuration & Seeding Guide](docs/configuration.md)** — Custom ports, storage paths, reverse-proxy sub-paths, and broker/dashboard auto-seeding.
> - **[systemd & Reverse-Proxy Guide](docs/systemd-apache-deployment.md)** — Production deployment as an unprivileged Linux service behind Apache.

---

## 🎛️ Dashboard Panels

| Panel | Type | Description |
| --- | --- | --- |
| **Gauge** | Monitor | Radial, bar, or numeric display with nested JSON path extraction (`data.temp`) |
| **Graph** | Monitor | Live time-series charts plotted from message history with wildcard multi-series |
| **Log** | Monitor | Live streaming message feed with persistent history, QoS badges, and date formatting |
| **Broker Stats** | Monitor | Live broker telemetry, memory usage, client counts, and `$SYS` metrics |
| **Toggle** | Control | On/off switch with separate read/write shapes (Zigbee2MQTT, Tasmota, Shelly) |
| **Slider** | Control | Range slider for brightness, setpoints, or volume with value interpolation |
| **Button** | Control | One-click message publish with optional confirmation modal |
| **Input** | Control | Interactive text input to publish ad-hoc payloads to any topic |
| **Cron** | Automation | Scheduled recurring publisher with visual schedule builder and countdown |
| **Logic** | Automation | Reactive rule triggers with payload conditions and automated actions |
| **Image / Markdown / Separator** | Visual | Static assets, rich documentation cards, and layout organization dividers |

---

## 🤖 AI-Powered Dashboard Generation (MCP)

MQTT Dashboard features a built-in **[Model Context Protocol (MCP)](https://modelcontextprotocol.io/)** server. Instead of clicking and typing out dozens of panels manually, you can connect your favorite AI assistant (**Claude Desktop**, **Cursor**, **Antigravity**, **OpenHands**, **Cline**, etc.) to inspect live broker telemetry and generate complete dashboards automatically in seconds.

```
┌─────────────────┐       ┌──────────────────────┐       ┌────────────────────────┐
│  Explore Topics │ ────► │ Inspect Raw Payloads │ ────► │ Auto-Generate Layout   │
│ (explore_topics)│       │(sample_topic_payload)│       │   (create_dashboard)   │
└─────────────────┘       └──────────────────────┘       └────────────────────────┘
         │                           │                                │
  Discovers active            Extracts nested JSON             Computes non-overlapping
  sensor & device topics      paths and value ranges           12-column grid placement
```

### 💬 Just Ask Your AI:
> *"Inspect my MQTT broker topics and build an energy monitoring dashboard with power gauges, daily usage graphs, and breaker toggles."*
>
> *"Look at the Zigbee2MQTT climate sensors on broker #1 and generate a clean living room dashboard with temperature alerts."*
>
> *"Add a real-time message log for `alerts/#` to my 'Factory Floor' dashboard."*

### 🚀 Quick Setup

Enable MCP via the toggle in **Settings** (`/config`), via `MQTT_DASHBOARD_MCP_ENABLED=true`, or in `config.toml` (`[mcp] enabled = true`). To require token authentication, set `MQTT_DASHBOARD_MCP_TOKEN` (when web authentication is enabled, `MQTT_DASHBOARD_AUTH_PASSWORD` is enforced automatically).

Then add the server to your MCP client config (e.g. `claude_desktop_config.json`, `.cursor/mcp.json`):

```json
{
  "mcpServers": {
    "mqtt-dashboard": {
      "url": "http://localhost:8080/mcp"
    }
  }
}
```

*(If token or web authentication is enabled, include `"headers": { "Authorization": "Bearer <token>" }`.)*

👉 **Read the complete [MCP Server & AI Guide](docs/mcp-server.md)** for detailed client setup recipes, the 10 exposed tools reference, and stdio workflows.

---

## 🏗️ Architecture

```
┌──────────────────────────┐         ┌──────────────────────┐
│   React Frontend (SPA)   │◄──WS──► │    Go Backend        │
│   Vite + Tailwind CSS +  │◄──API─► │    Single Binary     │
│   DaisyUI                │         │    (Chi Router)      │
└──────────────────────────┘         └──────────┬───────────┘
                                                │
                                     ┌──────────┴───────────┐
                                     │                      │
                              ┌──────▼──────┐    ┌──────────▼──────────┐
                              │   SQLite    │    │  MQTT Brokers (N)   │
                              │  (layouts,  │    │  TCP / TLS / Auth   │
                              │   configs,  │    └─────────────────────┘
                              │   history)  │
                              └─────────────┘
                                     ▲
                                     │ MCP (HTTP / SSE / Stdio)
                              ┌──────┴──────┐
                              │  AI Agents  │
                              │  (Claude,   │
                              │   Cursor,   │
                              │ Antigravity)│
                              └─────────────┘
```

The Go binary serves the embedded React build directly, routing REST API calls, WebSocket streams, MCP tool calls, and MQTT client connections from a single port (`:8080`).

---

## 📚 Documentation

Deep-dive architecture and development guides are available in the [`docs/`](docs/) directory:

- 🤖 **[MCP Server & AI Integration Guide](docs/mcp-server.md)** — Model Context Protocol endpoints, tool reference, AI workflows, and client configuration.
- 📘 **[Payload Shaping & Template Guide](docs/payload-shaping.md)** — Dynamic value extraction, loose JSON parsing, and device examples (Zigbee2MQTT, Tasmota, Shelly).
- 🛠️ **[Panel Architecture & Developer Guide](docs/panel-development-guide.md)** — Anatomy of `PanelDefinition`, UI primitives, validation rules, and step-by-step panel creation tutorial.
- ⚙️ **[Configuration & Seeding Guide](docs/configuration.md)** — Two-tier runtime configuration (env vars, TOML), web authentication, declarative `seed.json` schema, and GitOps provisioning.
- 🚀 **[Native & Reverse-Proxy Deployment Guide](docs/systemd-apache-deployment.md)** — Systemd service configuration, reverse proxy setup (Apache/Nginx), and sub-path routing.
- ⏰ **[Automations & Cron Engine](docs/automations-and-scheduler.md)** — In-memory scheduling with `gocron v2`, origin attribution, toggle APIs, and retention pruning.
- 🔌 **[WebSocket Protocol Specification](docs/websocket-protocol.md)** — Wire protocol frames, topic subscription multiplexing, and client backpressure.
- 🔐 **[Authentication & TLS Guide](docs/auth-and-tls.md)** — Plain TCP, TLS/SSL, mutual TLS (mTLS), and local test broker matrices.
- 🏗️ **[Backend Broker Workflow](docs/backend-broker-workflow.md)** & **[Publish Correlation Engine](docs/publish-correlation-engine.md)** — Concurrency and message origin attribution.

---

## 🛠️ Tech Stack

- **Frontend**: React 19, TypeScript, Vite, Tailwind CSS v4, DaisyUI v5, react-grid-layout
- **Backend**: Go 1.27, Chi Router, Eclipse Paho MQTT
- **Database**: SQLite (pure Go via `modernc.org/sqlite`, WAL mode)
- **Scheduling & Realtime**: `gocron v2`, Gorilla WebSocket
- **Deployment**: Single binary, Alpine Docker container (`ghcr.io/jmischler72/mqtt-dashboard`)

---

## 📄 License

Distributed under the [GPL-3.0 License](LICENSE.txt).

If you find MQTT Dashboard useful, **please consider giving it a ⭐ on GitHub!**
