# Obsidian RAG Plugin

Chat with your Obsidian vault using **retrieval-augmented generation (RAG)**.

This repository contains:

- **Obsidian desktop plugin** (TypeScript, bundled with esbuild)
- **Local backend** (Go) that indexes your vault into a local vector store and streams responses from an OpenAI-compatible LLM endpoint (LM Studio by default)

## What you get

- **A dedicated chat view** (“RAG Chat”) that opens in the right sidebar.
- **Multi-turn chat** (conversation history is sent to the backend each request).
- **Streaming responses** from the backend.
- **Local indexing** of your Markdown notes into a persistent vector store (backend).
- **Configurable backend URL** in **Settings → Obsidian RAG Plugin**.

## Architecture (high level)

- The plugin UI sends `POST /chat` to the backend configured in settings (`backendUrl`, default `http://localhost:8000`).
- The backend:
  - scans your vault for Markdown files (`.md`, `.markdown`), chunks them, and embeds them
  - stores embeddings in a local persistent vector DB
  - retrieves relevant chunks for each user message and injects them as `[CONTEXT] ... [END CONTEXT]` blocks
  - streams the model output back to the plugin as plain text

## Requirements

- **Obsidian desktop** (this plugin is desktop-only today)
- **Node.js** (current LTS recommended) + **pnpm**
- **Go** (for the backend)
- **An OpenAI-compatible LLM endpoint**
  - Recommended: **LM Studio** running locally with its OpenAI-compatible server enabled (default base URL: `http://localhost:1234/v1`)

## Quickstart (local LM Studio)

### 1) Start LM Studio’s server

- Enable LM Studio’s **OpenAI-compatible server**.
- Ensure the server is reachable at `http://localhost:1234/v1`.
- Load/download models that match (or update the backend flags to match your setup):
  - **Embedding model** (default): `text-embedding-nomic-embed-text-v2`
  - **Generation model** (default): `meta-llama-3.1-8b-instruct`

### 2) Run the backend

From this repo:

```bash
cd backend
go run . serve --obsidian-vault-path "/absolute/path/to/your/Vault"
```

Useful flags:

```bash
go run . serve \
  --addr ":8000" \
  --api-base-url "http://localhost:1234/v1" \
  --embedding-model "text-embedding-nomic-embed-text-v2" \
  --generation-model "meta-llama-3.1-8b-instruct"
```

Health check:

```bash
curl http://localhost:8000/health
```

### 3) Build the plugin

From the repo root:

```bash
pnpm install
pnpm run build
```

### 4) Install into your vault for testing

Copy these release artifacts into:

`<Vault>/.obsidian/plugins/<plugin-id>/`

- `main.js`
- `manifest.json`
- `styles.css` (optional)

The current plugin id is in `manifest.json` as `obsidian-rag-plugin`, so your folder should typically be:

`<Vault>/.obsidian/plugins/obsidian-rag-plugin/`

Reload Obsidian and enable the plugin in **Settings → Community plugins**.

### 5) Configure the backend URL

In **Settings → Obsidian RAG Plugin**, set:

- **Backend URL**: `http://localhost:8000`

The “RAG Chat” view should open automatically on launch.

## Usage

- Type your message in the chat textarea and press **Send**.
- Shortcut: **Cmd/Ctrl + Enter** sends a message.
- Use the **+** button to start a new chat (clears local UI history).

## Data, privacy, and security notes

- **Vault access**: the backend reads Markdown files from the vault path you pass via `--obsidian-vault-path`.
- **What gets sent to the model**: your prompt, your chat history, and retrieved note chunks (as `[CONTEXT]` blocks).
- **Local by default (recommended)**: when using LM Studio locally, your data stays on your machine.
- **If you point `--api-base-url` to a remote provider**, note content may be transmitted to that provider. Only do this if you understand and accept the privacy implications.
- **No telemetry**: this repo does not include analytics/telemetry code.

## Known limitations (current)

- **Desktop-only**: the plugin uses desktop-only assumptions and is marked `isDesktopOnly: true`.
- **Backend persistence path**: the backend currently persists its index under:
  - `<Vault>/.obsidian/plugins/ObsidianRAG/index`
  - If your plugin folder name differs, you may want to adjust this in code (see `backend/internal/server/server_cmd.go`).
- **Simple watcher**: the backend uses periodic rescans (not filesystem events).

## Development

### Plugin (TypeScript)

```bash
pnpm install
pnpm run dev
```

### Backend (Go)

```bash
cd backend
go run . serve --obsidian-vault-path "/absolute/path/to/your/Vault"
```

## Contributing

Issues and pull requests are welcome. If you’re proposing a behavioral change, please include:

- a short description of the desired UX
- how you tested it (vault size, LM Studio model, OS)

## License

See `LICENSE`.
