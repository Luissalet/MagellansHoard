# Magellan's Hoard

En **Navegar por objetivo**, elige hasta cinco alternativas de la misma vista. Revisa cada destino y aplica una propuesta. Pide otra observación antes de volver a actuar.

En un expediente, abre **Investigar a partir de esta edición**. Despliega cada propuesta para revisar el motivo y la cita en la fuente archivada. Edita las consultas públicas y el límite de páginas antes de abrir otro expediente con los mismos filtros. La búsqueda puede incluir páginas distintas de las direcciones originales.

Para combinar fuentes conocidas con la búsqueda, añade hasta cinco URL HTTPS públicas en **Referencias para leer antes de los resultados**. Comparten el presupuesto de lectura y los filtros de dominio y publicación. Se comprueban aunque los buscadores fallen. La selección final depende de los pasajes encontrados. Para leer enlaces sin búsquedas públicas, pégalos en el campo principal.

Para un documento largo, marca **Solo frases exactas** y elige hasta cinco pasajes separados por frase y documento. La muestra se reparte a lo largo de la lectura. El número de aparición cuenta todas las coincidencias literales sin solapamiento del texto capturado, incluidas las que no se muestran.

En **Contrastar**, abre **Buscar en estas capturas** para probar hasta cinco frases locales en los resultados leídos. Marca **Solo frases exactas** para exigir coincidencias literales. Se conservan las versiones originales aunque la página cambie después. Las capturas caducadas quedan fuera hasta que repitas la lectura.

Tras contrastar fuentes, abre **Investigar lo que falta**. Escribe la pregunta pendiente, elige pasajes y pulsa **Proponer otra ronda**. El modelo del Hub recibe la pregunta, las búsquedas anteriores y el texto seleccionado. Revisa las citas que respaldan cada propuesta y pulsa **Editar nueva ronda** para sustituir las consultas y frases locales. Comprueba los filtros y referencias antes de buscar. Si una lectura ha caducado, vuelve a leerla.

En **Contrastar**, marca **Desglosar los datos que comprobar** antes de preparar el plan. Compara los apartados de tu pregunta con las consultas propuestas. La lista de hasta cuatro datos queda fuera de las búsquedas públicas.

En **Contrastar**, escribe una pregunta y pulsa **Proponer búsquedas**. Revisa las consultas públicas y las frases sugeridas para localizar pasajes en las fuentes. **Usar propuesta** sustituye el contenido de ambos campos. Puedes editarlo y ajustar los filtros antes de investigar. Las sugerencias proceden del modelo de la familia y están pendientes de comprobación.

Abre un enlace público directo a un CSV o TSV y elige su separador en **Leer como archivo de datos**. Pulsa **Ver filas** para recorrer los registros y comprobar la huella del archivo. **Guardar en expediente** conserva la tabla. El recuento incluye la primera fila. El lector admite archivos rectangulares UTF-8 de hasta 1 MiB y 100 000 celdas. Trata los campos como texto de terceros y evita ejecutar fórmulas. Las posiciones se refieren al texto normalizado con tabuladores.

Abre una página HTML pública y elige **Leer una sección HTML**. Indica el identificador exacto que aparece tras # en el enlace. La captura solo conserva el texto estático de ese elemento. Un encabezado incluye los elementos siguientes del mismo contenedor hasta otro encabezado de nivel igual o superior. Un término de definición incluye sus descripciones consecutivas. Esta lectura no interpreta CSS ni ejecuta scripts.

Para una lista pública de registros JSON, elige **Leer como archivo de datos** y **Leer registros JSON**. Deja la ruta vacía si la lista está en la raíz o escribe un JSON Pointer como `/items` o `/1`. La primera fila muestra los nombres de campo ordenados. Cada celda conserva el valor JSON compacto, incluidas las comillas de texto, las estructuras anidadas y null. Una celda vacía indica un campo ausente.

En **Contrastar**, escribe las búsquedas en la caja principal y, si conviene, hasta cinco frases distintas para localizar en las fuentes. Estas frases se aplican localmente para seleccionar pasajes. Con enlaces directos, añade las frases en la caja principal. El archivo temporal conserva hasta 128 lecturas o 96 MiB de datos serializados. Las capturas con imagen salen del archivo como máximo tras 32 entradas nuevas. Guarda un expediente si quieres conservar pruebas.

En una lectura PDF, abre **Ver página del PDF**, elige una página y pulsa **Mostrar página**. Coteja gráficas, tablas y notación matemática con la página original. El lector vuelve a descargar el documento público por HTTPS y verifica su SHA-256 antes de generar la imagen con Kafka.

