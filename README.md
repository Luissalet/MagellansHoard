# Magellan's Hoard

In **Navigate by goal**, choose up to five alternatives from the same observation. Check each destination and apply one suggestion. Ask for a new observation before acting again.

In a saved investigation, choose **Investigate from this edition** to draft a follow-up. Expand a suggestion to compare its rationale with the cited passage. Review the public queries and page budget before starting a separate investigation with the same filters. This can search beyond the original URLs.

To check known sources alongside search results, add up to five public HTTPS URLs in **Referencias para leer antes de los resultados**. They share the reading budget and domain and publication filters. They remain candidates even if search engines are unavailable. The final selection depends on the passages found. To read links without public searches, paste them in the main box instead.

For a long document, check **Solo frases exactas** and choose up to five separate passages per phrase and document. The sample spans the reading. An occurrence number refers to all non-overlapping literal matches in the captured text, including those omitted from the sample.

In **Contrastar**, open **Buscar en estas capturas** to try up to five local phrases across the latest readable results. Choose **Solo frases exactas** to require literal matches. This uses the captured versions, including when a page has since changed. Expired snapshots remain unavailable until you explicitly repeat the reading.

After a comparison, open **Investigar lo que falta**. Enter the outstanding question, select passages and choose **Proponer otra ronda**. The Hub model receives your question, previous searches and selected text. Check the quotes supporting its suggestions, then use **Editar nueva ronda** to replace the queries and local phrases. Check your filters and references before starting another search. Expired readings must be repeated.

In **Contrastar**, select **Desglosar los datos que comprobar** before planning to preview up to four facts to verify. Review the coverage of the proposed searches. The checklist stays separate from public queries.

In **Contrastar**, enter one question and choose **Proponer búsquedas**. Review the public queries and the phrases suggested for locating passages within the sources. **Usar propuesta** replaces the two input fields. Edit the text and filters before starting research. Suggestions come from the family model and have not been verified.

Open a public HTML page and choose **Leer una sección HTML**. Enter the exact identifier after the link’s # sign. The new capture holds static text from that element only. A heading includes following siblings up to the next equal or higher heading. A definition term includes its following descriptions. CSS visibility and scripts are outside this reading.

For a public JSON array of records, select **Leer como archivo de datos** and **Leer registros JSON**. Leave the path empty for the root array or enter a JSON Pointer such as `/items` or `/1`. The first row contains sorted field names. Cells retain compact JSON, including string quotes, nested values and null. Empty cells indicate missing fields.

Open a direct public CSV or TSV address and choose **Leer como archivo de datos** with the correct separator. Use **Ver filas** to page through records and check the file hash. **Guardar en expediente** preserves the table. The first row is included in the count. The reader accepts rectangular UTF-8 files up to 1 MiB and 100,000 cells. Treat fields as untrusted text. Offsets refer to normalized tab-separated text.

In **Contrastar**, enter search queries in the main box and optionally specify up to five different phrases to find within the sources. The phrases are used locally to select passages. With direct URLs, include the phrases in the main box instead. The temporary archive holds up to 128 readings or 96 MiB of serialized data. Images leave this archive after 32 newer entries at the latest. Save a case to keep evidence.

For a PDF reading, open **Ver página del PDF**, choose a page and select **Mostrar página**. Inspect charts, tables and mathematical notation against the original. The reader downloads the public HTTPS document again and checks its SHA-256 before rendering a page with Kafka.

In the reader, check **Exacta** and use **Localizar** to highlight a phrase of up to 480 characters. Step through its non-overlapping matches within the same snapshot. The count covers only the text read and excludes matches across document pages.

Passage searches can locate multi-character Japanese and Chinese terms within continuous text. Use spaces between search terms. Full-width digits in these terms match their ordinary equivalents. Exact phrases keep digit width significant. Quotes and character positions refer to the unchanged text.

In **Compare**, you can check up to nine or twelve pages for up to six complete matches. Expand the initial check to see partial matches, discarded sources and final positions. Prioritize uncovered queries to select pages that match the most distinct questions. The report lists results per question before quote trimming. Pasted URLs are read on their own by default. Include up to six additional links from those pages by adding search terms on separate lines and selecting a number of same-site pages. The total including pasted links is limited to twelve. Only HTTPS links on the same origin without query strings qualify. Check the linked text before citing it. Enable DOI resolution to read HTTPS destinations that declare the same DOI in their metadata. In Papers, prefer open documents to check the indexed title against the opening text, skipping a recognized repository cover page before extracting quotes from a copy. Only retrieved text is available for quotations.

