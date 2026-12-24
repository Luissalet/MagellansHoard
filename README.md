# Magellan's Hoard

A local desk for web research: search, read, check and keep sources, with the literal quote and the address of each one. The interface is in Spanish, or in English when the browser is set to another language. On a phone, the microphone in the top bar talks to the family when the Hub can listen.

[Castellano](README.es.md) · [Everything it does, in detail](docs/FEATURES.md) · [Agent tools](FAUSTUS.md)

## What it does

- **Search** the web, news, papers, code, images, videos and places at once. Each result shows its domain and its engine, and if one engine fails the others still count.
- **Read** a page, a PDF, a data file or a video's captions, find a phrase and copy the passage with its position and the fingerprint of the text it came from.
- **Compare sources** (**Contrastar**) reads several pages for a question and separates full matches, partial ones and discarded pages. The Hub's model can propose searches and what is still missing; you decide what is sent.
- **Browse live** in a separate Chrome: controls, forms, tables, screenshots, recorded routes and performance measurements. For a page behind your account you sign in yourself and share only the tab you choose.
- **Keep investigations** (**Expedientes**) with their editions, quotes and field changes, and export them as Markdown, PDF, CSV or JSON. The library keeps up to eight versions of a page and can watch it for changes.
- **Look up prices**: shops, sealed products and delivery to Spain, checked in a disposable guest cart. It buys nothing.

It reads public pages. A blocked, withdrawn or expired page gives no quotes, and a match of words is a clue to check, not proof.

## Check a text

**Contrastar** reads a pasted text, or one from another app (a chapter, minutes, a post), splits it into claims that can be looked up and consults public pages for each. The text is shown whole, each claim underlined by its result: agrees, differs, undecided, to review or no source. Choosing one shows the literal quote, its page and the correction, which can be edited; it can also be searched again with other words and decided by hand.

**Proposing corrections** sends them to the app that owns the text as a proposal, with the quote and address of each source: they are accepted or discarded there one by one. If the text belongs to no app, or its app takes no proposals, **Copy corrected** leaves the text with the changes. A quote that is not in the page word for word decides nothing. Without a model, Magellan picks the sentences with figures and names, shows the passages and leaves the decision to the person.

For agents: `magellan_check`.

## Running

Windows:

```powershell
git clone https://github.com/Luissalet/MagellansHoard.git
cd MagellansHoard
go build -trimpath -o magellan.exe .
.\magellan serve   # http://127.0.0.1:5297
```

Linux and macOS:

```sh
git clone https://github.com/Luissalet/MagellansHoard.git
cd MagellansHoard
go build -trimpath -o magellan .
./magellan serve   # http://127.0.0.1:5297
```

It needs the Go version in `go.mod`. The interface comes built and embedded. After changes in `src`, run `npm ci` and `npm run build` before compiling. The screens are written in Spanish and `src/lang-en.js` holds the English of each sentence: add it there when you add one.

Optional settings in data/settings.json include Port, Hub and Searx (JSON-enabled, default http://127.0.0.1:8080). SSH and RemotePort select a preconfigured SSH alias and a remote loopback metasearch port. That mode uses noninteractive SSH and remote curl. Papers and code use Crossref and GitHub. Search terms are sent to the selected providers. News and public page reading require registration with the Hub. Watches check pages while the service is running.

## Structure

The executable embeds ui/. Keep the root .cjs modules, including wait.cjs, next to it for live browsing. The search and cache code is in engine.go, page exploration in research.go, snapshots in library.go and HTTP and MCP in main.go. See [FAUSTUS.md](FAUSTUS.md) for the agent tools. Run `go test ./...` for engine tests. The optional tests/smoke.py exercise requires the compiled app, Python with httpx, mcp, Playwright and Chrome. It uses a temporary data folder.

MIT license. Bundled dependency notices in licenses/.
