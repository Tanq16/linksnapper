<div align="center">
  <img src=".github/assets/logo.svg" alt="LinkSnapper Logo" width="200">
  <h1>LinkSnapper</h1>

  <a href="https://github.com/tanq16/linksnapper/actions/workflows/release.yaml"><img alt="Build Workflow" src="https://github.com/tanq16/linksnapper/actions/workflows/release.yaml/badge.svg"></a>&nbsp;<a href="https://hub.docker.com/r/tanq16/linksnapper"><img alt="Docker Pulls" src="https://img.shields.io/docker/pulls/tanq16/linksnapper"></a>&nbsp;<a href="https://github.com/tanq16/linksnapper/releases"><img alt="GitHub Release" src="https://img.shields.io/github/v/release/tanq16/linksnapper"></a><br><br>
  <a href="#features">Features</a> &bull; <a href="#screenshots">Screenshots</a> &bull; <a href="#installation">Installation</a> &bull; <a href="#usage">Usage</a> &bull; <a href="#tips-and-notes">Tips & Notes</a>
</div>

---

`LinkSnapper` is a sleek and minimalist bookmark and note manager designed for homelab and developer use. It keeps sticky notes, quick-access bookmarks, and a saved-link library as distinct, purpose-built surfaces, with hierarchical categories, live fuzzy search, and a soothing Catppuccin Mocha UI. Available as multi-platform binaries and a multi-architecture container image.

## Motivation

There are numerous bookmark managers available, and they're great. My personal favorites are Karakeep and Linkwarden. I also wanted a significantly simpler format of links to create a shareable repository from my bookmarks and take quick markdown notes. LinkSnapper was created to be that lightweight, no-nonsense manager that just works.

## Features

### Core Surfaces

- **Sticky Notes**: Quick Markdown notes and snippets with interactive task list checkboxes (`- [ ]` / `- [x]`), Catppuccin color swatches, quick-copy to clipboard, and an expanded preview modal.
- **Bookmarks**: Quick-access homelab and developer shortcuts with slash-path folders (`Homelab/Infra`), customizable Lucide icons, and Catppuccin color badges.
- **Resources**: Comprehensive saved-link library with a multi-level hierarchical path tree sidebar, draggable sidebar resize divider, background health status indicators, and fuzzy search across name, description, URL, and category.
- **Settings**: Simple, portable JSON export and import for all three surfaces (notes, bookmarks, resources).

### Design & Architecture

- **Catppuccin Mocha UI**: Modern dark theme built with Tailwind CSS, JetBrains Mono, Inter, and Lucide icons.
- **Fluid Multi-Column Grid**: Responsive layout scaling seamlessly from mobile viewports up to 5-column layouts on ultra-wide desktop monitors.
- **Flat File Storage**: Zero database setup required. Notes are stored in `data/notes.yaml`, bookmarks in `data/bookmarks.yaml`, and resources in `data/links.json`.
- **Single Process**: Lightweight Go backend with embedded static assets compiled into a single zero-dependency binary.

## Screenshots

### Bookmarks (Quick-Access Destinations)

| Desktop View | Mobile View |
| :---: | :---: |
| <img src="assets/bookmarks-desktop.png" alt="Bookmarks Desktop View" width="100%" /> | <img src="assets/bookmarks-mobile.png" alt="Bookmarks Mobile View" width="100%" /> |

### Sticky Notes (Markdown & Snippets)

| Desktop View | Mobile View |
| :---: | :---: |
| <img src="assets/notes-desktop.png" alt="Sticky Notes Desktop View" width="100%" /> | <img src="assets/notes-mobile.png" alt="Sticky Notes Mobile View" width="100%" /> |

### Resources (Saved Link Library)

| Desktop View | Mobile View |
| :---: | :---: |
| <img src="assets/resources-desktop.png" alt="Resources Desktop View" width="100%" /> | <img src="assets/resources-mobile.png" alt="Resources Mobile View" width="100%" /> |

## Installation

### Docker (Recommended)

```bash
docker pull tanq16/linksnapper:main
```

```bash
docker run -d \
  --name linksnapper \
  -p 8080:8080 \
  -v linksnapper_data:/app/data \
  tanq16/linksnapper:main
```

### Docker Compose

```yaml
version: "3.8"
services:
  linksnapper:
    image: tanq16/linksnapper:main
    container_name: linksnapper
    restart: unless-stopped
    ports:
      - "8080:8080"
    volumes:
      - ./data:/app/data
```

