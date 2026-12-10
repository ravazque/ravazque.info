# ravazque.info

Estadísticas para estudiantes de **42 Madrid Fundación Telefónica**, construidas sobre la API de 42. Inicia sesión con tu cuenta de 42 y
ve tu historia en un solo sitio: las horas que has logueado y dónde te sentaste, cada proyecto y cada reintento, tus
exámenes, cada evaluación que hiciste y recibiste, la gente con la que coincidiste, tu promo y tu coalición. En
español e inglés, claro y oscuro, en el azul de 42 o en el color de tu coalición.

En marcha en **https://ravazque.info**. Es un proyecto independiente: no está hecho, gestionado ni respaldado por 42
ni por 42 Madrid Fundación Telefónica.

La página pública con el CV del autor (https://ravazque.github.io) y una página con un pequeño resumen de 42
publicado desde la aplicación (https://ravazque.github.io/ravazque/) están en su propio repositorio,
[ravazque.github.io](https://github.com/ravazque/ravazque.github.io).

*<p align="left"> <c>Selector de idioma del README.md ➜</c> <b>Español</b> · <a href="../README.md">English</a></p>*

## Qué ves

Ocho páginas en la barra (Perfil, Proyectos, Evaluaciones, Coalición, Personas, Logtime, 42 Madrid y tu holy graph, en una página propia). Cada elección (periodo, filtros, vistas) queda en la
dirección, así que cualquier vista se puede guardar o compartir.

- **Perfil**, la página de inicio. Al entrar solo se lee un resumen ligero (unas diez peticiones): arriba, la hucha de
  puntos de evaluación de 42 Madrid dibujada como una hucha que se llena (y revienta en rebajas) y tu bonus de horas como
  un anillo; después, un horario de lo que viene para ti y para 42 Madrid; *Tú y 42 Madrid*, cada cifra tuya junto a la
  semana pasada del campus; tus milestones y los proyectos que validaste. Todo tu historial (unas 120 peticiones) solo
  se lee desde su botón; entonces llegan la ficha (foto, nombre, título, coalición, milestone, curso de C o de Python,
  grado, grupos), sus cuatro cifras (tu nivel y tu posición entre los estudiantes de Madrid, tu puesto en tu kickoff,
  wallet, puntos de corrección), tres módulos de resumen, tu recorrido en una línea de tiempo y los widgets que añadas
  desde el selector del final (ninguno para empezar): añádelos, quítalos, cambia su tamaño, arrástralos y pliégalos; se
  guarda en tu navegador. **Mi holy graph** se abre desde Perfil.
- **Mi holy graph** (desde Perfil): el Common Core de C o de Python y el Outer Core como los dibuja la intra, en toda la
  ventana, para arrastrar y hacer zoom: cada proyecto en su estado (aprobado en el azul de la intra, con un anillo si
  pasa de 100, en curso, suspendido, disponible, aún no disponible u otra opción elegida) y un panel por proyecto con tu
  nota, cada intento y la flag negativa que lo suspendió, la XP y cómo le fue al campus. El selector muestra solo tus grafos:
  el de la Piscina, si la hiciste, y el de tu curso.
- **Proyectos**: tu avance (tiempo en el Cursus, XP por mes, tu promo por nivel), skills, cada proyecto e intento
  en un solo registro con su milestone (0 = Libft … 6, para el Common Core de C y el de Python; un proyecto hecho en los
  dos cursos dice cuál es cuál) y filtros por estado y milestone, los proyectos de otros cursus (Discovery, Reload…)
  aparte, exportación a CSV, exámenes, dominios técnicos (cada skill por su nivel en la escala del radar de skills, o
  las etiquetas RNCP de la intra con un cuadrado por proyecto validado y la XP que suman, con un portafolio para
  previsualizar o descargar) y tus reintentos y proyectos validados a lo largo del tiempo.
- **42 Madrid**: una página con cuatro pestañas, 42 Madrid según un recuento semanal. *Resumen*: la semana pasada
  en seis cifras (evaluaciones y por estudiante, proyectos aprobados y suspendidos, exámenes, Outstandings y flags
  negativos, black holes), las doce semanas anteriores, la hucha de puntos de evaluación (cuánto está llena, cuándo se llena, sus rebajas: una
  estimación), la clasificación de las cuatro coaliciones (en vivo, cada 15 minutos), quién hay y cada año de inicio:
  dónde está hoy, cuántos seguían 3, 6, 12 y 18 meses después de empezar y el nivel medio de quienes siguen. *Exámenes*: cada
  examen de los tracks de C y Python (inscritos, aprobados, sesiones suspendidas, a la primera, en qué sesión, mediana
  de días y tú) y los de la Piscina (tu página Proyectos también enseña cada examen tuyo junto al de 42 Madrid).
  *Cursus*: hasta dónde llega cada curso, cada proyecto como un donut (aprobado, aprobado con
  tres Outstandings, suspendido, sin días, congelado o cerrado; un intento abierto en el Common Core está en ello,
  congelado o perdido por el black hole, y en el Outer Core en ello, en ello por un alumni que aún puede hacerlo, cerrado
  o perdido; su tooltip da primero los porcentajes, luego los intentos
  suspendidos por flag y luego cómo aprobaron), el Outer Core por grupos con buscador, por qué fallan los intentos (las
  flags negativas a un lado de un eje, el resto al otro). *Piscina*: quién entró y cada día, rush y examen. Cada tooltip
  dice cómo se cuenta su cifra. Las cifras de un proyecto son exactas, con los logins de las 1 a 4 personas que cubran;
  cualquier otra cifra de menos de 5 personas sale como "< 5", salvo la retención, exacta en un mes de inicio de 5 o
  más personas.
- **Evaluaciones**: lo que devuelves (horas, personas, valoración, cuántas acabaron por debajo de 50, Outstanding en
  los dos sentidos, según el milestone de la otra persona), recibidas y hechas a lo largo del tiempo, cuándo ocurren
  (día × hora, duración, con cuánta antelación se reservaron), tu feedback (como estudiante solo
  cuenta el Cursus; las piscinas Discovery van aparte; el feedback automático de 42 se nombra como tal y queda fuera
  de las medias), los puntos de corrección, las evaluaciones canceladas (las de
  tus proyectos que cancelaste tú, con el proyecto que eran cuando se puede saber; las que canceló tu corrector; las que ibas a
  hacer y cancelaste; las veces que tu corrector no vino), los proyectos que has corregido y el registro completo de
  evaluaciones: búsqueda y filtros por flag (también ausencias), milestone del proyecto, proyecto y asiento (sin login,
  login tarde, por clúster), quién marcó ausente a quién, cuánto tarde hizo login la parte evaluada (una estimación: 3
  minutos o menos no cuentan), y el líder de un equipo con el resto a un clic.
- **Coalición**: las coaliciones de Madrid, actualizadas cada cuarto de hora, y cada punto que diste a la tuya, el bonus
  de horas en detalle con todos los bonus hasta ahora, tus puntos por origen (todos, también los que están a cero) y por
  mes y origen (pasa el ratón por un mes para ver sus partes). Las deducciones salen como TIGs.
- **Personas**: quién te evaluó más, todas las personas con las que coincidiste (o solo tus compañeros de equipo, con
  sus proyectos en una línea y el resto a un clic), tus
  conexiones agrupadas por dónde están hoy y tu círculo. Las cuentas que 42 borró forman su propio grupo en tu círculo, con
  el nombre "Borrada" y nunca con su antiguo id, no aparecen en las conexiones (una nota dice cuántas) y en las tablas salen
  como "Cuenta borrada"; el staff tiene su propio grupo. Un login de una tabla o lista
  abre la página de ese estudiante en acerezo.top, otro sitio independiente, en una pestaña nueva.
- **Logtime**: tu ritmo (racha, semanas activas, tu día hora a hora), el plano con cada ordenador que usaste (los que
  están fuera de los clústeres, aparte), días y horas (el primer año completo, con tu primer día marcado), el registro
  de sesiones, dónde ocurren las evaluaciones (las que recibiste o hiciste, por clúster, con el clúster de la otra
  persona en los últimos 60 días). Las sesiones en otros campus cuentan como horas pero no entran en los asientos ni
  clústeres de Madrid.

Cosas que merece la pena probar:

- El **selector de periodo**: todo, solo el Cursus o solo la piscina.
- La **estrella** junto al título de cada sección: las secciones marcadas se reúnen en el menú de la estrella de la barra, a un clic
  (un perfil nuevo empieza sin ninguna).
- **Actualizar** tus datos una vez por hora; la extracción va en segundo plano con el progreso en la barra. La copia que
  guarda el servidor dibuja la página al momento cuando vuelves, y una de más de un día se actualiza sola.
- El botón de **ampliar** junto a una gráfica que comparte fila la abre en grande.
- **Ajustes** (el engranaje): acento (el azul de 42 por defecto o el color de tu coalición, ajustado para que se lea
  bien en los dos temas), tema (sistema, claro u oscuro), periodo e idioma.
- **Borrar mis datos**: elimina al momento todo lo que el servidor guarda de ti, y lo que guarda este navegador.

Algunas cifras son deducciones, y la aplicación lo indica donde aparecen: la regla del bonus de horas (deducida de los
premios porque la intra no la publica, comprobada con 11 estudiantes durante 12 días; ahí las sesiones en dos
ordenadores a la vez cuentan dos veces, mientras que el tiempo conectado las une como hace la intra), la fecha de alumni, la XP por
dominio, los asientos y retrasos calculados con las sesiones de login, y qué evaluaciones canceladas cancelaste tú (con
el proyecto que eran cuando se puede saber: uno entregado y esperando sus evaluaciones entonces, o si no el que volviste
a reservar en menos de dos horas; si no, "–"). 42 borra una evaluación cancelada, así que se leen de tus puntos de corrección;
cuando cancela el estudiante al que ibas a evaluar no se escribe nada en tu lado y no se puede contar.

<details>
<summary>Capturas (perfil de prueba, no un estudiante real; modo oscuro)</summary>
<br>

<p align="center">
  <a href="images/landing-es.png"><img src="images/landing-es.png" width="49%" alt="Entrada"></a>
  <a href="images/profile-es.png"><img src="images/profile-es.png" width="49%" alt="Perfil"></a>
</p>

<p align="center">
  <a href="images/projects-es.png"><img src="images/projects-es.png" width="49%" alt="Proyectos"></a>
  <a href="images/people-es.png"><img src="images/people-es.png" width="49%" alt="Personas: conexiones"></a>
</p>

<p align="center">
  <a href="images/campus-es.png"><img src="images/campus-es.png" width="49%" alt="Campus: días y horas"></a>
  <a href="images/evaluations-es.png"><img src="images/evaluations-es.png" width="49%" alt="Evaluaciones en el tiempo"></a>
</p>

</details>

## Quién puede entrar

Estudiantes, transcenders y alumni cuyo campus principal es 42 Madrid Fundación Telefónica. El staff, los piscineros y las cuentas en
blackhole o congeladas ven una página con el motivo. El acceso se comprueba de nuevo en cada actualización.

## Tus datos

- **Sin base de datos.** Tu informe se guarda en el disco del servidor, cifrado (AES-GCM, con una clave derivada de
  `SESSION_SECRET`, en un fichero nombrado por un hash con clave), durante 7 días desde su último uso, y en memoria
  durante la hora; en tu navegador no queda nada.
- Tu token de 42 se usa una vez para saber quién eres y se descarta; los tokens nunca llegan al navegador.
- De otros estudiantes solo se guarda login, nombre, grupo (milestone, alumni, blackhole…) y si son staff y, en tus
  evaluaciones de los últimos 60 días, el asiento que usó la otra parte (y cuánto tarde hicieron login los estudiantes que
  evaluaste). Del feedback que recibiste, solo el tuyo.
- Además de los informes, el servidor escribe el registro de aceptación (un hash con clave de tu id de 42, la versión de
  la política y la fecha, que se conserva dos años), el registro de visitas de la página de operaciones del responsable
  (tu login con tu primer y último inicio de sesión, que se va con *Borrar mis datos* o dos años después de tu último
  inicio de sesión), el recuento del campus y el holy graph que dibujó el responsable.
- *Borrar mis datos* elimina tu informe (memoria y disco), cancela una actualización pendiente y borra lo que guarda
  este navegador.
- **Estadísticas del campus** (42 Madrid, solo con sesión iniciada): una vez a la semana (lunes, 04:00 de Madrid) el
  servidor lee los estudiantes del Cursus y los candidatos de la Piscina de C de 42 Madrid y guarda totales por
  proyecto, promoción, Piscina y semana (la Piscina solo se vuelve a leer cuando termina una, seis semanas después por
  sus admisiones, cuando alguien más pide salir y al menos cada ocho semanas). Todas las cifras de un proyecto son exactas, y la que compartan de 1 a 4 personas, en un
  proyecto de cualquier tamaño (un resultado o un motivo de suspenso, incluida una flag negativa), muestra sus logins al
  lado, así que a menudo se puede saber cómo le fue a cada una, como ya lo muestra la intra; cualquier otra cifra de
  menos de 5 personas sale como "< 5". Mientras cuenta, el sitio se cierra para todos menos el
  responsable. Los estudiantes de `OPTOUT_LOGINS` quedan fuera. Después, con el sitio abierto, lee el historial de puntos
  de corrección de cada estudiante del Cursus para estimar la hucha, y solo guarda totales por día.
- **Resumen ligero**: al entrar, y en una visita más de una hora después de la última lectura, se leen unas diez
  peticiones de tus propios datos para el Perfil, que se guardan dos horas en la memoria del servidor; todo tu historial,
  solo desde su botón.
- Quien pide no aparecer sale como "Hidden N", sin nombre, foto ni asiento, en los informes de los demás (`OPTOUT_LOGINS`):
  el número solo distingue a unas personas de otras dentro de ese informe, y su login desaparece también de los nombres
  de equipo y los comentarios.
- Para tu posición en Madrid, el servidor lee el nivel de todos los estudiantes del Cursus de Madrid una vez por hora
  y guarda solo los números, en memoria: ningún login, nombre ni id.
- Un enlace de login a acerezo.top solo le manda ese login a ese sitio cuando haces clic, sin decirle desde qué página llegas.
- El servidor corre en Amazon Web Services, en la UE (Estocolmo), y se llega a él a través de Cloudflare.

La política completa está en la página de Privacidad de la aplicación. Problemas de seguridad: mira
[SECURITY.md](../SECURITY.md).

## Stack

- **Servidor**: Go 1.27, solo con la biblioteca estándar. Un único binario con el cliente y la extracción de la API
  de 42 (`server/api42/`), el análisis y las reglas del currículo (`server/core/`) y el servidor web: inicio de sesión
  con OAuth2 de 42, una API JSON, una cola de trabajos en el propio proceso y un almacén en memoria con caducidad
  (`server/internal/`).
- **Aplicación del navegador**: Vue 3.5, Vue Router 5 y TypeScript 5.9, compilada con Vite 8 e incrustada en el
  binario (`web/`). Las gráficas son SVG y HTML propios, sin librerías de gráficas.
- **Despliegue**: Docker Compose, Caddy 2.11 (HTTPS, cabeceras, compresión) y, en producción, un túnel de Cloudflare.
  La imagen se construye por etapas (Node 26 → Go 1.27 → distroless) y corre sin root; todas las imágenes base van
  fijadas por digest.
- **Tests**: `testing` de Go y Vitest 5.

## Compilar y arrancar

```
make                 # lista los comandos
make certs           # certificados HTTPS para https://localhost (mkcert si está, si no openssl)
make dev             # compila, arranca y abre https://localhost en Chrome sin perfiles guardados (solo inicio de sesión real con 42)
make dev-build       # dev más los perfiles de prueba sintéticos
make dev-real        # dev-build más los perfiles reales de DEV_REAL_LOGINS (se descargan una vez, ~120 peticiones cada uno)
make dev-live        # dev-real más edición en vivo: abre en Chrome la app del navegador desde web/src en http://localhost:5173
make dev-logs        # sigue los logs de dev
                     # cada nivel de dev se engancha a un dev ya levantado, salvo que cambien el código, los ajustes o el nivel; make dev-down baja de nivel
make dev-down        # para dev (los informes guardados se quedan)
make test            # tests de Go, comprobación de tipos, Vitest y tests de tools/update.sh
make holygraph       # reconstruye los datos del holy graph desde el catálogo de proyectos de la API (14 peticiones)
make update          # actualiza imágenes base, paquetes npm y Actions (parches y menores) y pasa make test; cada nivel de dev lista lo desactualizado
make production      # compila y arranca https://ravazque.info a través del túnel de Cloudflare; avisa si falta el recuento de 42 Madrid
make production-down # para producción (el registro de aceptación se queda en su volumen)
make logs            # sigue los logs de producción
make snapshot        # data/42.json del sitio a partir del informe guardado: lo que enviaría el botón de publicar
make site-sync       # ui.css y fonts.css del sitio a partir del aspecto de la app (el sitio clonado en ../ravazque.github.io)
make clean           # dev-down y los ficheros generados
make fclean          # clean, la imagen, volúmenes e informes guardados de dev, y web/node_modules
make re              # fclean y dev-build
```

`clean`, `fclean`, `re` y `test` nunca tocan producción: solo lo hacen `make production`, `make production-down` y
`make logs`.

Requisitos: Docker con el plugin de Compose, `make`, y `mkcert` u `openssl`. Go 1.27, Node 26 y Python 3.12 solo
para `make test` y las herramientas de desarrollo.

### Primera vez

1. Registra una aplicación de 42 en https://profile.intra.42.fr/oauth/applications (scope `public`) con las dos
   redirect URI, `https://ravazque.info/auth/callback` y `https://localhost/auth/callback`: inicia sesión en las dos.
   Hasta dos más son opcionales y solo añaden presupuesto de peticiones.
2. Ejecuta `make`: copia `.env.example` a `.env`. Rellénalo (abajo) y mantenlo privado (`chmod 600 .env`).
3. `make certs`, después `make dev-build`: https://localhost se abre en Chrome.

### Configuración

Todo vive en un único `.env`, que nunca se sube al repositorio. `.env.example` explica cada valor:

```
FT_UID, FT_SECRET            # app de 42 con la que se entra, en producción y en dev; también responde peticiones
FT_SECRET_NEXT               # opcional: su secreto rotado, se prueba cuando 42 rechaza FT_SECRET y luego va primero
FT_UID_2, FT_SECRET_2        # opcional: más presupuesto de peticiones, nunca inicia sesión
FT_UID_3, FT_SECRET_3        # opcional: más presupuesto de peticiones, nunca inicia sesión
FT_SECRET_2_NEXT, _3_NEXT    # opcional: los secretos rotados de esas dos apps
SESSION_SECRET               # openssl rand -hex 32
CONTROLLER_NAME              # responsable del tratamiento que nombra la política de privacidad
CONTACT_EMAIL                # contacto para solicitudes de privacidad (páginas Acerca de y Privacidad)
TUNNEL_TOKEN                 # producción: el token del túnel de Cloudflare
DEV_REAL_LOGINS              # dev: logins de 42 (separados por comas) cuyos informes reales sirve make dev-real
OPTOUT_LOGINS                # opcional: logins que se muestran como "Hidden"
CAMPUS_RESERVE               # opcional: devtools campus/pool, peticiones por app y hora que quedan para entrar (400)
VISITORS_SEED                # opcional, una vez: logins que entraron antes del registro de visitas (solo sin fichero)
ISSUES_URL                   # opcional: enlace "Informar de un problema"
OWNER_LOGIN, GITHUB_TOKEN,   # opcional: el botón de publicar (oculto salvo que OWNER_LOGIN,
GITHUB_REPO, GITHUB_BRANCH   #   GITHUB_TOKEN y GITHUB_REPO estén definidos)
```

## Modos

- **Dev** (`make dev-build`, https://localhost) entra con la misma app de 42 que producción. La página de entrada
  ofrece además once perfiles **Test** (un estudiante nuevo, uno a mitad del Common Core, un transcender del Outer Core,
  un alumni, un estudiante de la rama Python, un transcender de la rama Python, un estudiante que pasó de C a Python,
  dos para revisar las tablas y listas laterales, uno con muy pocos datos, que las rellena de plantillas, y otro con
  muchos, que las hace desplazarse, uno a dos días del kickoff sin nada después de la Piscina, y uno con todo: cada
  asiento de los clusters y cien evaluaciones recientes): datos
  sintéticos movidos a la fecha de hoy, nunca personas reales, que no pueden publicar ni actualizar. `make dev-real`
  añade **Real · login** para los logins de `DEV_REAL_LOGINS`, guardados en `web/preview/` (solo en local). Un cambio
  en el código necesita `make dev-build` de nuevo; `make dev-live` muestra al momento los cambios de la app del navegador,
  también los de `ui.json` y `colors.json` (el código del servidor sigue necesitando reconstruir). Dev tiene además el
  editor del holy graph del responsable (`/app/holygraph/edit`): mover, cambiar de tamaño y de forma cada proyecto,
  dibujar sus líneas y agrupar el Outer Core; guarda en el servidor y producción lo recibe con la importación de Server
  stats, igual que un recuento del campus hecho en dev.
- **Producción** (`make production`, https://ravazque.info) se sirve a través de un túnel
  de Cloudflare con nombre (Zero Trust → Networks → Tunnels: un conector Docker cuyo hostname público apunta a
  `http://caddy:8080`; su token va en `TUNNEL_TOKEN`). Dev y producción son proyectos de Compose distintos y pueden
  funcionar a la vez. Corre en una sola máquina, hoy un EC2 de AWS en Estocolmo.

### Actualizar producción

En la máquina que la sirve:

```
git pull --rebase    # el código nuevo (y lo que haya subido el botón de publicar)
make production-down # opcional: para los contenedores; los volúmenes (el registro de aceptación) se quedan
make production      # reconstruye la imagen con el código que tienes y la vuelve a arrancar
```

`make production` solo también sirve: reconstruye y sustituye solo lo que cambió, con unos segundos sin servicio.
Nunca añadas `-v` a un `down` a mano: eso borra los volúmenes, también el registro de aceptación. Lo que se pierde al
reiniciar es la memoria: todo el mundo vuelve a iniciar sesión y su informe vuelve desde el disco del servidor, cifrado
(se abre mientras `SESSION_SECRET` no cambie). Los datos nuevos que añade una versión al informe aparecen tras la
siguiente actualización de cada persona.

Si el volumen de producción no tiene un recuento de 42 Madrid (`/data/campus.json`), `make production` lo dice antes de
arrancar: lo que cuesta contar al arrancar y cómo traer uno de make dev (Estadísticas del servidor > *Descargar el
recuento* allí y luego *Importar un recuento…* en producción, o el fichero copiado al volumen). Pregunta si contar ya;
si no, el servidor espera al recuento del lunes (`CAMPUS_WAIT`).

### El presupuesto de la API de 42

Cada app de 42 puede hacer 2 peticiones por segundo y 1200 por hora, compartidas por todos los usuarios, así que la
aplicación las cuida:

- una actualización por usuario y hora, de una en una;
- listas pedidas en lotes de 100, y las listas independientes a la vez;
- peticiones repartidas entre todas las apps configuradas.

Una actualización completa son unas 120 peticiones y 40 segundos con tres apps, y cada actualización registra cuántas
peticiones ha hecho. Cuando queda poco presupuesto en la hora, el trabajo espera a la siguiente. Los niveles de Madrid
(tu posición en Perfil) cuestan unas 26 peticiones una vez por hora, compartidas por todos, y cuánta gente hay en el
campus unas 4 más. El recuento semanal del campus son unas 1.800 peticiones del Cursus, más 2
para saber si cambió alguna Piscina y, solo entonces, unas 2.700 de la Piscina (medido el 2026-12-02: 4.476 peticiones
y 1 h 48 min con ambas), y después unas 2.550 de la hucha (una hora, con el sitio abierto), a una petición por segundo por app, dejando 400 por hora para quien
inicia sesión (60 mientras el sitio está cerrado por él).

## La página pública y su workflow

El sitio del CV es una página estática en su propio repositorio,
[ravazque.github.io](https://github.com/ravazque/ravazque.github.io): el CV del autor (`cv.json`, editado a mano,
EN/ES) y un resumen de 42 (`data/42.json`). El botón **Publicar** de la aplicación (solo para el autor, también en
producción) escribe ese resumen y lo sube a la `main` de ese repositorio mediante la API de GitHub. El resumen es una lista cerrada de campos: nivel, estado del cursus, proyectos
validados, recuento de evaluaciones, coalición y mejores skills. Nunca incluye datos de contacto, asientos, horas,
ids, tokens, fotos ni nada sobre otros estudiantes.

Puesta en marcha:

1. Crea un token fine-grained en https://github.com/settings/personal-access-tokens con acceso solo al repositorio
   del sitio y **Contents: Read and write**. Ponlo en `GITHUB_TOKEN`, con `GITHUB_REPO=<usuario>/<usuario>.github.io`
   y `OWNER_LOGIN`. Si el token se filtrase, solo podría cambiar el sitio del CV, nunca este código.
2. El aspecto del sitio sigue al de la app: `make site-sync` escribe su `ui.css` y su `fonts.css` en la copia del
   sitio (`SITE_DIR`, por defecto `../ravazque.github.io`); haz commit allí. `accent.js` y los controles se mantienen
   iguales a mano.
3. Como el botón sube a la `main` del sitio, haz `git pull --rebase` allí antes de subir trabajo local.

## Premios

Premios votados entre compañeros de 42 Madrid: una aplicación pequeña aparte en `awards/` (Go, SQLite, páginas
generadas en el servidor) en https://awards.ravazque.info, con su propio proyecto de Compose, túnel de Cloudflare y
política de privacidad (su página Privacidad). Entran con 42 estudiantes, transcenders y alumni; entrar acepta esa
política y te hace candidato (el staff nunca). El admin crea secciones y categorías, cada una con su ventana de voto,
todos o unos candidatos elegidos, y personas fuera; un voto por categoría (cambiable mientras está abierta si la
categoría lo permite), nunca a ti mismo; el staff puede mirar pero no votar. El admin publica los resultados por
categoría o sección, solo el ranking o con porcentajes, y solo cuando la votación de esa categoría ha cerrado. Los votos
no son secretos para el admin, que además puede comparar el estado de los votantes entonces y ahora con la API de 42
(solo recuentos). `AWARDS_RETENTION_DAYS` (90) días después de la última publicación, los votantes se anonimizan y las
cuentas se borran.

Los admins de `AWARDS_ADMINS` también fijan, desde el panel, el nombre y el anuncio del evento en los dos idiomas, cuándo
abre y termina (la portada cuenta atrás hasta uno u otro) y los colaboradores que aparecen en la portada; un colaborador
con login puede ser co-admin, que lleva el panel salvo esas dos secciones. ravazque.info muestra un aviso de una línea con
la cuenta atrás mientras el admin lo tenga activado: su servidor lee el `/announce.json` público de los premios cada 15
minutos (`AWARDS_URL`).

```
make awards-dev        # http://localhost:8090 en modo dev: dev-admin, dev-student y dev-staff entran sin 42 (datos sintéticos)
make awards-dev-reset  # borra la base de datos de dev y empieza de nuevo
make awards-test       # go vet y go test -race de awards/
make awards-production # https://awards.ravazque.info por su propio túnel (AWARDS_TUNNEL_TOKEN)
make awards-down       # para dev y producción (los votos se quedan en el volumen awards)
make awards-logs       # sigue los logs de producción
```

Sus ajustes van en el mismo `.env`: `AWARDS_NAME`, `AWARDS_ADMINS`, `AWARDS_FT_UID`, `AWARDS_FT_SECRET` (y
`AWARDS_FT_SECRET_NEXT`), `AWARDS_TUNNEL_TOKEN`, `AWARDS_RETENTION_DAYS`, y el `AWARDS_URL` de ravazque.info;
`.env.example` explica cada uno.

## CI/CD

Cada pull request y cada push a `main` ejecutan `.github/workflows/ci.yml`:

- `go`: vet, tests con el detector de carreras y govulncheck, del servidor y de los premios;
- `web`: comprobación de tipos, tests, compilación y `npm audit` de la aplicación del navegador;
- `image`: la imagen de Docker compila;
- `secrets`: gitleaks sobre todo el historial, y un control de que no se sube ningún fichero privado (`.env`,
  resultados de compilación, carpetas locales).

`main` está protegida: los cuatro checks tienen que pasar, y el force-push y el borrado están bloqueados. CodeQL analiza Go, TypeScript y los workflows, y las
alertas de Dependabot avisan de dependencias vulnerables. Las actualizaciones se aplican a mano con `make update`
(`tools/update.sh`): digests de las imágenes, cloudflared, paquetes npm y Actions a la última versión de parche o
menor, y después `make test`; las versiones mayores solo se listan. Cada `make dev*` lista lo desactualizado (lo
consulta como mucho una vez al día). Las Actions van fijadas por SHA de commit.

La aplicación web no la despliega el CI: producción corre en una sola máquina (hoy un EC2 de AWS) y se actualiza allí
con `make production`.

## Tests

`make test` lo ejecuta todo:

- los tests de Go junto a su código en `server/`. El análisis se compara con ficheros golden guardados, incluido el
  orden de las claves;
- los tests de la aplicación del navegador en `web/src/` (Vitest), que también comprueban que cada texto existe en
  los dos idiomas;
- `tools/update.sh selftest`, las comprobaciones del propio script de actualización.

Los datos de prueba están anonimizados o son sintéticos.

## Personalizar

- `server/core/data/colors.json`: los colores del sitio, claro y oscuro. Primero los que se cambian de uno en uno por un
  nombre claro (piscine, common-core, outer-core, alumni, frozen, black-hole, ok, outstanding, fail), cada uno diciendo a
  quién o qué marca, y después el resto; VS Code muestra un selector de color junto a cada valor (`colors.schema.json`).
- `server/core/data/ui.json`: los colores neutros, tipografía, espaciado, puntos de corte y disposición de los paneles;
  con `colors.json`, servido como `/ui.css`.
- `web/src/styles/spacing.css`: cada distancia y línea de cada página, sección a sección, para ajustar a mano (los
  valores negativos acercan más).
- `web/src/styles/zoom.css`: el panel que abre una gráfica en grande (ancho, alto, posición, márgenes, alto de la
  gráfica, cuánto se oscurece la página de detrás).
- `server/core/data/i18n/{en,es}.json`: todos los textos; los dos ficheros deben tener las mismas claves.
- `server/core/data/tracks.json`: a qué milestone del Common Core pertenece cada proyecto, para los cursos de C y de
  Python. Cualquier otro proyecto del 42cursus cuenta como Outer Core.
- `server/core/data/skills.json` (orden de las skills) y `rncp.json` (los proyectos detrás de cada etiqueta RNCP).
- `server/core/data/holygraph.json`: la estructura del holy graph, que construye `tools/holygraph/build.py` (`make
  holygraph`); el editor del responsable en dev dibuja encima.

## Licencia

[AGPL-3.0](../LICENSE). Si ofreces una versión modificada como servicio en red, debes ofrecer su código a sus
usuarios.