Search filters and cases support an optional list of up to six allowed host names and up to 32 excluded names. Both lists cover subdomains and exclusions take priority. Use ASCII host names separated by commas. Web searches run per site and locale, up to six combinations. Restrictions apply to results and evidence. Providers and the Hub may consult other hosts or follow redirects.

Public page reads expose declared HTML captions, subtitles, descriptions and chapter links over HTTPS without query strings. Choose a track to read WebVTT, then locate phrases in the timed text. Each quotation indicates the interval of the relevant cues and offsets into the normalized transcript. Tracks are fetched only on request, without playing the media.

**Videos** searches by topic and combines with web, images, papers, news and code. Results distinguish YouTube and Vimeo provider metadata from index links and public PeerTube listings in Sepia. Author, duration and publication are shown when available. Freshness excludes undated clips. Open the source and verify the actual recording or transcript before citing it.

In **Contrastar**, set either or both inclusive publication bounds to limit evidence by the publisher’s calendar date. This also applies to pasted links. Expand the date details to inspect individual publication and modification claims. Pages outside the window or with conflicting, partial or missing publication metadata stay listed without excerpts. Search engine recency is independent.

In **Lugares**, search for a public locality with an optional two-letter country code. Enter a two-letter name language or leave it blank. If the first lookup has no matches, the automatic mode tries languages suggested by the script. Check displayed spellings, including possible Japanese or Korean administrative suffixes. Select the destination for local time and a 1–16 day forecast. Name and public location coordinates go to [Open-Meteo](https://open-meteo.com/en/terms). This free endpoint is for non-commercial use. Data from Open-Meteo and [GeoNames](https://www.geonames.org/) under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Use only public place names.

In **Navigate**, use **Type key by key** for fields that display suggestions on keystrokes. This replaces the text with one line of up to 256 characters and works with multi-field entry. Read-only fields are identified separately.

In **Navigate → Wait for a change**, check visible or absent text, an exact HTTPS URL or a control by role and accessible name. Visible or enabled controls must be unique. The selected frame is used. A wait reports success, timeout or a change during observation. Absence can also mean the element was already missing at the start.

In News, Magellan looks up opaque index entries by headline on the publisher’s domain. The original entry, index date and match type remain available. Check the publication date and content on the publisher page before citing it. News research marks extracts under 35 words as suspect. For very short extracts the public reader can recover paragraphs from a single article in the same HTML and flags this in `warning`.

Paste up to twelve public URLs, one per line. Other lines search inside these pages. Links differing only by fragment are grouped. Use **Filtros** to request Markdown for HTML headings, links and code blocks. Complex table layouts can lose structure. The download checks the captured text before saving. Treat page instructions as untrusted. MAGELLAN_HUB_TOKEN_FILE optionally selects a separate registered app credential file for requests to the default local Hub.

In **Contrastar**, enter one or two preferred domains and prioritize up to two or three pages in total from those publishers. Supplied addresses go first. Check the reading log for attempted pages and retained matches.

For a long list or a native multiple select, open the options from the live browser. Review the current selection, change it across pages and press **Aplicar selección**. Check the result before continuing. These changes are unavailable while recording recipe steps.

On a public page, **Extraer datos** collects authors, dates with nearby headings, metadata, JSON-LD entities, products and form labels. Declared values may differ from visible content. For Amazon Spain, a delivery lookup can show a seller and the charges displayed for the postcode. If a subscription appears alongside a one-time offer, check which option is selected and which fields are missing. The advertised subtotal still needs cart confirmation.

**Imágenes** combines Wikimedia Commons and Openverse. Select a thumbnail for the original file, source page, dimensions and reported attribution. Check the original page before reuse. Filters apply to the current page and match the exact license label, ignoring case. Upload dates do not establish publication dates. The browser requests previews from the two services as results become visible.

**Estudios** combines Crossref, OpenAlex and arXiv, using title, authors and year to rank results. **Código** also searches repository names and shows language, stars and archived status. Results keep available sources when another index fails.

In **Consultar mercado**, enter the English or Spanish Pokémon set name followed by ETB, booster bundle or booster box. TCGdex identifies equivalent names. Slabr’s public sealed product index (20+ tier) supplies dated Cardmarket references by language. Prices older than two days are marked stale. Links identify the product and language. Confirm stock, condition and delivery separately.

Use **Consultar mercado** with search terms for Google Shopping in Spain or a clean product URL for GAME pickup by province and European prices by language from TCGGO or Cardmarket. When Shopping is inaccessible, regular web results appear separately. These observations exclude shipping.

**Contrastar búsquedas y calcular envío** interleaves up to five searches and exposes provider failures. Check one item for delivery to Spain in a disposable guest cart. The store receives the destination. Compatible Shopify, WooCommerce and Wix shops can return estimates. Amazon Spain can report destination restrictions. An unverified cost or variant stays pending.

Local web research, source comparison and versioned reading lists. [Manual en español](README.es.md)

Search the web, news, images, scholarly works or code. Inspect the final address and readable body, follow matching links on the same host, save notes, monitor pages and export citations. Collections are grouped by the originating application. A collection is an organization aid within one local installation. Search responses share a ten-minute memory cache. Reading uses the family's public web and browser service. A successful read does not establish that a listing is available.

Choose **Ver foco** to find the current keyboard target in the selected frame. In **Gesto → Pulsar tecla**, select a control and a key, then choose **Aplicar**. Inspect focus, active options, slider values and expanded groups after each step. A highlighted option may still need confirmation. To see the rest of the controls, clear the filter and choose **Buscar**.

Choose **Navegar** on a public HTTPS source to work with a live screenshot, controls, tab groups, text changes and structured page data. Install Node 22, Chrome and run `npm ci` beside the executable for interactive navigation. Public browsing uses temporary profiles, public IPv4 HTTPS and GET or HEAD requests. Each session expires after eight idle minutes. Set `MAGELLAN_LIVE_BROWSER=1` for the optional external browser smoke test.

**Contrastar** and **Explorar enlaces** locate up to one verbatim passage per query in the first 600,000 Unicode code points of a readable page. **Copiar pasaje** copies the quote, final address, offsets and SHA-256 of the reader text. Review the surrounding text before drawing conclusions. The MCP and HTTP tools also support focused reading of a known URL.

For account pages, choose **Expedientes → Ventana con cuenta**. Complete sign-in yourself in a separate temporary Chrome window. Select a tab and share its reading code with the agent to read the current document and tables or scroll. Navigation or revocation ends access. Leave the investigations view to close the window.

In **Dirección, marcos y gestos** select a frame, hover, double-click, press a key, drag or print the tab to PDF. **Numerar controles** links the screenshot to the control list. Click a point only on an unchanged capture. **Historial visual** optionally keeps up to 32 public observations in session memory. Compare two samples from the same tab to inspect pixels and the observed text and controls. Handoff pauses recording.

Use **Bajar** and **Subir** to move a scrollable table by part of its viewport, or **Arriba** and **Abajo** to reach the ends. Check the row numbers at each position. Saving a table includes only rows present in the document at that moment.

Open **Extraer datos → Figuras e imágenes** in a public session. Select **Capturar figura** to scroll to a diagram and inspect its image and available labels. Check for overlays and partial labels before using **Guardar en expediente**. An estimated chart value can differ from a value in the document.

**Extraer datos** includes headings and tables from open shadow roots. Expand **Tablas dentro de componentes** to open one of the first forty component tables. Cells include text projected through slots. Virtual grids can contain only the loaded rows.

**Extraer datos** lists native tables first, then ARIA tables and grids in the selected document. A grid can represent navigation. Check the declared dimensions and logical positions. A partial view may omit rows or columns outside the document.

In **Contrastar búsquedas y calcular envío**, enter one product name and select **Buscar fichas de tienda**. Four additional web searches look for product URLs, including Spanish domains. The path labels suggest where to check an item. Verify the seller, edition and delivery before comparing.

Use **Reunir todas las filas** for a scrolling grid with declared dimensions and numbered rows. The reader moves through up to 36 overlapping views and tries to restore the original scroll position. Missing rows, merged cells or conflicting values stop collection. Saved tables show how many views contributed. Changes outside the visible rows can go undetected.

Choose **Extraer datos → Guardar tabla → Guardar en expediente** to archive rows present in the DOM. JSON exports retain merged-cell metadata. Preview the rows for Nightingale with their original cell order, row indices and source revision. Virtualized tables may have unloaded rows. **Copiar enlace** opens a quotation at the saved edition and text range.

**Filtros** supports multiple search channels, web languages, result pages and preferred publishers. Merged hits retain their individual ranks. A preferred publisher can appear through an additional domain query. Multiple rankings do not constitute independent evidence.

**Herramientas web** discovers WebMCP tools on the main page and can prepare compatible same-origin GET forms. Review the site-provided parameters. Native support depends on the Chromium build and is enabled in temporary public profiles. Actions without a read-only declaration need human confirmation in the UI. **Accesibilidad** reads the active frame's accessibility tree. **Dirección, marcos y gestos** controls viewport size, exact dialog confirmation and optional network and console traces.

Use the download arrow on same-origin links for supported documents, data and images up to 4 MiB. File controls accept public files explicitly selected in the UI. The web page can read an attachment immediately.

**Guardar grupo de pestañas** previews full addresses before saving. Restore the group from **Expedientes** to reopen public tabs in a fresh profile with their original viewport sizes and scroll positions. Check main document text comparisons and redirects before relying on the result.

**Comprobar controles y formularios** verifies individual controls and batches of up to twelve fields. **Pruebas de red** supports temporary disconnection and JSON fixtures for matching same-origin GET requests. These changes mark the entire session as a test. Start a new session to archive evidence.

**Diagnóstico** shows provisional Web Vitals for this visit. Check again after interacting. Start **Registrar red y consola** before reloading for request timing and size. Use **Medir CPU**, reproduce the issue and select **Descargar perfil de CPU** to inspect up to 30 seconds in a CPU profile viewer. Files include function names and script origins.

In **Expedientes**, open **Extraer datos con citas**, choose **Comparar varias fuentes** and select 2–12 text sources. Each completed row is saved before the next request. Click values to review their exact passages. Check product codes, units and missing fields before comparing offers. Download the analysis as JSON or use **Descargar CSV con citas** for one record per field.

In **Historial visual**, start recording, then select **Compartir vista**. The temporary read-only code shows the latest recorded screenshot and subsequent steps across active tabs in **Expedientes → Seguir una sesión**. Share only with authorized viewers. Revoke the view, pause, erase, hand off or close the session to invalidate it. Compare two **Accesibilidad** observations of the same tab, frame and tree offset to inspect line differences.

In a public tab, use **Localizar texto en la página** to scroll to a literal phrase. Move through matches with **Anterior** and **Siguiente**. A change to the text requires a new search. The tool searches text nodes within a block in the selected frame, including inline formatting. It skips editable content, hidden sections and drawing surfaces. Check the screenshot for clipping or overlays.

In a public tab, enter up to twelve terms and choose **Por relevancia**. Controls matching more terms come first, with priority for words in the label over substrings and link paths. The same ordering is available in **Navegar por objetivo** using explicit filter terms. Review the selected control and its destination before acting.

In **Navegar por objetivo**, enable ordering and leave the filter empty to find controls using words from the goal. Review the proposed control and destination before applying each step. An explicit filter selects your own terms.

In a public tab, **Navegar por objetivo** asks the Hub model to suggest a control. Optionally filter the control names or include a screenshot. Review the proposed action and destination, then use **Aplicar propuesta** with an optional new text to check. Inspect uncertain results before retrying.

Use **Buscar en el árbol de accesibilidad** to find literal or regular expression matches in the focused frame. In **Dirección, marcos y gestos**, check a control for a unique locator or download an image. The viewport accepts point gestures, drag and region captures. **Soltar archivo sobre un control** shares a file with the site. Check its effect before retrying. **Preferencias de prueba** keeps one in-memory checkpoint of host cookies and local and session storage for one public tab. Restoring or clearing switches to test mode. Reload to see the effects.

In **Expedientes**, **Segundos por ejecución** limits each reading run to 1–480 seconds. Resume after a timeout with a new limit. If pending URLs remain at the page limit, use **Ampliar y continuar** to raise the total up to 30. Finished readings and citations remain in the same edition. Active time excludes pauses and starts over with a new edition.

**Mapa del sitio** follows same-host links from HTML or public XML sitemaps. Choose a query, optional path prefix, up to three additional levels and a budget of up to twelve pages. Browse a frozen index, compare a fresh sample or select up to thirty URLs for an investigation.

Under **Contrastar**, choose **Contexto de lectura** to receive whole passages within a character budget. Use **Abrir lectura guardada** to recover the surrounding text from the same in-memory snapshot. **Citas del informe** applies a quote budget to an investigation report. Metadata and change records are separate.

## Check a text

**Contrastar** reads a pasted text, or one from another app (a chapter, minutes, a post), splits it into claims that can be looked up and consults public pages for each. The text is shown whole, each claim underlined by its result: agrees, differs, undecided, to review or no source. Choosing one shows the literal quote, its page and the correction, which can be edited; it can also be searched again with other words and decided by hand.

**Proposing corrections** sends them to the app that owns the text as a proposal, with the quote and address of each source: they are accepted or discarded there one by one. If the text belongs to no app, or its app takes no proposals, **Copy corrected** leaves the text with the changes. A quote that is not in the page word for word decides nothing. Without a model, Magellan picks the sentences with figures and names, shows the passages and leaves the decision to the person.

For agents: `magellan_check`.

## Investigations

For a recent reading or an archived edition, select exact phrases and enter a second phrase in **Junto a esta frase**. The closest pairs in either order must fit in a passage of 480 characters within one page. The gap counts Unicode characters between them. The occurrence count still covers every match of the main phrase.

Open **Buscar en la edición guardada** to search the selected edition without revisiting its sources. Enter up to five lines. Exact search samples up to three passages per phrase and source. **Abrir cita guardada** highlights the original text. The view limits quotes to 12,000 characters and counts omitted passages.

In a saved investigation, set **Citas del informe** and choose **Informe PDF** after the reading stops. The PDF contains the selected edition’s questions, quotations, source numbers, local evidence references, recorded changes and notices. Only public HTTPS source links are clickable. Look up evidence references in the original collection. Chrome prints the report locally without revisiting the sources. Keep report-pdf.cjs next to the executable.

In a new investigation, select **Planificar con el modelo del Hub** to prepare editable search queries and fields. Review the proposed domains and channels before starting. Use **Extraer datos con citas** on a saved edition to extract typed fields. Verify the context of each literal match, then download the analysis as JSON. Unsupported fields are null.

In **Expedientes**, start a bounded investigation with up to five queries or supply fixed addresses. Compare literal fields, inspect each quote in its original edition, pause and continue, or watch for later changes. Distinct excerpts and domains help identify repetition. Differences need review. Document reading uses Kafka through the Hub, with optional OCR. Public files are limited to 25 MB and 100 pages.

In **Cobertura**, groups flag common domains, likely republication and long shared quotes. Verify independent authorship before relying on a group count. **Informe Markdown** and **Informe JSON** export the selected edition with question status, variants and evidence links. Open both sides of a field change to check affected deliveries.

Use **Grabar recorrido** to record public actions with optional visible text checks. Replay from a fresh session in **Expedientes**. Use **Guardar pestañas** for a text snapshot of distinct tab addresses. Single live captures can include a screenshot. Later editions reread public URLs. Each investigation stores its editions locally. Preview a selected passage before confirming a delivery through the Hub.

Select **Contrastar citas** to compare evidence through the Hub model. Quotes are checked against the exact text of the selected edition. To examine a chart, save a live capture to an investigation, select the image and drag across the chart. Review estimated values against the original before using them.

Mark a recorded action for manual completion and give the visible text expected afterwards. For a paused run, use **Revisar paso** to inspect the tab. **Comprobar sin repetir** checks for the new visible text without repeating an uncertain action. When a named control disappears, explicitly choose a proposed replacement with **Usar y comprobar**. A verified revision can be saved as a separate recipe during the session.

Investigations, their quotes and saved pages are listed, previewed and exported to the other apps (`GET /api/family/things`, `/api/family/things/preview`, `/api/family/material`): an investigation as Markdown, PDF, its table as CSV or JSON, a quote with its source address, a page as Markdown or its link. A link from any app can be read and saved in the library. `/?case=<id>` and `/?page=<id>` open them in their collection.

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

It needs the Go version in `go.mod`. The interface comes built and embedded. After changes in `src`, run `npm ci` and `npm run build` before compiling. The browser UI is in Spanish.

Optional settings in data/settings.json include Port, Hub and Searx (JSON-enabled, default http://127.0.0.1:8080). SSH and RemotePort select a preconfigured SSH alias and a remote loopback metasearch port. That mode uses noninteractive SSH and remote curl. Papers and code use Crossref and GitHub. Search terms are sent to the selected providers. News and public page reading require registration with the Hub. Watches check pages while the service is running.

## Structure

The executable embeds ui/. Keep the root .cjs modules, including wait.cjs, next to it for live browsing. The search and cache code is in engine.go, page exploration in research.go, snapshots in library.go and HTTP and MCP in main.go. See [FAUSTUS.md](FAUSTUS.md) for the agent tools. Run `go test ./...` for engine tests. The optional tests/smoke.py exercise requires the compiled app, Python with httpx, mcp, Playwright and Chrome. It uses a temporary data folder.

MIT license. Bundled dependency notices in licenses/.