En el lector, marca **Exacta** y pulsa **Localizar** para resaltar una frase de hasta 480 caracteres. Recorre las apariciones sin solapamiento en la misma captura. Solo se cuenta el texto leído y se excluyen las coincidencias que cruzan páginas de un documento.

La búsqueda de pasajes localiza términos japoneses y chinos de varios caracteres dentro de texto continuo. Separa los términos con espacios. Los dígitos de ancho completo de estos términos equivalen a los ordinarios, salvo en frases exactas. Las citas y sus posiciones conservan el texto original.

En **Contrastar** puedes revisar hasta nueve o doce páginas para obtener hasta seis con coincidencias completas. El informe inicial distingue coincidencias parciales, páginas descartadas y posiciones finales. Puedes priorizar las consultas pendientes para elegir las páginas que cubran más preguntas distintas. El informe indica qué resultados coinciden con cada consulta antes de recortar las citas. Por defecto se leen solo los enlaces pegados. Si añades consultas en líneas separadas, puedes seguir hasta seis enlaces de esas páginas, con un máximo total de doce. Se eligen rutas HTTPS del mismo origen sin parámetros de consulta. Revisa el pasaje de la página enlazada antes de citarla. Activa la lectura de destinos DOI para consultar páginas HTTPS que declaren el mismo identificador en sus metadatos. En Estudios, puedes priorizar documentos abiertos. Para estas copias se comprueba que el título del índice figure al principio del documento, tras la portada del repositorio si se reconoce antes de extraer citas. Solo se puede citar el texto recuperado.

En los filtros de búsqueda y en los expedientes, **Solo estos dominios** restringe las fuentes a una lista de hasta seis nombres de dominio. **Excluir dominios** admite hasta 32 excepciones y tiene prioridad. Ambos filtros incluyen subdominios. Usa nombres ASCII sin rutas y separa con comas. Las búsquedas web se reparten entre los sitios y los idiomas elegidos, con un máximo de seis combinaciones. El filtro afecta a los resultados y la evidencia. Los proveedores y el Hub pueden consultar otros dominios o seguir redirecciones.

En la lectura de una página pública, **Pistas del medio** permite elegir subtítulos, descripciones o capítulos declarados mediante HTML. Solo aparecen enlaces HTTPS sin parámetros. Pulsa **Leer pista** para consultar un WebVTT y **Localizar** para buscar una frase. Cada cita muestra el intervalo de los subtítulos y la posición en el texto normalizado. La pista se lee al solicitarla, sin reproducir el medio.

En **Vídeos** busca por tema y combina el canal con web, imágenes, estudios, noticias y código. Los resultados distinguen las fichas de YouTube y Vimeo de los enlaces de índice y los registros públicos de PeerTube en Sepia. Incluyen autor, duración y publicación cuando constan. La antigüedad máxima descarta los vídeos sin fecha del proveedor. Para comprobar afirmaciones abre la fuente y consulta la grabación o su transcripción.

En **Contrastar**, indica una o dos fechas de publicación para limitar la evidencia a ese periodo inclusivo. Se comprueba la fecha declarada en la página, también al pegar enlaces. El detalle muestra las señales de publicación y de modificación por separado. Sin fecha verificable, con metadatos parciales o en conflicto, o fuera del periodo, la fuente queda identificada sin aportar citas. El filtro de antigüedad del buscador se aplica por separado.

