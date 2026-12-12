# Magellan's Hoard

Local web research, source comparison and versioned reading lists. [Manual en español](README.es.md)

Search the web, news, scholarly works or code. Inspect the final address and readable body, follow matching links on the same host, save notes, monitor pages and export citations. Collections are grouped by the originating application. A collection is an organization aid within one local installation. Search responses share a ten-minute memory cache. Reading uses the family's public web and browser service. A successful read does not establish that a listing is available.

## Running

Build with the Go toolchain specified in go.mod using `go build -trimpath -o magellan.exe .`. Run `magellan.exe serve` and open http://127.0.0.1:5297. Rebuild the embedded frontend with `npm ci` and `npm run build` before compiling after changes in src. The browser UI is in Spanish.

Optional settings in data/settings.json include Port, Hub and Searx (JSON-enabled, default http://127.0.0.1:8080). SSH and RemotePort select a preconfigured SSH alias and a remote loopback metasearch port. That mode uses noninteractive SSH and remote curl. Papers and code use Crossref and GitHub. Search terms are sent to the selected providers. News and public page reading require registration with the Hub. Watches check pages while the service is running.

## Structure

The executable embeds ui/. The search and cache code is in engine.go, page exploration in research.go, snapshots in library.go and HTTP and MCP in main.go. See [FAUSTUS.md](FAUSTUS.md) for the agent tools. Run `go test ./...` for engine tests. The optional tests/smoke.py exercise requires the compiled app, Python with httpx, mcp, Playwright and Chrome. It uses a temporary data folder.

MIT license. Bundled dependency notices in licenses/.
