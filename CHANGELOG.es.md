# Historial de cambios – I am THE SWARM

🇵🇱 [Polski](CHANGELOG.md) · 🇬🇧 [English](CHANGELOG.en.md) · 🇨🇳 [中文](CHANGELOG.zh.md) · 🇮🇳 [हिन्दी](CHANGELOG.hi.md) · 🇫🇷 [Français](CHANGELOG.fr.md) · 🇺🇦 [Українська](CHANGELOG.uk.md)

Los cambios más recientes, arriba. La primera sección se añade automáticamente a la descripción de cada versión en GitHub.

## 2026-12-28 – Privacidad del código y las versiones
- Se eliminaron identificadores de cuentas personales del código, la interfaz y los metadatos de los instaladores. El actualizador identifica el proyecto mediante el ID estable del repositorio y sigue comprobando el origen y SHA-256 de los archivos.
- Se añadieron controles del código y los archivos de distribución antes de publicar. Las notas históricas están en el [archivo](docs/RELEASE-HISTORY.md).

## 2026-12-19 – Carpetas de modelos e importación de herramientas
- Modelos y Dispositivos comparten la carpeta predeterminada. Cambiarla no mueve archivos ni modifica las carpetas de búsqueda y descarga.
- Se mejoraron las rutas Unicode y la validación ZIP/JSON. Se verifican las copias, se muestran los conflictos de nombres y se pueden mover modelos Whisper GGML individuales desde la carpeta anterior.
- **Comprueba la carpeta anterior de cada modelo tras importarlo o moverlo.** La importación conserva el original. Un conflicto de nombres puede impedir el traslado. Antes de borrar nada, comprueba que el modelo de destino esté completo y funcione. **Mejora pendiente:** detectar e indicar automáticamente los archivos que quedan en la carpeta anterior.

## 2026-12-10 – Calidad, actualizaciones, registro (revisión sénior)
- **Las pruebas controlan las publicaciones:** CI ejecuta `go vet` y las pruebas (con detector de carreras) antes de compilar – una prueba fallida ya no llega a los dispositivos. Se añadió un escaneo de seguridad (govulncheck, staticcheck, gosec).
- **Actualizaciones más seguras:** firma ed25519 independiente de GitHub (verificada antes de instalar; se activa con una clave – ver docs/AKTUALIZACJE.md), despliegue por fases con «canario» (un build malo no se propaga a todo el enjambre) y vuelta a la versión anterior cuando una nueva entra en bucle de reinicios.
- **Registro preciso:** el nivel «todo» registra cada solicitud (quién, resultado, tamaño, tiempo) y una traza completa tras un fallo; los secretos (claves, contraseñas) se ocultan. El nivel se ajusta en los ajustes del dispositivo.
- **Versión del formato de datos:** la configuración y el estado del enjambre llevan un número de formato y migraciones – versiones distintas en el enjambre no malinterpretan sus datos.
- **Orden en el código:** el modelo de autenticación está documentado y probado; el script del panel se sacó de `index.html` a su propio archivo (2745 → 190 líneas), sin cambios de comportamiento. Notas: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.

## 2026-12-10 – Seguridad, lista de descargas, progreso de actualización, resistencia a fallos
- **Vulnerabilidad crítica corregida:** un sitio web abierto en un navegador de un dispositivo del enjambre podía enviar órdenes al panel (CSRF) y ejecutar cualquier programa, o leer la clave del enjambre (DNS rebinding). Ahora se bloquean las solicitudes de otros sitios y los derechos de «este dispositivo» solo funcionan en 127.0.0.1/localhost.
- Los archivos HTML/SVG abiertos en la vista previa quedan aislados: no pueden acceder al panel.
- Cambiar los programas de las herramientas, las carpetas, las rutas del motor y el sitio web requiere el rol de administrador (un operador ya no puede ejecutar cualquier programa).
- Cabeceras de seguridad del panel, inicio de sesión reforzado, límites de tiempo de los servidores, los archivos ocultos del sitio web ya no se sirven. Informe (en polaco): [docs/AUDYT-BEZPIECZENSTWA.md](docs/AUDYT-BEZPIECZENSTWA.md).
- **Lista de descargas en la pestaña Modelos:** ✕ junto a cada entrada finalizada y «🧹 Limpiar finalizadas»: quitar solo la entrada o la entrada junto con el archivo descargado. Las entradas terminadas se ocultan solas (ajuste: tras 1 h, 24 h, 7 días o nunca); las fallidas se quedan hasta que las quites.
- **Progreso de actualización de dispositivos:** barra de toda la cola, barra de cada dispositivo y pasos (descarga → tareas → instalación → reinicio).
- **50 fallos simulados** (motor que se cae, red cortada, caída del coordinador, archivos dañados, descarga interrumpida…) – errores corregidos:
  - una respuesta cortada por la caída del motor o sin datos válidos ya no se da por terminada: la tarea se reanuda en otro dispositivo;
  - un modelo desconocido ya no bloquea la consulta: el enjambre usa enseguida el modelo «auto» (modo estricto: error 404);
  - un archivo de ajustes dañado no impide el arranque: la aplicación vuelve a la última copia buena;
  - iniciar sesión a través de un dispositivo que no es el coordinador a veces cerraba la sesión al instante; ahora la sesión funciona de inmediato y el límite de intentos cuenta la dirección real del cliente;
  - un dispositivo quitado del enjambre mientras funcionaba vuelve solo en lugar de quedarse fuera;
  - el mismo archivo ya no se descarga varias veces a la vez y traer un modelo ya no espera para siempre;
  - los ajustes fuera de rango (p. ej. RAM 500 %, número de hilos negativo) se corrigen.