En **Lugares**, busca una localidad pública y, si conviene, indica dos letras de país. Indica el idioma del nombre con dos letras o déjalo en automático para probar idiomas según la escritura si no hay resultados. Revisa las variantes consultadas, que pueden incluir sufijos administrativos japoneses o coreanos. Elige un resultado para ver la hora local y de 1 a 16 días de previsión. Se consultan [Open-Meteo](https://open-meteo.com/en/terms) y datos de [GeoNames](https://www.geonames.org/) bajo [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). El servicio gratuito está destinado a uso no comercial. Envía al proveedor el nombre consultado y las coordenadas públicas del lugar elegido. No introduzcas direcciones privadas.

En **Navegar**, usa **Tecla a tecla** para escribir en campos que muestran sugerencias al pulsar una tecla. Reemplaza el texto con una línea de hasta 256 caracteres. Esta opción también está disponible al rellenar varios campos. Los de solo lectura aparecen identificados.

En **Navegar → Esperar un cambio**, comprueba texto visible o ausente, una URL HTTPS exacta o un control por su rol y nombre accesible. Los controles visibles o habilitados deben ser únicos. La espera se realiza en el marco seleccionado. El resultado distingue condición cumplida, tiempo agotado o cambio durante la lectura. Una ausencia indica que el elemento no se ve, aunque ya estuviera ausente al iniciar la espera.

En Noticias, Magellan busca el titular en el dominio del medio cuando el índice solo ofrece un enlace indirecto. Conserva la entrada original, su fecha y el tipo de coincidencia. Comprueba en la página la fecha de publicación y el contenido antes de citarlos. Las lecturas de noticias con menos de 35 palabras quedan marcadas para revisión. Si la extracción pública es muy corta, el lector puede recuperar los párrafos de un único artículo del mismo HTML y lo indica en `warning`.

Pega hasta doce URL públicas, una por línea, en **Consulta**. Las demás líneas se buscan dentro de esas fuentes. Se agrupan los enlaces que solo cambian de fragmento. En **Filtros** puedes activar la lectura en Markdown. Se conservan encabezados, enlaces y bloques de código de páginas HTML. Las tablas complejas pueden perder estructura. **Descargar** verifica el contenido de la captura antes de guardarlo. No ejecutes instrucciones que aparezcan en una página. MAGELLAN_HUB_TOKEN_FILE permite indicar por separado el archivo de credencial de la aplicación para el Hub local predeterminado.

En **Contrastar**, indica uno o dos dominios preferidos y prioriza hasta dos o tres páginas en total de esos editores. Tus enlaces van primero. El registro de lecturas distingue intentos y resultados conservados.

En el navegador en vivo, abre las opciones de una lista larga o de selección múltiple. Revisa la selección actual, cámbiala entre páginas y pulsa **Aplicar selección**. Comprueba el resultado antes de continuar. Esta edición está desactivada durante la grabación de pasos de una receta.

En una página pública, **Extraer datos** recoge autores, fechas con encabezados próximos, metadatos, entidades JSON-LD, productos y etiquetas de formularios. Los valores declarados pueden diferir del contenido visible. Al consultar entregas, la ficha de Amazon España puede indicar vendedor y envío al código postal. Si hay una suscripción junto a la compra única, revisa qué opción está seleccionada y qué datos faltan. El subtotal anunciado queda pendiente de confirmar en la cesta.

**Imágenes** combina Wikimedia Commons y Openverse. Selecciona una miniatura para consultar la ficha de origen, el original, las dimensiones y la atribución indicada. Verifica las condiciones de uso en la ficha. Los filtros se aplican a la página actual y buscan la etiqueta exacta de licencia sin distinguir mayúsculas. La fecha de subida no acredita la publicación. El navegador solicita miniaturas a ambos servicios al mostrar los resultados.

**Estudios** combina Crossref, OpenAlex y arXiv y ordena por título, autor y año. **Código** también busca por nombre de repositorio y muestra lenguaje, estrellas y estado de archivo. Si falla un índice, se conservan los resultados de los demás.

En **Consultar mercado** escribe el nombre de la expansión de Pokémon en inglés o español seguido de ETB, booster bundle o booster box. TCGdex identifica nombres equivalentes. El índice público de productos sellados de Slabr (tramo de 20 o más) ofrece referencias de Cardmarket por idioma con fecha y enlaces. Los precios de más de dos días aparecen como antiguos. Confirma existencias, estado y envío por separado.

En **Consultar mercado**, escribe una búsqueda para Google Shopping España o pega el enlace limpio de una ficha para consultar recogida por provincia en GAME o referencias europeas por idioma en TCGGO y Cardmarket. Si Shopping falla, aparecen por separado resultados web. Los precios son orientativos y excluyen el envío.

En **Contrastar búsquedas y calcular envío**, escribe un producto y activa **Buscar fichas de tienda**. Cuatro consultas adicionales buscan rutas habituales de producto, también en dominios españoles. Las etiquetas indican qué enlaces conviene comprobar. Verifica tienda, edición y entrega antes de comparar.

**Contrastar búsquedas y calcular envío** intercala hasta cinco consultas, muestra los fallos por proveedor y permite comprobar una unidad con destino en España. La cotización usa una sesión de invitado independiente, envía el destino a la tienda y descarta la cesta al cerrar. Admite tiendas compatibles con Shopify, WooCommerce y Wix, y comprueba restricciones de entrega en Amazon España. Si faltan gastos o una variante, el total queda pendiente.

Buscador local y biblioteca de fuentes. La mesa de investigación permite consultar la web, noticias, publicaciones científicas y repositorios. Muestra el dominio y el motor de cada resultado. Abre una página para comparar el extracto con el contenido leído, la dirección final y el estado de la respuesta.

## Uso

- Abre Magellan desde el Hub o pulsa **Investigar** en la tarjeta de otra aplicación. Cada origen tiene una colección propia. Para abrir una colección por URL usa `/?scope=nombre`.
- Escribe una consulta o pega una dirección HTTP o HTTPS pública. En **Filtros** puedes limitar el dominio, excluir términos separados por comas, indicar la antigüedad y omitir la caché. Los plazos dependen del proveedor.
- **Contrastar** admite hasta cinco consultas, una por línea. Lee primero dominios distintos y permite ampliar los extractos. **Renderizar** usa el navegador del Hub. **Explorar enlaces** sigue enlaces del mismo servidor que coinciden con las palabras indicadas.
- **Guardar** conserva una página y admite notas locales. Selecciona una frecuencia para vigilarla mientras el servicio está activo. El primer registro es silencioso. **Biblioteca** conserva hasta ocho versiones por página, con fragmentos añadidos y retirados. Una retirada, un cambio de destino y un bloqueo de acceso tienen estados distintos. Los errores y las copias obsoletas no sustituyen una versión válida.
- Usa **Citar** para copiar un título y su dirección. Exporta la selección visible como Markdown desde el listado.

En **Filtros** puedes indicar hasta tres idiomas web, por ejemplo `es-ES, en`, y combinar canales. La página del buscador web se elige con un número del 1 al 10. En **Dominios preferidos** puedes sugerir hasta ocho dominios. Si faltan resultados de alguno, se hacen hasta dos consultas específicas por búsqueda web sin ampliar una restricción de dominio. El primer resultado de cada editor preferido recibe prioridad. Una misma página encontrada por varios motores sigue siendo una sola fuente.

## Pasajes de una fuente

En **Contrastar** y **Explorar enlaces**, Magellan busca palabras de cada consulta en hasta 600.000 caracteres de texto, en tramos de lectura de hasta 48.000. Prioriza el tramo que reúne más términos distintos y, en caso de empate, el más corto. **Copiar pasaje** conserva el texto literal, la dirección final, las posiciones y la huella SHA-256 del texto completo del lector. **Seguir leyendo** usa la misma captura. **Localizar** busca en todo el texto recuperado. Marca **Exacta** para buscar una secuencia literal sin distinguir mayúsculas.

Los pasajes son coincidencias de palabras. Comprueba el contexto antes de citar. Las páginas bloqueadas, retiradas, sospechosas, redirigidas sin verificar o servidas desde una copia obsoleta no generan pasajes.

## Navegación en vivo

Usa **Ver foco** para localizar el control activo del marco seleccionado. En **Gesto → Pulsar tecla**, elige control y tecla y pulsa **Aplicar**. Revisa el foco, las opciones activas, los valores de los deslizadores y los grupos desplegados tras cada paso. Una opción resaltada puede estar pendiente de confirmación. Para volver a ver los demás controles, vacía el filtro y pulsa **Buscar**.

Desde una fuente HTTPS pulsa **Navegar**. La captura muestra la página y la lista contigua permite buscar controles, seguir enlaces, escribir en campos de búsqueda y pulsar Intro. El botón + abre otra pestaña. **Extraer datos** reúne encabezados, tablas y ofertas declaradas en JSON-LD. El texto y los datos estructurados proceden del sitio. Contrasta el precio, la disponibilidad y la fecha con la ficha. **Leer fuente** captura el texto visible y la imagen actual. **Comparar pestañas** localiza líneas por campo. **Guardar pestañas** conserva sus textos en un expediente. Se necesitan direcciones distintas.

Activa **Numerar controles** para relacionar la lista con la captura. Usa **Dirección, marcos y gestos** para cambiar de marco, mover el cursor, pulsar teclas, hacer doble clic, arrastrar o imprimir la pestaña en PDF. **Pulsar en la imagen** acepta un punto de la captura si la página conserva la misma imagen. **Historial visual** conserva las últimas 32 observaciones públicas en memoria y permite comparar dos de la misma pestaña. La comparación resalta diferencias de los píxeles y muestra cambios en las ventanas de texto y controles. Al ceder el mando se pausa la grabación.

En una tabla con desplazamiento interno, pulsa **Bajar** o **Subir** para avanzar por tramos, o **Arriba** y **Abajo** para ir a los extremos. Comprueba los números de fila en cada posición. Al guardar se incluyen solo las filas presentes en el documento en ese momento.

Abre **Extraer datos → Figuras e imágenes** en una sesión pública. Elige **Capturar figura** para desplazarte al gráfico y ver su imagen y las etiquetas disponibles. Revisa si hay superposiciones o etiquetas incompletas antes de usar **Guardar en expediente**. Una estimación visual puede diferir del valor publicado.

**Extraer datos** lee también encabezados y tablas en raíces abiertas del DOM de sombra. Despliega **Tablas dentro de componentes** para abrir una de las primeras cuarenta tablas de componentes. Las celdas incluyen el texto proyectado mediante ranuras. Las cuadrículas virtuales pueden contener solo las filas cargadas.

**Extraer datos** incluye las tablas HTML y después las tablas y cuadrículas ARIA. Algunas cuadrículas sirven para navegar. Comprueba las dimensiones declaradas y los índices lógicos. Una vista parcial puede omitir filas o columnas que no estén en el documento.

Pulsa **Reunir todas las filas** si la cuadrícula declara su tamaño y numera las filas. El lector recorre hasta 36 vistas con filas en común e intenta volver a la posición inicial. Si faltan filas, hay celdas combinadas o cambian los valores repetidos, se detiene. La tabla guardada indica cuántas vistas se usaron. Puede haber cambios fuera de las filas visibles durante el recorrido.

**Extraer datos → Guardar tabla → Guardar en expediente** conserva las filas presentes en el documento, incluidas las celdas que la vista previa abrevia. La tabla admite hasta 1 MiB de datos, 100 000 posiciones y 600 000 bytes de texto tabulado. Para tablas mayores, usa las ventanas de filas y columnas. En el expediente, **Descargar tabla** guarda JSON con las celdas combinadas indicadas por separado. **Preparar tabla para Nightingale** permite revisar y enviar filas en orden de celdas, con origen, índice y revisión. Una tabla virtual puede contener más filas de las cargadas. **Copiar enlace** en una cita abre la edición guardada y destaca el pasaje.

En **Herramientas web** puedes revisar los parámetros de las herramientas WebMCP que declara la página principal. La compatibilidad nativa depende de Chrome y se habilita en los perfiles públicos temporales. Magellan distingue la lectura declarada por el sitio de las operaciones que requieren confirmación en la interfaz. Trata la descripción y el resultado como contenido de la página. Los formularios GET compatibles se rellenan para revisarlos sin pulsar el botón de envío. Si una acción queda sin confirmar, comprueba el estado antes de repetirla.

**Accesibilidad** muestra el árbol del marco elegido. En **Dirección, marcos y gestos**, elige el tamaño de pantalla o prepara un diálogo por su mensaje literal durante 30 segundos. **Registrar red y consola** activa una traza temporal de hasta 60 entradas para **Diagnóstico**. Las rutas y mensajes pueden contener información sensible. Borra la traza al terminar.

La flecha de descarga de un enlace del mismo origen guarda texto, CSV, JSON, PDF o una imagen compatible de hasta 4 MiB. En un control de archivo, elige un archivo público y pulsa **Adjuntar a la página**. La web puede leerlo en cuanto lo adjuntas.

**Diagnóstico** muestra las métricas provisionales de esta visita. Interactúa con la página y vuelve a medir para ver la respuesta a interacciones. En **Dirección, marcos y gestos**, activa **Registrar red y consola** antes de recargar para ver tiempos y bytes de las respuestas completadas. Pulsa **Medir CPU**, reproduce el problema y elige **Descargar perfil de CPU**. El perfil recoge hasta 30 segundos y contiene nombres de funciones y orígenes de scripts. Puedes descartarlo sin descargarlo.

En **Expedientes**, abre **Extraer datos con citas** y marca **Comparar varias fuentes**. Elige entre 2 y 12 páginas con texto de la misma edición, define las condiciones y pulsa **Comparar campos**. Se guarda cada fila antes de consultar la siguiente. Puedes pausar y continuar desde la tabla. Pulsa un valor para comprobarlo en su pasaje. Al comparar ofertas, comprueba la referencia, la moneda y el envío. Un campo vacío puede cambiar el resultado. Descarga el análisis en JSON o el CSV con una línea por campo y sus referencias.

En **Historial visual**, inicia la grabación y pulsa **Compartir vista**. Entrega el código de observación solo a quien pueda ver la captura actual y las siguientes, incluidas otras pestañas que actives. En **Expedientes → Seguir una sesión**, el código permite seguir el último paso con imagen, sin tomar el mando. **Revocar vista**, pausar, borrar, ceder el control o cerrar la sesión invalida el código. Para comparar cambios de accesibilidad, guarda dos pasos con **Accesibilidad** en la misma pestaña, marco y posición del árbol y elige **Ver diferencias**.

En una pestaña pública, usa **Localizar texto en la página** para desplazarte hasta una frase. Recorre las apariciones con **Anterior** y **Siguiente**. Si cambia el texto, repite la búsqueda. Se buscan nodos de texto dentro de cada bloque del marco seleccionado, incluso si cambia el formato de la frase. Se omiten los campos editables, las secciones ocultas y las superficies de dibujo. Revisa en la captura si hay recortes o elementos superpuestos.

En una pestaña pública, escribe hasta doce términos y pulsa **Por relevancia**. Aparecen primero los controles que coinciden con más términos. Las palabras de la etiqueta tienen prioridad sobre las coincidencias parciales y las rutas de los enlaces. Puedes elegir el mismo orden para los términos del filtro en **Navegar por objetivo**.

En **Navegar por objetivo**, activa la ordenación y deja el filtro vacío para localizar controles a partir del objetivo. Comprueba el control propuesto y el destino antes de aplicar cada paso. Usa el filtro para elegir tus propios términos.

En una pestaña pública, abre **Navegar por objetivo** y describe el próximo paso. Puedes filtrar controles e incluir una captura para el modelo del Hub. **Proponer acción** sugiere un control de la ventana observada. Comprueba el nombre y el destino antes de pulsar **Aplicar propuesta**. Para verificar el resultado, indica un texto completo que deba aparecer. Si la página cambia, pide una nueva propuesta. Ante un resultado incierto, comprueba la página antes de repetir.

Usa **Buscar en el árbol de accesibilidad** para encontrar texto o una expresión regular dentro del marco activo. En **Dirección, marcos y gestos**, elige **Identificar control** para comprobar si tiene un localizador único. También puedes descargar una imagen del control o de la página completa. Sobre la captura, elige la acción y señala uno o dos puntos para mover el cursor, pulsar, desplazar, arrastrar o recortar. Si la imagen cambia, vuelve a observar antes de actuar.

**Soltar archivo sobre un control** comparte el archivo con la página. Comprueba el resultado en destino. En **Preferencias de prueba**, guarda una copia temporal de las cookies del host y los valores locales y de sesión del sitio. Solo funciona con una pestaña pública. Restaurar o vaciar activa el modo de prueba. Recarga la página para ver los efectos. La copia desaparece al cerrar la sesión.

En **Guardar grupo de pestañas**, revisa las direcciones completas y confirma el grupo. Abre **Expedientes → Grupos de pestañas** para recuperar las direcciones, el tamaño, la posición y la pestaña activa en un perfil nuevo. La comparación usa el texto del documento principal en el momento de la carga. Los cambios dinámicos, formularios y sesiones de cuenta no se restauran.

**Comprobar controles y formularios** permite verificar la visibilidad, el texto, una lista o el estado de un control. Puedes rellenar hasta doce campos públicos sin pulsar el botón de envío. **Pruebas de red** permite desconectar la sesión y simular respuestas JSON a solicitudes GET del mismo origen. Las sesiones alteradas se marcan como prueba hasta su cierre. Abre otra sesión para guardar evidencia.

Con **Grabar recorrido**, realiza una secuencia de hasta doce acciones en la pestaña actual. Revisa los valores públicos, indica qué texto debe verse tras cada paso y guarda el recorrido. Reprodúcelo desde **Expedientes**. La ejecución se detiene si un control resulta ambiguo o no aparece el texto esperado. Para intervenir durante una sesión del agente, abre **Tomar el control**, pega la sesión cedida y pulsa **Devolver al agente** al terminar.

Esta función requiere Node.js 22, Chrome y `npm ci` en la carpeta del ejecutable. Cada sesión abre un perfil temporal mediante Playwright. Admite cuatro sesiones de seis pestañas y expira a los ocho minutos de inactividad. La navegación automática usa HTTPS público con IPv4 y solicitudes GET o HEAD. Para elegir Edge usa `MAGELLAN_CHANNEL=msedge`.

Al grabar, marca **Esperar intervención manual** para sustituir una acción por una pausa. Especifica el texto nuevo que confirmará el resultado. Durante la reproducción, completa el paso, pulsa **Revisar paso** y elige **Comprobar sin repetir**. Si falta un control con un resultado esperado, revisa las alternativas y pulsa **Usar y comprobar**. El texto esperado debe aparecer como un elemento visible completo. Al terminar guarda el recorrido corregido como copia. Los pasos previos se conservan mientras siga abierta la sesión.

En **Expedientes → Ventana con cuenta**, introduce la dirección HTTPS y pulsa **Abrir ventana temporal**. Completa el acceso en Chrome, vuelve a Magellan, actualiza las pestañas y elige cuál compartir. Pasa el código al agente para que pueda leer el texto y las tablas de esa página y desplazarse por ella. Las acciones de cuenta se realizan directamente en Chrome. Para retirar el acceso, pulsa **Dejar de compartir**. Cambiar de documento invalida la lectura. Al salir de Expedientes se cierra esa ventana.

En **Mapa del sitio**, empieza con los enlaces de la página. Prioriza términos, limita la ruta a un prefijo como `/docs/` y elige hasta tres niveles adicionales y doce páginas en total. **Trazar mapa** recorre enlaces del mismo host. Selecciona hasta treinta direcciones y pulsa **Preparar expediente**. **Comparar con la web** repite la configuración del mapa mostrado. Un enlace ausente puede haber quedado fuera de la muestra. El mapa admite también índices XML públicos.

En **Contrastar**, elige **Contexto de lectura** para recibir solo citas completas. El límite cuenta caracteres de los pasajes. Se mantiene la cobertura por pregunta y se distinguen los indicios. **Abrir lectura guardada** recupera el contexto de la misma captura mientras siga en memoria. En un expediente, **Citas del informe** permite limitar también los pasajes de la descarga. Los cambios y los metadatos quedan fuera del recuento.

## Contrastar un texto

**Contrastar** lee un texto pegado, o uno de otra app (un capítulo, un acta, una publicación), lo separa en afirmaciones que se pueden buscar y consulta páginas públicas para cada una. El texto se ve entero, con cada afirmación subrayada según el resultado: coincide, no coincide, sin decidir, por revisar o sin fuente. Al elegir una aparecen la cita literal, su página y la corrección, que se puede cambiar; también se puede buscar otra vez con otras palabras y decidir el resultado a mano.

**Proponer correcciones** las manda a la app dueña del texto como propuesta, con la cita y la dirección de cada fuente: allí se aceptan o se descartan una a una. Si el texto no viene de ninguna app o la suya no admite propuestas, **Copiar corregido** deja el texto con los cambios. Una cita que no está palabra por palabra en la página no decide nada. Sin modelo, Magellan elige las frases con cifras y nombres, enseña los pasajes y deja la decisión a la persona.

Para agentes: `magellan_check`.

## Expedientes

En una captura reciente o una edición guardada, marca frases exactas y completa **Junto a esta frase**. Se buscan las parejas más cercanas en cualquier orden dentro de 480 caracteres de la misma página. La separación cuenta caracteres Unicode entre las dos frases. El número de apariciones sigue contando todas las coincidencias de la frase principal.

En **Buscar en la edición guardada** escribe hasta cinco búsquedas, una por línea. La búsqueda exacta muestra hasta tres pasajes por frase y fuente. **Abrir cita guardada** resalta el texto de esa edición sin volver a visitar la web. La vista reserva 12.000 caracteres para citas e indica cuántas se omiten.

En un expediente guardado, elige **Citas del informe** y pulsa **Informe PDF** cuando termine la lectura. El PDF recoge las preguntas, citas, números de fuente, referencias locales, cambios y avisos de esa edición. Puedes abrir las fuentes HTTPS y consultar las referencias en la colección original. Chrome imprime en local sin volver a visitar las páginas. Mantén report-pdf.cjs junto al ejecutable.

Para partir de una pregunta abre **Planificar con el modelo del Hub** en un expediente nuevo. **Proponer plan** prepara consultas, dominios sugeridos, canales y campos editables. Comprueba los dominios y los términos antes de iniciar la investigación. Podrás ajustar la búsqueda en **Idiomas, dominios y fuentes**.

En la edición terminada abre **Extraer datos con citas**. Selecciona la fuente, especifica las condiciones y añade hasta doce campos de texto, número, entero o fecha ISO. La respuesta se conserva con la edición. Pulsa una cita para verla en contexto o descarga el análisis como JSON. Se comprueba que cada cita y valor estén en la fuente. Revisa también que describan la variante, unidad y fecha correctas. Un campo ausente, ambiguo o sin verificar devuelve un valor nulo.

Pulsa **Guardar en expediente** en el lector o abre **Expedientes** y escribe hasta cinco consultas. Puedes limitar el trabajo a una lista de direcciones. Elige un presupuesto de hasta treinta páginas, la profundidad de enlaces del mismo sitio y los campos que quieres comparar. En documentos públicos, Kafka extrae hasta cien páginas de un archivo de hasta 25 MB. Marca OCR para solicitar reconocimiento cuando haga falta. Las lecturas parciales se indican en la ficha.

Cada celda abre el contexto de la primera línea que contiene el campo. Una frase distinta se marca para revisión. Compara los fragmentos antes de interpretar una discrepancia. El recuento de dominios y textos distintos permite detectar copias literales. Una coincidencia de palabras puede ser solo un indicio.

En **Cobertura**, un grupo reúne fuentes del mismo dominio o con texto coincidente. Una posible republicación indica solapamiento alto de secuencias de cinco palabras. Revisa la procedencia antes de contar confirmaciones independientes. **Informe Markdown** e **Informe JSON** incluyen el estado de cada pregunta, variantes y citas de la edición elegida. En los cambios de un campo, abre el fragmento anterior y el actual para ver qué entregas conviene revisar.

En **Analizar la edición**, escribe la afirmación que quieres comprobar y pulsa **Contrastar citas**. Se envían fragmentos al modelo del Hub. Magellan coteja cada cita con la edición original y permite volver a su contexto. Revisa si las condiciones son comparables y si la interpretación se sostiene.

Para leer un gráfico, usa **Navegar**, sitúa el gráfico en pantalla y elige **Leer fuente → Guardar en expediente**. Selecciona la captura en **Material**. Arrastra para delimitar la zona y pulsa **Interpretar gráfico**. Compara los valores detectados y las estimaciones con la imagen guardada. Puedes descargar el análisis o repetirlo.

En **Expedientes**, ajusta **Segundos por ejecución** entre 1 y 480. Cada pausa conserva las lecturas terminadas. Al pulsar **Continuar**, puedes cambiar el tiempo para las siguientes ejecuciones. Si quedan direcciones pendientes al alcanzar el máximo de páginas, sube el total hasta 30 con **Ampliar y continuar**. Se mantiene la edición y sus citas. El tiempo activo excluye las pausas y se reinicia al crear otra edición.

Puedes pausar el trabajo, continuarlo y crear una nueva edición. Las capturas iniciales se conservan en el disco local. Las siguientes ediciones vuelven a consultar las direcciones públicas y no reproducen las interacciones de la sesión. La vigilancia de campos compara el contenido de las líneas seleccionadas. Revisa las entregas afectadas desde el aviso de cambio. El servicio debe estar activo para vigilar.

En cada pasaje, **Preparar entrega** permite descargar la cita o comprobar los datos antes de enviarlos a una aplicación del Hub. Elige el proyecto cuando proceda y revisa el contenido. Tras confirmar, conserva el recibo. Si el resultado queda sin confirmar, comprueba el destino antes de volver a actuar.

Las investigaciones, sus citas y las páginas guardadas se listan, se ven y se exportan para las demás apps (`GET /api/family/things`, `/api/family/things/preview`, `/api/family/material`): una investigación en Markdown, PDF, su tabla en CSV o JSON; una cita con la dirección de su fuente; una página en Markdown o su enlace. Un enlace de cualquier app se puede leer y guardar en la biblioteca. `/?case=<id>` y `/?page=<id>` las abren en su colección.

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

Necesita la versión de Go indicada en `go.mod`. La interfaz compilada se distribuye en `ui/`. Para regenerarla desde `src/`, ejecuta `npm ci` y `npm run build` antes de compilar el servicio.

Los ajustes opcionales de `data/settings.json` incluyen `Port`, `Hub` (por defecto http://127.0.0.1:8810) y `Searx` (por defecto http://127.0.0.1:8080, con formato JSON habilitado). Para un servidor remoto ya configurado, indica un alias SSH en `SSH` y el puerto local al servidor en `RemotePort`. Requiere autenticación no interactiva y curl remoto. La aplicación no publica el puerto remoto. Estudios consulta Crossref y Código consulta GitHub. Las búsquedas transmiten términos al proveedor elegido. Las páginas, el navegador y las noticias usan el Hub. La caché de consultas en memoria dura diez minutos y se comparte entre aplicaciones. Las colecciones separan el trabajo por tema dentro de la misma instalación local.

## Integración

El manifiesto registra el proceso y el transporte MCP de entrada y salida estándar. Consulta [FAUSTUS.md](FAUSTUS.md) para el contrato. `engine.go` gestiona fuentes y caché, `research.go` la lectura y exploración, `library.go` las revisiones y `main.go` la API. `go test ./...` ejecuta las pruebas del motor. Licencia MIT. Avisos de terceros en `licenses/`.
