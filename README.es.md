# Magellan's Hoard

Buscador local y biblioteca de fuentes. La mesa de investigación permite consultar la web, noticias, publicaciones científicas y repositorios. Muestra el dominio y el motor de cada resultado. Abre una página para comparar el extracto con el contenido leído, la dirección final y el estado de la respuesta.

## Uso

- Abre Magellan desde el Hub o pulsa **Investigar** en la tarjeta de otra aplicación. Cada origen tiene una colección propia. Para abrir una colección por URL usa `/?scope=nombre`.
- Escribe una consulta o pega una dirección HTTP o HTTPS pública. En **Filtros** puedes limitar el dominio, excluir términos separados por comas, indicar la antigüedad y omitir la caché. Los plazos dependen del proveedor.
- **Contrastar** admite hasta cinco consultas, una por línea. Lee primero dominios distintos y permite ampliar los extractos. **Renderizar** usa el navegador del Hub. **Explorar enlaces** sigue enlaces del mismo servidor que coinciden con las palabras indicadas.
- **Guardar** conserva una página y admite notas locales. Selecciona una frecuencia para vigilarla mientras el servicio está activo. El primer registro es silencioso. **Biblioteca** conserva hasta ocho versiones por página, con fragmentos añadidos y retirados. Una retirada, un cambio de destino y un bloqueo de acceso tienen estados distintos. Los errores y las copias obsoletas no sustituyen una versión válida.
- Usa **Citar** para copiar un título y su dirección. Exporta la selección visible como Markdown desde el listado.

## Pasajes de una fuente

En **Contrastar** y **Explorar enlaces**, Magellan busca palabras de cada consulta en los primeros 48.000 caracteres del texto leído. Prioriza el tramo que reúne más términos distintos y, en caso de empate, el más corto. **Copiar pasaje** conserva el texto literal, la dirección final, las posiciones y la huella SHA-256 del texto completo del lector. **Ampliar lectura** vuelve a pedir la página. El sitio puede haber cambiado.

Los pasajes son coincidencias de palabras. Comprueba el contexto antes de citar. Las páginas bloqueadas, retiradas, sospechosas, redirigidas o servidas desde una copia obsoleta no generan pasajes.

## Navegación en vivo

Desde una fuente HTTPS pulsa **Navegar**. La captura muestra la página y la lista contigua permite buscar controles, seguir enlaces, escribir en campos de búsqueda y pulsar Intro. El botón + abre otra pestaña. **Extraer datos** reúne encabezados, tablas y ofertas declaradas en JSON-LD. El texto y los datos estructurados proceden del sitio. Contrasta el precio, la disponibilidad y la fecha con la ficha. **Leer fuente** devuelve la dirección elegida al lector y su biblioteca.

Esta función requiere Node.js 22, Chrome y `npm ci` en la carpeta del ejecutable. Cada sesión abre un perfil temporal mediante Playwright. Admite cuatro sesiones de seis pestañas y expira a los ocho minutos de inactividad. Opera sobre HTTPS público con IPv4 y solicitudes GET o HEAD. Quedan fuera las descargas, el envío por POST, los perfiles personales y las páginas que requieran esos mecanismos. Para elegir Edge usa `MAGELLAN_CHANNEL=msedge`.

## Instalación y configuración

Con Go de la versión indicada en `go.mod`, ejecuta `go build -trimpath -o magellan.exe .` y `magellan.exe serve`. Abre http://127.0.0.1:5297. La interfaz compilada se distribuye en `ui/`. Para regenerarla desde `src/`, ejecuta `npm ci` y `npm run build` antes de compilar el servicio.

Los ajustes opcionales de `data/settings.json` incluyen `Port`, `Hub` (por defecto http://127.0.0.1:8810) y `Searx` (por defecto http://127.0.0.1:8080, con formato JSON habilitado). Para un servidor remoto ya configurado, indica un alias SSH en `SSH` y el puerto local al servidor en `RemotePort`. Requiere autenticación no interactiva y curl remoto. La aplicación no publica el puerto remoto. Estudios consulta Crossref y Código consulta GitHub. Las búsquedas transmiten términos al proveedor elegido. Las páginas, el navegador y las noticias usan el Hub. La caché de consultas en memoria dura diez minutos y se comparte entre aplicaciones. Las colecciones separan el trabajo por tema dentro de la misma instalación local.

## Integración

El manifiesto registra el proceso y el transporte MCP de entrada y salida estándar. Consulta [FAUSTUS.md](FAUSTUS.md) para el contrato. `engine.go` gestiona fuentes y caché, `research.go` la lectura y exploración, `library.go` las revisiones y `main.go` la API. `go test ./...` ejecuta las pruebas del motor. Licencia MIT. Avisos de terceros en `licenses/`.