- Compilado con Go 1.26 (correcciones de seguridad); **macOS 12 o posterior**.

## 2026-12-10 – Panel: ajuste de las descripciones
- Las descripciones, distintivos y etiquetas de estado largos (p. ej. «pausa: batería…», «límites forzados · suavizado en…») pasan a la línea siguiente en lugar de salirse de la tarjeta; los botones caben en pantallas estrechas.
- El distintivo «⚠ límites forzados» y la nota sobre la suavización están traducidos a todos los idiomas del panel, con el plural correcto para el número de pasos.

## 2026-12-10 – Respuestas más rápidas
- **Contador tok/s**: cada respuesta y los detalles de la tarea muestran cuántos tokens por segundo generó el modelo (y lo rápido que leyó la consulta).
- **Memoria de contexto de 8 bits** (KV cache q8_0 con flash attention): la mitad de RAM por conversación, conversaciones largas más rápidas y más contexto en la misma memoria. Se elige en los ajustes del dispositivo: 8 bits (por defecto), 16 o 4 bits.
- **La siguiente pregunta no vuelve a leer toda la conversación**: el motor reutiliza la parte ya procesada (prompt cache).
- **Decodificación especulativa**: si el dispositivo tiene un modelo pequeño de la misma familia (p. ej. Qwen2.5 0.5B junto a Qwen2.5 7B), este propone unas palabras por adelantado y el grande las comprueba de una vez. El enjambre lo elige solo (vocabulario compatible, memoria suficiente); bajo la respuesta se ve cuántas propuestas acertaron. Se puede desactivar en los ajustes.
- **Vuelta atrás segura**: si el motor rechaza alguna aceleración, el modelo se vuelve a iniciar sin ella.
- **Hilos solo en núcleos rápidos** en teléfonos y procesadores con núcleos de rendimiento y de bajo consumo.
- **Modelos MoE** en el catálogo: Qwen3 30B A3B Instruct 2507, gpt-oss 20B, LFM2.5 8B A1B: el conocimiento de un modelo grande con la velocidad de uno pequeño. Distintivo «MoE» en la lista de modelos.
- **Modelos auxiliares** en el catálogo: Qwen2.5 0.5B y Llama 3.2 1B.
- **«auto» omite los modelos demasiado lentos**: si hay una opción más rápida, el enjambre no elige un modelo que daría menos de 2 tok/s en un dispositivo (p. ej. elige un MoE en lugar de un gran modelo denso).

## 2026-12-10 – Windows: instalador y panel en el navegador
- **Instalador `setup.exe`** para Windows (x64, ARM64, x86): sin permisos de administrador, acceso directo en el menú Inicio, acceso en el escritorio e inicio automático opcionales, desinstalación en Configuración → Aplicaciones. Los datos del enjambre se quedan en el disco. La versión portátil (ZIP) sigue disponible.
- **El panel del enjambre se abre en el navegador predeterminado** en lugar de en una ventana aparte. La aplicación funciona en segundo plano como icono en la bandeja: doble clic abre el panel, clic derecho muestra el menú.
- La aplicación de Windows ya no necesita Microsoft Edge WebView2.
- Configuración → Aplicaciones muestra la versión actual también tras una actualización desde el enjambre.
- La descripción de cada versión incluye el historial de cambios y la lista de commits desde la versión anterior.

## 2026-12-10 – Un enjambre más rápido (beta 48)
- El planificador asigna tareas unas 24 veces más rápido (0,07 ms en lugar de 1,72 ms por ronda con 8 dispositivos y 400 tareas).
- El panel web cambia solo lo que cambió al actualizarse: las tablas no saltan y los elementos desplegados siguen desplegados.
- Montaje más rápido de respuestas largas del chat, ping comprueba puertos en paralelo, menos cálculos en cuentas y estado.
- Correcciones: la barra de estado ya no tapa la barra de actualización; eliminado un error de concurrencia en el chat.
- Nuevas pruebas: 3000 situaciones registradas del planificador y una prueba de rendimiento.

## 2026-12-09 – El enjambre se centra en la IA (beta 47)
- Eliminados los servicios en contenedores (Jellyfin, torrents, Home Assistant, AdGuard, Syncthing, Vaultwarden, Immich, túnel de Cloudflare) con la instalación de Podman, Docker y cloudflared, y los recursos compartidos de archivos (NAS).
- Se mantienen: chat, modelos, clúster de modelos, memoria y ajuste fino, búsqueda en internet, API, herramientas de IA, archivos de resultados, sitio web desde GitHub, rutinas de IA, herramientas de red.
- Panel traducido por completo al inglés, español, francés, ucraniano, chino e hindi.

## 2026-12-05 – Carga de modelos, idiomas, memoria del enjambre (beta 44)
- La carga de un modelo grande (p. ej. desde una memoria USB) se ve en Panel, Eventos, Tareas y Chat; el enjambre la espera en lugar de mover la tarea.
- El chat puede mostrar el «razonamiento» del modelo.
- Actualizaciones «sin preguntar», activadas desde el coordinador para cada dispositivo.
- Elección del idioma de la aplicación (detecta el idioma del sistema): polaco, inglés, chino, hindi, español, francés, ucraniano.
- Funciona con la pantalla apagada.
- Memoria del enjambre (RAG) y preparación de datos para ajuste fino (LoRA), sin datos sensibles; búsqueda en internet para los modelos.

Cambios anteriores: README.md → „Nowości w 0.7.1”.
