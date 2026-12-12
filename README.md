# Magellan's Hoard

Local web research, source comparison and versioned reading lists. [Manual en español](README.es.md)

Search the web, news, scholarly works or code. Inspect the final address and readable body, follow matching links on the same host, save notes, monitor pages and export citations. Collections are grouped by the originating application. A collection is an organization aid within one local installation. Search responses share a ten-minute memory cache. Reading uses the family's public web and browser service. A successful read does not establish that a listing is available.

Choose **Navegar** on a public HTTPS source to work with a live screenshot, controls, tab groups, text changes and structured page data. Install Node 22, Chrome and run `npm ci` beside the executable for interactive navigation. The Playwright worker uses temporary profiles, public IPv4 HTTPS and GET or HEAD requests. Each session expires after eight idle minutes. Set `MAGELLAN_LIVE_BROWSER=1` for the optional external browser smoke test.

**Contrastar** and **Explorar enlaces** locate up to one verbatim passage per query in the first 48,000 Unicode code points of a readable page. **Copiar pasaje** copies the quote, final address, offsets and SHA-256 of the reader text. Review the surrounding text before drawing conclusions. The MCP and HTTP tools also support focused reading of a known URL.

## Running

Build with the Go toolchain specified in go.mod using `go build -trimpath -o magellan.exe .`. Run `magellan.exe serve` and open http://127.0.0.1:5297. Rebuild the embedded frontend with `npm ci` and `npm run build` before compiling after changes in src. The browser UI is in Spanish.

Optional settings in data/settings.json include Port, Hub and Searx (JSON-enabled, default http://127.0.0.1:8080). SSH and RemotePort select a preconfigured SSH alias and a remote loopback metasearch port. That mode uses noninteractive SSH and remote curl. Papers and code use Crossref and GitHub. Search terms are sent to the selected providers. News and public page reading require registration with the Hub. Watches check pages while the service is running.

## Structure

The executable embeds ui/. The search and cache code is in engine.go, page exploration in research.go, snapshots in library.go and HTTP and MCP in main.go. See [FAUSTUS.md](FAUSTUS.md) for the agent tools. Run `go test ./...` for engine tests. The optional tests/smoke.py exercise requires the compiled app, Python with httpx, mcp, Playwright and Chrome. It uses a temporary data folder.

MIT license. Bundled dependency notices in licenses/.