### Binary & Building from Source

You can download prebuilt binaries from [GitHub Releases](https://github.com/Tanq16/linksnapper/releases). To compile from source:

```bash
git clone https://github.com/tanq16/linksnapper.git
cd linksnapper
make build
# or: go build -o linksnapper .
```

Run the compiled binary:

```bash
./linksnapper serve
```

## Usage

Access the web interface in your browser at `http://localhost:8080/`.

> [!NOTE]
> LinkSnapper has no built-in authentication by design. For remote access, place it behind a reverse proxy (such as Nginx Proxy Manager, Traefik, or Caddy) with authentication or keep it on a private VPN/Tailscale network.

### `linksnapper serve`

Starts the web server:

```bash
linksnapper serve -p 8080 -H 0.0.0.0 -d ./data
```

**Flags:**
- `-p, --port` - Port to listen on (default: `8080`)
- `-H, --host` - Host to bind to (default: `0.0.0.0`)
- `-d, --data` - Data directory for storage (default: `data`)

### REST API

#### Sticky Notes (`notes.yaml`)

```bash
# List all notes
curl http://localhost:8080/api/notes

# Create note
curl -X POST http://localhost:8080/api/notes \
  -H "Content-Type: application/json" \
  -d '{"content":"# Ideas\n- [ ] Task 1\n- [x] Task 2","color":"mauve"}'

# Update / delete note
curl -X PUT http://localhost:8080/api/notes/{id} \
  -H "Content-Type: application/json" \
  -d '{"content":"Updated content","color":"blue"}'
curl -X DELETE http://localhost:8080/api/notes/{id}

# Export / import JSON
curl http://localhost:8080/api/notes/export -o notes.json
curl -X POST 'http://localhost:8080/api/notes/import?mode=merge' \
  -H "Content-Type: application/json" \
  -d @notes.json
```

#### Bookmarks (`bookmarks.yaml`)

```bash
# List all bookmarks
curl http://localhost:8080/api/bookmarks

# Create bookmark (folder supports slash paths like 'Homelab/Infra')
curl -X POST http://localhost:8080/api/bookmarks \
  -H "Content-Type: application/json" \
  -d '{"name":"Proxmox","url":"https://proxmox.home.lab","icon":"server","color":"peach","folder":"Homelab/Infra"}'

# Update / delete bookmark
curl -X PUT http://localhost:8080/api/bookmarks/{id} \
  -H "Content-Type: application/json" \
  -d '{"name":"Proxmox VE","url":"https://proxmox.home.lab","icon":"server","color":"peach","folder":"Homelab/Infra"}'
curl -X DELETE http://localhost:8080/api/bookmarks/{id}

# Export / import JSON
curl http://localhost:8080/api/bookmarks/export -o bookmarks.json
curl -X POST 'http://localhost:8080/api/bookmarks/import?mode=merge' \
  -H "Content-Type: application/json" \
  -d @bookmarks.json
```

#### Resources (`links.json`)

```bash
# List all resources
curl http://localhost:8080/api/links

# Create resource
curl -X POST http://localhost:8080/api/links \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com","name":"Example","description":"Useful guide","path":["Tech","Go"]}'

# Update / delete resource
curl -X PUT http://localhost:8080/api/links/{id} \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com","name":"Updated Name","description":"Updated description","path":["Tech","Go"]}'
curl -X DELETE http://localhost:8080/api/links/{id}

# Export / import JSON
curl -X POST 'http://localhost:8080/api/links/import?mode=merge' \
  -H "Content-Type: application/json" \
  -d '{"links":[{"url":"https://example.com","name":"Example","path":["Tech"]}]}'
```

## Tips and Notes

- **No authentication**: LinkSnapper has no built-in auth, so don't expose it directly to the public internet without protection. Put it behind a reverse proxy (e.g. Nginx Proxy Manager, Caddy, Traefik) with access controls, or keep it on a trusted local/Tailscale network.
- **Back up your data**: Notes live in `data/notes.yaml`, bookmarks in `data/bookmarks.yaml`, and resources in `data/links.json` (or whatever directory you pass to `-d`/`--data`). Back them up regularly or use the Settings page export.
- **Reverse proxy**: LinkSnapper is plain HTTP with no WebSocket requirements, so a standard reverse proxy config forwarding to port `8080` is all that's needed.
- **Building locally**: `make build` (or `go build -o linksnapper .`) compiles the standalone `linksnapper` binary with embedded static assets in one step.
