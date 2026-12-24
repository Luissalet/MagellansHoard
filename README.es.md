# Magellan's Hoard

Una mesa local para investigar en la web: buscar, leer, contrastar y guardar fuentes, con la cita literal y la dirección de cada una. La interfaz sale en castellano, o en inglés si el navegador está en otro idioma. En el móvil, el micrófono de la barra de arriba habla con la familia cuando el Hub puede escuchar.

[English](README.md) · [Todo lo que hace, en detalle](docs/FEATURES.es.md) · [Herramientas para agentes](FAUSTUS.md)

## Qué hace

- **Buscar** a la vez en la web, noticias, estudios, código, imágenes, vídeos y lugares. Cada resultado enseña su dominio y su motor, y si falla uno se conservan los demás.
- **Leer** una página, un PDF, un archivo de datos o los subtítulos de un vídeo, localizar una frase y copiar el pasaje con su posición y la huella del texto del que sale.
- **Contrastar** lee varias páginas para una pregunta y separa las coincidencias completas, las parciales y las páginas descartadas. El modelo del Hub puede proponer búsquedas y lo que falta por mirar; tú decides qué se envía.
- **Navegar** en directo en un Chrome aparte: controles, formularios, tablas, capturas, recorridos grabados y medidas de rendimiento. En una página con cuenta entras tú y compartes solo la pestaña que elijas.
- **Expedientes** guarda investigaciones con sus ediciones, sus citas y los cambios de cada campo, y las saca en Markdown, PDF, CSV o JSON. La biblioteca conserva hasta ocho versiones de una página y puede vigilarla.
- **Consultar precios**: tiendas, productos sellados y envío a España, comprobado en una cesta de invitado que se descarta. No compra nada.

Lee páginas públicas. Una página bloqueada, retirada o caducada no da citas, y una coincidencia de palabras es una pista que hay que comprobar, no una prueba.

## Contrastar un texto

**Contrastar** lee un texto pegado, o uno de otra app (un capítulo, un acta, una publicación), lo separa en afirmaciones que se pueden buscar y consulta páginas públicas para cada una. El texto se ve entero, con cada afirmación subrayada según el resultado: coincide, no coincide, sin decidir, por revisar o sin fuente. Al elegir una aparecen la cita literal, su página y la corrección, que se puede cambiar; también se puede buscar otra vez con otras palabras y decidir el resultado a mano.

**Proponer correcciones** las manda a la app dueña del texto como propuesta, con la cita y la dirección de cada fuente: allí se aceptan o se descartan una a una. Si el texto no viene de ninguna app o la suya no admite propuestas, **Copiar corregido** deja el texto con los cambios. Una cita que no está palabra por palabra en la página no decide nada. Sin modelo, Magellan elige las frases con cifras y nombres, enseña los pasajes y deja la decisión a la persona.

Para agentes: `magellan_check`.

## Instalación y configuración

Windows:

```powershell
git clone https://github.com/Luissalet/MagellansHoard.git
cd MagellansHoard
go build -trimpath -o magellan.exe .
.\magellan serve   # http://127.0.0.1:5297
```

Linux y macOS:

```sh
git clone https://github.com/Luissalet/MagellansHoard.git
cd MagellansHoard
go build -trimpath -o magellan .
./magellan serve   # http://127.0.0.1:5297
```

Necesita la versión de Go indicada en `go.mod`. La interfaz compilada se distribuye en `ui/`. Para regenerarla desde `src/`, ejecuta `npm ci` y `npm run build` antes de compilar el servicio. Las pantallas se escriben en castellano y `src/lang-en.js` guarda el inglés de cada frase: añádelo allí al escribir una nueva.

Los ajustes opcionales de `data/settings.json` incluyen `Port`, `Hub` (por defecto http://127.0.0.1:8810) y `Searx` (por defecto http://127.0.0.1:8080, con formato JSON habilitado). Para un servidor remoto ya configurado, indica un alias SSH en `SSH` y el puerto local al servidor en `RemotePort`. Requiere autenticación no interactiva y curl remoto. La aplicación no publica el puerto remoto. Estudios consulta Crossref y Código consulta GitHub. Las búsquedas transmiten términos al proveedor elegido. Las páginas, el navegador y las noticias usan el Hub. La caché de consultas en memoria dura diez minutos y se comparte entre aplicaciones. Las colecciones separan el trabajo por tema dentro de la misma instalación local.

## Integración

El manifiesto registra el proceso y el transporte MCP de entrada y salida estándar. Consulta [FAUSTUS.md](FAUSTUS.md) para el contrato. `engine.go` gestiona fuentes y caché, `research.go` la lectura y exploración, `library.go` las revisiones y `main.go` la API. `go test ./...` ejecuta las pruebas del motor. Licencia MIT. Avisos de terceros en `licenses/`.
