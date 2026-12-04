# ravazque.info

42 Madrid Fundación Telefónica en cifras, a partir de la API de 42. Inicia sesión con tu cuenta de 42 para ver el
campus semana a semana: evaluaciones, proyectos aprobados y suspendidos, exámenes por rank, la hucha de puntos de
evaluación, las coaliciones, cada proyecto del Cursus y las Piscinas de C. No se lee nada de tu propio historial. En
español e inglés, claro y oscuro, en el azul de 42 o en el color de tu coalición.

En marcha en **https://ravazque.info**. Es un proyecto independiente: no está hecho, gestionado ni respaldado por 42
ni por 42 Madrid Fundación Telefónica.

La página pública con el CV del autor (https://ravazque.github.io) está en su propio repositorio,
[ravazque.github.io](https://github.com/ravazque/ravazque.github.io).

*<p align="left"> <c>Selector de idioma del README.md ➜</c> <b>Español</b> · <a href="../README.md">English</a></p>*

## Qué ves

Cuatro pestañas en la barra, todas de un recuento semanal de 42 Madrid (lunes, 04:00 de Madrid). Cada elección queda en
la dirección.

- **Resumen**: la semana pasada en una línea (evaluaciones, proyectos aprobados y suspendidos, quién trascendió,
  Outstandings y flags negativas, black holes) con los exámenes aprobados por rank; quién hizo más (las tres personas que
  rellenaron más evaluaciones y las tres que validaron más proyectos, por login); la hucha de puntos de evaluación, cómo
  de llena está, cuándo se llena y sus ventas (una estimación), con los días y las ventas pasadas plegados; la
  clasificación de las cuatro coaliciones de Madrid (en directo, cada 15 minutos) y los puntos que ganó cada una semana a
  semana; las doce semanas anteriores; quién hay; cada año de inicio: dónde está hoy, cuántos seguían 3, 6, 12 y 18 meses
  después de empezar y el nivel medio de quienes siguen.
- **Exámenes**: cada examen de los tracks de C y Python (inscritos, aprobados, sesiones suspendidas, aprobados a la
  primera, en qué sesión, mediana de días) y los de la Piscina.
- **Cursus**: hasta dónde llega cada track, cada proyecto como un donut hito a hito (aprobado, aprobado con tres
  Outstandings, suspendido, sin días, congelado o cerrado; su tooltip da los porcentajes, los intentos suspendidos por
  flag y cómo aprobaron), el Outer Core por grupos con buscador, por qué fallan los intentos (las flags negativas a un lado
  de un eje, el resto al otro).
- **Piscina**: quién entró, cada Piscina (una reciente dice que su admisión está pendiente), cada día, rush y examen.

Cada tooltip dice cómo se cuenta su cifra. Las cifras de un proyecto son exactas, con los logins de las 1 a 4 personas
que cubran; cualquier otra cifra de menos de 5 personas sale como "< 5", salvo la retención, exacta en un mes de inicio de 5 o más personas. Lo lleno de la hucha y el final de una venta son
estimaciones, y la página lo dice.

## Quién puede entrar

Estudiantes, transcenders y alumni cuyo campus principal es 42 Madrid Fundación Telefónica. El staff, los piscineros y las cuentas en
blackhole o congeladas ven una página con el motivo. El acceso se comprueba de nuevo en cada inicio de sesión.

## Tus datos

- **No se lee nada de tu propio historial.** Al entrar se lee tu perfil de 42 una vez, para comprobar que puedes usar el
  sitio y para tu nombre, el enlace a tu foto y el color de tu coalición; después tu token de 42 se descarta y nunca
  llega al navegador.
- El servidor guarda tu sesión en memoria, el registro de aceptación (una huella con clave de tu id de 42, la versión de
  la política y la fecha, durante dos años) y el registro de visitas para la página de operaciones del responsable (tu
  login con tu primer y último inicio de sesión, que se va con *Borrar mis datos* o dos años después del último).
- **Estadísticas del campus** (solo con sesión iniciada): una vez a la semana el servidor lee los estudiantes del Cursus
  y los candidatos de la Piscina de C de 42 Madrid y guarda totales por proyecto, promoción, Piscina y semana (la Piscina
  solo se vuelve a leer cuando termina una, seis semanas después por sus admisiones, cuando alguien más pide salir y al
  menos cada ocho semanas). Todas las cifras de un proyecto son exactas, y la que compartan de 1 a 4 personas, en un
  proyecto de cualquier tamaño (un resultado o un motivo de suspenso, incluida una flag negativa), muestra sus logins al
  lado; cualquier otra cifra de menos de 5 personas sale como "< 5". Nombra además a las tres personas que rellenaron más
  evaluaciones y a las tres que validaron más proyectos (exámenes aparte) la semana pasada, entre las que cuenta. Mientras
  cuenta, el sitio se cierra para todos menos el responsable. Los estudiantes de `OPTOUT_LOGINS` quedan fuera de todo, y
  las cuentas borradas también. Después, con el sitio abierto, lee el historial de puntos de corrección de cada
  estudiante del Cursus para estimar la hucha, y solo guarda totales por día.
- Las puntuaciones de las coaliciones en la primera lectura de cada semana se guardan durante las últimas 13 semanas
  (`coalition-weeks.json`, junto al recuento): cifras públicas, nada sobre nadie.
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
- **Tests**: `testing` de Go, Vitest 5 y `unittest` de Python.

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
make test            # tests de Go, comprobación de tipos y Vitest, tests del informe de evaluaciones y de tools/update.sh
make holygraph       # reconstruye los datos del holy graph desde el catálogo de proyectos de la API (14 peticiones)
make update          # actualiza imágenes base, paquetes npm y Actions (parches y menores) y pasa make test; cada nivel de dev lista lo desactualizado
make production      # compila y arranca https://ravazque.info a través del túnel de Cloudflare; avisa si falta el recuento de 42 Madrid
make production-down # para producción (el registro de aceptación se queda en su volumen)
make logs            # sigue los logs de producción
make snapshot        # data/42.json del sitio a partir del informe guardado: lo que enviaría el botón de publicar
make site-sync       # ui.css y fonts.css del sitio a partir del aspecto de la app (el sitio clonado en ../ravazque.github.io)
make eval-report     # pide un login de 42 y escribe su historial de evaluaciones en una página HTML privada (~130 peticiones)
make report          # lo mismo, y abre la página en Chrome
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
FT_UID_2, FT_SECRET_2        # opcional: más presupuesto de peticiones, nunca inicia sesión
FT_UID_3, FT_SECRET_3        # opcional: más presupuesto de peticiones, nunca inicia sesión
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
reiniciar es la memoria: todo el mundo vuelve a iniciar sesión; el recuento y las semanas de las coaliciones siguen en el
disco.

Si el volumen de producción no tiene un recuento de 42 Madrid (`/data/campus.json`), `make production` lo dice antes de
arrancar: lo que cuesta contar al arrancar y cómo traer uno de make dev (Estadísticas del servidor > *Descargar el
recuento* allí y luego *Importar un recuento…* en producción, o el fichero copiado al volumen). Pregunta si contar ya;
si no, el servidor espera al recuento del lunes (`CAMPUS_WAIT`).

### El presupuesto de la API de 42

Cada app de 42 puede hacer 2 peticiones por segundo y 1200 por hora, compartidas por todos los usuarios. Este sitio no
lee nada personal: entrar cuesta dos peticiones (tu perfil y tus coaliciones), y las puntuaciones de las coaliciones una
cada 15 minutos. El recuento semanal del campus son unas 1.800 peticiones del Cursus, más 2 para saber si cambió alguna
Piscina y, solo entonces, unas 2.700 de la Piscina (medido el 2026-12-02: 4.476 peticiones y 1 h 48 min con ambas), y
después unas 2.550 de la hucha (una hora, con el sitio abierto), a una petición por segundo por app, dejando 400 por
hora para quien inicia sesión (60 mientras el sitio está cerrado por él).

## CI/CD

Cada push y cada pull request ejecutan `.github/workflows/ci.yml`:

- `go`: vet, tests con el detector de carreras y govulncheck;
- `web`: comprobación de tipos, tests, compilación y `npm audit` de la aplicación del navegador, y los tests del informe de evaluaciones;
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
- los tests del informe de evaluaciones en `tools/evaluation-report/`.

Los datos de prueba están anonimizados o son sintéticos.

## Herramientas

- [`tools/evaluation-report`](../tools/evaluation-report/README.md): `make eval-report` pide un login de 42 y escribe el historial de
  evaluaciones de ese estudiante en una página HTML privada: cada intento con sus correctores, tiempos y asientos. Se ejecuta
  en local, no forma parte de la aplicación desplegada y podría convertirse en una página de ella más adelante. Oculta a los
  estudiantes de `OPTOUT_LOGINS` igual que la aplicación, pero queda fuera de la política de privacidad del sitio: mira su
  sección Privacy.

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
