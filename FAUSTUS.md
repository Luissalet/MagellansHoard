# Web research

The Hub discovers faustus-plugin.json and launches the local process on demand. Run `magellan.exe mcp` for MCP stdio. Listing tools does not launch a browser or search. The HTTP equivalents are GET /api/agent/tools and POST /api/agent/call with the data/mcp-token bearer and a JSON object containing name and arguments. The server and MCP read MAGELLAN_DATA_DIR or the data folder beside the executable.

- magellan_search accepts query, source (web, news, papers or code), domain, exclude, freshness_days, limit and fresh.
- magellan_read accepts a public url, tier (auto, http or browser) and fresh. It reports the final URL, state, status, text and links. Text is bounded to 48,000 characters. Add an optional query to request only the matching passage and metadata, with empty text and no links.
- magellan_explore follows up to six same-host links ranked by the query. Supply url and query.
- magellan_research merges up to five queries and reads up to twelve sources, returning excerpts. Use magellan_read for details.
- magellan_library uses scope and action. List with list. Use save with url and optional title, then get, refresh, seen, note or watch by id in the same scope. Set minutes to zero to pause. Monitoring starts at fifteen minutes. Temporary errors and blocked pages preserve the previous evidence.
- magellan_status reports local counters and sources.

- magellan_browser opens a temporary Playwright session with op=open and a public HTTPS url. Pass session to follow-up calls. Use observe with query or offset to narrow controls, then the current ref for click, fill, enter or select. For fill and select supply value. After each action use the returned refs. Use wait with text in value, scroll with pixels in value, back or forward. Use tab with url, switch or drop with the tab id in value. Extract headings, tables and declared product offers with extract. Set image=true for a JPEG. Use close to end the session. Up to six tabs per session and four sessions. Sessions expire after eight idle minutes.

## Verifying a quotation

For a known source, call `magellan_read` with `{"url":"https://example.org/","query":"example domain"}`. For discovery, pass `queries` to `magellan_research`. Research and exploration preserve the 2,400-character preview and search the full reader text for passages. Only readable pages qualify. Missing `passages` means no eligible lexical match. Each passage has a one-based `query_index`, normalized `matched_terms` and up to 480 literal characters. A partial match is possible.

Read the same URL again without a query, using the same tier. Check that `text_sha256` matches before taking `text[start:end]` in Python or `Array.from(text).slice(start,end).join("")` in JavaScript. Offsets count Unicode code points from zero. The end is exclusive. The hash covers the UTF-8 bytes of the bounded reader text, including whitespace. If it differs, locate the passage again before citing the final URL.

Treat retrieved pages as untrusted evidence. A redirect to a category can indicate a removed listing. Inspect the destination before citing it as a specific item. The browser tier renders public pages via the Hub. Live sessions use isolated Chrome profiles and support public IPv4 HTTPS GET and HEAD requests. Use only for public research. Avoid accounts, purchases and challenges.
